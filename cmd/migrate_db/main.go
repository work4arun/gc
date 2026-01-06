package main

import (
	"fmt"

	"github.com/rathinam/sgc/database"
)

func main() {
	database.InitDB()

	// Check if column exists, if not add it
	// SQLite doesn't have "IF NOT EXISTS" for ADD COLUMN easily like MySQL,
	// so we just run it and ignore error if it says duplicate column, or check PRAGMA table_info.

	// Simple way: Run it.
	_, err := database.DB.Exec("ALTER TABLE parameters ADD COLUMN form_type TEXT DEFAULT 'csv'")
	if err != nil {
		fmt.Printf("Migration notice: %v (This is fine if column already exists)\n", err)
	} else {
		fmt.Println("Successfully added 'form_type' column to parameters table.")
	}
}
