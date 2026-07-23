package postgres

import (
	"time"

	"github.com/Grsaiago/bunker/internal/domain/entities"
)

type UserModel struct {
	Id        string     `gorm:"type:uuid;primaryKey"`
	Name      string
	Coalition string
	Campus    string
}

type ProjectModel struct {
	Id            string     `gorm:"type:uuid;primaryKey"`
	Name          string
	BodyID        string
	CreatedBy     string
	LastRevisedAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func UserEntityFromUserModel(m UserModel) *entities.User {
	return &entities.User{
		Id:        m.Id,
		Name:      m.Name,
		Coalition: m.Coalition,
		Campus:    m.Campus,
	}
}

func UserModelFromUserEntity(e *entities.User) UserModel {
	return UserModel{
		Id:        e.Id,
		Name:      e.Name,
		Coalition: e.Coalition,
		Campus:    e.Campus,
	}
}

func ProjectEntityFromProjectModel(m ProjectModel) entities.Project {
	return entities.Project{
		Id:            m.Id,
		Name:          m.Name,
		BodyID:        m.BodyID,
		CreatedBy:     m.CreatedBy,
		LastRevisedAt: m.LastRevisedAt,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

func ProjectModelFromProjectEntity(e *entities.Project) ProjectModel {
	return ProjectModel{
		Id:            e.Id,
		Name:          e.Name,
		BodyID:        e.BodyID,
		CreatedBy:     e.CreatedBy,
		LastRevisedAt: e.LastRevisedAt,
		CreatedAt:     e.CreatedAt,
		UpdatedAt:     e.UpdatedAt,
	}
}
