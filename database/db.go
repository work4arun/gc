package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./sgc.db")
	if err != nil {
		log.Fatal(err)
	}

	createTables()
}

func createTables() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		role TEXT NOT NULL,
		email TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		action TEXT NOT NULL,
		details TEXT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES users(id)
	);

    CREATE TABLE IF NOT EXISTS parameters (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        description TEXT,
        weightage INTEGER NOT NULL,
        parent_id INTEGER, -- NULL for main parameters
        assigned_spoc_id INTEGER,
        form_type TEXT DEFAULT 'csv',
        options TEXT, -- JSON string for dynamic options
        FOREIGN KEY(assigned_spoc_id) REFERENCES users(id)
    );

    CREATE TABLE IF NOT EXISTS parameter_spocs (
        parameter_id INTEGER,
        spoc_id INTEGER,
        PRIMARY KEY (parameter_id, spoc_id),
        FOREIGN KEY(parameter_id) REFERENCES parameters(id) ON DELETE CASCADE,
        FOREIGN KEY(spoc_id) REFERENCES users(id) ON DELETE CASCADE
    );

    CREATE TABLE IF NOT EXISTS students (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        reg_no TEXT UNIQUE NOT NULL,
        name TEXT NOT NULL,
        email TEXT UNIQUE,
        batch TEXT,
        department TEXT
    );

    CREATE TABLE IF NOT EXISTS scores (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        student_id INTEGER NOT NULL,
        parameter_id INTEGER NOT NULL,
        score REAL NOT NULL,
        max_score REAL NOT NULL,
        evidence TEXT, -- JSON or Text for proofs
        updated_by INTEGER,
        updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY(student_id) REFERENCES students(id),
        FOREIGN KEY(parameter_id) REFERENCES parameters(id),
        FOREIGN KEY(updated_by) REFERENCES users(id)
    );
	`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal("Error creating tables:", err)
	}
}
