package api

import (
	"net/http"
	"wacomori/wacomori-backend/models"
	"wacomori/wacomori-backend/setup"

	"github.com/gin-gonic/gin"
)

// GetSellerProfileByUser returns the seller profile for the authenticated user
func GetSellerProfileByUser(c *gin.Context) {
	userID := c.GetUint("user_id") // set by auth middleware

	// Fetch user's WhatsApp number (phone)
	var user models.User
	if err := setup.GormDB.Select("phone").Where("id = ?", userID).First(&user).Error; err != nil {
		// If user not found, still continue with empty phone
		user.Phone = ""
	}

	// Fetch seller profile
	profile, err := models.GetSellerProfile(setup.GormDB, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}

	// Compose response: keep existing profile fields and add user's WhatsApp number
	type sellerProfileResponse struct {
		models.SellerProfile
		UserWhatsappNumber string `json:"user_whatsapp_number"`
	}

	resp := sellerProfileResponse{
		SellerProfile:      *profile,
		UserWhatsappNumber: user.Phone,
	}

	c.JSON(http.StatusOK, resp)
}

// CreateOrUpdateSellerProfile creates or updates the seller profile for the authenticated user
func CreateOrUpdateSellerProfile(c *gin.Context) {
	userID := c.GetUint("user_id") // set by auth middleware
	var profile models.SellerProfile
	if err := c.ShouldBindJSON(&profile); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ok, msg := profile.ValidateSellerProfile()
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	if err := models.CreateOrUpdateSellerProfile(setup.GormDB, userID, &profile); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Profile saved"})
}

// GetSellerProfileByUUID returns a seller profile by its UUID (public)
func GetSellerProfileByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	var profile models.SellerProfile
	if err := setup.GormDB.Where("uuid = ?", uuid).First(&profile).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}
	c.JSON(http.StatusOK, profile)
}
