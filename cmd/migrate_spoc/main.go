package main

import (
	"fmt"
	"log"

	"github.com/rathinam/sgc/database"
)

func main() {
	database.InitDB()

	// 1. Create parameter_spocs table
	query := `
    CREATE TABLE IF NOT EXISTS parameter_spocs (
        parameter_id INTEGER,
        spoc_id INTEGER,
        PRIMARY KEY (parameter_id, spoc_id),
        FOREIGN KEY(parameter_id) REFERENCES parameters(id) ON DELETE CASCADE,
        FOREIGN KEY(spoc_id) REFERENCES users(id) ON DELETE CASCADE
    );
	`
	_, err := database.DB.Exec(query)
	if err != nil {
		log.Fatalf("Error creating parameter_spocs table: %v", err)
	}
	fmt.Println("[+] Created parameter_spocs table")

	// 2. Add options column to parameters (if not exists)
	_, err = database.DB.Exec("ALTER TABLE parameters ADD COLUMN options TEXT")
	if err != nil {
		fmt.Printf("[!] Options column migration notice: %v (likely already exists)\n", err)
	} else {
		fmt.Println("[+] Added options column to parameters")
	}

	// 3. Migrate existing SPOC data
	rows, err := database.DB.Query("SELECT id, assigned_spoc_id FROM parameters WHERE assigned_spoc_id IS NOT NULL")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var paramID, spocID int
		if err := rows.Scan(&paramID, &spocID); err != nil {
			log.Println("Error scanning:", err)
			continue
		}

		// Insert into new table
		_, err := database.DB.Exec("INSERT INTO parameter_spocs (parameter_id, spoc_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", paramID, spocID)
		if err != nil {
			log.Printf("Error migrating Param %d -> SPOC %d: %v", paramID, spocID, err)
		} else {
			count++
		}
	}
	fmt.Printf("[+] Migrated %d existing SPOC assignments.\n", count)
}
