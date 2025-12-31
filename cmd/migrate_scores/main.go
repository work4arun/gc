package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./sgc.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Check if column exists
	var evidence string
	err = db.QueryRow("SELECT evidence FROM scores LIMIT 1").Scan(&evidence)
	if err == nil {
		fmt.Println("Column 'evidence' already exists.")
		return
	}

	fmt.Println("Adding 'evidence' column to 'scores' table...")
	_, err = db.Exec("ALTER TABLE scores ADD COLUMN evidence TEXT;")
	if err != nil {
		// Ignore duplicates if race condition, but log error
		if err.Error() != "duplicate column name: evidence" {
			log.Fatal(err)
		}
	}
	fmt.Println("Migration Complete: 'evidence' column added.")
}
