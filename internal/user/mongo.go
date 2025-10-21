// package user

// import (
// 	"context"
// 	"errors"

// 	"github.com/HatefBarari/todo-api/internal/pkg/mongo" // پکیج داخلی ما
// 	"go.mongodb.org/mongo-driver/bson"
// 	driver "go.mongodb.org/mongo-driver/mongo" // alias برای ErrNoDocuments
// )

// type mongoRepo struct{}

// // NewMongoRepo سازنده‌ی implementation
// func NewMongoRepo() Repository {
// 	return &mongoRepo{}
// }

// func (r *mongoRepo) Create(ctx context.Context, u *User) error {
// 	_, err := mongo.UsersColl().InsertOne(ctx, u)
// 	return err
// }

// func (r *mongoRepo) GetByEmail(ctx context.Context, email string) (*User, error) {
// 	res := mongo.UsersColl().FindOne(ctx, bson.M{"email": email})
// 	if err := res.Err(); err != nil {
// 		if errors.Is(err, driver.ErrNoDocuments) {
// 			return nil, nil
// 		}
// 		return nil, err
// 	}
// 	var u User
// 	if err := res.Decode(&u); err != nil {
// 		return nil, err
// 	}
// 	return &u, nil
// }

package user

import (
	"context"
	"errors"

	"github.com/HatefBarari/todo-api/internal/pkg/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	driver "go.mongodb.org/mongo-driver/mongo"
)

type mongoRepo struct{}

func NewMongoRepo() Repository {
	return &mongoRepo{}
}

func (r *mongoRepo) Create(ctx context.Context, u *User) error {
	res, err := mongo.UsersColl().InsertOne(ctx, u)
	if err != nil {
		return err
	}
	u.ID = res.InsertedID.(primitive.ObjectID).Hex()
	return nil
}

func (r *mongoRepo) GetByEmail(ctx context.Context, email string) (*User, error) {
	res := mongo.UsersColl().FindOne(ctx, bson.M{"email": email})
	if err := res.Err(); err != nil {
		if errors.Is(err, driver.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	var u User
	if err := res.Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}