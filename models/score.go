package models

import (
	"database/sql"
	"time"
)

type Score struct {
	ID          int       `json:"id"`
	StudentID   int       `json:"student_id"`
	ParameterID int       `json:"parameter_id"`
	Score       float64   `json:"score"`
	MaxScore    float64   `json:"max_score"`
	Evidence    string    `json:"evidence"`
	UpdatedBy   int       `json:"updated_by"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UpsertScore inserts or updates a score
func UpsertScore(db *sql.DB, score Score) error {
	// Check if score exists
	var exists int
	err := db.QueryRow("SELECT id FROM scores WHERE student_id = $1 AND parameter_id = $2", score.StudentID, score.ParameterID).Scan(&exists)
	if err == sql.ErrNoRows {
		_, err = db.Exec("INSERT INTO scores (student_id, parameter_id, score, max_score, evidence, updated_by) VALUES ($1, $2, $3, $4, $5, $6)",
			score.StudentID, score.ParameterID, score.Score, score.MaxScore, score.Evidence, score.UpdatedBy)
	} else if err == nil {
		_, err = db.Exec("UPDATE scores SET score = $1, max_score = $2, evidence = $3, updated_by = $4, updated_at = CURRENT_TIMESTAMP WHERE id = $5",
			score.Score, score.MaxScore, score.Evidence, score.UpdatedBy, exists)
	}
	return err
}

// GetStudentByRegNo retrieves a student ID by RegNo
func GetStudentByRegNo(db *sql.DB, regNo string) (int, error) {
	var id int
	err := db.QueryRow("SELECT id FROM students WHERE reg_no = $1", regNo).Scan(&id)
	return id, err
}

// CreateStudent creates a new student if not exists
func CreateStudent(db *sql.DB, regNo, name, email string) (int, error) {
	var id int
	err := db.QueryRow("INSERT INTO students (reg_no, name, email) VALUES ($1, $2, $3) RETURNING id", regNo, name, email).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// GetStudentDetails retrieves student info
func GetStudentDetails(db *sql.DB, regNo string) (Student, error) {
	var s Student
	err := db.QueryRow("SELECT id, reg_no, name, email FROM students WHERE reg_no = $1", regNo).Scan(&s.ID, &s.RegNo, &s.Name, &s.Email)
	return s, err
}
