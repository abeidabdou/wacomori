package setup

import (
	"database/sql"
	"fmt"

	"github.com/appwrite/sdk-for-go/appwrite"
	"github.com/appwrite/sdk-for-go/client"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var RedisClient *redis.Client
var GormDB *gorm.DB
var AppwriteClient *client.Client

// InitRedis initializes the Redis client with the provided URL
func InitRedis(redisURL string) {

	// Check if Redis URL is set
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		panic(err)
	}

	// Create a new Redis client
	RedisClient = redis.NewClient(opt)
}

// InitRDS initializes the database connection using the provided DSN
func InitDatabase(dsn string) {

	// Check if DSN is set
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}
	defer db.Close()

	// Call db.Ping() to check the connection
	pingErr := db.Ping()
	if pingErr != nil {
		panic("Failed to ping database: " + pingErr.Error())
	}
	fmt.Println("[setup] Database connection established successfully")
}

// InitGormDB initializes the GORM DB and runs auto-migrations
func InitGormDB(dsn string) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database: " + err.Error())
	}
	GormDB = db
	fmt.Println("[setup] GORM DB initialized successfully")
}

// InitAppwrite initializes the Appwrite client with the provided endpoint, project ID, and API key
func InitAppwrite(appwriteEndpoint string, appwriteProjectID string, appwriteAPIKey string) {
	client := appwrite.NewClient(
		appwrite.WithEndpoint(appwriteEndpoint),
		appwrite.WithProject(appwriteProjectID),
		appwrite.WithKey(appwriteAPIKey),
	)
	AppwriteClient = &client

	if AppwriteClient == nil {
		panic("FATAL: Appwrite client is not initialized. Application will exit.")
	}
	fmt.Println("[setup] Appwrite client initialized successfully", AppwriteClient)
}
