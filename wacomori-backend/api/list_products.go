package api

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	domain "wacomori/wacomori-backend/models"
	"wacomori/wacomori-backend/setup"

	"github.com/appwrite/sdk-for-go/appwrite"
	awquery "github.com/appwrite/sdk-for-go/query"
	"github.com/gin-gonic/gin"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ProductsResponse represents the paginated products response
type ProductsResponse struct {
	Products []domain.Product `json:"products"`
	Page     int              `json:"page"`
	Limit    int              `json:"limit"`
	Total    int              `json:"total"`
	HasMore  bool             `json:"has_more"`
}

func ListProducts(c *gin.Context) {
	// Public listing of products for home page
	// Supports: page, limit, search, category, subcategories (pipe-separated)
	// Only returns products with status = active
	// Orders by $createdAt desc

	// Parse pagination
	page := 1
	limit := 20
	if pageParam := c.Query("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}
	if limitParam := c.Query("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	// Search/filter params
	searchQuery := strings.TrimSpace(c.Query("search"))
	searchCategory := strings.TrimSpace(c.Query("category"))
	subcategoriesParam := strings.TrimSpace(c.Query("subcategories"))

	db := appwrite.NewDatabases(*setup.AppwriteClient)

	// Build base query parts
	baseQueries := []string{
		awquery.Equal("status", "active"),
		awquery.OrderDesc("$createdAt"),
	}

	// Fetch documents
	items := make([]domain.Product, 0, 128)
	if searchQuery != "" || searchCategory != "" || subcategoriesParam != "" {
		// Scan multiple pages so older matching items aren't missed by a low limit
		step := 100
		maxScan := 1000 // cap to avoid excessive scans
		for offset := 0; offset < maxScan; offset += step {
			queries := append([]string{}, baseQueries...)
			queries = append(queries, awquery.Limit(step), awquery.Offset(offset))
			docs, err := db.ListDocuments(
				setup.AppwriteDatabaseID,
				setup.AppwriteProductsCollectionID,
				db.WithListDocumentsQueries(queries),
			)
			if err != nil {
				log.Printf("Error listing products (public) at offset %d: %v", offset, err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des produits"})
				return
			}
			if len(docs.Documents) == 0 {
				break
			}
			for _, doc := range docs.Documents {
				full, err := db.GetDocument(setup.AppwriteDatabaseID, setup.AppwriteProductsCollectionID, doc.Id)
				if err != nil {
					log.Printf("Error fetching document %s: %v", doc.Id, err)
					continue
				}
				data := map[string]any{}
				_ = full.Decode(&data)
				p := domain.Product{
					UUID:         full.Id,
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
				if strings.ToLower(p.Status) != "active" {
					continue
				}
				populateImageURLs(&p)
				items = append(items, p)
			}
			if len(docs.Documents) < step {
				break // reached the end
			}
		}
	} else {
		// No filters: simple single-page fetch with pagination
		queries := append([]string{}, baseQueries...)
		queries = append(queries, awquery.Limit(limit), awquery.Offset((page-1)*limit))
		log.Printf("Public ListProducts queries: %v", queries)
		docs, err := db.ListDocuments(
			setup.AppwriteDatabaseID,
			setup.AppwriteProductsCollectionID,
			db.WithListDocumentsQueries(queries),
		)
		if err != nil {
			log.Printf("Error listing products (public): %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des produits"})
			return
		}
		for _, doc := range docs.Documents {
			full, err := db.GetDocument(setup.AppwriteDatabaseID, setup.AppwriteProductsCollectionID, doc.Id)
			if err != nil {
				log.Printf("Error fetching document %s: %v", doc.Id, err)
				continue
			}
			data := map[string]any{}
			_ = full.Decode(&data)
			p := domain.Product{
				UUID:         full.Id,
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
			if strings.ToLower(p.Status) != "active" {
				continue
			}
			populateImageURLs(&p)
			items = append(items, p)
		}
		// fall through to default response below
	}

	// Apply search filters if provided
	if searchQuery != "" || searchCategory != "" || subcategoriesParam != "" {
		filtered := make([]domain.Product, 0, len(items))
		searchLower := strings.ToLower(searchQuery)
		categoryLower := strings.ToLower(searchCategory)

		// Prepare normalized selected subcategories
		var selectedSubcategories []string
		if subcategoriesParam != "" {
			parts := strings.Split(subcategoriesParam, "|")
			for _, sub := range parts {
				s := strings.TrimSpace(sub)
				if s != "" {
					selectedSubcategories = append(selectedSubcategories, s)
				}
			}
		}

		selectedNorm := make([]string, 0, len(selectedSubcategories))
		for _, s := range selectedSubcategories {
			selectedNorm = append(selectedNorm, normalizeSubcat(s))
		}

		for _, item := range items {
			matchesSearch := true
			matchesCategory := true
			matchesSubcategories := true

			// Precompute normalized subcategories for the product
			prodSubsNorm := make([]string, 0, len(item.SubCategory))
			for _, ps := range item.SubCategory {
				prodSubsNorm = append(prodSubsNorm, normalizeSubcat(ps))
			}

			if searchQuery != "" {
				text := strings.ToLower(item.Name + " " + item.Description + " " + strings.Join(item.SubCategory, " "))
				if !strings.Contains(text, searchLower) {
					matchesSearch = false
				}
			}

			if searchCategory != "" {
				catText := strings.ToLower(strings.Join(item.SubCategory, " "))
				if !strings.Contains(catText, categoryLower) {
					matchesCategory = false
				}
			}

			if len(selectedSubcategories) > 0 {
				matchesSubcategories = false
				for _, sel := range selectedNorm {
					for _, ps := range prodSubsNorm {
						if sel == ps {
							matchesSubcategories = true
							break
						}
					}
					if matchesSubcategories {
						break
					}
				}
			}

			// Decide category/subcategory requirement
			requireCat := searchCategory != ""
			requireSubs := len(selectedSubcategories) > 0
			passesCatOrSubs := true
			if requireCat && requireSubs {
				// If both provided, accept match when either matches
				passesCatOrSubs = matchesCategory || matchesSubcategories
			} else if requireCat {
				passesCatOrSubs = matchesCategory
			} else if requireSubs {
				passesCatOrSubs = matchesSubcategories
			}

			if matchesSearch && passesCatOrSubs {
				filtered = append(filtered, item)
			}
		}

		totalFiltered := len(filtered)
		startIdx := (page - 1) * limit
		endIdx := startIdx + limit
		if startIdx >= totalFiltered {
			filtered = []domain.Product{}
		} else if endIdx > totalFiltered {
			filtered = filtered[startIdx:]
		} else {
			filtered = filtered[startIdx:endIdx]
		}

		c.JSON(http.StatusOK, ProductsResponse{
			Products: filtered,
			Page:     page,
			Limit:    limit,
			Total:    totalFiltered,
			HasMore:  (page * limit) < totalFiltered,
		})
		return
	}

	// Default response (no additional filtering beyond status)
	if searchQuery == "" && searchCategory == "" && subcategoriesParam == "" {
		totalDocs := len(items)
		hasMore := false
		if totalDocs == limit+1 { // not accurate; but we didn't overfetch here. Keep simple.
			hasMore = (page * limit) < totalDocs
		}
		c.JSON(http.StatusOK, ProductsResponse{
			Products: items,
			Page:     page,
			Limit:    limit,
			Total:    totalDocs,
			HasMore:  hasMore,
		})
	}
}

// normalizeSubcat normalizes a subcategory string for robust comparison by
// removing diacritics, punctuation, spaces, and a simple plural trailing 's'.
func normalizeSubcat(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = removeDiacritics(s)
	// keep only letters and digits
	b := strings.Builder{}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	out := b.String()
	// simple plural normalization
	out = strings.TrimSuffix(out, "s")
	return out
}

func removeDiacritics(s string) string {
	t := transform.Chain(norm.NFD, transform.RemoveFunc(func(r rune) bool {
		return unicode.Is(unicode.Mn, r)
	}), norm.NFC)
	res, _, err := transform.String(t, s)
	if err != nil {
		return s
	}
	return res
}

// GET /api/products - list products with pagination
func ListProductsBySeller(c *gin.Context) {
	userID := c.GetUint("user_id")
	profile, err := domain.GetSellerProfile(setup.GormDB, userID)
	if err != nil || profile.UUID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Profil vendeur manquant"})
		return
	}

	// Parse pagination parameters
	page := 1
	limit := 20 // Default items per page

	if pageParam := c.Query("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}

	if limitParam := c.Query("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	// Parse search parameters
	searchQuery := strings.TrimSpace(c.Query("search"))
	searchCategory := strings.TrimSpace(c.Query("category"))
	subcategoriesParam := strings.TrimSpace(c.Query("subcategories"))

	db := appwrite.NewDatabases(*setup.AppwriteClient)

	// Build base queries
	queries := []string{
		awquery.Equal("seller_uuid", profile.UUID),
		awquery.Equal("status", "active"), // Only fetch active products
		awquery.OrderDesc("$createdAt"),   // Order by creation date, newest first
	}

	// Note: We don't use Appwrite's search here as it may not work properly
	// Instead, we'll fetch all products and filter in Go code

	// For pagination, we need to handle it differently when searching
	// because filtering happens after fetching from Appwrite
	fetchLimit := limit
	fetchOffset := (page - 1) * limit

	if searchQuery != "" || searchCategory != "" || subcategoriesParam != "" {
		// When searching, fetch more items to account for filtering
		fetchLimit = limit * 5 // Fetch 5x more to ensure we have enough after filtering
		fetchOffset = 0        // Start from beginning for search
	}

	queries = append(queries,
		awquery.Limit(fetchLimit),
		awquery.Offset(fetchOffset),
	)

	log.Printf("ListDocuments queries: %v", queries)
	docs, err := db.ListDocuments(
		setup.AppwriteDatabaseID,
		setup.AppwriteProductsCollectionID,
		db.WithListDocumentsQueries(queries),
	)
	if err != nil {
		// Log full error for troubleshooting and return without fallback to avoid listing all products
		log.Printf("Error listing products with query: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des produits"})
		return
	}

	// For reliability, fetch each document individually (GetDocument) so custom attributes are decoded
	items := make([]domain.Product, 0, len(docs.Documents))
	for _, doc := range docs.Documents {
		full, err := db.GetDocument(setup.AppwriteDatabaseID, setup.AppwriteProductsCollectionID, doc.Id)
		if err != nil {
			log.Printf("Error fetching document %s: %v", doc.Id, err)
			continue
		}
		data := map[string]any{}
		_ = full.Decode(&data)

		p := domain.Product{
			UUID:         full.Id,
			SellerUUID:   profile.UUID,
			ImageFileID:  asString(data["image_file_id"]),
			ImageFileIDs: asStringArray(data["image_file_ids"]),
			Name:         asString(data["name"]),
			Description:  asString(data["description"]),
			SubCategory:  asStringArray(data["sub_category"]),
			Sizes:        asStringArray(data["sizes"]),
			Colors:       asStringArray(data["colors"]),
			Status:       asString(data["status"]),
		}

		// Populate image URLs
		populateImageURLs(&p)
		items = append(items, p)
	}

	// Apply comprehensive search filtering if search parameters are provided
	if searchQuery != "" || searchCategory != "" || subcategoriesParam != "" {
		filtered := make([]domain.Product, 0)
		searchLower := strings.ToLower(searchQuery)
		categoryLower := strings.ToLower(searchCategory)

		// Parse subcategories filter (pipe-separated)
		var selectedSubcategories []string
		if subcategoriesParam != "" {
			selectedSubcategories = strings.Split(subcategoriesParam, "|")
			for i, sub := range selectedSubcategories {
				selectedSubcategories[i] = strings.TrimSpace(sub)
			}
		}

		for _, item := range items {
			matchesSearch := true
			matchesCategory := true
			matchesSubcategories := true

			// Search in name, description, and subcategories
			if searchQuery != "" {
				productText := strings.ToLower(item.Name + " " + item.Description + " " + strings.Join(item.SubCategory, " "))
				if !strings.Contains(productText, searchLower) {
					matchesSearch = false
				}
			}

			// Search in categories (legacy support)
			if searchCategory != "" {
				categoryText := strings.ToLower(strings.Join(item.SubCategory, " "))
				if !strings.Contains(categoryText, categoryLower) {
					matchesCategory = false
				}
			}

			// Filter by specific subcategories
			if len(selectedSubcategories) > 0 {
				matchesSubcategories = false
				for _, selectedSub := range selectedSubcategories {
					for _, productSub := range item.SubCategory {
						if strings.EqualFold(selectedSub, productSub) {
							matchesSubcategories = true
							break
						}
					}
					if matchesSubcategories {
						break
					}
				}
			}

			if matchesSearch && matchesCategory && matchesSubcategories {
				filtered = append(filtered, item)
			}
		}

		// Apply pagination to filtered results
		totalFiltered := len(filtered)
		startIdx := (page - 1) * limit
		endIdx := startIdx + limit

		if startIdx >= totalFiltered {
			filtered = []domain.Product{}
		} else if endIdx > totalFiltered {
			filtered = filtered[startIdx:]
		} else {
			filtered = filtered[startIdx:endIdx]
		}

		// Update response with filtered results
		response := ProductsResponse{
			Products: filtered,
			Page:     page,
			Limit:    limit,
			Total:    totalFiltered,
			HasMore:  (page * limit) < totalFiltered,
		}

		c.JSON(http.StatusOK, response)
		return
	}

	// Prepare response with pagination info
	response := ProductsResponse{
		Products: items,
		Page:     page,
		Limit:    limit,
		Total:    docs.Total,
		HasMore:  (page * limit) < docs.Total,
	}

	c.JSON(http.StatusOK, response)
}

// generateImageURL creates a public URL for an Appwrite Storage file
func generateImageURL(fileID string) string {
	if fileID == "" {
		return ""
	}
	// Return a server proxied URL so frontend doesn't see Appwrite details or need credentials
	return fmt.Sprintf("/api/images/products/%s", fileID)
}

// populateImageURLs adds the server-generated image URLs to a product
func populateImageURLs(product *domain.Product) {
	if product.ImageFileID != "" {
		product.ImageURL = generateImageURL(product.ImageFileID)
	}

	if len(product.ImageFileIDs) > 0 {
		urls := make([]string, 0, len(product.ImageFileIDs))
		for _, fileID := range product.ImageFileIDs {
			if url := generateImageURL(fileID); url != "" {
				urls = append(urls, url)
			}
		}
		if len(urls) > 0 {
			product.ImageURLs = urls
		}
	}
}
