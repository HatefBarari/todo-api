package tests

import (
	"context"

	"github.com/HatefBarari/todo-api/internal/pkg/mongo"
	"go.mongodb.org/mongo-driver/bson"
	drivermongo "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// cleanupCollections clears all test collections and recreates indexes
func cleanupCollections() {
	ctx := context.Background()
	mongo.UsersColl().Drop(ctx)
	mongo.DB().Collection("todos").Drop(ctx)
	
	// Recreate the unique index on email field
	idx := mongo.UsersColl().Indexes()
	_, err := idx.CreateOne(ctx, drivermongo.IndexModel{
		Keys: bson.M{"email": 1}, 
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		// Log error but don't fail the test
		// The index might already exist
	}
}
