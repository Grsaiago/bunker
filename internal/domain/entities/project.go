package entities

import (
	"errors"
	"time"
)

var (
	ErrInvalidProjectName    = errors.New("project name is required")
	ErrInvalidProjectBodyID  = errors.New("project body id is required")
	ErrInvalidProjectCreator = errors.New("project creator is required")
)

type Project struct {
	Id            string
	Name          string
	BodyID        string
	CreatedBy     string
	LastRevisedAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (p *Project) Validate() error {
	if p.Name == "" {
		return ErrInvalidProjectName
	}
	if p.BodyID == "" {
		return ErrInvalidProjectBodyID
	}
	if p.CreatedBy == "" {
		return ErrInvalidProjectCreator
	}
	return nil
}
