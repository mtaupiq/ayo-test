package config

import (
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"github.com/mtaupiq/ayo-technical-test-backend/models"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "test.db"
	}

	database, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database!", err)
	}

	err = database.AutoMigrate(
		&models.User{},
		&models.Team{},
		&models.Player{},
		&models.Match{},
		&models.Goal{},
	)
	if err != nil {
		log.Fatal("Failed to auto-migrate database schema!", err)
	}

	DB = database
}
