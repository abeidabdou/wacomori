package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"wacomori/wacomori-backend/setup"

	"github.com/gin-gonic/gin"
)

// proxyRequest streams the Appwrite file view through the server so clients don't need Appwrite credentials
func proxyRequest(c *gin.Context, bucketID string, fileId string) {
	if fileId == "" {
		c.Status(http.StatusBadRequest)
		return
	}

	// Build Appwrite file view URL
	url := fmt.Sprintf("%s/storage/buckets/%s/files/%s/view?project=%s", setup.AppwriteEndpoint, bucketID, fileId, setup.AppwriteProjectID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("proxyRequest new request error: %v", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	// Use server API key so Appwrite treats this request as authorized
	req.Header.Set("X-Appwrite-Key", setup.AppwriteAPIKey)
	// Some Appwrite deployments also require the project header
	req.Header.Set("X-Appwrite-Project", setup.AppwriteProjectID)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("proxyRequest fetch error: %v", err)
		c.Status(http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Propagate status code on error responses
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, "text/plain", body)
		return
	}

	// Copy content-type and stream body
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Header("Content-Type", contentType)
	// Set cache headers if present
	if cache := resp.Header.Get("Cache-Control"); cache != "" {
		c.Header("Cache-Control", cache)
	}

	// Stream body
	_, copyErr := io.Copy(c.Writer, resp.Body)
	if copyErr != nil {
		log.Printf("proxyRequest copy error: %v", copyErr)
	}
}

// ServeProductImage proxies product images from Appwrite products bucket
func ServeProductImage(c *gin.Context) {
	fileId := c.Param("fileId")
	proxyRequest(c, setup.AppwriteProductsBucketID, fileId)
}

// ServeSellerImage proxies seller profile images from Appwrite seller profile bucket
func ServeSellerImage(c *gin.Context) {
	fileId := c.Param("fileId")
	proxyRequest(c, setup.AppwriteSellerProfileBucketID, fileId)
}
