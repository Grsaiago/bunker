package postgres

import (
	"log"

	"github.com/Grsaiago/bunker/internal/domain/entities"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func New(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&entities.User{}, &entities.Project{}); err != nil {
		log.Printf("warning: auto-migrate failed: %v", err)
	}

	return db, nil
}
