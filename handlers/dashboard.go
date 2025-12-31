package handlers

import (
	"fmt"
	"net/http"
)

func SuperAdminDashboard(w http.ResponseWriter, r *http.Request) {
	// Just a placeholder to verify auth worked
	fmt.Fprintf(w, "Welcome Super Admin! (This is a placeholder)")
}

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome Admin! (This is a placeholder)")
}
