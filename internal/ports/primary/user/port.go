package user

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
)

type CreateUserUseCase interface {
	Execute(ctx context.Context, user *entities.User) error
}

type GetUserByIDUseCase interface {
	Execute(ctx context.Context, id string) (*entities.User, error)
}
