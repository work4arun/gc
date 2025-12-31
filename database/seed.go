package database

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/rathinam/sgc/models"
	"golang.org/x/crypto/bcrypt"
)

func SeedSuperAdmin() {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE role = ?", models.RoleSuperAdmin).Scan(&count)
	if err != nil {
		log.Println("Error checking super admin:", err)
		return
	}

	if count == 0 {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal("Error hashing password:", err)
		}

		_, err = DB.Exec("INSERT INTO users (username, password, role, email) VALUES (?, ?, ?, ?)",
			"admin", string(hashedPassword), models.RoleSuperAdmin, "admin@example.com")
		if err != nil {
			log.Fatal("Error seeding super admin:", err)
		}
		fmt.Println("Seeded default Super Admin: admin / admin123")
	} else {
		// FORCE RESET PASSWORD for debugging (or just ensure it matches)
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		_, err := DB.Exec("UPDATE users SET password = ? WHERE role = ? AND username = 'admin'", string(hashedPassword), models.RoleSuperAdmin)
		if err != nil {
			log.Println("Error resetting super admin password:", err)
		} else {
			fmt.Println("Reset Super Admin password to: admin123")
		}
	}

	// Seed Custom Super Admin 'arun'
	var arunCount int
	err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = 'arun'").Scan(&arunCount)
	if arunCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("M07ece007"), bcrypt.DefaultCost)
		_, err = DB.Exec("INSERT INTO users (username, password, role, email) VALUES (?, ?, ?, ?)",
			"arun", string(hashedPassword), models.RoleSuperAdmin, "arun@example.com")
		if err != nil {
			log.Println("Error seeding SuperAdmin arun:", err)
		} else {
			fmt.Println("Seeded SuperAdmin: arun")
		}
	}

	// Seed Admin (Manager)
	var adminCount int
	err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE role = ?", models.RoleAdmin).Scan(&adminCount)
	if adminCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("manager123"), bcrypt.DefaultCost)
		_, err = DB.Exec("INSERT INTO users (username, password, role, email) VALUES (?, ?, ?, ?)",
			"manager", string(hashedPassword), models.RoleAdmin, "manager@example.com")
		if err != nil {
			log.Println("Error seeding Admin:", err)
		} else {
			fmt.Println("Seeded Admin: manager / manager123")
		}
	}

	// Seed SPOC for testing
	var spocCount int
	err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = 'spoc1'").Scan(&spocCount)
	if spocCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("spoc123"), bcrypt.DefaultCost)
		res, err := DB.Exec("INSERT INTO users (username, password, role, email) VALUES (?, ?, ?, ?)",
			"spoc1", string(hashedPassword), models.RoleSPOC, "spoc1@example.com")
		if err != nil {
			log.Println("Error seeding SPOC:", err)
		} else {
			spocID, _ := res.LastInsertId()
			fmt.Println("Seeded SPOC: spoc1 / spoc123")

			// Assign to first parameter if exists
			_, err = DB.Exec("UPDATE parameters SET assigned_spoc_id = ? WHERE id = (SELECT min(id) FROM parameters)", spocID)
			if err == nil {
				fmt.Println("Assigned SPOC to first parameter")
			}
		}
	}

	// Seed Student for testing
	// ID: 22UCS001 (Matches sample CSV)
	var studUserCount int
	err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = '22UCS001'").Scan(&studUserCount)
	if studUserCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("student123"), bcrypt.DefaultCost)
		_, err := DB.Exec("INSERT INTO users (username, password, role, email) VALUES (?, ?, ?, ?)",
			"22UCS001", string(hashedPassword), models.RoleStudent, "student1@rathinam.in")
		if err == nil {
			fmt.Println("Seeded Student User: 22UCS001 / student123")
		}
	}

	// Ensure the Student Record exists (it might have been created by CSV upload, but if we restart with clean DB, we need it)
	// Actually schema migration doesn't drop tables, so data persists.
	// But good to ensure.
	var studID int
	err = DB.QueryRow("SELECT id FROM students WHERE reg_no = '22UCS001'").Scan(&studID)
	if err == sql.ErrNoRows {
		_, err = DB.Exec("INSERT INTO students (reg_no, name, email) VALUES (?, ?, ?)", "22UCS001", "Student One", "student1@rathinam.in")
		fmt.Println("Seeded Student Record: 22UCS001")
	}
}
