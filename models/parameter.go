package models

import (
	"database/sql"
)

type Parameter struct {
	ID            int         `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description"`
	Weightage     int         `json:"weightage"`
	ParentID      *int        `json:"parent_id"` // Nullable for top-level
	FormType      string      `json:"form_type"` // Legacy: 'csv' or 'manual' defaults
	Options       string      `json:"options"`   // JSON string
	SPOCIDs       []int       `json:"spoc_ids"`  // List of assigned SPOC IDs
	SubParameters []Parameter `json:"sub_parameters,omitempty"`
}

// CreateParameter adds a new parameter
func CreateParameter(db *sql.DB, param Parameter) error {
	res, err := db.Exec("INSERT INTO parameters (name, description, weightage, parent_id, form_type, options) VALUES (?, ?, ?, ?, ?, ?)",
		param.Name, param.Description, param.Weightage, param.ParentID, param.FormType, param.Options)
	if err != nil {
		return err
	}

	pID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	// Insert SPOC mappings
	if len(param.SPOCIDs) > 0 {
		for _, spocID := range param.SPOCIDs {
			_, err := db.Exec("INSERT INTO parameter_spocs (parameter_id, spoc_id) VALUES (?, ?)", pID, spocID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// GetParameters retrieves all parameters hierarchically
func GetAllParameters(db *sql.DB) ([]Parameter, error) {
	// 1. Fetch Parameters
	rows, err := db.Query("SELECT id, name, description, weightage, parent_id, form_type, options FROM parameters")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allParams []Parameter
	for rows.Next() {
		var p Parameter
		var formType, options sql.NullString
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
		p.SPOCIDs = []int{} // Initialize
		allParams = append(allParams, p)
	}
	rows.Close()

	// 2. Fetch SPOC mappings
	spocRows, err := db.Query("SELECT parameter_id, spoc_id FROM parameter_spocs")
	if err == nil {
		defer spocRows.Close()
		spocMap := make(map[int][]int)
		for spocRows.Next() {
			var pID, sID int
			spocRows.Scan(&pID, &sID)
			spocMap[pID] = append(spocMap[pID], sID)
		}
		// Attach to params
		for i := range allParams {
			if ids, ok := spocMap[allParams[i].ID]; ok {
				allParams[i].SPOCIDs = ids
			}
		}
	}

	// Build hierarchy
	return buildHierarchy(allParams), nil
}

func buildHierarchy(params []Parameter) []Parameter {
	var rootParams []Parameter
	paramMap := make(map[int]*Parameter)

	// First pass: map inputs
	for i := range params {
		paramMap[params[i].ID] = &params[i]
	}

	// Second pass: attach children
	for i := range params {
		if params[i].ParentID == nil {
			// It's a root param
		} else {
			parent, exists := paramMap[*params[i].ParentID]
			if exists {
				parent.SubParameters = append(parent.SubParameters, params[i])
			}
		}
	}

	// Collect roots from map
	for _, p := range paramMap {
		if p.ParentID == nil {
			rootParams = append(rootParams, *p)
		}
	}
	return rootParams
}

// DeleteParameter deletes a parameter and its children
func DeleteParameter(db *sql.DB, id int) error {
	// Deleting parent cascade deletes sub-parameters? Assuming manual delete for safety.
	// But first, delete mappings not handled by foreign key if using old SQLite?
	// Our schema uses ON DELETE CASCADE for mappings, but we need to delete the parameters ourselves.

	// Delete children first
	_, err := db.Exec("DELETE FROM parameters WHERE parent_id = ?", id)
	if err != nil {
		return err
	}
	// Delete self
	_, err = db.Exec("DELETE FROM parameters WHERE id = ?", id)
	return err
}

// UpdateParameter updates a parameter
func UpdateParameter(db *sql.DB, param Parameter) error {
	_, err := db.Exec("UPDATE parameters SET name=?, description=?, weightage=?, form_type=?, options=? WHERE id=?",
		param.Name, param.Description, param.Weightage, param.FormType, param.Options, param.ID)
	if err != nil {
		return err
	}

	// Update Mappings: Delete all, Re-insert
	_, err = db.Exec("DELETE FROM parameter_spocs WHERE parameter_id = ?", param.ID)
	if err != nil {
		return err
	}

	if len(param.SPOCIDs) > 0 {
		for _, spocID := range param.SPOCIDs {
			_, err := db.Exec("INSERT INTO parameter_spocs (parameter_id, spoc_id) VALUES (?, ?)", param.ID, spocID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
