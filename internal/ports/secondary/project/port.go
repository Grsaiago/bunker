package project

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
)

type Repository interface {
	Save(ctx context.Context, proj *entities.Project) error
	FindAll(ctx context.Context) ([]entities.Project, error)
}
