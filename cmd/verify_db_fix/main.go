package main

import (
	"log"
	"os"

	"github.com/rathinam/sgc/database"
	"github.com/rathinam/sgc/models"
)

func main() {
	// Initialize DB
	log.Println("Initializing Database Connection...")
	// Assuming local dev setup or environment variables are set correctly as per database/db.go logic
	// We might need to manually set DATABASE_URL if it's not set in the environment this script runs in.
	// However, database/db.go has a default fallback.
	// "postgres://localhost:5432/sgc?sslmode=disable"
	os.Setenv("DATABASE_URL", "postgres://localhost:5432/sgc?sslmode=disable")
	database.InitDB()

	// Test case 1: GetParametersBySPOC
	log.Println("Testing GetParametersBySPOC with dummy ID 1...")
	_, err := models.GetParametersBySPOC(database.DB, 1)
	if err != nil {
		log.Printf("FAIL: GetParametersBySPOC returned error: %v\n", err)
		// We only care about SQL syntax errors here. If it says "no rows" or similar, that's fine.
		// But scanning errors might occur if no rows.
	} else {
		log.Println("PASS: GetParametersBySPOC executed without error.")
	}

	// Test case 2: GetStudentReport
	log.Println("Testing GetStudentReport with dummy ID 1...")
	_, err = models.GetStudentReport(database.DB, 1)
	if err != nil {
		log.Printf("FAIL: GetStudentReport returned error: %v\n", err)
	} else {
		log.Println("PASS: GetStudentReport executed without error.")
	}
}
