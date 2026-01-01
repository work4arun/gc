package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

func InitDB() {
	var err error
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		// Default local connection string for development
		// On macOS/Homebrew, the default user is the system user with no password.
		// Leaving user/pass empty allows the driver to default to OS user.
		connStr = "postgres://localhost:5432/sgc?sslmode=disable"
	}

	DB, err = sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}

	// Ping to ensure connection is valid
	if err = DB.Ping(); err != nil {
		log.Fatal("Could not connect to database: ", err)
	}

	createTables()
}

func createTables() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		role TEXT NOT NULL,
		email TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS audit_logs (
		id SERIAL PRIMARY KEY,
		user_id INTEGER,
		action TEXT NOT NULL,
		details TEXT,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES users(id)
	);

    CREATE TABLE IF NOT EXISTS parameters (
        id SERIAL PRIMARY KEY,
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
        id SERIAL PRIMARY KEY,
        reg_no TEXT UNIQUE NOT NULL,
        name TEXT NOT NULL,
        email TEXT UNIQUE,
        batch TEXT,
        department TEXT
    );

    CREATE TABLE IF NOT EXISTS scores (
        id SERIAL PRIMARY KEY,
        student_id INTEGER NOT NULL,
        parameter_id INTEGER NOT NULL,
        score DOUBLE PRECISION NOT NULL,
        max_score DOUBLE PRECISION NOT NULL,
        evidence TEXT, -- JSON or Text for proofs
        updated_by INTEGER,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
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
