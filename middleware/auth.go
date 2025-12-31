package middleware

import (
	"context"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/rathinam/sgc/models"
)

var Store = sessions.NewCookieStore([]byte("super-secret-key-change-in-prod"))

// RequireRole middleware checks if the user is logged in and has the required role
func RequireRole(next http.Handler, allowedRoles ...models.Role) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := Store.Get(r, "current-session")
		userID, ok := session.Values["userID"].(int)

		// If not logged in, redirect to login
		if !ok || userID == 0 {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		// Check Role
		userRoleStr, ok := session.Values["role"].(string)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		userRole := models.Role(userRoleStr)

		roleAllowed := false
		for _, role := range allowedRoles {
			if role == userRole {
				roleAllowed = true
				break
			}
		}

		// Also allow SuperAdmin to access everything (optional, but good practice)
		if userRole == models.RoleSuperAdmin {
			roleAllowed = true
		}

		if !roleAllowed {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		// Add user info to context for handlers
		ctx := context.WithValue(r.Context(), "userID", userID)
		ctx = context.WithValue(ctx, "role", userRole)

		if username, ok := session.Values["username"].(string); ok {
			ctx = context.WithValue(ctx, "username", username)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
