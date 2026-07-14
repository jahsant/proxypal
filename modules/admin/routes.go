package admin

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"proxypal/modules/router"
)

func (s *Service) routes() []router.RouteConfig {
	return []router.RouteConfig{
		{Method: http.MethodPost, Path: "/login", Handler: s.Login},
		{Method: http.MethodPost, Path: "/logout", Handler: s.Logout, Auth: true},
		{Method: http.MethodGet, Path: "/me", Handler: s.Me, Auth: true},
		{Method: http.MethodGet, Path: "/customers", Handler: s.ListCustomers, Auth: true},
		{Method: http.MethodPost, Path: "/customers", Handler: s.CreateCustomer, Auth: true},
		{Method: http.MethodDelete, Path: "/customers/:id", Handler: s.DeleteCustomer, Auth: true},
	}
}

func (s *Service) registerRoutes(e *echo.Echo, apiPrefix string) {
	router.ApplyAll(e, apiPrefix, s.routes())
}