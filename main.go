package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/mtaupiq/ayo-technical-test-backend/config"
	"github.com/mtaupiq/ayo-technical-test-backend/routes"
)

// @title Football Management API
// @version 1.0
// @description API for managing football teams, players, matches, and generating reports.
// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Load .env file if exists
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	if mode := os.Getenv("GIN_MODE"); mode != "" {
		gin.SetMode(mode)
	}

	// Initialize Database
	config.ConnectDatabase()

	// Setup Router
	r := routes.SetupRouter()

	// Start Server
	log.Println("Server is running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
