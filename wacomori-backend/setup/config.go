package setup

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func init() {

	//Load environement variables from .env file
	// This is useful for local development
	godotenv.Load()

	// Load server address and port from environment variable
	serverAddress := os.Getenv("SERVER_ADDRESS")
	if serverAddress == "" {
		panic("FATAL: SERVER_ADDRESS environment variable is not set. Application will exit.")
	}
	ServerAddress = serverAddress
	fmt.Printf("[setup] ServerAddress: %s\n", ServerAddress)

	// Load CORS allowed origin from environment variable
	cors := strings.Split(os.Getenv("CORS_ALLOWED_ORIGIN"), ",")
	if len(cors) == 0 {
		panic("FATAL: CORS_ALLOWED_ORIGIN environment variable is not set. Application will exit.")
	}
	CORSAllowedOrigins = cors
	fmt.Printf("[setup] CORSAllowedOrigins: %q\n", CORSAllowedOrigins)

	// Load cookie secure flag from environment variable
	CookieSecure = os.Getenv("COOKIE_SECURE") == "true"
	fmt.Printf("[setup] CookieSecure: %v\n", CookieSecure)

	//Load redis TCP url connection from environment variable
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		panic("FATAL: REDIS_URL environment variable is not set. Application will exit.")
	}
	RedisURL = redisURL

	// Load Supabase DSN from environment variable
	supDSN := os.Getenv("SUPDSN")
	if supDSN == "" {
		panic("FATAL: SUPDSN environment variable is not set. Application will exit.")
	}
	SUPDSN = supDSN

	// Load Appwrite endpoint and configuration from environment variables
	appwriteEndpoint := os.Getenv("APPWRITE_ENDPOINT")
	appwriteProjectID := os.Getenv("APPWRITE_PROJECT_ID")
	appwriteAPIKey := os.Getenv("APPWRITE_API_KEY")
	appwriteSellerProfileBucketID := os.Getenv("APPWRITE_SELLER_PROFILE_BUCKET_ID")
	appwriteDatabaseID := os.Getenv("APPWRITE_DATABASE_ID")
	appwriteProductsCollectionID := os.Getenv("APPWRITE_PRODUCTS_COLLECTION_ID")
	appwriteProductsBucketID := os.Getenv("APPWRITE_PRODUCTS_BUCKET_ID")

	if appwriteEndpoint == "" || appwriteProjectID == "" || appwriteAPIKey == "" || appwriteSellerProfileBucketID == "" || appwriteDatabaseID == "" || appwriteProductsCollectionID == "" || appwriteProductsBucketID == "" {
		panic("FATAL: Appwrite configuration is not set. Application will exit.")
	}

	AppwriteEndpoint = appwriteEndpoint
	AppwriteProjectID = appwriteProjectID
	AppwriteAPIKey = appwriteAPIKey
	AppwriteSellerProfileBucketID = appwriteSellerProfileBucketID
	AppwriteDatabaseID = appwriteDatabaseID
	AppwriteProductsCollectionID = appwriteProductsCollectionID
	AppwriteProductsBucketID = appwriteProductsBucketID
}

var ServerAddress string
var CORSAllowedOrigins []string
var CookieSecure bool
var RedisURL string
var SUPDSN string

// AppwriteEndpoint is the base URL of the Appwrite server API
var AppwriteEndpoint string
var AppwriteProjectID string
var AppwriteAPIKey string
var AppwriteSellerProfileBucketID string
var AppwriteDatabaseID string
var AppwriteProductsCollectionID string
var AppwriteProductsBucketID string
