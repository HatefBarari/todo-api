package user

import (
	"context"
	"errors"
	"time"

	"github.com/HatefBarari/todo-api/config"
	"github.com/HatefBarari/todo-api/internal/pkg/auth" // فقط برای UsersColl اگر لازم شد
	driver "go.mongodb.org/mongo-driver/mongo"
)

type Service struct {
	repo Repository
	cfg  *config.Config
}

func NewService(cfg *config.Config) *Service {
	return &Service{
		repo: NewMongoRepo(),
		cfg:  cfg,
	}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*RegisterResponse, error) {
	// duplicate email?
	existing, _ := s.repo.GetByEmail(ctx, req.Email)
	if existing != nil {
		return nil, errors.New("email already exists")
	}
	// hash password
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	// create user
	u := &User{
		Email:        req.Email,
		PasswordHash: hash,
		CreatedAt:    time.Now(),
	}
	if err := s.repo.Create(ctx, u); err != nil {
		// mongo duplicate key
		if driver.IsDuplicateKeyError(err) {
			return nil, errors.New("email already exists")
		}
		return nil, err
	}
	// generate tokens
	acc, ref, err := auth.GenerateTokens(
		u.ID,
		s.cfg.Auth.AccessSecret,
		s.cfg.Auth.RefreshSecret,
		s.cfg.Auth.AccessTTLMin,
		s.cfg.Auth.RefreshTTLHour,
	)
	if err != nil {
		return nil, err
	}
	return &RegisterResponse{
		AccessToken:  acc,
		RefreshToken: ref,
	}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	u, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if u == nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
		return nil, errors.New("invalid email or password")
	}
	acc, ref, err := auth.GenerateTokens(
		u.ID, // ← اصلاح اصلی
		s.cfg.Auth.AccessSecret,
		s.cfg.Auth.RefreshSecret,
		s.cfg.Auth.AccessTTLMin,
		s.cfg.Auth.RefreshTTLHour,
	)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{
		AccessToken:  acc,
		RefreshToken: ref,
	}, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*RefreshResponse, error) {
	claims, err := auth.ValidateToken(refreshToken, s.cfg.Auth.RefreshSecret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	// فقط access جدید
	acc, _, err := auth.GenerateTokens(
		claims.UserID,
		s.cfg.Auth.AccessSecret,
		s.cfg.Auth.RefreshSecret,
		s.cfg.Auth.AccessTTLMin,
		s.cfg.Auth.RefreshTTLHour,
	)
	if err != nil {
		return nil, err
	}
	return &RefreshResponse{AccessToken: acc}, nil
}