package middleware

import (
	"encoding/json"
	"net/http"
	"time"
	"wacomori/wacomori-backend/setup"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// AuthMiddleware returns a gin.HandlerFunc for authentication
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		// Get session ID from cookie
		sessionID, err := c.Cookie("session_id")
		if err != nil || sessionID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session manquante, actualisez la page et réessayez"})
			return
		}

		// Check session in Redis
		if setup.RedisClient == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Nous pouvons pas vérifier votre session, actualisez la page et réessayez"})
			return
		}
		val, err := setup.RedisClient.Get(c, "session:"+sessionID).Result()
		if err == redis.Nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session invalide, actualisez la page et réessayez"})
			return
		} else if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Nous pouvons pas vérifier votre session, actualisez la page et réessayez"})
			return
		}

		// Parse session JSON
		var session struct {
			Phone    string `json:"phone"`
			Complete bool   `json:"complete"`
			UserID   uint   `json:"user_id"`
		}
		if err := json.Unmarshal([]byte(val), &session); err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Données de session invalides, actualisez la page et réessayez"})
			return
		}

		if !session.Complete {
			// Block access if info is incomplete
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Informations utilisateur incomplètes"})
			return
		}

		// Optionally, set user info in context
		c.Set("phone", session.Phone)
		c.Set("user_id", session.UserID)

		// Automatically refresh session TTL to 24h
		err = setup.RedisClient.Set(c, "session:"+sessionID, val, 24*time.Hour).Err()
		if err != nil {
			c.Error(err)
		}

		c.Next()
	}
}
