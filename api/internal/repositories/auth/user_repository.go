package auth_repositories

import (
	"context"
	"online-store-api/internal/models"
	"online-store-api/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	repositories.Repository[models.User]
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (ur *UserRepository) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	v, err := gorm.G[models.User](ur.DB).Where("username = ?", username).First(ctx)
	if err != nil {
		return nil, repositories.TranslateError(err)
	}
	return &v, nil
}

func (ur *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	v, err := gorm.G[models.User](ur.DB).Where("email = ?", email).First(ctx)
	if err != nil {
		return nil, repositories.TranslateError(err)
	}
	return &v, nil
}

func (ur *UserRepository) MarkUserAsVerified(ctx context.Context, id uuid.UUID) error {
	_, err := gorm.G[models.User](ur.DB).Where("id = ?", id).Update(ctx, "verified", true)
	if err != nil {
		return repositories.TranslateError(err)
	}
	return nil
}
