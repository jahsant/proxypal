package uiprefs

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"proxypal/modules/router"
)

func (s *Service) routes() []router.RouteConfig {
	return []router.RouteConfig{
		{Method: http.MethodGet, Path: "/uiprefs", Handler: s.GetPrefs, Auth: true},
		{Method: http.MethodPut, Path: "/uiprefs/theme", Handler: s.UpdateTheme, Auth: true},
	}
}

func (s *Service) registerRoutes(e *echo.Echo, apiPrefix string) {
	router.ApplyAll(e, apiPrefix, s.routes())
}