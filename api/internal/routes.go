package internal

import (
	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, authMiddleware *jwt.GinJWTMiddleware) {
	r.Use(authMiddleware.MiddlewareFunc())

	r.Group("/auth")
	{
		r.POST("/login", authMiddleware.LoginHandler)
		r.POST("/refresh", authMiddleware.RefreshHandler)
	}
}
