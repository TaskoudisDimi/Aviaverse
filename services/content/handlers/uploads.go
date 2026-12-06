package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// uploadsDir is where uploaded images land on disk. Must be backed by a
// persistent volume in docker-compose (not the container's own writable
// layer), since every deploy rebuilds the container from scratch — see
// the `uploads_data` volume mount for the content service.
func uploadsDir() string {
	if d := os.Getenv("UPLOADS_DIR"); d != "" {
		return d
	}
	return "uploads"
}

// publicBaseURL returns this service's public-facing origin, used to build
// absolute URLs for uploaded images. Must be absolute (not path-relative):
// the mobile app's WebView runs on its own capacitor:// origin, so a
// relative "/api/..." URL stored in article HTML would fail to resolve there.
func publicBaseURL() string {
	if b := os.Getenv("APP_BASE_URL"); b != "" {
		return strings.TrimSuffix(b, "/")
	}
	return "https://vjet-academy.academy"
}

var allowedImageExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
}

const maxUploadSize = 8 << 20 // 8MB

// AdminUploadImage accepts one image file (multipart field "file") and
// returns a public URL to it, for inserting into a Knowledge Hub article
// via the rich text editor's image button.
func (h *Handler) AdminUploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no file uploaded (expected multipart field \"file\")"})
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedImageExt[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported image type — use PNG, JPG, GIF or WebP"})
		return
	}
	if header.Size > maxUploadSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "image too large — max 8MB"})
		return
	}

	dir := uploadsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	dst, err := os.Create(filepath.Join(dir, filename))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	defer dst.Close()

	if _, err := dst.ReadFrom(file); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": publicBaseURL() + "/api/v1/content/uploads/" + filename})
}

// ServeUpload serves a previously uploaded image. Filenames are always our
// own generated UUIDs (see AdminUploadImage), but c.Param already decodes
// path segments — filepath.Base strips any directory traversal attempt
// before it ever reaches the filesystem call.
func (h *Handler) ServeUpload(c *gin.Context) {
	filename := filepath.Base(c.Param("filename"))
	path := filepath.Join(uploadsDir(), filename)
	if _, err := os.Stat(path); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.File(path)
}
