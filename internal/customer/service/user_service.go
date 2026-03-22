package service

import (
	"context"
	common "example-project/internal/common/domain"
	"example-project/internal/customer/domain"
	"log/slog"
	"os"
)

type userServiceImpl struct {
	repo domain.Repository
	txer common.Transactor
	log  *slog.Logger
}

func NewUserService(repo domain.Repository, txer common.Transactor) domain.UserService {
	// Normally centralize this stuff, but once again, example code
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})).With(slog.String("Service", "UserService"))

	return &userServiceImpl{repo, txer, log}
}

func (u *userServiceImpl) CreateUser(ctx context.Context, input *domain.CreateUserInput) (*domain.User, error) {
	log := u.log.With(slog.String("Method", "CreateUser"))

	user, err := u.repo.InsertUser(ctx, input)
	if err != nil {
		log.Error("error creating user", slog.Any("Error", err))
		return nil, err
	}

	return user, nil
}

func (u *userServiceImpl) CreateUsers(ctx context.Context, input []*domain.CreateUserInput) ([]*domain.User, error) {
	log := u.log.With(slog.String("Method", "CreateUsers"))

	result := make([]*domain.User, len(input))
	err := u.txer.WithinTransaction(ctx, func(txCtx context.Context) error {
		for i, v := range input {
			user, txErr := u.CreateUser(txCtx, v)
			if txErr != nil {
				// Logged in other service, otherwise log
				return txErr
			}

			result[i] = user
		}

		return nil
	})
	if err != nil {
		log.Error("error within transaction", slog.Any("error", err))
		return nil, err
	}

	return result, nil
}

func (u *userServiceImpl) GetUser(ctx context.Context, id int) (*domain.User, error) {
	log := u.log.With(slog.String("Method", "GetUser"))

	user, err := u.repo.GetUserByID(ctx, id)
	if err != nil {
		log.Error("error fetching user", slog.Any("error", err))
		return nil, err
	}

	return user, nil
}

func (u *userServiceImpl) GetUsers(ctx context.Context) ([]*domain.User, error) {
	log := u.log.With(slog.String("Method", "GetUsers"))

	users, err := u.repo.ListUsers(ctx)
	if err != nil {
		log.Error("error fetching users", slog.Any("error", err))
		return nil, err
	}

	return users, nil
}

func (u *userServiceImpl) RemoveUser(ctx context.Context, id int) error {
	log := u.log.With(slog.String("Method", "RemoveUser"))

	err := u.repo.DeleteUser(ctx, id)
	if err != nil {
		log.Error("error deleting user", slog.Any("error", err))
		return err
	}

	return nil
}
