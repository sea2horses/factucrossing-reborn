package main

import (
	"net/http"
	"online-store-api/internal"
	"time"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

const (
	JWT_Access_Timeout  time.Duration = time.Minute * 15
	JWT_Refresh_Timeout time.Duration = time.Hour * 3
)

func main() {
	internal.SetupValidator()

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
