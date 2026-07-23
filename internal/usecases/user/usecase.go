package user

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
	primary "github.com/Grsaiago/bunker/internal/ports/primary/user"
	secondary "github.com/Grsaiago/bunker/internal/ports/secondary/user"
)

type CreateUserUseCase struct {
	repo secondary.Repository
}

var _ primary.CreateUserUseCase = (*CreateUserUseCase)(nil)

func NewCreateUserUseCase(repo secondary.Repository) *CreateUserUseCase {
	return &CreateUserUseCase{repo: repo}
}

func (uc *CreateUserUseCase) Execute(ctx context.Context, user *entities.User) error {
	if err := user.Validate(); err != nil {
		return err
	}
	return uc.repo.Save(ctx, user)
}

type GetUserByIDUseCase struct {
	repo secondary.Repository
}

func NewGetUserByIDUseCase(repo secondary.Repository) *GetUserByIDUseCase {
	return &GetUserByIDUseCase{repo: repo}
}

func (uc *GetUserByIDUseCase) Execute(ctx context.Context, id string) (*entities.User, error) {
	return uc.repo.FindByID(ctx, id)
}
