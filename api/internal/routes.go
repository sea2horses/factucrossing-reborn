package internal

import (
	"online-store-api/internal/auth"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, authMiddleware *jwt.GinJWTMiddleware) {
	g_auth := r.Group("/auth")
	{
		g_auth.POST("/login", authMiddleware.LoginHandler)
		g_auth.POST("/refresh", authMiddleware.RefreshHandler)
		g_auth.POST("/verify", auth.SessionVerifyHandler)
	}
}
