package environment

import (
	"errors"
	"online-store-api/internal/logs"
	"online-store-api/internal/validation"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

var envConfig *EnvConfig = nil

type EnvConfig struct {
	/* Backend and Database */
	JWTSecret  string `env:"JWT_SECRET" binding:"required,min=32"`
	PgUser     string `env:"PG_USER" binding:"required"`
	PgPassword string `env:"PG_PASSWORD" binding:"required"`
	PgUrl      string `env:"PG_URL" binding:"required"`
	PgDBName   string `env:"PG_DATABASE" binding:"required"`
	PgPort     uint16 `env:"PG_PORT"`

	/* SMTP configuration */
	SmtpHost       string `env:"SMTP_HOST" binding:"required"`
	SmtpPort       uint16 `env:"SMTP_PORT" binding:"required"`
	SmtpEncryption string `env:"SMTP_ENCRYPTION" binding:"required"`
	SmtpUsername   string `env:"SMTP_USERNAME" binding:"required,email"`
	SmtpPassword   string `env:"SMTP_PASSWORD" binding:"required"`
}

func (e *EnvConfig) Validate(validate *validator.Validate) error {
	return validate.Struct(e)
}

func SetupEnv() error {
	/* load .env! */
	err := godotenv.Load()
	if err != nil {
		return errors.New("could not load .env")
	}
	/* parse config from environment variables */
	environment, err := env.ParseAs[EnvConfig]()
	if err != nil {
		logs.Logger().Error("environment config failed", "error", err)
		return errors.New("could not parse environment config")
	}

	err = validation.Validate(&environment)
	if err != nil {
		logs.Logger().Error("environment config failed", "error", err)
		return errors.New("error validating environment config")
	}

	envConfig = &environment
	return nil
}

func Env() *EnvConfig {
	if envConfig == nil {
		logs.Logger().Error("use of envs before setup")
		panic("cannot use nil config, use SetupEnv() before calling")
	}
	return envConfig
}
