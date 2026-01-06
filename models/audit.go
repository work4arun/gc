package models

import (
	"database/sql"
	"time"
)

type AuditLog struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"` // Joined field
	Action    string    `json:"action"`
	Details   string    `json:"details"`
	Timestamp time.Time `json:"timestamp"`
}

// CreateAuditLog adds a new log entry
func CreateAuditLog(db *sql.DB, userID int, action, details string) error {
	// If userID is 0 (e.g. failed login with unknown user), we might store NULL or 0?
	// Schema allows nullable user_id.
	var uid interface{}
	if userID != 0 {
		uid = userID
	}

	_, err := db.Exec("INSERT INTO audit_logs (user_id, action, details) VALUES ($1, $2, $3)",
		uid, action, details)
	return err
}

// GetAllAuditLogs retrieves all logs ordered by time desc
func GetAllAuditLogs(db *sql.DB) ([]AuditLog, error) {
	rows, err := db.Query(`
        SELECT a.id, a.user_id, u.username, a.action, a.details, a.timestamp 
        FROM audit_logs a
        LEFT JOIN users u ON a.user_id = u.id
        ORDER BY a.timestamp DESC
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		var uid sql.NullInt64
		var uname sql.NullString

		if err := rows.Scan(&l.ID, &uid, &uname, &l.Action, &l.Details, &l.Timestamp); err != nil {
			continue
		}

		if uid.Valid {
			l.UserID = int(uid.Int64)
		}
		if uname.Valid {
			l.Username = uname.String
		} else {
			l.Username = "System/Unknown"
		}

		logs = append(logs, l)
	}
	return logs, nil
}
