package internal

import (
	"fmt"
	"online-store-api/internal/environment"
	"online-store-api/internal/logs"
	"online-store-api/internal/validation"

	"github.com/go-playground/validator/v10"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

/* made for Postgres! */
type DBConnection struct {
	PgUser     string `validate:"required"`
	PgPassword string `validate:"required"`
	PgUrl      string `validate:"required"`
	PgDBName   string `validate:"required"`
	PgPort     uint16
}

func (d *DBConnection) FromConfig(env *environment.EnvConfig) {
	/* just do this bunch of stuff */
	d.PgUser = env.PgUser
	d.PgPassword = env.PgPassword
	d.PgUrl = env.PgUrl
	d.PgDBName = env.PgDBName
	d.PgPort = env.PgPort
}

func (d *DBConnection) Validate(v *validator.Validate) error {
	return v.Struct(d)
}

var db *gorm.DB = nil

func ConnectDB(conn *DBConnection) error {
	/* validate arguments */
	err := conn.Validate(validation.Validator())
	if err != nil {
		logs.Logger().Error("database error: arguments could not be validated", "error", err)
		return err
	}

	/* default! */
	if conn.PgPort == 0 {
		conn.PgPort = 5432
	}

	/* create the connection string */
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=America/Managua",
		conn.PgUrl, conn.PgUser, conn.PgPassword, conn.PgDBName, conn.PgPort)
	/* return the connection */
	connection, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logs.Logger().Error("database error: could not connect", "error", err)
		return err
	}
	db = connection
	return nil
}

/* get the current application database */
func DB() *gorm.DB {
	if db == nil {
		logs.Logger().Error("use of db before connection")
		panic("cannot use nil db, use ConnectDB() before calling")
	}
	return db
}
