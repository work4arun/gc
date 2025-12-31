package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

// ManageUsersHandler renders the user management page
func ManageUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	spocs, _ := models.GetAllSPOCs(database.DB)

	tmpl, err := template.ParseFiles("templates/layout.html", "templates/user_management.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title": "User Management",
		"User": map[string]interface{}{
			"Username": r.Context().Value("username"),
			"Role":     r.Context().Value("role"),
		},
		"SPOCs": spocs,
	}

	tmpl.Execute(w, data)
}

// APIUserCreate creates a new user (Admin, SPOC, Student Manual)
func APIUserCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type CreateUserRequest struct {
		Username string      `json:"username"`
		Password string      `json:"password"`
		Role     models.Role `json:"role"`
		Email    string      `json:"email"`
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Password == "" || req.Role == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	id, err := models.CreateUser(database.DB, req.Username, req.Password, req.Role, req.Email)
	if err != nil {
		http.Error(w, "Error creating user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Audit Log
	userID := r.Context().Value("userID").(int)
	models.CreateAuditLog(database.DB, userID, "Create User", "Created user: "+req.Username+" ("+string(req.Role)+")")

	// Return ID
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int{"id": id})
}

// APIStudentUpload handles bulk creation of students via CSV
func APIStudentUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse Multipart Form
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("csvFile")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Validation: Read Header
	// Expected: RegNo, Name, Email, Password (Optional, default to RegNo?)
	header, err := reader.Read()
	if err != nil {
		http.Error(w, "Error reading CSV", http.StatusBadRequest)
		return
	}

	// Simple check based on column count
	if len(header) < 3 {
		http.Error(w, "Invalid CSV. Required: RegNo, Name, Email (Password optional)", http.StatusBadRequest)
		return
	}

	createdCount := 0
	userID := r.Context().Value("userID").(int)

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
		password := regNo // Default password = RegNo
		if len(record) > 3 && record[3] != "" {
			password = record[3]
		}

		// 1. Create User Login
		_, err = models.CreateUser(database.DB, regNo, password, models.RoleStudent, email)
		if err != nil {
			log.Println("Error creating user login for", regNo, err)
			// Continue, maybe user exists, try creating student profile anyway
		}

		// 2. Create Student Profile
		_, err = models.CreateStudent(database.DB, regNo, name, email)
		if err != nil {
			log.Println("Error creating student profile for", regNo, err)
		} else {
			createdCount++
		}
	}

	models.CreateAuditLog(database.DB, userID, "Bulk User Upload", fmt.Sprintf("Uploaded %d students", createdCount))
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Successfully processed. Created %d students.", createdCount)))
}
