package handlers

import (
	"html/template"
	"log"
	"net/http"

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

	// Let's assume the username IS the RegNo for students.
	username := r.Context().Value("username").(string) // We need to ensure middleware sets this

	// Try to find student by RegNo (assuming username==regno)
	studentID, err := models.GetStudentByRegNo(database.DB, username)
	if err != nil {
		// Fallback for demo: If not found, maybe look for any student?
		// Or show unauthorized.
		// Let's create a "student1" dummy user in seed that maps to a "22UCS001" student.
		// For now, let's just error if not found.
		http.Error(w, "Student record not found for user: "+username, http.StatusForbidden)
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
		"User":   map[string]interface{}{"Username": username},
		"Report": report,
	}

	tmpl.Execute(w, data)
}
