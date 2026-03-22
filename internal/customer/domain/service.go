package domain

import "context"

// For simplicity, hoist types. Ideally separate structs but useful in simple cases
type CreateUserInput = InsertUserInput

type UserService interface {
	CreateUser(ctx context.Context, input *CreateUserInput) (*User, error)
	CreateUsers(ctx context.Context, input []*CreateUserInput) ([]*User, error)
	GetUser(ctx context.Context, id int) (*User, error)
	GetUsers(ctx context.Context) ([]*User, error)
	RemoveUser(ctx context.Context, id int) error
}
