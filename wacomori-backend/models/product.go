package models

// Product represents a product stored in Appwrite Databases and image in Appwrite Storage
// Note: Persistence for this model is handled via Appwrite SDK (not GORM)
type Product struct {
	UUID         string   `json:"uuid"`                     // Appwrite document ID mirrored here for convenience
	SellerUUID   string   `json:"seller_uuid"`              // UUID of the seller profile owning this product
	ImageFileID  string   `json:"image_file_id"`            // Appwrite Storage file ID in products bucket
	ImageFileIDs []string `json:"image_file_ids,omitempty"` // Optional list of additional product images (max 5 total)
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Price        float64  `json:"price"` // Product price in local currency
	SubCategory  []string `json:"subcategory,omitempty"`
	Sizes        []string `json:"sizes,omitempty"`
	Colors       []string `json:"colors,omitempty"`
	Status       string   `json:"status,omitempty"` // "active" or "inactive" for soft delete

	// Server-generated URLs (not stored in database)
	ImageURL  string   `json:"image_url,omitempty"`  // Primary image URL
	ImageURLs []string `json:"image_urls,omitempty"` // Additional image URLs
}

// ValidateProduct performs minimal validation for required fields
func (p *Product) ValidateProduct() (bool, string) {
	if len(p.Name) < 2 {
		return false, "Le nom du produit doit contenir au moins 2 caractères"
	}
	if len(p.Name) > 125 {
		return false, "Le nom du produit doit contenir au plus 125 caractères"
	}
	if p.SellerUUID == "" {
		return false, "Profil vendeur introuvable"
	}
	if len(p.SubCategory) == 0 {
		return false, "Veuillez renseigner une sous-catégorie"
	}
	if p.ImageFileID == "" {
		return false, "L'image du produit est requise"
	}
	if p.Price <= 0 {
		return false, "Le prix doit être supérieur à zéro"
	}
	// Max 5 images total if list provided (primary + others)
	if len(p.ImageFileIDs) > 5 {
		return false, "Un maximum de 5 images est autorisé"
	}
	return true, ""
}
