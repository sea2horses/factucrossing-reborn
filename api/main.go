package main

import (
	"net/http"
	"online-store-api/internal"
	"time"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/caarlos0/env/v11"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type EnvConfig struct {
	JWTSecret string `env:"JWT_SECRET" validate:"required,min=32"`
}

func (e *EnvConfig) Validate(validate *validator.Validate) error {
	return validate.Struct(e)
}

const (
	JWT_Access_Timeout  time.Duration = time.Minute * 15
	JWT_Refresh_Timeout time.Duration = time.Hour * 3
)

func main() {
	internal.SetupValidator()
	/* parse config from environment variables */
	environment, err := env.ParseAs[EnvConfig]()
	if err != nil {
		internal.Logger().Error("environment config failed", "error", err)
		panic("could not parse environment config")
	}

	err = environment.Validate(internal.Validator())
	if err != nil {
		internal.Logger().Error("environment config failed", "error", err)
		panic("error validating environment config")
	}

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
