package cmd

import (
	"context"
	common "example-project/internal/common/adapters"
	"example-project/internal/customer/adapters"
	"example-project/internal/customer/service"
	"example-project/pkg/postgres"
	"example-project/pkg/sqlc/orm"
)

func main() {
	// Initialize Dependencies
	pg, _ := postgres.NewPostgresDB(nil)
	repo := adapters.NewPostgresRepository(pg)
	txer := common.NewPostgresTransactor(pg, orm.New(pg.Pool))
	userService := service.NewUserService(repo, txer)

	// Example service calls, place these in Apps / HTTP / CLI Command handlers
	u, _ := userService.CreateUser(context.Background(), nil)
	u2, _ := userService.GetUser(context.Background(), u.ID)
	_ = userService.RemoveUser(context.Background(), u2.ID)
}
