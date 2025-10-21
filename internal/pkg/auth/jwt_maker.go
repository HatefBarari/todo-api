package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"uid"`
	jwt.RegisteredClaims
}

// GenerateTokens return (access, refresh, err)
func GenerateTokens(uid, accessSecret, refreshSecret string, accMin, refHour int) (acc, ref string, err error) {
	now := time.Now()
	// access
	accClaims := Claims{
		UserID: uid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(accMin) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	accToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accClaims)
	acc, err = accToken.SignedString([]byte(accessSecret))
	if err != nil {
		return "", "", err
	}
	// refresh
	refClaims := Claims{
		UserID: uid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(refHour) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	refToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refClaims)
	ref, err = refToken.SignedString([]byte(refreshSecret))
	return acc, ref, err
}

// ValidateToken parses and verifies JWT (access or refresh)
func ValidateToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}