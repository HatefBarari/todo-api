package todo

import "context"

type Repository interface {
	Create(ctx context.Context, t *Todo) error
	GetByID(ctx context.Context, id, userID string) (*Todo, error)
	List(ctx context.Context, userID string) ([]*Todo, error)
	Update(ctx context.Context, t *Todo) error
	Delete(ctx context.Context, id, userID string) error
}