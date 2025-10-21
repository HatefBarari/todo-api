package todo

import "time"

type Todo struct {
	ID        string    `bson:"_id,omitempty"`
	UserID    string    `bson:"user_id"`          // مالک تسک
	Title     string    `bson:"title"`
	Done      bool      `bson:"done"`
	CreatedAt time.Time `bson:"created_at"`
}