package internal

import (
	"errors"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
)

var envConfig *EnvConfig = nil

type EnvConfig struct {
	JWTSecret  string `env:"JWT_SECRET" validate:"required,min=32"`
	PgUser     string `env:"PG_USER" validate:"required"`
	PgPassword string `env:"PG_PASSWORD" validate:"required"`
	PgUrl      string `env:"PG_URL" validate:"required"`
	PgDBName   string `env:"PG_DATABASE" validate:"required"`
	PgPort     uint16 `env:"PORT"`
}

func (e *EnvConfig) Validate(validate *validator.Validate) error {
	return validate.Struct(e)
}

func SetupEnv() error {
	/* parse config from environment variables */
	environment, err := env.ParseAs[EnvConfig]()
	if err != nil {
		Logger().Error("environment config failed", "error", err)
		return errors.New("could not parse environment config")
	}

	err = environment.Validate(Validator())
	if err != nil {
		Logger().Error("environment config failed", "error", err)
		return errors.New("error validating environment config")
	}

	envConfig = &environment
	return nil
}

func Env() *EnvConfig {
	if envConfig == nil {
		Logger().Error("use of envs before setup")
		panic("cannot use nil validator, use SetupEnv() before calling")
	}
	return envConfig
}
