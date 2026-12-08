package internal

import (
	"online-store-api/internal/models"

	"gorm.io/gorm"
)

func AutoMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(&models.User{}, &models.TokenVerifications{})
	if err != nil {
		return err
	}

	return nil
}
