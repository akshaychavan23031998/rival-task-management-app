package database

import (
	"log"

	"rival-task-management-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(databaseURL string) {
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not configured")
	}

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB = db

	log.Println("Database connected successfully")
}

func AutoMigrate() {
	if DB == nil {
		log.Fatal("Database connection is not initialized")
	}

	err := DB.AutoMigrate(
		&models.User{},
		&models.Task{},
		&models.TaskAttachment{},
		&models.ActivityLog{},
	)

	if err != nil {
		log.Fatal("Database migration failed:", err)
	}

	log.Println("Database migrated successfully")
}
