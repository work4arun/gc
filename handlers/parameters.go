package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

// ParameterHandler manages the view and API for parameters
func ParameterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// Render the Admin Dashboard with Parameters
		params, err := models.GetAllParameters(database.DB)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		funcMap := template.FuncMap{
			"derefInt": func(i *int) int {
				if i == nil {
					return 0
				}
				return *i
			},
		}

		tmpl, err := template.New("layout.html").Funcs(funcMap).ParseFiles("templates/layout.html", "templates/admin_dashboard.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Fetch SPOCs for assignment
		spocs, err := models.GetAllSPOCs(database.DB)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := map[string]interface{}{
			"Title": "Admin Dashboard",
			"User": map[string]interface{}{
				"Username": r.Context().Value("username"),
				"Role":     r.Context().Value("role"),
			},
			"Parameters": params,
			"SPOCs":      spocs,
		}

		tmpl.Execute(w, data)
		return
	}
}

// API for adding parameters (AJAX)
func APIParameterCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var p models.Parameter
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := models.CreateParameter(database.DB, p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Audit Log
	userID := r.Context().Value("userID").(int)
	models.CreateAuditLog(database.DB, userID, "Create Parameter", "Created parameter: "+p.Name)

	w.WriteHeader(http.StatusCreated)

}

// API for deleting parameters
func APIParameterDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	if err := models.DeleteParameter(database.DB, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Audit Log
	// Note: We should probably fetch param name before deleting for better logs, but simplified for now.
	userID := r.Context().Value("userID").(int)
	models.CreateAuditLog(database.DB, userID, "Delete Parameter", "Deleted parameter ID: "+idStr)

	w.WriteHeader(http.StatusOK)
}
