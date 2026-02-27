package models

import (
	"database/sql/driver"
	"encoding/json"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type SellerProfile struct {
	ID             uint          `gorm:"primaryKey" json:"id"`
	UUID           string        `gorm:"type:uuid;default:gen_random_uuid();uniqueIndex" json:"uuid"`
	UserID         uint          `gorm:"uniqueIndex" json:"user_id"`
	LogoURL        string        `json:"logo_url"`
	BusinessName   string        `gorm:"size:100;not null" json:"business_name" validate:"required,min=2,max=100"`
	WhatsappNumber string        `json:"whatsapp_number"`
	Category       StringArray   `gorm:"type:text[];not null" json:"categories" validate:"required,min=1,dive,required"`
	Locations      LocationArray `gorm:"type:jsonb;not null" json:"locations" validate:"required,min=1,dive,required"`
	Description    string        `gorm:"size:255;not null" json:"description" validate:"required,min=5,max=255"`
}

// StringArray for categories (text[])
type StringArray []string

func (a *StringArray) Scan(value interface{}) error {
	var tmp []string
	if err := pq.Array(&tmp).Scan(value); err != nil {
		return err
	}
	*a = tmp
	return nil
}
func (a StringArray) Value() (driver.Value, error) {
	return pq.Array([]string(a)).Value()
}

// Location struct for island/city pair
type Location struct {
	Island string `json:"island"`
	City   string `json:"city"`
}

// LocationArray for locations (jsonb)
type LocationArray []Location

func (a *LocationArray) Scan(value interface{}) error {
	return json.Unmarshal(value.([]byte), a)
}
func (a LocationArray) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// CreateOrUpdateSellerProfile creates or updates seller profile for a given user
func CreateOrUpdateSellerProfile(db *gorm.DB, userID uint, profile *SellerProfile) error {
	var existing SellerProfile
	if err := db.Where("user_id = ?", userID).First(&existing).Error; err == nil {
		// Update existing profile
		existing.LogoURL = profile.LogoURL
		existing.BusinessName = profile.BusinessName
		existing.WhatsappNumber = profile.WhatsappNumber
		existing.Category = profile.Category
		existing.Locations = profile.Locations
		existing.Description = profile.Description
		return db.Save(&existing).Error
	} else if err == gorm.ErrRecordNotFound {
		// Create new profile
		profile.UserID = userID
		return db.Create(profile).Error
	} else {
		return err
	}
}

// GetSellerProfile retrieves seller profile by user ID
func GetSellerProfile(db *gorm.DB, userID uint) (*SellerProfile, error) {
	var profile SellerProfile
	if err := db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

// DeleteSellerProfile deletes seller profile by user ID
func DeleteSellerProfile(db *gorm.DB, userID uint) error {
	return db.Where("user_id = ?", userID).Delete(&SellerProfile{}).Error
}

// ValidateSellerProfile validates seller profile fields
func (sp *SellerProfile) ValidateSellerProfile() (bool, string) {
	// Validate business name
	name := sp.BusinessName
	if len(name) < 2 {
		return false, "Le nom de la boutique doit contenir au moins 2 caractères"
	}
	if len(name) > 100 {
		return false, "Le nom de la boutique ne peut pas dépasser 100 caractères"
	}
	if len(sp.Category) < 1 {
		return false, "Veuillez sélectionner au moins une catégorie"
	}
	if len(sp.Locations) < 1 {
		return false, "Veuillez sélectionner au moins une localisation"
	}
	if len(sp.Description) < 5 {
		return false, "La description doit contenir au moins 5 caractères"
	}
	if len(sp.Description) > 255 {
		return false, "La description ne peut pas dépasser 255 caractères"
	}
	return true, ""
}
