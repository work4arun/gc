package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// Connect to DB
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://localhost:5432/sgc?sslmode=disable"
	}
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 1. Get SPOC ID
	var spocID int
	err = db.QueryRow("SELECT id FROM users WHERE username = 'spoc1'").Scan(&spocID)
	if err != nil {
		log.Printf("Error finding spoc1: %v\n", err)
		return
	}

	// 2. Get First Parameter ID
	var pID int
	err = db.QueryRow("SELECT min(id) FROM parameters").Scan(&pID)
	if err != nil {
		log.Printf("Error finding parameter: %v\n", err)
		return
	}

	// 3. Insert Mapping
	_, err = db.Exec("INSERT INTO parameter_spocs (parameter_id, spoc_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", pID, spocID)
	if err != nil {
		log.Fatal("Error inserting mapping:", err)
	}

	fmt.Printf("Successfully mapped Parameter %d to SPOC %d\n", pID, spocID)
}
