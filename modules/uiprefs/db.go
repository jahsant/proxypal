package uiprefs

type Prefs struct {
	Theme string `json:"theme"`
}

func (s *Service) getTheme() (string, error) {
	var theme string
	err := s.db.QueryRow(`SELECT theme FROM uiprefs WHERE id = 1`).Scan(&theme)
	if err != nil {
		return "", err
	}
	return theme, nil
}

func (s *Service) setTheme(theme string) error {
	_, err := s.db.Exec(`UPDATE uiprefs SET theme = ? WHERE id = 1`, theme)
	return err
}