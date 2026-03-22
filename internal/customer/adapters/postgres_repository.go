package adapters

import (
	"context"
	"example-project/internal/customer/domain"
	"example-project/internal/customer/mapper"
	"example-project/pkg/postgres"
	"example-project/pkg/sqlc/orm"
)

type pgRepo struct {
	db *postgres.Postgres
}

func NewPostgresRepository(db *postgres.Postgres) domain.Repository {
	return &pgRepo{db}
}

func (p *pgRepo) InsertUser(ctx context.Context, input *domain.InsertUserInput) (*domain.User, error) {
	user, err := p.db.WithQtx(ctx).InsertUser(ctx, orm.InsertUserParams{
		Name:  input.Name,
		Email: input.Email,
		Phone: input.Phone,
	})
	if err != nil {
		return nil, err
	}

	return mapper.MapOrmToUser(user), nil
}

func (p *pgRepo) GetUserByID(ctx context.Context, userID int) (*domain.User, error) {
	user, err := p.db.WithQtx(ctx).GetUserByID(ctx, int32(userID))
	if err != nil {
		return nil, err
	}

	return mapper.MapOrmToUser(user), nil
}

func (p *pgRepo) ListUsers(ctx context.Context) ([]*domain.User, error) {
	users, err := p.db.WithQtx(ctx).ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]*domain.User, len(users))

	for i, v := range users {
		list[i] = mapper.MapOrmToUser(v)
	}

	return list, nil
}

func (p *pgRepo) DeleteUser(ctx context.Context, userID int) error {
	return p.db.WithQtx(ctx).DeleteUserByID(ctx, int32(userID))
}
