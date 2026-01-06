package models

import (
	"database/sql"
)

// GetParametersBySPOC retrieves parameters assigned to a specific SPOC
// For simplification, we assume if a main param is assigned, they can edit all subs?
// OR if a sub param is assigned, they see it.
// Let's implement: Return all params where assigned_spoc_id = userID OR parent's assigned_spoc_id = userID (if we inherit)
// For V1: Strict assignment.
// GetParametersBySPOC retrieves parameters assigned to a specific SPOC
func GetParametersBySPOC(db *sql.DB, spocID int) ([]Parameter, error) {
	// Join with parameter_spocs table
	query := `
		SELECT p.id, p.name, p.description, p.weightage, p.parent_id, p.form_type, p.options
		FROM parameters p
		JOIN parameter_spocs ps ON p.id = ps.parameter_id
		WHERE ps.spoc_id = $1
	`
	rows, err := db.Query(query, spocID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var params []Parameter
	for rows.Next() {
		var p Parameter
		var formType, options sql.NullString
		// Scan matches query order
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Weightage, &p.ParentID, &formType, &options)
		if err != nil {
			continue
		}
		if formType.Valid {
			p.FormType = formType.String
		} else {
			p.FormType = "csv"
		}
		if options.Valid {
			p.Options = options.String
		}
		// We don't necessarily need to fetch SPOCIDs for the SPOC view, but we could.
		params = append(params, p)
	}
	return params, nil
}
