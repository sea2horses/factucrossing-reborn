package internal

import (
	"online-store-api/internal/models"

	"gorm.io/gorm"
)

func AutoMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(&models.User{})
	if err != nil {
		return err
	}

	return nil
}
