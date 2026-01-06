package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

type ScoreSubmission struct {
	ParameterID int     `json:"parameter_id"`
	RegNo       string  `json:"reg_no"`
	Score       float64 `json:"score"`
	MaxScore    float64 `json:"max_score"`
}

// APIScoreSubmit handles manual score submission
// APIScoreSubmit handles manual score submission with support for files
func APIScoreSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse Multipart Form (10 MB limit)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Error parsing form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Extract Basic Fields
	paramIDStr := r.FormValue("parameter_id")
	regNo := r.FormValue("reg_no")
	scoreStr := r.FormValue("score")
	maxScoreStr := r.FormValue("max_score")

	paramID, _ := strconv.Atoi(paramIDStr)
	scoreVal, _ := strconv.ParseFloat(scoreStr, 64)
	maxScoreVal, _ := strconv.ParseFloat(maxScoreStr, 64)
	if maxScoreVal == 0 {
		maxScoreVal = 100 // Default
	}

	// Handle Evidence Collection
	evidenceMap := make(map[string]interface{})

	// 1. Handle Text/URL inputs
	// The frontend should send these as simple form fields like "field_text_Label", or we can iterate.
	// Simpler: Frontend sends a JSON string "additional_data" with text/url content.
	additionalData := r.FormValue("additional_data")
	if additionalData != "" {
		var data map[string]string
		json.Unmarshal([]byte(additionalData), &data)
		for k, v := range data {
			evidenceMap[k] = v
		}
	}

	// 2. Handle File Uploads
	files := r.MultipartForm.File["files"]
	var filePaths []string
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			continue
		}
		defer file.Close()

		// Generate unique filename
		ext := filepath.Ext(fileHeader.Filename)
		newFileName := fmt.Sprintf("%s_%s_%d%s", regNo, paramIDStr, time.Now().UnixNano(), ext)
		dstPath := filepath.Join("uploads", newFileName)

		dst, err := os.Create(dstPath)
		if err != nil {
			log.Println("Error saving file:", err)
			continue
		}
		defer dst.Close()
		io.Copy(dst, file)

		filePaths = append(filePaths, dstPath)
	}

	if len(filePaths) > 0 {
		evidenceMap["files"] = filePaths
	}

	// Serialize Evidence
	evidenceJSON, _ := json.Marshal(evidenceMap)

	// Lookup Student
	studentID, err := models.GetStudentByRegNo(database.DB, regNo)
	if err != nil {
		http.Error(w, "Student not found: "+err.Error(), http.StatusNotFound)
		return
	}

	userID := r.Context().Value("userID").(int)

	score := models.Score{
		StudentID:   studentID,
		ParameterID: paramID,
		Score:       scoreVal,
		MaxScore:    maxScoreVal,
		Evidence:    string(evidenceJSON),
		UpdatedBy:   userID,
	}

	if err := models.UpsertScore(database.DB, score); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Audit
	models.CreateAuditLog(database.DB, userID, "Manual Score", "Submitted score for RegNo: "+regNo)

	// Update CRS History Snapshot
	go func() {
		if err := models.SnapshotStudentCRS(database.DB, studentID); err != nil {
			log.Println("Error updating CRS snapshot:", err)
		}
	}()

	w.WriteHeader(http.StatusOK)
}
