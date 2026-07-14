package uiprefs

import (
	"github.com/labstack/echo/v4"

	"proxypal/modules/middleware"
)

type setThemeReq struct {
	Theme string `json:"theme"`
}

func (s *Service) GetPrefs(c echo.Context) error {
	theme, err := s.GetTheme()
	if err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	return c.JSON(middleware.OK, Prefs{Theme: theme})
}

func (s *Service) UpdateTheme(c echo.Context) error {
	var req setThemeReq
	if err := c.Bind(&req); err != nil {
		return middleware.JSONErr(c, middleware.BadRequest, ErrInvalidRequest)
	}
	if err := s.SetTheme(req.Theme); err != nil {
		if err == ErrThemeEmpty {
			return middleware.JSONErr(c, middleware.BadRequest, err)
		}
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	return c.JSON(middleware.OK, Prefs{Theme: req.Theme})
}