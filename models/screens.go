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
func (s *Screen) GetAllScreens() ([]Screen, error) {
	var screens = []Screen{}
	connection := database.GetDbConnection()
	rows, err := connection.Query("SELECT * FROM screens;")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var screenType string
		var createdAt string

		if err := rows.Scan(&id, &screenType, &createdAt); err != nil {
			return nil, err
		}

		screen := &Screen{ID: id, ScreenType: screenType, CreatedAt: createdAt}
		screens = append(screens, *screen)
	}

	return screens, nil
}

// GetScreenByID retrieves a screen by its ID and populates the receiver.
func (s *Screen) GetScreenByID() error {
	connection := database.GetDbConnection()

	row := connection.QueryRow("SELECT * FROM screens WHERE id = $1", s.ID)

	err := row.Scan(&s.ID, &s.ScreenType, &s.CreatedAt)
	if err != nil {
		return err
	}

	return nil
}

// CreateScreen inserts a new screen into the database and sets its ID.
func (s *Screen) CreateScreen() error {
	connection := database.GetDbConnection()

	err := connection.QueryRow("INSERT INTO screens (screen_type) VALUES ($1) RETURNING id", s.ScreenType).Scan(&s.ID)
	if err != nil {
		return fmt.Errorf("CreateScreen: failed to insert screen: %w", err)
	}

	return nil
}

// DeleteScreen removes a screen from the database by its ID.
func (s *Screen) DeleteScreen() error {
	connection := database.GetDbConnection()

	_, err := connection.Exec("DELETE FROM screens WHERE id = $1", s.ID)
	if err != nil {
		return err
	}

	return nil
}
