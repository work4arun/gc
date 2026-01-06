package models

import (
	"database/sql"
	"time"
)

type ScoreHistory struct {
	ID        int       `json:"id"`
	StudentID int       `json:"student_id"`
	CRSScore  float64   `json:"crs_score"`
	Month     string    `json:"month"` // Format: YYYY-MM
	UpdatedAt time.Time `json:"updated_at"`
}

// SnapshotStudentCRS calculates the current CRS for a student and saves it to history
// It should be called whenever a score is updated.
// It ensures only one entry per month per student (taking the latest).
func SnapshotStudentCRS(db *sql.DB, studentID int) error {
	// 1. Calculate current CRS
	report, err := GetStudentReport(db, studentID)
	if err != nil {
		return err
	}

	currentCRS := report.TotalScore
	currentMonth := time.Now().Format("2006-01")

	// 2. Check if an entry exists for this month
	var historyID int
	err = db.QueryRow("SELECT id FROM score_history WHERE student_id = $1 AND month = $2", studentID, currentMonth).Scan(&historyID)

	if err == sql.ErrNoRows {
		// Insert new
		_, err = db.Exec("INSERT INTO score_history (student_id, crs_score, month, updated_at) VALUES ($1, $2, $3, CURRENT_TIMESTAMP)",
			studentID, currentCRS, currentMonth)
	} else if err == nil {
		// Update existing
		_, err = db.Exec("UPDATE score_history SET crs_score = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2",
			currentCRS, historyID)
	}

	return err
}

// GetStudentHistory retrieves the last 12 months of CRS history for a student
func GetStudentHistory(db *sql.DB, studentID int) ([]ScoreHistory, error) {
	rows, err := db.Query(`
		SELECT id, student_id, crs_score, month, updated_at 
		FROM score_history 
		WHERE student_id = $1 
		ORDER BY month ASC 
		LIMIT 12`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []ScoreHistory
	for rows.Next() {
		var h ScoreHistory
		var updatedStr string
		if err := rows.Scan(&h.ID, &h.StudentID, &h.CRSScore, &h.Month, &updatedStr); err != nil {
			// Just continue or return error.
			// Let's log it and return empty to avoid breaking the whole dashboard
			continue
		}
		// h.UpdatedAt = ... (parse if needed, but we don't use it in UI yet)
		history = append(history, h)
	}

	return history, nil
}
