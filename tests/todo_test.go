package tests

import (
	"context"
	"testing"
	"time"

	"github.com/HatefBarari/todo-api/internal/todo"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestTodoCRUD(t *testing.T) {
	cleanupCollections() // Clean up before test
	repo := todo.NewMongoRepo()
	userID := primitive.NewObjectID().Hex()
	ctx := context.Background()

	// 1) Create
	req := todo.CreateRequest{Title: "Test task"}
	t1 := &todo.Todo{
		UserID:    userID,
		Title:     req.Title,
		Done:      false,
		CreatedAt: time.Now(),
	}
	err := repo.Create(ctx, t1) // فقط error
	assert.NoError(t, err)
	assert.NotEmpty(t, t1.ID) // بعد Insert پر شده

	// 2) Get
	got, err := repo.GetByID(ctx, t1.ID, userID)
	assert.NoError(t, err)
	assert.Equal(t, "Test task", got.Title)

	// 3) Update
	got.Done = true
	err = repo.Update(ctx, got)
	assert.NoError(t, err)

	// 4) List
	list, err := repo.List(ctx, userID)
	assert.NoError(t, err)
	assert.Len(t, list, 1)
	assert.True(t, list[0].Done)

	// 5) Delete
	err = repo.Delete(ctx, t1.ID, userID)
	assert.NoError(t, err)
	list, _ = repo.List(ctx, userID)
	assert.Len(t, list, 0)
}