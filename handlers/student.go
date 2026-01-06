package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

func StudentDashboard(w http.ResponseWriter, r *http.Request) {
	// For now, we need to know WHICH student is logged in.
	// In our simplified auth, "student" role logic might be tricky if we don't handle mapping user -> student_id.
	// OPTION: The user table should have a link to student_id or we use RegNo as username.

	// HACK for Prototype:
	// If the logged in user is a student, we look up their student record by EMAIL (assuming username=email or something similar)
	// Or we simply implement a "Get First Student" if no mapping exists, OR we update Seed to create a Student User linked to a Student Record.

	var studentID int
	var err error

	// Check if admin is viewing a specific student
	role := r.Context().Value("role").(models.Role)
	targetStudentIDStr := r.URL.Query().Get("student_id")

	if (role == models.RoleAdmin || role == models.RoleSuperAdmin) && targetStudentIDStr != "" {
		studentID, err = strconv.Atoi(targetStudentIDStr)
		if err != nil {
			http.Error(w, "Invalid student ID", http.StatusBadRequest)
			return
		}
	} else {
		// Normal Student Login Flow
		username := r.Context().Value("username").(string)
		studentID, err = models.GetStudentByRegNo(database.DB, username)
		// For demo, if not found and user is admin, maybe show error or fallback?
		// If admin visits /student without param, what happens?
		// Ideally admin shouldn't be here without param, but let's handle gracefully.
	}

	if err != nil {
		http.Error(w, "Student record not found", http.StatusNotFound)
		return
	}

	report, err := models.GetStudentReport(database.DB, studentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	funcMap := template.FuncMap{
		"iterate": func(count int) []int {
			var i []int
			for j := 0; j < count; j++ {
				i = append(i, j)
			}
			return i
		},
		"sub": func(a, b int) int { return a - b },
	}

	tmpl, err := template.New("layout.html").Funcs(funcMap).ParseFiles("templates/layout.html", "templates/student_dashboard.html")
	if err != nil {
		log.Println("Template Error:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":  "My Growth Card",
		"User":   map[string]interface{}{"Username": r.Context().Value("username"), "Role": role},
		"Report": report,
	}

	tmpl.Execute(w, data)
}
