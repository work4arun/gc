package handlers

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

func SuperAdminDashboard(w http.ResponseWriter, r *http.Request) {
	// Just a placeholder to verify auth worked
	fmt.Fprintf(w, "Welcome Super Admin! (This is a placeholder)")
}

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	// 1. Get All Students
	rows, err := database.DB.Query("SELECT id, reg_no, name FROM students")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type StudentSummary struct {
		ID         int
		RegNo      string
		Name       string
		TotalScore float64
		Rating     int
	}

	var students []StudentSummary
	var totalCRS float64
	var count int

	for rows.Next() {
		var s StudentSummary
		if err := rows.Scan(&s.ID, &s.RegNo, &s.Name); err != nil {
			continue
		}

		// Calculate Report for each student
		// Note: This matches the requirement "same average of parameters"
		// We reuse the existing logic. For performance optimization in a real app, we would cache this or use a summary table.
		report, err := models.GetStudentReport(database.DB, s.ID)
		if err == nil {
			s.TotalScore = report.TotalScore
			s.Rating = report.StarRating
			totalCRS += s.TotalScore
			count++
		}
		students = append(students, s)
	}

	var averageCRS float64
	if count > 0 {
		averageCRS = totalCRS / float64(count)
	}

	// Template Data
	data := map[string]interface{}{
		"Title":      "Admin Dashboard",
		"User":       map[string]interface{}{"Username": "Admin", "Role": "Admin"},
		"Students":   students,
		"AverageCRS": fmt.Sprintf("%.2f", averageCRS),
		"TotalCount": count,
	}

	funcMap := template.FuncMap{
		"iterate": func(count int) []int {
			var i []int
			for j := 0; j < count; j++ {
				i = append(i, j)
			}
			return i
		},
	}

	tmpl, err := template.New("layout.html").Funcs(funcMap).ParseFiles("templates/layout.html", "templates/admin_dashboard.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}
