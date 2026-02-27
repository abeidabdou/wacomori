package api

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"wacomori/wacomori-backend/models"
	"wacomori/wacomori-backend/setup"
	"wacomori/wacomori-backend/utils"

	"github.com/gin-gonic/gin"
)

// sanitizeName removes unwanted characters and normalizes whitespace
func sanitizeName(name string) string {
	// Remove leading/trailing whitespace
	sanitized := strings.TrimSpace(name)

	// Replace multiple consecutive spaces with single space
	re := regexp.MustCompile(`\s+`)
	sanitized = re.ReplaceAllString(sanitized, " ")

	// Remove special characters except letters, spaces, hyphens, and apostrophes
	re = regexp.MustCompile(`[^a-zA-ZÀ-ÿ\s\-']`)
	sanitized = re.ReplaceAllString(sanitized, "")

	return sanitized
}

// validateName validates the name field
func validateName(name string) (bool, string) {
	sanitized := sanitizeName(name)

	if sanitized == "" {
		return false, "Le nom est obligatoire"
	}

	if len(sanitized) < 2 {
		return false, "Le nom doit contenir au moins 2 caractères"
	}

	if len(sanitized) > 100 {
		return false, "Le nom ne peut pas dépasser 100 caractères"
	}

	// Check for at least one letter
	hasLetter := regexp.MustCompile(`[a-zA-ZÀ-ÿ]`)
	if !hasLetter.MatchString(sanitized) {
		return false, "Le nom doit contenir au moins une lettre"
	}

	return true, ""
}

// RequestOTPHandler simulates sending an OTP via WhatsApp
// In a real application, this would integrate with a WhatsApp API service
func RequestOTPHandler(c *gin.Context) {

	var req models.OTPRequest

	// Bind the request JSON to the OTPRequest model
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
		return
	}

	// Validate phone number format
	if !utils.ValidatePhoneNumber(req.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format de numéro de téléphone invalide. Doit être +2564XXXXXX ou +2563XXXXXX"})
		return
	}

	// Check rate limit (5 requests per 2 hours)
	rateLimited, remainingSeconds := utils.CheckRateLimit(req.Phone)
	if rateLimited {
		hours := remainingSeconds / 3600
		minutes := (remainingSeconds % 3600) / 60

		var timeMessage string
		if hours > 0 {
			timeMessage = fmt.Sprintf("%dh %dmin", hours, minutes)
		} else {
			timeMessage = fmt.Sprintf("%dmin", minutes)
		}

		c.JSON(http.StatusTooManyRequests, gin.H{
			"error":                fmt.Sprintf("Trop de tentatives. Veuillez attendre %s avant de faire une nouvelle demande", timeMessage),
			"rate_limit_remaining": remainingSeconds,
		})
		return
	}

	// Check cooldown period
	inCooldown, remainingSeconds := utils.CheckOTPCooldown(req.Phone)
	if inCooldown {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error":              fmt.Sprintf("Veuillez attendre %d secondes avant de demander un nouveau code", remainingSeconds),
			"cooldown_remaining": remainingSeconds,
		})
		return
	}

	// Generate a random OTP
	otp := utils.GenerateOTP(req.Phone)
	fmt.Printf("Simulated WhatsApp OTP for %s: %s\n", req.Phone, otp)

	// Set cooldown period
	utils.SetOTPCooldown(req.Phone)

	// Increment rate limit counter
	utils.IncrementRateLimit(req.Phone)

	// In a real application, you would send the OTP via WhatsApp here
	// For this simulation, we just return a success message
	c.JSON(http.StatusOK, gin.H{"message": "Code envoyé (simulé)"})
}

// VerifyOTPHandler checks the OTP and creates a session
// In a real application, this would verify the OTP against a service
func VerifyOTPHandler(c *gin.Context) {
	var req models.OTPVerify

	// Bind the request JSON to the OTPVerify model
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
		return
	}

	// Validate phone number format
	if !utils.ValidatePhoneNumber(req.Phone) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format de numéro de téléphone invalide. Doit être +2564XXXXXX ou +2563XXXXXX"})
		return
	}

	// Validate the OTP
	otp, ok := utils.GetAndDeleteOTP(req.Phone)
	if !ok || otp != req.OTP {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Code de vérification invalide"})
		return
	}

	// Check if user exists in DB
	var user models.User
	result := setup.GormDB.Where("phone = ?", req.Phone).First(&user)
	userExists := result.Error == nil

	// Generate a random session ID
	sessionID, err := generateSessionID()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer la session"})
		return
	}

	// Prepare session data
	sessionData := map[string]any{
		"phone":    req.Phone,
		"complete": false,
	}

	if userExists {
		// Check if user info is complete
		info, err := models.GetUserInfo(setup.GormDB, user.ID)
		if err == nil && info.Name != "" {
			sessionData["complete"] = true
			sessionData["user_id"] = user.ID
		}
	}

	// Store session in Redis (24h expiration)
	jsonData, _ := json.Marshal(sessionData)
	err = setup.RedisClient.Set(c, "session:"+sessionID, jsonData, 24*time.Hour).Err()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de mettre en cache la session"})
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   setup.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})

	if sessionData["complete"].(bool) {
		c.JSON(http.StatusOK, gin.H{"complete": true})
	} else {
		c.JSON(http.StatusOK, gin.H{"complete": false})
	}
}

// generateSessionID creates a random 32-character session ID
func generateSessionID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

// ProtectedHandler is an example protected route that requires authentication
func ProtectedHandler(c *gin.Context) {
	phone, _ := c.Get("phone")
	// Return a minimal payload including the user's phone (if available)
	c.JSON(http.StatusOK, gin.H{
		"message": "Vous êtes authentifié!",
		"phone":   phone,
	})
}

// SubmitUserInfoHandler allows a user to submit their info and complete registration
func SubmitUserInfoHandler(c *gin.Context) {
	// Get session ID from cookie
	sessionID, err := c.Cookie("session_id")
	if err != nil || sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Session manquante veuillez actualiser la page"})
		return
	}

	// Get session from Redis
	val, err := setup.RedisClient.Get(c, "session:"+sessionID).Result()
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Session invalide ou expirée veuillez actualiser la page"})
		return
	}
	var session struct {
		Phone    string `json:"phone"`
		Complete bool   `json:"complete"`
		UserID   uint   `json:"user_id"`
	}
	if err := json.Unmarshal([]byte(val), &session); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Données de session invalides veuillez actualiser la page"})
		return
	}

	// Parse user info from request
	var info models.UserInfo
	if err := c.ShouldBindJSON(&info); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Informations invalides veuillez actualiser la page"})
		return
	}
	// Validate and sanitize name
	if valid, errMsg := validateName(info.Name); !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	// Sanitize the name
	info.Name = sanitizeName(info.Name)

	// Additional model-level validation
	if valid, errMsg := info.ValidateUserInfo(); !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	// Create user in DB if not exists
	var user models.User
	result := setup.GormDB.Where("phone = ?", session.Phone).First(&user)
	if result.Error != nil {
		user.Phone = session.Phone
		if err := setup.GormDB.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer l'utilisateur"})
			return
		}
	}

	// Save user info
	info.UserID = user.ID
	if err := models.CreateOrUpdateUserInfo(setup.GormDB, user.ID, &info); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de sauvegarder les informations"})
		return
	}

	// Update session in Redis to mark as complete
	session.Complete = true
	session.UserID = user.ID
	jsonData, _ := json.Marshal(session)
	if err := setup.RedisClient.Set(c, "session:"+sessionID, jsonData, 24*time.Hour).Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de mettre à jour la session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Informations sauvegardées, inscription terminée"})
}
