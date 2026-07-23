package project

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
	primary "github.com/Grsaiago/bunker/internal/ports/primary/project"
	secondary "github.com/Grsaiago/bunker/internal/ports/secondary/project"
)

type CreateProjectUseCase struct {
	repo secondary.Repository
}

var _ primary.CreateProjectUseCase = (*CreateProjectUseCase)(nil)

func NewCreateProjectUseCase(repo secondary.Repository) *CreateProjectUseCase {
	return &CreateProjectUseCase{repo: repo}
}

func (uc *CreateProjectUseCase) Execute(ctx context.Context, proj *entities.Project) error {
	if err := proj.Validate(); err != nil {
		return err
	}
	return uc.repo.Save(ctx, proj)
}

type ListProjectsUseCase struct {
	repo secondary.Repository
}

func NewListProjectsUseCase(repo secondary.Repository) *ListProjectsUseCase {
	return &ListProjectsUseCase{repo: repo}
}

func (uc *ListProjectsUseCase) Execute(ctx context.Context) ([]entities.Project, error) {
	return uc.repo.FindAll(ctx)
}
