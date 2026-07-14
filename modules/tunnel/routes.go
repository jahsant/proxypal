package tunnel

import (
	"github.com/labstack/echo/v4"

	"proxypal/modules/conf"
)

func (s *Service) registerRoutes(e *echo.Echo, apiPrefix string) {
	_ = apiPrefix
	e.GET(conf.TunnelPath, s.Handshake)
}