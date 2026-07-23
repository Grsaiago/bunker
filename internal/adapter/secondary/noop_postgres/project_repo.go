package noop_postgres

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
)

type ProjectRepo struct{}

func NewProjectRepo() *ProjectRepo {
	return &ProjectRepo{}
}

func (r *ProjectRepo) Save(_ context.Context, _ *entities.Project) error {
	return nil
}

func (r *ProjectRepo) FindAll(_ context.Context) ([]entities.Project, error) {
	return []entities.Project{}, nil
}
