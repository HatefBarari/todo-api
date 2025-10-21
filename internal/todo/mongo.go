package todo

import (
	"context"
	"errors"

	"github.com/HatefBarari/todo-api/internal/pkg/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type mongoRepo struct{}

func NewMongoRepo() Repository { return &mongoRepo{} }


func (r *mongoRepo) Create(ctx context.Context, t *Todo) error {
	res, err := mongo.DB().Collection("todos").InsertOne(ctx, t)
	if err != nil {
		return err
	}
	t.ID = res.InsertedID.(primitive.ObjectID).Hex() // ← string ID
	return nil
}
func (r *mongoRepo) GetByID(ctx context.Context, id, userID string) (*Todo, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	var t Todo
	err = mongo.DB().Collection("todos").FindOne(ctx, bson.M{"_id": oid, "user_id": userID}).Decode(&t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
func (r *mongoRepo) List(ctx context.Context, userID string) ([]*Todo, error) {
	cur, err := mongo.DB().Collection("todos").Find(ctx, bson.M{"user_id": userID}, options.Find().SetSort(bson.M{"created_at": -1}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []*Todo
	for cur.Next(ctx) {
		var t Todo
		if err := cur.Decode(&t); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	return out, cur.Err()
}


func (r *mongoRepo) Update(ctx context.Context, t *Todo) error {
	oid, err := primitive.ObjectIDFromHex(t.ID)
	if err != nil {
		return err
	}
	update := bson.M{
		"$set": bson.M{
			"title": t.Title,
			"done":  t.Done,
		},
	}
	_, err = mongo.DB().Collection("todos").UpdateOne(ctx, bson.M{"_id": oid, "user_id": t.UserID}, update)
	return err
}

func (r *mongoRepo) Delete(ctx context.Context, id, userID string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	res, err := mongo.DB().Collection("todos").DeleteOne(ctx, bson.M{"_id": oid, "user_id": userID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("todo not found")
	}
	return nil
}