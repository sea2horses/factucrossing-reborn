package internal

import (
	"fmt"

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

func (d *DBConnection) FromConfig(env EnvConfig) {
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

func ConnectDB(conn *DBConnection) (*gorm.DB, error) {
	/* validate arguments */
	err := conn.Validate(Validator())
	if err != nil {
		Logger().Error("database error: arguments could not be validated", "error", err)
		return nil, err
	}

	/* default! */
	if conn.PgPort == 0 {
		conn.PgPort = 5432
	}

	/* create the connection string */
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=America/Managua",
		conn.PgUrl, conn.PgUser, conn.PgPassword, conn.PgDBName, conn.PgPort)
	/* return the connection */
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

var db *gorm.DB = nil

/* binds the application database to the provided one */
func BindDB(new *gorm.DB) {
	if new == nil {
		Logger().Warn("cannot bind application database to nil, ignoring directive")
		return
	}
	db = new
}

/* get the current application database */
func DB() *gorm.DB {
	if db == nil {
		Logger().Error("use of db before bind")
		panic("cannot use nil db, use BindDB() before calling")
	}
	return db
}
