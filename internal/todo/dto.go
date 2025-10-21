package todo

import "time"

// CreateRequest
type CreateRequest struct {
	Title string `json:"title" validate:"required,min=3"`
}

// UpdateRequest
type UpdateRequest struct {
	Title string `json:"title,omitempty"`
	Done  *bool  `json:"done,omitempty"` // pointer برای تمایز null
}

// Response
type Response struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}