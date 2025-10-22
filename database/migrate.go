package database

import (
	"fmt"
	"log"

	"github.com/yourusername/go-gin-api/models"
	"gorm.io/gorm"
)

// AutoMigrateDatabase runs all GORM migrations
func AutoMigrateDatabase(db *gorm.DB) {
	err := db.AutoMigrate(&models.Book{})
	db.AutoMigrate(&models.Book{}, &models.User{})

	if err != nil {
		log.Fatalf("❌ Failed to migrate database: %v", err)
	}
	fmt.Println("✅ Database migration completed successfully!")
}
