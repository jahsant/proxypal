package uiprefs

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrThemeEmpty     = errors.New("theme is required")
	ErrServerError    = errors.New("server error")
)