package auth

import (
	"context"
	"online-store-api/internal/models"
	"online-store-api/internal/repositories"
	"online-store-api/internal/repositories/repos"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func RegisterUser(ctx context.Context, repos *repos.Repos, request *models.RegisterRequest) (*models.User, error) {
	password, err := bcrypt.GenerateFromPassword([]byte(request.Password), ENCRYPTION_COST)
	if err != nil {
		return nil, repositories.TranslateError(err)
	}
	user := models.User{
		ID:           uuid.New(),
		Username:     request.Username,
		FirstName:    request.FirstName,
		LastName:     request.LastName,
		Email:        request.Email,
		PasswordHash: password,
		Verified:     false,
		/* User by default */
		Role: models.USER,
	}
	return &user, repositories.TranslateError(repos.Users.Create(ctx, &user))
}
