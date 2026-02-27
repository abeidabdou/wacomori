package api

import (
	"wacomori/wacomori-backend/middleware"
	"wacomori/wacomori-backend/setup"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up all API routes on the given router
func RegisterRoutes(router *gin.Engine) {

	// Auth routes
	router.POST("/api/auth/request-otp", RequestOTPHandler)
	router.POST("/api/auth/verify-otp", VerifyOTPHandler)
	router.POST("/api/auth/submit-info", SubmitUserInfoHandler)

	// Protected route
	router.GET("/api/protected", middleware.AuthMiddleware(), ProtectedHandler)

	// Seller profile routes
	router.GET("/api/seller/profile", middleware.AuthMiddleware(), GetSellerProfileByUser)
	router.POST("/api/seller/profile", middleware.AuthMiddleware(), CreateOrUpdateSellerProfile)
	router.GET("/api/seller/profile/:uuid", GetSellerProfileByUUID)

	// Seller image routes (protected)
	router.POST("/api/seller/image", middleware.AuthMiddleware(), AddImage(setup.AppwriteSellerProfileBucketID))
	router.DELETE("/api/seller/image/:fileId", middleware.AuthMiddleware(), RemoveImage(setup.AppwriteSellerProfileBucketID))
	router.PUT("/api/seller/image/:fileId", middleware.AuthMiddleware(), ReplaceImage(setup.AppwriteSellerProfileBucketID))

	// Product image routes (protected) — reuse same handlers with products bucket
	router.POST("/api/products/image", middleware.AuthMiddleware(), AddImage(setup.AppwriteProductsBucketID))
	router.DELETE("/api/products/image/:fileId", middleware.AuthMiddleware(), RemoveImage(setup.AppwriteProductsBucketID))
	router.PUT("/api/products/image/:fileId", middleware.AuthMiddleware(), ReplaceImage(setup.AppwriteProductsBucketID))

	// Product CRUD routes (protected)
	router.POST("/api/products", middleware.AuthMiddleware(), CreateProduct)
	router.PUT("/api/products/:id", middleware.AuthMiddleware(), UpdateProduct)
	router.DELETE("/api/products/:id", middleware.AuthMiddleware(), DeleteProduct)

	// List products
	router.GET("/api/list-products/home", ListProducts)
	router.GET("/api/list-products/seller", middleware.AuthMiddleware(), ListProductsBySeller)

	// Get product by UUID (public)
	router.GET("/api/products/:id", GetProductByUUID)

	// Public image proxy endpoints (hide Appwrite details and use server API key)
	router.GET("/api/images/products/:fileId", ServeProductImage)
	router.GET("/api/images/seller/:fileId", ServeSellerImage)
}
