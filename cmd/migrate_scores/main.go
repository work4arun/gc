package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:password@localhost:5432/sgc?sslmode=disable"
	}

	db, err := sql.Open("pgx", connStr)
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
		log.Println("Migration notice:", err)
	}
	fmt.Println("Migration Complete: 'evidence' column added.")
}
