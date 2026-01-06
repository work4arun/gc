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
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE role = $1", models.RoleSuperAdmin).Scan(&count)
	if err != nil {
		log.Println("Error checking super admin:", err)
		return
	}

	if count == 0 {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("@@M07ece007"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal("Error hashing password:", err)
		}

		_, err = DB.Exec("INSERT INTO users (username, password, role, email) VALUES ($1, $2, $3, $4)",
			"admin", string(hashedPassword), models.RoleSuperAdmin, "admin@example.com")
		if err != nil {
			log.Fatal("Error seeding super admin:", err)
		}
		fmt.Println("Seeded default Super Admin: admin / @@M07ece007")
	} else {
		// FORCE RESET PASSWORD for debugging (or just ensure it matches)
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("@@M07ece007"), bcrypt.DefaultCost)
		_, err := DB.Exec("UPDATE users SET password = $1 WHERE role = $2 AND username = 'admin'", string(hashedPassword), models.RoleSuperAdmin)
		if err != nil {
			log.Println("Error resetting super admin password:", err)
		} else {
			fmt.Println("Reset Super Admin password to: @@M07ece007")
		}
	}

	// Seed Custom Super Admin 'arun'
	var arunCount int
	err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = 'arun'").Scan(&arunCount)
	if arunCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("M07ece007"), bcrypt.DefaultCost)
		_, err = DB.Exec("INSERT INTO users (username, password, role, email) VALUES ($1, $2, $3, $4)",
			"arun", string(hashedPassword), models.RoleSuperAdmin, "arun@example.com")
		if err != nil {
			log.Println("Error seeding SuperAdmin arun:", err)
		} else {
			fmt.Println("Seeded SuperAdmin: arun")
		}
	}

	// Seed Admin (Manager)
	var adminCount int
	err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE role = $1", models.RoleAdmin).Scan(&adminCount)
	if adminCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("manager123"), bcrypt.DefaultCost)
		_, err = DB.Exec("INSERT INTO users (username, password, role, email) VALUES ($1, $2, $3, $4)",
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
		var spocID int
		err := DB.QueryRow("INSERT INTO users (username, password, role, email) VALUES ($1, $2, $3, $4) RETURNING id",
			"spoc1", string(hashedPassword), models.RoleSPOC, "spoc1@example.com").Scan(&spocID)
		if err != nil {
			log.Println("Error seeding SPOC:", err)
		} else {
			fmt.Println("Seeded SPOC: spoc1 / spoc123")

			// Assign to first parameter if exists
			// Assign to first parameter if exists
			var pID int
			err = DB.QueryRow("SELECT min(id) FROM parameters").Scan(&pID)
			if err == nil {
				_, err = DB.Exec("INSERT INTO parameter_spocs (parameter_id, spoc_id) VALUES ($1, $2)", pID, spocID)
				if err == nil {
					fmt.Println("Assigned SPOC to first parameter (Mapping Table)")
				} else {
					log.Println("Error assigning SPOC mapping:", err)
				}
			}
		}
	}

	// Seed Student for testing
	// ID: 22UCS001 (Matches sample CSV)
	var studUserCount int
	err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = '22UCS001'").Scan(&studUserCount)
	if studUserCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("student123"), bcrypt.DefaultCost)
		_, err := DB.Exec("INSERT INTO users (username, password, role, email) VALUES ($1, $2, $3, $4)",
			"22UCS001", string(hashedPassword), models.RoleStudent, "student1@rathinam.in")
		if err == nil {
			fmt.Println("Seeded Student User: 22UCS001 / student123")
		}
	}

	// Ensure the Student Record exists
	var studID int
	err = DB.QueryRow("SELECT id FROM students WHERE reg_no = '22UCS001'").Scan(&studID)
	if err == sql.ErrNoRows {
		_, err = DB.Exec("INSERT INTO students (reg_no, name, email) VALUES ($1, $2, $3)", "22UCS001", "Student One", "student1@rathinam.in")
		if err == nil {
			fmt.Println("Seeded Student Record: 22UCS001")
		}
	}
}
