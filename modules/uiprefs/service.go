package uiprefs

import (
	"strings"

	"github.com/labstack/echo/v4"

	"proxypal/modules/conf"
	"proxypal/modules/dbutil"
)

type Service struct {
	db *dbutil.Service
}

func NewService(e *echo.Echo, db *dbutil.Service) *Service {
	s := &Service{db: db}
	s.registerRoutes(e, conf.APIPrefix())
	return s
}

func (s *Service) GetTheme() (string, error) {
	return s.getTheme()
}

func (s *Service) SetTheme(theme string) error {
	theme = strings.TrimSpace(theme)
	if theme == "" {
		return ErrThemeEmpty
	}
	return s.setTheme(theme)
}