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

	// 1. Check SPOC User
	var spocID int
	err = db.QueryRow("SELECT id FROM users WHERE username = 'spoc1'").Scan(&spocID)
	if err != nil {
		log.Printf("Error finding spoc1: %v\n", err)
		return
	}
	fmt.Printf("SPOC1 ID: %d\n", spocID)

	// 2. Check Parameter Count
	var paramCount int
	db.QueryRow("SELECT COUNT(*) FROM parameters").Scan(&paramCount)
	fmt.Printf("Total Parameters: %d\n", paramCount)

	// 3. Check Mappings
	rows, err := db.Query("SELECT parameter_id, spoc_id FROM parameter_spocs WHERE spoc_id = $1", spocID)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	mappedCount := 0
	fmt.Println("Mappings for SPOC1:")
	for rows.Next() {
		var pID, sID int
		rows.Scan(&pID, &sID)
		fmt.Printf(" - Parameter ID: %d assigned to SPOC ID: %d\n", pID, sID)
		mappedCount++
	}

	if mappedCount == 0 {
		fmt.Println("WARNING: No parameters assigned to spoc1!")
	} else {
		fmt.Println("Verification Successful: SPOC has assigned parameters.")
	}
}
