package middleware

import (
	"strings"

	"github.com/labstack/echo/v4"

	"proxypal/modules/conf"
)

var proxyHandler echo.HandlerFunc

func SetProxyHandler(fn echo.HandlerFunc) { proxyHandler = fn }

func Host() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			host := c.Request().Host
			if i := strings.IndexByte(host, ':'); i >= 0 {
				host = host[:i]
			}
			if isApex(host) {
				return next(c)
			}
			if proxyHandler == nil {
				return JSONErr(c, InternalServerError, ErrInternal)
			}
			return proxyHandler(c)
		}
	}
}

func isApex(host string) bool {
	apex := conf.Domain
	return host == apex || host == "localhost" || host == "127.0.0.1" || !strings.HasSuffix(host, "."+apex)
}