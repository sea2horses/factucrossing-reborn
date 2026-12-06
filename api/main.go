package main

import (
	"net/http"
	"online-store-api/internal"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

func main() {
	internal.SetupValidator()
	internal.SetupEnv()

	/* gin default's engine */
	engine := gin.Default()

	/* set up auth middleware */
	authMiddleware := &jwt.GinJWTMiddleware{
		Key:            []byte(environment.JWTSecret),
		Timeout:        JWT_Access_Timeout,
		MaxRefresh:     JWT_Refresh_Timeout,
		SecureCookie:   true,
		CookieHTTPOnly: true,
		CookieSameSite: http.SameSiteStrictMode,
		SendCookie:     true,
	}
}
