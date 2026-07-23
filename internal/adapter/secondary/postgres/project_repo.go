package postgres

import (
	"context"

	"github.com/Grsaiago/bunker/internal/domain/entities"
	"gorm.io/gorm"
)

type ProjectRepo struct {
	db *gorm.DB
}

func NewProjectRepo(db *gorm.DB) *ProjectRepo {
	return &ProjectRepo{db: db}
}

func (r *ProjectRepo) Save(ctx context.Context, proj *entities.Project) error {
	model := ProjectModelFromProjectEntity(proj)
	return r.db.WithContext(ctx).Create(&model).Error
}

func (r *ProjectRepo) FindAll(ctx context.Context) ([]entities.Project, error) {
	var models []ProjectModel
	if err := r.db.WithContext(ctx).Find(&models).Error; err != nil {
		return nil, err
	}

	projects := make([]entities.Project, len(models))
	for i, m := range models {
		projects[i] = ProjectEntityFromProjectModel(m)
	}
	return projects, nil
}
