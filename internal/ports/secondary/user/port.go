package user

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
)

type Repository interface {
	Save(ctx context.Context, user *entities.User) error
	FindByID(ctx context.Context, id string) (*entities.User, error)
}
