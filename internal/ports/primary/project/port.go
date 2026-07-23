package project

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
)

type CreateProjectUseCase interface {
	Execute(ctx context.Context, proj *entities.Project) error
}

type ListProjectsUseCase interface {
	Execute(ctx context.Context) ([]entities.Project, error)
}
