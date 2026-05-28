package models

import (
	"fmt"

	"itips-go-demo/database"
)

// Module represents a module in the system with its associated screen relationship.
type Module struct {
	ID         int    `json:"id"`
	ModuleName string `json:"module_name"`
	Label      string `json:"label"`
	ScreenID   int    `json:"screen_id"`
}

// Create inserts a new module record into the database.
// Returns an error if required fields (ModuleName, Label, ScreenID) are missing
// or if the insert fails.
func (m *Module) Create() error {
	if m.ModuleName == "" || m.Label == "" || m.ScreenID == 0 {
		return fmt.Errorf("module requires non-empty ModuleName, Label, and a non-zero ScreenID")
	}

	conn := database.GetDbConnection()
	_, err := conn.Exec(
		"INSERT INTO modules (module_name, label, screen_id) VALUES ($1, $2, $3)",
		m.ModuleName, m.Label, m.ScreenID,
	)
	return err
}

// GetByID populates the Module fields from the database record matching m.ID.
// Returns an error if m.ID is invalid or no matching record is found.
func (m *Module) GetByID() error {
	if m.ID <= 0 {
		return fmt.Errorf("invalid module ID: %d", m.ID)
	}

	conn := database.GetDbConnection()
	row := conn.QueryRow("SELECT id, module_name, label, screen_id FROM modules WHERE id = $1", m.ID)
	if err := row.Scan(&m.ID, &m.ModuleName, &m.Label, &m.ScreenID); err != nil {
		return fmt.Errorf("module with id %d not found", m.ID)
	}

	return nil
}

// GetAll retrieves all module records from the database.
// Returns a slice of Module values and any error encountered.
func (m *Module) GetAll() ([]Module, error) {
	conn := database.GetDbConnection()

	rows, err := conn.Query("SELECT id, module_name, label, screen_id FROM modules")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var modules []Module
	for rows.Next() {
		var mod Module
		if err := rows.Scan(&mod.ID, &mod.ModuleName, &mod.Label, &mod.ScreenID); err != nil {
			return nil, err
		}
		modules = append(modules, mod)
	}

	return modules, nil
}

// Delete removes the module record matching m.ID from the database.
// Returns an error if the delete operation fails.
func (m *Module) Delete() error {
	conn := database.GetDbConnection()

	_, err := conn.Exec("DELETE FROM modules WHERE id = $1", m.ID)
	return err
}
