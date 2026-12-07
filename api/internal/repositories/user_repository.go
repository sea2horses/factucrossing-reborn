package repositories

import (
	"context"
	"online-store-api/internal/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	Repository[models.User]
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (ur *UserRepository) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	v, err := gorm.G[models.User](ur.db).Where("id = ?", username).First(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return &v, nil
}
