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
	return &user, repos.Users.Create(ctx, &user)
}

func LoginUser(ctx context.Context, repos *repos.Repos, request *models.LoginRequest) (*models.User, error) {
	user, err := repos.Users.FindByUsername(ctx, request.Username)
	if err != nil {
		return nil, err
	}
	/* check if password hash and current password match */
	if err = bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(request.Password)); err != nil {
		return nil, err
	}
	return user, nil
}
