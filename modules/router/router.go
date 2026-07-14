package router

import (
	"github.com/labstack/echo/v4"

	"proxypal/modules/middleware"
)

type RouteConfig struct {
	Method  string
	Path    string
	Handler echo.HandlerFunc
	Auth    bool
}

func apply(e *echo.Echo, prefix string, cfg RouteConfig) {
	var mws []echo.MiddlewareFunc
	if cfg.Auth {
		mws = append(mws, middleware.Auth())
	}
	e.Add(cfg.Method, prefix+cfg.Path, cfg.Handler, mws...)
}

func ApplyAll(e *echo.Echo, prefix string, cfgs []RouteConfig) {
	for _, cfg := range cfgs {
		apply(e, prefix, cfg)
	}
}