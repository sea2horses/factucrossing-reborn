package auth_repositories

import (
	"online-store-api/internal/models"
	"online-store-api/internal/repositories"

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
