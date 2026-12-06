package main

import (
	"net/http"
	"online-store-api/internal"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

func main() {
	setup()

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

func setup() {
	/*
	 * Setup validator, envs and database connection
	 */

	err := internal.SetupValidator()
	if err != nil {
		panic(err)
	}

	err = internal.SetupEnv()
	if err != nil {
		panic(err)
	}

	var conn internal.DBConnection
	conn.FromConfig(internal.Env())

	err = internal.ConnectDB(&conn)
	if err != nil {
		panic(err)
	}
}
