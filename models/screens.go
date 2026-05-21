package models

import "itips-go-demo/database"

type Screen struct {
	ID         int    `json:"id"`
	ScreenType string `json:"screen_type"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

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
		if err := rows.Scan(&id, &screenType); err != nil {
			return nil, err
		}

		screen := &Screen{ID: id, ScreenType: screenType}
		screens = append(screens, *screen)
	}

	return screens, nil
}
