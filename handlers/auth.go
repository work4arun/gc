package handlers

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/middleware"
	"github.com/rathinam/sgc/models"
	"github.com/rathinam/sgc/utils"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, err := template.ParseFiles("templates/layout.html", "templates/login.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, map[string]interface{}{"Title": "Login", "Error": ""})
		return
	}

	// POST - Process Login
	username := strings.TrimSpace(r.FormValue("username"))
	password := strings.TrimSpace(r.FormValue("password"))

	var user models.User
	err := database.DB.QueryRow("SELECT id, username, password, role FROM users WHERE username = $1", username).Scan(&user.ID, &user.Username, &user.Password, &user.Role)

	if err == sql.ErrNoRows {
		log.Printf("Login failed: User '%s' not found", username)
		renderLoginError(w, "Invalid credentials")
		return
	} else if err != nil {
		log.Println("DB Error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	match := utils.CheckPasswordHash(password, user.Password) // Direct Compare for Log info

	if !match {
		log.Printf("Login failed: Invalid password for user '%s'", username)
		renderLoginError(w, "Invalid credentials")
		return
	}

	// Optional: enforce role match strictly from the dropdown (if we want to prevent a student form logging in via Admin tab)

	// success - set session
	session, _ := middleware.Store.Get(r, "current-session")
	session.Values["userID"] = user.ID
	session.Values["username"] = user.Username
	session.Values["role"] = string(user.Role)
	err = session.Save(r, w)
	if err != nil {
		log.Println("Error saving session:", err)
		http.Error(w, "Session Error", http.StatusInternalServerError)
		return
	}
	log.Printf("Session saved for UserID: %d, Role: %s", user.ID, user.Role)

	models.CreateAuditLog(database.DB, int(user.ID), "Login Success", "User logged in successfully")

	// Redirect based on role
	redirectPath := "/student"
	switch user.Role {
	case models.RoleSuperAdmin:
		redirectPath = "/admin/super"
	case models.RoleAdmin:
		redirectPath = "/admin"
	case models.RoleSPOC:
		redirectPath = "/spoc"
	}

	http.Redirect(w, r, redirectPath, http.StatusFound)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := middleware.Store.Get(r, "current-session")
	session.Options.MaxAge = -1
	session.Save(r, w)
	http.Redirect(w, r, "/login", http.StatusFound)
}

func renderLoginError(w http.ResponseWriter, msg string) {
	tmpl, _ := template.ParseFiles("templates/layout.html", "templates/login.html")
	tmpl.Execute(w, map[string]interface{}{
		"Title": "Login",
		"Error": msg,
	})
}
