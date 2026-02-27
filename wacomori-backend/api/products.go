package api

import (
	"fmt"
	"net/http"
	"strings"

	domain "wacomori/wacomori-backend/models"
	"wacomori/wacomori-backend/setup"

	"github.com/appwrite/sdk-for-go/appwrite"
	"github.com/gin-gonic/gin"
)

// POST /api/products - create product with image upload (multipart form)
// Form fields: name, description, category; file field: image
func CreateProduct(c *gin.Context) {
	userID := c.GetUint("user_id")

	// Get seller profile to obtain seller UUID (owner link)
	profile, err := domain.GetSellerProfile(setup.GormDB, userID)
	if err != nil || profile.UUID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"": "Profil vendeur manquant"})
		return
	}

	// Parse form fields
	name := c.PostForm("name")
	description := c.PostForm("description")
	priceStr := c.PostForm("price")
	subcategory := c.PostForm("subcategory")
	sizesCsv := c.PostForm("sizes")
	colorsCsv := c.PostForm("colors")

	if len(name) > 125 {
		c.JSON(http.StatusBadRequest, gin.H{"": "Le nom du produit doit contenir au plus 125 caractères"})
		return
	}

	// Parse and validate price
	price := 0.0
	if priceStr != "" {
		if parsed, err := fmt.Sscanf(priceStr, "%f", &price); err != nil || parsed != 1 || price <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"": "Le prix doit être un nombre valide supérieur à zéro"})
			return
		}
	}

	// Image is now handled via the generic image upload API. Expect the file ID(s) from client.
	// Primary image
	imageFileID := c.PostForm("image_file_id")
	// Additional images (comma-separated optional)
	imageIDsCsv := c.PostForm("image_file_ids")
	extraImageIDs := []string{}
	if imageIDsCsv != "" {
		parts := strings.Split(imageIDsCsv, ",")
		for _, p := range parts {
			if v := (p); v != "" {
				extraImageIDs = append(extraImageIDs, v)
			}
		}
	}
	if imageFileID == "" && len(extraImageIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"": "Au moins une image est requise"})
		return
	}
	if imageFileID == "" && len(extraImageIDs) > 0 {
		// if no primary provided, pick the first as primary and rest as extras
		imageFileID = extraImageIDs[0]
		extraImageIDs = extraImageIDs[1:]
	}
	if 1+len(extraImageIDs) > 5 {
		c.JSON(http.StatusBadRequest, gin.H{"": "Un maximum de 5 images est autorisé"})
		return
	}

	// Prepare product document
	prod := domain.Product{
		UUID:         "", // will be set to document ID after creation
		SellerUUID:   profile.UUID,
		ImageFileID:  imageFileID,
		ImageFileIDs: extraImageIDs,
		Name:         name,
		Description:  description,
		Price:        price,
		SubCategory:  splitAndCleanCSV(subcategory),
		Status:       "active", // Default status for new products
	}

	// Normalize optional lists
	if sizesCsv != "" {
		cleaned := splitAndCleanDelimited(sizesCsv, "|")
		if len(cleaned) > 0 {
			prod.Sizes = cleaned
		}
	}
	if colorsCsv != "" {
		cleaned := splitAndCleanDelimited(colorsCsv, "|")
		if len(cleaned) > 0 {
			prod.Colors = cleaned
		}
	}

	if ok, msg := prod.ValidateProduct(); !ok {
		fmt.Println("Product validation error:", msg)
		c.JSON(http.StatusBadRequest, gin.H{"": "Validation échouée"})
		return
	}

	db := appwrite.NewDatabases(*setup.AppwriteClient)
	data := map[string]any{
		"seller_uuid":   prod.SellerUUID,
		"image_file_id": prod.ImageFileID,
		"name":          prod.Name,
		"description":   prod.Description,
		"price":         prod.Price,
		"sub_category":  prod.SubCategory,
		"status":        prod.Status,
	}

	if len(prod.Sizes) > 0 {
		data["sizes"] = prod.Sizes
	}
	if len(prod.Colors) > 0 {
		data["colors"] = prod.Colors
	}
	if len(prod.ImageFileIDs) > 0 {
		data["image_file_ids"] = prod.ImageFileIDs
	}

	createdDoc, err := db.CreateDocument(setup.AppwriteDatabaseID, setup.AppwriteProductsCollectionID, "unique()", data)
	if err != nil {
		fmt.Println(prod.SellerUUID)
		fmt.Println("Error creating product:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"": "La création du produit a échoué"})
		return
	}

	prod.UUID = createdDoc.Id
	c.JSON(http.StatusOK, prod)
}

// PUT /api/products/:id - update product fields (and optionally image)
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")

	// Ensure product belongs to current seller via seller UUID match
	profile, err := domain.GetSellerProfile(setup.GormDB, userID)
	if err != nil || profile.UUID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Profil vendeur manquant"})
		return
	}

	db := appwrite.NewDatabases(*setup.AppwriteClient)

	// Fetch existing product document
	doc, err := db.GetDocument(setup.AppwriteDatabaseID, setup.AppwriteProductsCollectionID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produit introuvable"})
		return
	}

	// Decode to map for safe access
	current := map[string]any{}
	_ = doc.Decode(&current)

	// Ownership check
	if asString(current["seller_uuid"]) != profile.UUID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès refusé"})
		return
	}

	update := map[string]any{}
	if v := strings.TrimSpace(c.PostForm("name")); v != "" {
		if len(v) > 125 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Le nom du produit doit contenir au plus 125 caractères"})
			return
		}
		update["name"] = v
	}
	if v := strings.TrimSpace(c.PostForm("description")); v != "" {
		update["description"] = v
	}
	if priceStr := strings.TrimSpace(c.PostForm("price")); priceStr != "" {
		price := 0.0
		if parsed, err := fmt.Sscanf(priceStr, "%f", &price); err == nil && parsed == 1 && price > 0 {
			update["price"] = price
		}
	}
	if v := strings.TrimSpace(c.PostForm("subcategory")); v != "" {
		update["sub_category"] = splitAndCleanCSV(v)
	}

	// Optional sizes/colors: if provided, update; support empty to clear
	if raw, exists := c.GetPostForm("sizes"); exists {
		csv := strings.TrimSpace(raw)
		if csv == "" { // clear
			update["sizes"] = []string{}
		} else {
			cleaned := splitAndCleanDelimited(csv, "|")
			update["sizes"] = cleaned
		}
	}
	if raw, exists := c.GetPostForm("colors"); exists {
		csv := strings.TrimSpace(raw)
		if csv == "" {
			update["colors"] = []string{}
		} else {
			cleaned := splitAndCleanDelimited(csv, "|")
			update["colors"] = cleaned
		}
	}

	// Optional new image via file ID (provided by image upload API)
	if newIDRaw, exists := c.GetPostForm("image_file_id"); exists {
		newID := strings.TrimSpace(newIDRaw)
		if newID != "" && newID != asString(current["image_file_id"]) {
			update["image_file_id"] = newID
			// delete old image if exists
			if old := asString(current["image_file_id"]); old != "" {
				storage := appwrite.NewStorage(*setup.AppwriteClient)
				_, _ = storage.DeleteFile(setup.AppwriteProductsBucketID, old)
			}
		}
	}

	// Optional list of images: image_file_ids (comma-separated). Enforce max 5 including primary.
	if raw, exists := c.GetPostForm("image_file_ids"); exists {
		csv := strings.TrimSpace(raw)
		list := []string{}
		if csv != "" {
			parts := strings.Split(csv, ",")
			for _, p := range parts {
				if s := strings.TrimSpace(p); s != "" {
					list = append(list, s)
				}
			}
		}
		// ensure uniqueness excluding primary
		primary := asString(current["image_file_id"])
		if v, ok := update["image_file_id"]; ok {
			if s, ok2 := v.(string); ok2 && s != "" {
				primary = s
			}
		}
		filtered := make([]string, 0, len(list))
		seen := map[string]struct{}{}
		for _, id := range list {
			if id == primary {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			filtered = append(filtered, id)
		}
		if 1+len(filtered) > 5 && primary != "" { // if primary present
			c.JSON(http.StatusBadRequest, gin.H{"error": "Un maximum de 5 images est autorisé"})
			return
		}
		update["image_file_ids"] = filtered

		// Cleanup: delete any images that were previously present but removed now
		// Compute old list
		oldList := []string{}
		if v, ok := current["image_file_ids"]; ok {
			switch vv := v.(type) {
			case []any:
				for _, it := range vv {
					if s, ok := it.(string); ok {
						oldList = append(oldList, s)
					}
				}
			case []string:
				oldList = append(oldList, vv...)
			}
		}
		storage := appwrite.NewStorage(*setup.AppwriteClient)
		// build set of new
		newSet := map[string]struct{}{}
		for _, id := range filtered {
			newSet[id] = struct{}{}
		}
		for _, old := range oldList {
			if _, ok := newSet[old]; !ok {
				// not present anymore, delete
				_, _ = storage.DeleteFile(setup.AppwriteProductsBucketID, old)
			}
		}
	}

	if len(update) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Aucune donnée à mettre à jour"})
		return
	}

	if _, err := db.UpdateDocument(
		setup.AppwriteDatabaseID,
		setup.AppwriteProductsCollectionID,
		id,
		db.WithUpdateDocumentData(update),
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return merged view
	for k, v := range update {
		current[k] = v
	}
	c.JSON(http.StatusOK, current)
}

// DELETE /api/products/:id - soft delete a product by setting status to inactive
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")

	profile, err := domain.GetSellerProfile(setup.GormDB, userID)
	if err != nil || profile.UUID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Profil vendeur manquant"})
		return
	}

	db := appwrite.NewDatabases(*setup.AppwriteClient)

	// Fetch document for ownership check
	doc, err := db.GetDocument(setup.AppwriteDatabaseID, setup.AppwriteProductsCollectionID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produit introuvable"})
		return
	}
	current := map[string]any{}
	_ = doc.Decode(&current)
	if asString(current["seller_uuid"]) != profile.UUID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès refusé"})
		return
	}

	// Soft delete by updating status to inactive
	update := map[string]any{
		"status": "inactive",
	}

	if _, err := db.UpdateDocument(
		setup.AppwriteDatabaseID,
		setup.AppwriteProductsCollectionID,
		id,
		db.WithUpdateDocumentData(update),
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Produit masqué"})
}

// GET /api/products/:id - public endpoint to fetch a single active product by UUID
func GetProductByUUID(c *gin.Context) {
	id := c.Param("id")
	if strings.TrimSpace(id) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Identifiant manquant"})
		return
	}

	db := appwrite.NewDatabases(*setup.AppwriteClient)
	doc, err := db.GetDocument(setup.AppwriteDatabaseID, setup.AppwriteProductsCollectionID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produit introuvable"})
		return
	}

	data := map[string]any{}
	_ = doc.Decode(&data)

	p := domain.Product{
		UUID:         doc.Id,
		SellerUUID:   asString(data["seller_uuid"]),
		ImageFileID:  asString(data["image_file_id"]),
		ImageFileIDs: asStringArray(data["image_file_ids"]),
		Name:         asString(data["name"]),
		Description:  asString(data["description"]),
		SubCategory:  asStringArray(data["sub_category"]),
		Sizes:        asStringArray(data["sizes"]),
		Colors:       asStringArray(data["colors"]),
		Status:       asString(data["status"]),
	}

	// Only expose active products publicly
	if strings.ToLower(strings.TrimSpace(p.Status)) != "active" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produit introuvable"})
		return
	}

	// Populate server-generated image URLs
	populateImageURLs(&p)

	c.JSON(http.StatusOK, p)
}

func asString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func asStringArray(v any) []string {
	if v == nil {
		return []string{}
	}
	switch vv := v.(type) {
	case []any:
		arr := make([]string, 0, len(vv))
		for _, it := range vv {
			if s, ok := it.(string); ok {
				arr = append(arr, s)
			}
		}
		return arr
	case []string:
		return vv
	default:
		return []string{}
	}
}

// splitAndCleanCSV splits a pipe-separated string, trims spaces, removes empties and duplicates
// Using pipe (|) instead of comma to avoid conflicts with category names that contain commas
func splitAndCleanCSV(csv string) []string {
	return splitAndCleanDelimited(csv, "|")
}

// splitAndCleanDelimited splits a delimited string, trims spaces, removes empties and duplicates
func splitAndCleanDelimited(input string, delimiter string) []string {
	if strings.TrimSpace(input) == "" {
		return []string{}
	}
	parts := strings.Split(input, delimiter)
	out := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, p := range parts {
		s := strings.TrimSpace(p)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
