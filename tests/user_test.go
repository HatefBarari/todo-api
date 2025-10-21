package tests

import (
	"context"
	"testing"
	"time"

	"github.com/HatefBarari/todo-api/internal/user"
	"github.com/stretchr/testify/assert"
	drivermongo "go.mongodb.org/mongo-driver/mongo"
)

func TestUserDuplicateEmail(t *testing.T) {
	cleanupCollections() // Clean up before test
	repo := user.NewMongoRepo()
	ctx := context.Background()

	// ۱) insert اول
	u1 := &user.User{
		Email:        "test@example.com",
		PasswordHash: "hashed",
		CreatedAt:    time.Now(),
	}
	err := repo.Create(ctx, u1)
	assert.NoError(t, err)
	assert.NotEmpty(t, u1.ID) // ← بعد Insert پر می‌شه

	// ۲) duplicate
	u2 := &user.User{
		Email:        "test@example.com",
		PasswordHash: "hashed2",
		CreatedAt:    time.Now(),
	}
	err = repo.Create(ctx, u2)
	assert.Error(t, err) // باید duplicate بیاد
	assert.True(t, drivermongo.IsDuplicateKeyError(err), "Expected duplicate key error")
}