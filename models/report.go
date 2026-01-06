package models

import (
	"database/sql"
	"math"
	"sort"
)

type StudentReport struct {
	Student        Student
	MainParameters []MainParameterDetail
	TotalScore     float64
	StarRating     int
	History        []ScoreHistory
}

type MainParameterDetail struct {
	ID              int
	Name            string
	Weightage       int     // Expected Weight based on definition
	Contribution    float64 // Sum of sub-param contributions
	MaxContribution float64 // Sum of sub-param MAX contributions (usually equal to weight, but calculated for accuracy)
	Percentage      float64 // (Contribution / MaxContribution) * 100
	DisplayScore    string  // Formatted score
	Stars           int
	SubParameters   []ScoreDetail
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

	// Get Scores joined with Parameters and Parent Parameters
	query := `
        SELECT 
            p.id, p.name, p.weightage, p.parent_id,
            parent.name, parent.weightage,
            s.score, s.max_score
        FROM scores s
        JOIN parameters p ON s.parameter_id = p.id
        LEFT JOIN parameters parent ON p.parent_id = parent.id
        WHERE s.student_id = $1
    `
	rows, err := db.Query(query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Aggregation Map
	// Key: Main Parameter ID
	mainParamMap := make(map[int]*MainParameterDetail)

	// Temporary map to hold running totals for calculation
	type runningTotals struct {
		WeightedScoreSum float64 // Sum of (Score/Max * SubWeight)
		WeightSum        float64 // Sum of SubWeight
	}
	totalsMap := make(map[int]*runningTotals)

	var totalCRS float64

	for rows.Next() {
		var pID int
		var pName string
		var pWeightage int
		var pParentID sql.NullInt64
		var parentName sql.NullString
		var parentWeightage sql.NullInt64
		var score, maxScore float64

		if err := rows.Scan(&pID, &pName, &pWeightage, &pParentID, &parentName, &parentWeightage, &score, &maxScore); err != nil {
			continue
		}

		// Determine Main Parameter
		var mainID int
		var mainName string
		var mainWeight int

		if pParentID.Valid {
			mainID = int(pParentID.Int64)
			if parentName.Valid {
				mainName = parentName.String
			} else {
				mainName = "Unknown Parent"
			}
			if parentWeightage.Valid {
				mainWeight = int(parentWeightage.Int64)
			}
		} else {
			mainID = pID
			mainName = pName
			mainWeight = pWeightage
		}

		// Calculate Child Performance (Ratio)
		var ratio float64
		var stars int
		if maxScore > 0 {
			ratio = score / maxScore

			// Stars for this specific sub-parameter
			if ratio >= 0.85 {
				stars = 5
			} else if ratio >= 0.70 {
				stars = 4
			} else if ratio >= 0.55 {
				stars = 3
			} else if ratio >= 0.40 {
				stars = 2
			} else {
				stars = 1
			}
		}

		// Sub Parameter Detail
		subDetail := ScoreDetail{
			ParameterName: pName,
			Weightage:     pWeightage,
			Score:         score,
			MaxScore:      maxScore,
			Contribution:  0, // Not used for display in sub-list
			Stars:         stars,
		}

		// Init map entry if not exists
		if _, exists := mainParamMap[mainID]; !exists {
			mainParamMap[mainID] = &MainParameterDetail{
				ID:            mainID,
				Name:          mainName,
				Weightage:     mainWeight,
				SubParameters: []ScoreDetail{},
			}
			totalsMap[mainID] = &runningTotals{}
		}

		// Aggregate
		mp := mainParamMap[mainID]
		mp.SubParameters = append(mp.SubParameters, subDetail)

		stats := totalsMap[mainID]
		if maxScore > 0 {
			stats.WeightedScoreSum += ratio * float64(pWeightage)
			stats.WeightSum += float64(pWeightage)
		}
	}

	// Finalize Main Parameters
	var mainParameters []MainParameterDetail
	for id, mp := range mainParamMap {
		stats := totalsMap[id]

		var contribution float64
		if stats.WeightSum > 0 {
			// Weighted Average Efficiency (0.0 to 1.0)
			efficiency := stats.WeightedScoreSum / stats.WeightSum

			// Apply to Main Parameter Global Weightage
			contribution = efficiency * float64(mp.Weightage)
		}

		mp.Contribution = math.Round(contribution*100) / 100
		mp.MaxContribution = float64(mp.Weightage) // Max contribution is the Main Weight itself

		if mp.MaxContribution > 0 {
			mp.Percentage = (mp.Contribution / mp.MaxContribution) * 100
		}

		// Main Stars
		if mp.Percentage >= 85 {
			mp.Stars = 5
		} else if mp.Percentage >= 70 {
			mp.Stars = 4
		} else if mp.Percentage >= 55 {
			mp.Stars = 3
		} else if mp.Percentage >= 40 {
			mp.Stars = 2
		} else {
			mp.Stars = 1
		}

		totalCRS += mp.Contribution
		mainParameters = append(mainParameters, *mp)
	}

	// Sort MainParameters by ID for consistent display
	sort.Slice(mainParameters, func(i, j int) bool {
		return mainParameters[i].ID < mainParameters[j].ID
	})

	// Calculate Star Rating for Total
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

	// Fetch History
	history, _ := GetStudentHistory(db, studentID) // Ignore error, simple fallback to empty

	return &StudentReport{
		Student:        s,
		MainParameters: mainParameters,
		TotalScore:     math.Round(totalCRS*100) / 100,
		StarRating:     starRating,
		History:        history,
	}, nil
}
