package domain

import "context"

type Repository interface {
	InsertUser(ctx context.Context, input *InsertUserInput) (*User, error)
	GetUserByID(ctx context.Context, userID int) (*User, error)
	ListUsers(ctx context.Context) ([]*User, error)
	DeleteUser(ctx context.Context, userID int) error
}

type InsertUserInput struct {
	Name  string
	Email string
	Phone string
}
