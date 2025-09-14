package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"pilahai/config"
	"pilahai/models"
	"pilahai/utils"
	"time"

	"github.com/gin-gonic/gin"
)

func Classify(c *gin.Context) {
	// STEP 1: ambil file dulu
	file, err := c.FormFile("file")
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "file not found in request")
		return
	}

	fmt.Println("Uploaded file:", file.Filename)

	uploadPath := filepath.Join("uploads", file.Filename)
	if err := c.SaveUploadedFile(file, uploadPath); err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "failed to save uploaded file")
		return
	}

	// STEP 2: setelah file aman → set SSE header
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Flush()

	// kirim event progress
	sendSSE(c, "uploading", fmt.Sprintf("receiving file %s", file.Filename))

	// STEP 3: baca file ke []byte
	imgBytes, err := os.ReadFile(uploadPath)
	if err != nil {
		sendSSE(c, "error", "failed to read uploaded file")
		return
	}

	// STEP 4: kirim ke Gemini
	sendSSE(c, "classifying", "classifying image with Gemini...")

	classifications, err := utils.ClassifyImageWithGemini(imgBytes)
	if err != nil {
		sendSSE(c, "error", err.Error())
		return
	}

	// STEP 5: simpan DB
	sendSSE(c, "saving", "saving classification to database")

	record := models.Classification{
		ImageURL:        uploadPath,
		Classifications: models.JSONB{"results": classifications},
	}

	if err := config.DB.Create(&record).Error; err != nil {
		sendSSE(c, "error", err.Error())
		return
	}

	// STEP 6: selesai
	data, _ := json.Marshal(record)
	sendSSE(c, "done", string(data))
}

// Helper untuk kirim SSE event
func sendSSE(c *gin.Context, event string, message string) {
	fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, message)
	c.Writer.Flush()
	// kasih sedikit jeda biar client bisa lihat progress
	time.Sleep(500 * time.Millisecond)
}

// GetAll → GET /classifications
func GetAll(c *gin.Context) {
	var classifications []models.Classification
	if err := config.DB.Find(&classifications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch classifications"})
		return
	}
	c.JSON(http.StatusOK, classifications)
}

// GetByID → GET /classifications/:id
func GetByID(c *gin.Context) {
	id := c.Param("id")
	var classification models.Classification

	if err := config.DB.First(&classification, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "classification not found"})
		return
	}
	c.JSON(http.StatusOK, classification)
}

// Feedback → PUT /classifications/:id/feedback
func Feedback(c *gin.Context) {
	id := c.Param("id")
	var classification models.Classification

	// cari record di DB
	if err := config.DB.First(&classification, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "classification not found"})
		return
	}

	// request body
	var feedback struct {
		Key     string `json:"key" binding:"required"`
		Correct bool   `json:"correct"`
	}
	if err := c.ShouldBindJSON(&feedback); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": err.Error()})
		return
	}

	// ambil JSONB
	classJSON := classification.Classifications
	if classJSON == nil {
		classJSON = make(map[string]interface{})
	}

	// pastikan "results" ada dan berupa array
	results, ok := classJSON["results"].([]interface{})
	if !ok {
		results = []interface{}{}
	}

	// update array berdasarkan "id"
	updated := false
	for i, r := range results {
		if item, ok := r.(map[string]interface{}); ok {
			if itemID, ok := item["id"].(string); ok && itemID == feedback.Key {
				// tambahin field feedback
				item["feedback"] = map[string]interface{}{
					"correct": feedback.Correct,
				}
				results[i] = item
				updated = true
				break
			}
		}
	}

	// kalau belum ketemu, bisa disimpan sebagai feedback baru (opsional)
	if !updated {
		results = append(results, map[string]interface{}{
			"id": feedback.Key,
			"feedback": map[string]interface{}{
				"correct": feedback.Correct,
			},
		})
	}

	// assign balik
	classJSON["results"] = results
	classification.Classifications = classJSON

	// simpan ke DB
	if err := config.DB.Save(&classification).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update feedback"})
		return
	}

	c.JSON(http.StatusOK, classification)
}
