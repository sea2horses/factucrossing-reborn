package main

import (
	"fmt"
	"online-store-api/internal"
	"online-store-api/internal/auth"
	"online-store-api/internal/environment"
	"online-store-api/internal/logs"
	"online-store-api/internal/mail"
	"online-store-api/internal/middleware"
	"online-store-api/internal/repositories/repos"
	"online-store-api/internal/validation"

	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

const PORT = 8080

func main() {
	/* set up everything needed! */
	setup()

	/* gin default's engine */
	engine := gin.Default()
	engine.Use(middleware.ErrorHandler())

	/* Set up repositories */
	repos := repos.InitRepos(internal.DB())

	/* set up mail handler */
	var mailConfig mail.SMTPConfig
	err := mailConfig.FromConfig(environment.Env())
	if err != nil {
		panic(err)
	}
	mhandler := mail.NewHandler(mailConfig)

	/* set up auth middleware */
	authMiddleware, err := jwt.New(auth.AuthMiddleware(repos))
	if err != nil {
		panic(err)
	}

	/* register routes */
	internal.RegisterRoutes(engine, &internal.ServerConfig{
		Repositories:   repos,
		AuthMiddleware: authMiddleware,
		MailHandler:    mhandler,
	})

	logs.Logger().Info("server starting...", "port", PORT)

	err = engine.Run(fmt.Sprintf(":%d", PORT))
	if err != nil {
		logs.Logger().Error("error on server!", "error", err)
	}
}

func setup() {
	/*
	 * Setup validator, envs and database connection
	 */

	err := validation.SetupValidator()
	if err != nil {
		panic(err)
	}

	err = environment.SetupEnv()
	if err != nil {
		panic(err)
	}

	var conn internal.DBConnection
	conn.FromConfig(environment.Env())

	err = internal.ConnectDB(&conn)
	if err != nil {
		panic(err)
	}

	/* migrations */
	err = internal.AutoMigrations(internal.DB())
	if err != nil {
		panic(err)
	}
}
