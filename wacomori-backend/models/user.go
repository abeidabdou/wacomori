package models

import (
	"context"
	"encoding/json"
	"time"
	"wacomori/wacomori-backend/setup"
)

type User struct {
	ID        uint      `gorm:"primaryKey"`
	Phone     string    `gorm:"unique;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// CreateOrGetUser creates a user if not exists, or fetches existing user by phone
func CreateOrGetUser(phone string) (*User, error) {
	var user User

	// Check if user exists in DB
	result := setup.GormDB.Where("phone = ?", phone).First(&user)
	if result.Error == nil {
		return &user, nil
	}

	// If user not found, create a new user
	if result.Error.Error() == "record not found" || result.RowsAffected == 0 {
		user.Phone = phone
		if err := setup.GormDB.Create(&user).Error; err != nil {
			return nil, err
		}
		return &user, nil
	}
	return nil, result.Error
}

// CacheUserSession stores user info in Redis for fast session lookup
func CacheUserSession(sessionID string, user *User, expiration time.Duration) error {
	ctx := context.Background()
	userJSON, err := json.Marshal(user)
	if err != nil {
		return err
	}
	return setup.RedisClient.Set(ctx, "session:"+sessionID, userJSON, expiration).Err()
}

// GetUserFromSession retrieves user info from Redis session cache
func GetUserFromSession(sessionID string) (*User, error) {
	ctx := context.Background()

	// Check if Redis client is initialized
	val, err := setup.RedisClient.Get(ctx, "session:"+sessionID).Result()
	if err != nil {
		return nil, err
	}

	// Unmarshal JSON to User struct
	var user User
	if err := json.Unmarshal([]byte(val), &user); err != nil {
		return nil, err
	}
	return &user, nil
}
