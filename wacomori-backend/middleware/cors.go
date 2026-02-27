package middleware

import (
	"strings"
	"wacomori/wacomori-backend/setup"

	"github.com/gin-gonic/gin"
)

// CORSMiddleware returns a gin.HandlerFunc for CORS handling
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Check if the origin is in the allowed list
		var matchedOrigin string
		for _, allowedOrigin := range setup.CORSAllowedOrigins {
			if strings.TrimSpace(allowedOrigin) == origin {
				matchedOrigin = origin
				break
			}
		}

		// If origin is allowed, set it in the header
		if matchedOrigin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", matchedOrigin)
		}

		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
