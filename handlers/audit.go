package handlers

import (
	"html/template"
	"net/http"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

func AuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	logs, err := models.GetAllAuditLogs(database.DB)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/layout.html", "templates/audit_logs.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title": "Audit Logs",
		"User": map[string]interface{}{
			"Username": r.Context().Value("username"),
			"Role":     r.Context().Value("role"),
		},
		"Logs": logs,
	}

	tmpl.Execute(w, data)
}
