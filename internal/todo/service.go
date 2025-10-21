package todo

import (
	"context"
	"errors"
	"time"

	"github.com/HatefBarari/todo-api/config"
	"go.mongodb.org/mongo-driver/mongo"
)

type Service struct {
	repo Repository
	cfg  *config.Config
}

func NewService(cfg *config.Config) *Service {
	return &Service{repo: NewMongoRepo(), cfg: cfg}
}

func (s *Service) Create(ctx context.Context, userID string, req CreateRequest) (*Response, error) {
	t := &Todo{
		UserID:    userID,
		Title:     req.Title,
		Done:      false,
		CreatedAt: time.Now(),
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	return &Response{
		ID:        t.ID,
		Title:     t.Title,
		Done:      t.Done,
		CreatedAt: t.CreatedAt,
	}, nil
}
func (s *Service) List(ctx context.Context, userID string) ([]*Response, error) {
	list, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]*Response, len(list))
	for i, t := range list {
		out[i] = &Response{ID: t.ID, Title: t.Title, Done: t.Done, CreatedAt: t.CreatedAt}
	}
	return out, nil
}
func (s *Service) Get(ctx context.Context, id, userID string) (*Response, error) {
	t, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("todo not found")
		}
		return nil, err
	}
	return &Response{ID: t.ID, Title: t.Title, Done: t.Done, CreatedAt: t.CreatedAt}, nil
}
func (s *Service) Update(ctx context.Context, id, userID string, req UpdateRequest) (*Response, error) {
	t, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("todo not found")
		}
		return nil, err
	}
	if req.Title != "" {
		t.Title = req.Title
	}
	if req.Done != nil {
		t.Done = *req.Done
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	return &Response{ID: t.ID, Title: t.Title, Done: t.Done, CreatedAt: t.CreatedAt}, nil
}
func (s *Service) Delete(ctx context.Context, id, userID string) error {
	if err := s.repo.Delete(ctx, id, userID); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return errors.New("todo not found")
		}
		return err
	}
	return nil
}