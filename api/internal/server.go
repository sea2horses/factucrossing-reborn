package internal

import (
	"online-store-api/internal/mail"
	"online-store-api/internal/repositories/repos"

	jwt "github.com/appleboy/gin-jwt/v3"
)

type ServerConfig struct {
	MailHandler    *mail.MailHandler
	Repositories   *repos.Repos
	AuthMiddleware *jwt.GinJWTMiddleware
}
