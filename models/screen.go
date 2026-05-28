package models

import (
	"fmt"

	"itips-go-demo/database"
)

// Screen represents a screen entity in the database.
type Screen struct {
	ID         int    `json:"id"`
	ScreenType string `json:"screen_type"`
	CreatedAt  string `json:"created_at"`
}

// GetAllScreens retrieves all screens from the database.
// It returns an empty slice (not nil) when no rows are found.
func (s *Screen) GetAll() ([]Screen, error) {
	screens := []Screen{}
	connection := database.GetDbConnection()

	rows, err := connection.Query("SELECT id, screen_type, created_at FROM screens")
	if err != nil {
		return nil, fmt.Errorf("GetAllScreens: query failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var screen Screen
		if err := rows.Scan(&screen.ID, &screen.ScreenType, &screen.CreatedAt); err != nil {
			return nil, fmt.Errorf("GetAllScreens: scan failed: %w", err)
		}
		screens = append(screens, screen)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetAllScreens: row iteration error: %w", err)
	}

	return screens, nil
}

// GetScreenByID retrieves a screen by its ID and populates the receiver.
func (s *Screen) GetByID() error {
	connection := database.GetDbConnection()

	row := connection.QueryRow("SELECT id, screen_type, created_at FROM screens WHERE id = $1", s.ID)

	if err := row.Scan(&s.ID, &s.ScreenType, &s.CreatedAt); err != nil {
		return fmt.Errorf("GetScreenByID: scan failed for id %d: %w", s.ID, err)
	}

	return nil
}

// CreateScreen inserts a new screen into the database and populates the
// receiver's ID with the value assigned by the database.
func (s *Screen) Create() error {
	connection := database.GetDbConnection()

	err := connection.QueryRow(
		"INSERT INTO screens (screen_type) VALUES ($1) RETURNING id",
		s.ScreenType,
	).Scan(&s.ID)
	if err != nil {
		return fmt.Errorf("CreateScreen: failed to insert screen: %w", err)
	}

	return nil
}

// DeleteScreen removes a screen from the database by its ID.
func (s *Screen) Delete() error {
	connection := database.GetDbConnection()

	if _, err := connection.Exec("DELETE FROM screens WHERE id = $1", s.ID); err != nil {
		return fmt.Errorf("DeleteScreen: failed to delete screen with id %d: %w", s.ID, err)
	}

	return nil
}
