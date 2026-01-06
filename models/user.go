package models

import (
	"database/sql"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Role string

const (
	RoleSuperAdmin Role = "SuperAdmin"
	RoleAdmin      Role = "Admin"
	RoleSPOC       Role = "SPOC"
	RoleStudent    Role = "Student"
)

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	Role      Role      `json:"role"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateUser creates a new user with hashed password
func CreateUser(db *sql.DB, username, password string, role Role, email string) (int, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	var id int
	err = db.QueryRow("INSERT INTO users (username, password, role, email) VALUES ($1, $2, $3, $4) RETURNING id",
		username, string(hashedPassword), role, email).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

// GetAllSPOCs returns all users with SPOC role
func GetAllSPOCs(db *sql.DB) ([]User, error) {
	rows, err := db.Query("SELECT id, username, email FROM users WHERE role = $1", RoleSPOC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var spocs []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email); err != nil {
			continue
		}
		u.Role = RoleSPOC
		spocs = append(spocs, u)
	}
	return spocs, nil
}

// GetUserByUsername checks if user exists
func GetUserByUsername(db *sql.DB, username string) (User, error) {
	var u User
	err := db.QueryRow("SELECT id, username, role, email FROM users WHERE username = $1", username).Scan(&u.ID, &u.Username, &u.Role, &u.Email)
	return u, err
}
