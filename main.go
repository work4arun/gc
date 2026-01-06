package main

import (
	"log"
	"net/http"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/handlers"
	"github.com/rathinam/sgc/middleware"
	"github.com/rathinam/sgc/models"
)

func main() {
	// Initialize Database
	database.InitDB()
	database.SeedSuperAdmin()

	// Static Files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Public Routes
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	// Redirect root to login
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/login", http.StatusFound)
	})

	// Protected Routes
	// Super Admin & Admin
	// 1. Dashboard (Overall Performance)
	http.Handle("/admin", middleware.RequireRole(http.HandlerFunc(handlers.AdminDashboard), models.RoleAdmin, models.RoleSuperAdmin))

	// 2. Parameters Management
	http.Handle("/admin/super", middleware.RequireRole(http.HandlerFunc(handlers.ParameterHandler), models.RoleSuperAdmin)) // Keep super separate if needed, or unify
	http.Handle("/admin/params", middleware.RequireRole(http.HandlerFunc(handlers.ParameterHandler), models.RoleAdmin, models.RoleSuperAdmin))

	// API Routes for Parameters
	http.Handle("/api/params", middleware.RequireRole(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" {
			handlers.APIParameterDelete(w, r)
		} else {
			handlers.APIParameterCreate(w, r)
		}
	}), models.RoleAdmin, models.RoleSuperAdmin))

	// SPOC
	http.Handle("/spoc", middleware.RequireRole(http.HandlerFunc(handlers.SPOCDashboardHandler), models.RoleSPOC, models.RoleSuperAdmin))
	http.Handle("/upload", middleware.RequireRole(http.HandlerFunc(handlers.UploadCSVHandler), models.RoleSPOC, models.RoleSuperAdmin))
	http.Handle("/api/student/lookup", middleware.RequireRole(http.HandlerFunc(handlers.APIStudentLookup), models.RoleSPOC, models.RoleSuperAdmin))
	http.Handle("/api/score/submit", middleware.RequireRole(http.HandlerFunc(handlers.APIScoreSubmit), models.RoleSPOC, models.RoleSuperAdmin))

	// User Management (Super Admin)
	http.Handle("/admin/users", middleware.RequireRole(http.HandlerFunc(handlers.ManageUsersHandler), models.RoleSuperAdmin))
	http.Handle("/api/users", middleware.RequireRole(http.HandlerFunc(handlers.APIUserCreate), models.RoleSuperAdmin))
	http.Handle("/api/students/upload", middleware.RequireRole(http.HandlerFunc(handlers.APIStudentUpload), models.RoleSuperAdmin))

	// Audit (Super Admin Only)
	http.Handle("/admin/audit", middleware.RequireRole(http.HandlerFunc(handlers.AuditLogsHandler), models.RoleSuperAdmin))

	// Student
	http.Handle("/student", middleware.RequireRole(http.HandlerFunc(handlers.StudentDashboard), models.RoleStudent, models.RoleSuperAdmin))

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
