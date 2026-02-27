package utils

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"time"
	"wacomori/wacomori-backend/setup"

	"github.com/redis/go-redis/v9"
)

// CheckRateLimit checks if the phone number has exceeded the rate limit
func CheckRateLimit(phone string) (bool, int) {
	if setup.RedisClient == nil {
		panic("RedisClient not initialized")
	}

	rateLimitKey := "rate_limit:" + phone

	// Get current request count
	countStr, err := setup.RedisClient.Get(context.Background(), rateLimitKey).Result()
	if err == redis.Nil {
		// No rate limit record, can proceed
		return false, 0
	} else if err != nil {
		panic("Failed to check rate limit from Redis: " + err.Error())
	}

	count, err := strconv.Atoi(countStr)
	if err != nil {
		// If parsing fails, reset the counter
		setup.RedisClient.Del(context.Background(), rateLimitKey)
		return false, 0
	}

	// Check if rate limit exceeded (5 requests)
	if count >= 5 {
		// Get remaining TTL for the rate limit key
		ttl, err := setup.RedisClient.TTL(context.Background(), rateLimitKey).Result()
		if err != nil {
			panic("Failed to get TTL from Redis: " + err.Error())
		}

		if ttl > 0 {
			return true, int(ttl.Seconds())
		} else {
			// TTL expired, reset counter
			setup.RedisClient.Del(context.Background(), rateLimitKey)
			return false, 0
		}
	}

	return false, 0
}

// IncrementRateLimit increments the rate limit counter for a phone number
func IncrementRateLimit(phone string) {
	if setup.RedisClient == nil {
		panic("RedisClient not initialized")
	}

	rateLimitKey := "rate_limit:" + phone

	// Increment counter
	count, err := setup.RedisClient.Incr(context.Background(), rateLimitKey).Result()
	if err != nil {
		panic("Failed to increment rate limit in Redis: " + err.Error())
	}

	// Set expiration to 2 hours if this is the first request
	if count == 1 {
		err = setup.RedisClient.Expire(context.Background(), rateLimitKey, 2*time.Hour).Err()
		if err != nil {
			panic("Failed to set rate limit expiration in Redis: " + err.Error())
		}
	}
}

// CheckOTPCooldown checks if the phone number is in cooldown period
func CheckOTPCooldown(phone string) (bool, int) {
	if setup.RedisClient == nil {
		panic("RedisClient not initialized")
	}

	cooldownKey := "otp_cooldown:" + phone
	lastRequestTime, err := setup.RedisClient.Get(context.Background(), cooldownKey).Result()

	if err == redis.Nil {
		// No cooldown record, can proceed
		return false, 0
	} else if err != nil {
		panic("Failed to check cooldown from Redis: " + err.Error())
	}

	// Parse the last request time
	lastTime, err := time.Parse(time.RFC3339, lastRequestTime)
	if err != nil {
		// If parsing fails, assume no cooldown
		return false, 0
	}

	// Check if 60 seconds have passed
	elapsed := time.Since(lastTime)
	cooldownPeriod := 60 * time.Second

	if elapsed < cooldownPeriod {
		remainingSeconds := int(cooldownPeriod.Seconds() - elapsed.Seconds())
		return true, remainingSeconds
	}

	return false, 0
}

// SetOTPCooldown sets the cooldown period for a phone number
func SetOTPCooldown(phone string) {
	if setup.RedisClient == nil {
		panic("RedisClient not initialized")
	}

	cooldownKey := "otp_cooldown:" + phone
	currentTime := time.Now().Format(time.RFC3339)

	// Set cooldown with 60 seconds expiration
	err := setup.RedisClient.Set(context.Background(), cooldownKey, currentTime, 60*time.Second).Err()
	if err != nil {
		panic("Failed to set cooldown in Redis: " + err.Error())
	}
}

// GenerateOTP creates a 6-digit OTP and stores it for the phone
func GenerateOTP(phone string) string {

	// Generate a secure random 6-digit OTP
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		panic("Failed to generate secure OTP")
	}
	otp := fmt.Sprintf("%06d", n.Int64())

	// Store OTP in Redis with 5 min expiration
	if setup.RedisClient == nil {
		panic("RedisClient not initialized")
	}
	err = setup.RedisClient.Set(context.Background(), "otp:"+phone, otp, 5*time.Minute).Err()
	if err != nil {
		panic("Failed to store OTP in Redis: " + err.Error())
	}
	return otp
}

// GetAndDeleteOTP retrieves and deletes the OTP for a phone
func GetAndDeleteOTP(phone string) (string, bool) {

	// Check if Redis client is initialized
	if setup.RedisClient == nil {
		panic("RedisClient not initialized")
	}

	// Retrieve OTP from Redis
	key := "otp:" + phone
	otp, err := setup.RedisClient.Get(context.Background(), key).Result()
	if err == redis.Nil {
		return "", false
	} else if err != nil {
		panic("Failed to get OTP from Redis: " + err.Error())
	}

	// Delete OTP after retrieval
	setup.RedisClient.Del(context.Background(), key)
	return otp, true
}

// ValidatePhoneNumber validates that the phone number is in the correct format
func ValidatePhoneNumber(phone string) bool {
	// Regex pattern for +2564XXXXX or +2563XXXXX (6 digits after the prefix)
	pattern := `^\+256[43]\d{6}$`
	matched, err := regexp.MatchString(pattern, phone)
	if err != nil {
		return false
	}
	return matched
}
