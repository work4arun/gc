package handlers

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

func SPOCDashboardHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	if r.Method == "GET" {
		params, err := models.GetParametersBySPOC(database.DB, userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tmpl, _ := template.ParseFiles("templates/layout.html", "templates/spoc_dashboard.html")
		data := map[string]interface{}{
			"Title":      "SPOC Dashboard",
			"User":       map[string]interface{}{"Username": "SPOC"},
			"Parameters": params,
		}
		tmpl.Execute(w, data)
		return
	}
}

func UploadCSVHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse Form
	err := r.ParseMultipartForm(10 << 20) // 10MB
	if err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("csvFile")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	paramIDStr := r.FormValue("parameter_id")
	paramID, _ := strconv.Atoi(paramIDStr)
	userID := r.Context().Value("userID").(int)

	reader := csv.NewReader(file)

	// Validation: Read Header
	header, err := reader.Read()
	if err != nil {
		return
	}

	// Expected Header: RegNo, Name, Email, Score, MaxScore
	// For simplicity, we assume fixed column order or check indices. Let's assume:
	// 0: RegNo, 1: Name, 2: Email, 3: Score, 4: MaxScore
	if len(header) < 5 {
		http.Error(w, "Invalid CSV Format. Headers required: RegNo, Name, Email, Score, MaxScore", http.StatusBadRequest)
		return
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Println("CSV Error:", err)
			continue
		}

		regNo := record[0]
		name := record[1]
		email := record[2]
		scoreVal, _ := strconv.ParseFloat(record[3], 64)
		maxScoreVal, _ := strconv.ParseFloat(record[4], 64)

		// Find or Create Student
		studentID, err := models.GetStudentByRegNo(database.DB, regNo)
		if err == sql.ErrNoRows {
			studentID, err = models.CreateStudent(database.DB, regNo, name, email)
		}

		if err != nil {
			log.Println("Error processing student:", regNo, err)
			continue
		}

		// Insert Score
		score := models.Score{
			StudentID:   studentID,
			ParameterID: paramID,
			Score:       scoreVal,
			MaxScore:    maxScoreVal,
			UpdatedBy:   userID,
		}

		models.UpsertScore(database.DB, score)

		// Determine usage: snapshot immediately or collect?
		// For robustness, let's just snapshot here for now.
		// Optimization: Collect IDs and snapshot in a separate goroutine.
		go func(sid int) {
			models.SnapshotStudentCRS(database.DB, sid)
		}(studentID)
	}

	models.CreateAuditLog(database.DB, userID, "Upload Scores", "Uploaded CSV for Parameter ID: "+paramIDStr)
	fmt.Fprintf(w, "Upload Successful")
}
