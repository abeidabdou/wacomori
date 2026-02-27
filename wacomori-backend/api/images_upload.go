package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"time"
	"wacomori/wacomori-backend/setup"

	"github.com/appwrite/sdk-for-go/appwrite"
	"github.com/appwrite/sdk-for-go/file"
	"github.com/gin-gonic/gin"
)

// extractFileId extracts the Id field from Appwrite's CreateFile response using reflection
func extractFileId(created interface{}) string {
	val := reflect.ValueOf(created)
	// Handle pointer to struct
	if val.Kind() == reflect.Ptr && !val.IsNil() {
		val = val.Elem()
	}
	if val.Kind() == reflect.Struct {
		if idField := val.FieldByName("Id"); idField.IsValid() && idField.Kind() == reflect.String {
			return idField.String()
		}
	}
	return ""
}

// POST /api/seller/image - upload seller profile image
func AddImage(bucketId string) gin.HandlerFunc {
	return func(c *gin.Context) {
		fileHeader, err := c.FormFile("image")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"": "Une image est requise"})
			return
		}

		// Create a secure temp file and stream the uploaded content into it to avoid SaveUploadedFile
		src, err := fileHeader.Open()
		if err != nil {
			log.Printf("AddImage: failed to open uploaded file: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"": "Échec de l'enregistrement de l'image"})
			return
		}
		defer src.Close()

		tmp, err := os.CreateTemp("", "wacomori_*_")
		if err != nil {
			log.Printf("AddImage: failed to create temp file: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"": "Échec de l'enregistrement de l'image"})
			return
		}
		tempPath := tmp.Name()
		// Ensure temp file is removed and closed
		defer func() {
			tmp.Close()
			os.Remove(tempPath)
		}()

		if _, err := io.Copy(tmp, src); err != nil {
			log.Printf("AddImage: failed to copy uploaded content: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"": "Échec de l'enregistrement de l'image"})
			return
		}

		bucketID := bucketId // set this in your setup
		inputFile := file.NewInputFile(tempPath, fileHeader.Filename)

		storage := appwrite.NewStorage(*setup.AppwriteClient)
		// Let Appwrite generate a compliant unique ID; retry a couple of times on transient network errors.
		var created interface{}
		var upErr error
		for attempt := 0; attempt < 3; attempt++ {
			created, upErr = storage.CreateFile(bucketID, "unique()", inputFile)
			if upErr == nil {
				break
			}
			// small backoff
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
		}
		if upErr != nil {
			fmt.Printf("AddImage CreateFile error: %v", upErr)
			c.JSON(http.StatusInternalServerError, gin.H{"": "Échec de l'enregistrement de l'image"})
			return
		}

		// Extract ID from the response
		id := extractFileId(created)
		if id == "" {
			log.Printf("AddImage: Failed to extract file ID from: %#v", created)
			c.JSON(http.StatusInternalServerError, gin.H{"": "Réponse inconnue du stockage"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"fileId": id})
	}
}

// DELETE /api/seller/image/:fileId - delete seller profile image
func RemoveImage(bucketId string) gin.HandlerFunc {
	return func(c *gin.Context) {
		fileId := c.Param("fileId")
		bucketID := bucketId
		storage := appwrite.NewStorage(*setup.AppwriteClient)
		_, err := storage.DeleteFile(bucketID, fileId)
		if err != nil {
			log.Printf("RemoveImage DeleteFile error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{})
			return
		}
		c.JSON(http.StatusOK, gin.H{"Message": "Image deleted"})
	}
}

// PUT /api/seller/image/:fileId - update/replace seller profile image
func ReplaceImage(bucketId string) gin.HandlerFunc {
	return func(c *gin.Context) {
		fileId := c.Param("fileId")
		fileHeader, err := c.FormFile("image")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Image file is required"})
			return
		}
		// Save to temp path to conform to appwrite file input
		tempPath := filepath.Join(os.TempDir(), fileHeader.Filename)
		if err := c.SaveUploadedFile(fileHeader, tempPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image file"})
			return
		}
		defer os.Remove(tempPath)

		bucketID := bucketId
		storage := appwrite.NewStorage(*setup.AppwriteClient)
		// Delete old file first
		_, err = storage.DeleteFile(bucketID, fileId)
		if err != nil {
			log.Printf("ReplaceImage DeleteFile error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to replace image"})
			return
		}

		// Upload new file
		inputFile := file.NewInputFile(tempPath, fileHeader.Filename)
		created, err := storage.CreateFile(bucketID, "unique()", inputFile)
		if err != nil {
			log.Printf("ReplaceImage CreateFile error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload new image"})
			return
		}

		// Extract ID from the response
		id := extractFileId(created)
		if id == "" {
			log.Printf("ReplaceImage: Failed to extract file ID from: %#v", created)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to extract file ID"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"fileId": id})
	}
}
