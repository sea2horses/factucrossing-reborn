package repos

import (
	auth_repositories "online-store-api/internal/repositories/auth"

	"gorm.io/gorm"
)

type Repos struct {
	Users  *auth_repositories.UserRepository
	Tokens *auth_repositories.TokenRepository
}

func InitRepos(db *gorm.DB) *Repos {
	users := auth_repositories.NewUserRepository(db)

	return &Repos{
		Users:  users,
		Tokens: auth_repositories.NewTokenRepository(db, users),
	}
}
