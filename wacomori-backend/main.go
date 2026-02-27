package main

import (
	"wacomori/wacomori-backend/api"
	"wacomori/wacomori-backend/middleware"
	"wacomori/wacomori-backend/setup"
	"wacomori/wacomori-backend/utils"

	"github.com/gin-gonic/gin"
)

func main() {

	// Initialize Supabase database connection
	setup.InitDatabase(setup.SUPDSN)

	// Initialize Appwrite Client
	setup.InitAppwrite(setup.AppwriteEndpoint, setup.AppwriteProjectID, setup.AppwriteAPIKey)

	// Initialize GORM DB
	setup.InitGormDB(setup.SUPDSN)

	// Run GORM auto-migrations
	utils.InitAndMigrate(setup.GormDB)

	// Initialize Redis client
	setup.InitRedis(setup.RedisURL)

	router := gin.Default()

	// Cors middleware to allow cross-origin requests
	router.Use(middleware.CORSMiddleware())

	// Register all API routes
	api.RegisterRoutes(router)

	// Start the server on all network interfaces port 8080
	router.Run(setup.ServerAddress)
}
