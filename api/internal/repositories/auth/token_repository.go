package auth_repositories

import (
	"context"
	"online-store-api/internal/models"
	"online-store-api/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TokenRepository struct {
	repositories.Repository[models.TokenVerifications]
	users *UserRepository
}

func NewTokenRepository(db *gorm.DB, users *UserRepository) *TokenRepository {
	return &TokenRepository{
		DB:    db,
		users: users,
	}
}

/* Finds most recent token by UserID */
func (tr *TokenRepository) FindTokenByUserID(ctx context.Context, user_id uuid.UUID) (*models.TokenVerifications, error) {
	v, err := gorm.G[models.TokenVerifications](tr.DB).Where("user_id = ?", user_id).Order("created_at desc").First(ctx)
	if err != nil {
		return nil, repositories.TranslateError(err)
	}
	return &v, nil
}

/* Makes sure no token with UserID exists */
func (tr *TokenRepository) DeleteIfUserID(ctx context.Context, user_id uuid.UUID) error {
	_, err := gorm.G[models.TokenVerifications](tr.DB).Where("user_id = ?", user_id).Delete(ctx)
	return err
}
