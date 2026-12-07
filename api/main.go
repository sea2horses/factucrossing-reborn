package main

import (
	"online-store-api/internal"

	"github.com/gin-gonic/gin"
)

func main() {
	setup()

	/* gin default's engine */
	engine := gin.Default()

	engine.Use(gin.Logger())
	engine.Use(gin.Recovery())

	/* set up auth middleware */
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
