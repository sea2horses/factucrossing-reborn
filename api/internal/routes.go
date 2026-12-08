package internal

import (
	"online-store-api/internal/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, config *ServerConfig) {
	g_auth := r.Group("/auth")
	{
		g_auth.POST("/login", config.AuthMiddleware.LoginHandler)
		g_auth.POST("/register", auth.RegisterHandler(config.Repositories))

		g_auth_tokens := g_auth.Group("/session")
		{
			g_auth_tokens.POST("/refresh", config.AuthMiddleware.RefreshHandler)
			g_auth_tokens.POST("/verify", config.AuthMiddleware.MiddlewareFunc(), auth.SessionVerifyHandler)
		}

		g_auth_account := g_auth.Group("/account")
		{
			g_auth_account.POST("/send-code",
				auth.RequestVerificationHandler(config.Repositories, config.MailHandler))
			g_auth_account.POST("/verify-code",
				auth.ReceiveVerificationHandler(config.Repositories, config.MailHandler))
		}
	}
}
