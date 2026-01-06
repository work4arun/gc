package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

// APIStudentLookup searches for a student by RegNo
func APIStudentLookup(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	regNo := r.URL.Query().Get("reg_no")
	if regNo == "" {
		http.Error(w, "RegNo required", http.StatusBadRequest)
		return
	}

	// We need to fetch details. models/score.go has GetStudentByRegNo returning ID.
	// We need Name and Email.
	// I need to update models/score.go or add a generic GetStudentDetails function.
	// For now, I will query directly here or add a helper in this file if I can't touch models too much,
	// BUT best practice is to put DB logic in models.
	// I will add GetStudentDetailsByRegNo to models/score.go first?
	// Or just do a query here for expediency if models/score.go is strictly ID based.
	// Let's add GetStudentDetails to models/score.go first.
	// Wait, I can't do that effectively in parallel.
	// I will write this handler assuming models.GetStudentDetails exists, and then implement it.
	// Actually, I'll implement the handler to query directly for now to save a step, or better:
	// I'll update models/score.go to return the student struct.

	student, err := models.GetStudentDetails(database.DB, regNo)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Student not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(student)
}
