package models

import (
	"database/sql"
	"math"
)

type StudentReport struct {
	Student    Student
	Scores     []ScoreDetail
	TotalScore float64
	StarRating int
}

type Student struct {
	ID    int
	RegNo string
	Name  string
	Email string
}

type ScoreDetail struct {
	ParameterName string
	Weightage     int
	Score         float64
	MaxScore      float64
	Contribution  float64 // (Score/Max)*Weightage
	Stars         int     // 1-5 rating based on Score/Max
}

func GetStudentReport(db *sql.DB, studentID int) (*StudentReport, error) {
	// Get Student Details
	var s Student
	err := db.QueryRow("SELECT id, reg_no, name, email FROM students WHERE id = $1", studentID).Scan(&s.ID, &s.RegNo, &s.Name, &s.Email)
	if err != nil {
		return nil, err
	}

	// Get Scores joined with Parameters
	rows, err := db.Query(`
        SELECT p.name, p.weightage, s.score, s.max_score
        FROM scores s
        JOIN parameters p ON s.parameter_id = p.id
        WHERE s.student_id = $1
    `, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []ScoreDetail
	var totalCRS float64

	for rows.Next() {
		var d ScoreDetail
		if err := rows.Scan(&d.ParameterName, &d.Weightage, &d.Score, &d.MaxScore); err != nil {
			continue
		}

		// Calculate Contribution
		if d.MaxScore > 0 {
			ratio := d.Score / d.MaxScore
			d.Contribution = ratio * float64(d.Weightage)
			d.Contribution = math.Round(d.Contribution*100) / 100 // Round for display

			// Calculate Stars (Simple 5-bucket)
			if ratio >= 0.85 {
				d.Stars = 5
			} else if ratio >= 0.70 {
				d.Stars = 4
			} else if ratio >= 0.55 {
				d.Stars = 3
			} else if ratio >= 0.40 {
				d.Stars = 2
			} else {
				d.Stars = 1
			}
		}
		totalCRS += d.Contribution
		details = append(details, d)
	}

	// Calculate Star Rating
	starRating := 1
	if totalCRS >= 85 {
		starRating = 5
	} else if totalCRS >= 70 {
		starRating = 4
	} else if totalCRS >= 55 {
		starRating = 3
	} else if totalCRS >= 40 {
		starRating = 2
	}

	return &StudentReport{
		Student:    s,
		Scores:     details,
		TotalScore: math.Round(totalCRS*100) / 100, // Round to 2 decimal places
		StarRating: starRating,
	}, nil
}
