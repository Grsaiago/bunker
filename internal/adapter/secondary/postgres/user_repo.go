package postgres

import (
	"context"
	"errors"

	"github.com/Grsaiago/bunker/internal/domain/entities"
	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Save(ctx context.Context, user *entities.User) error {
	model := UserModelFromUserEntity(user)
	return r.db.WithContext(ctx).Create(&model).Error
}

func (r *UserRepo) FindByID(ctx context.Context, id string) (*entities.User, error) {
	var model UserModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, entities.ErrNotFound
		}
		return nil, err
	}
	return UserEntityFromUserModel(model), nil
}
