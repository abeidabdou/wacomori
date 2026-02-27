package models

import (
	"regexp"
	"strings"

	"gorm.io/gorm"
)

type UserInfo struct {
	ID     uint   `gorm:"primaryKey"`
	UserID uint   `gorm:"not null;index"`
	UUID   string `gorm:"type:uuid;default:gen_random_uuid();uniqueIndex" json:"uuid"`
	Name   string `gorm:"size:100;not null" validate:"required,min=2,max=100"`
	// Add more fields as needed
}

// CreateOrUpdateUserInfo creates or updates user info for a given user
func CreateOrUpdateUserInfo(db *gorm.DB, userID uint, info *UserInfo) error {
	var existing UserInfo
	if err := db.Where("user_id = ?", userID).First(&existing).Error; err == nil {
		// Update existing info
		existing.Name = info.Name
		return db.Save(&existing).Error
	} else if err == gorm.ErrRecordNotFound {
		// Create new info
		info.UserID = userID
		return db.Create(info).Error
	} else {
		return err
	}
}

// GetUserInfo retrieves user info by user ID
func GetUserInfo(db *gorm.DB, userID uint) (*UserInfo, error) {
	var info UserInfo
	if err := db.Where("user_id = ?", userID).First(&info).Error; err != nil {
		return nil, err
	}
	return &info, nil
}

// DeleteUserInfo deletes user info by user ID
func DeleteUserInfo(db *gorm.DB, userID uint) error {
	return db.Where("user_id = ?", userID).Delete(&UserInfo{}).Error
}

// ValidateUserInfo validates user info fields
func (ui *UserInfo) ValidateUserInfo() (bool, string) {
	// Validate name
	name := strings.TrimSpace(ui.Name)
	if name == "" {
		return false, "Le nom est obligatoire"
	}

	if len(name) < 2 {
		return false, "Le nom doit contenir au moins 2 caractères"
	}

	if len(name) > 100 {
		return false, "Le nom ne peut pas dépasser 100 caractères"
	}

	// Check for at least one letter
	hasLetter := regexp.MustCompile(`[a-zA-ZÀ-ÿ]`)
	if !hasLetter.MatchString(name) {
		return false, "Le nom doit contenir au moins une lettre"
	}

	return true, ""
}
