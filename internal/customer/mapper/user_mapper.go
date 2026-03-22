package mapper

import (
	"example-project/internal/customer/domain"
	"example-project/pkg/sqlc/orm"
)

func MapOrmToUser(from *orm.User) *domain.User {
	return &domain.User{
		ID:      int(from.ID),
		Name:    from.Name,
		Email:   from.Email,
		Phone:   from.Phone,
		Created: from.Created.Time,
		Updated: from.Updated.Time,
	}
}
