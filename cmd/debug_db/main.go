package main

import (
	"fmt"
	"log"

	"github.com/rathinam/sgc/database"
)

func main() {
	// Initialize (this will create tables if missing)
	database.InitDB()

	database.SeedSuperAdmin()

	rows, err := database.DB.Query("SELECT id, username, password, role FROM users")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("--- USERS IN DB ---")
	for rows.Next() {
		var id int
		var user, pass, role string
		rows.Scan(&id, &user, &pass, &role)
		fmt.Printf("ID: %d | User: %s | Role: %s | Hash: %s...\n", id, user, role, pass[:10])
	}
	fmt.Println("-------------------")
}
