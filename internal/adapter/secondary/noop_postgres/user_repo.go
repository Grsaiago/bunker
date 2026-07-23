package noop_postgres

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
)

type UserRepo struct{}

func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

func (r *UserRepo) Save(_ context.Context, _ *entities.User) error {
	return nil
}

func (r *UserRepo) FindByID(_ context.Context, id string) (*entities.User, error) {
	return &entities.User{Id: id}, nil
}
