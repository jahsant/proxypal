package middleware

import (
	"time"

	"github.com/labstack/echo/v4"

	"proxypal/modules/logger"
	"proxypal/modules/session"
)

type SessionResolver func(sessionID string) (adminID string, ok bool)

var sessionResolver SessionResolver

func SetSessionResolver(fn SessionResolver) { sessionResolver = fn }

func JSONErr(c echo.Context, status int, err error) error {
	return c.JSON(status, echo.Map{"error": err.Error()})
}

func Request() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			if err != nil && !c.Response().Committed {
				HandleError(err, c)
				err = nil
			}
			status := c.Response().Status
			fields := []any{
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"status", status,
				"dur", time.Since(start).Truncate(time.Microsecond).String(),
				"ip", c.RealIP(),
			}
			switch {
			case status >= InternalServerError:
				logger.Error("request", fields...)
			case status >= BadRequest:
				logger.Warn("request", fields...)
			default:
				logger.Info("request", fields...)
			}
			return err
		}
	}
}

func Recover() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("panic", "path", c.Path(), "ip", c.RealIP(), "value", r)
					err = JSONErr(c, InternalServerError, ErrInternal)
				}
			}()
			return next(c)
		}
	}
}

func HSTS() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("Strict-Transport-Security", HSTSValue)
			return next(c)
		}
	}
}

func Auth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if sessionResolver == nil {
				logger.Error(ErrSessionResolverNotSet.Error())
				return JSONErr(c, InternalServerError, ErrInternal)
			}
			ck, err := c.Cookie(session.CookieName)
			if err != nil || ck.Value == "" {
				return JSONErr(c, Unauthorized, ErrUnauthorized)
			}
			adminID, ok := sessionResolver(ck.Value)
			if !ok {
				return JSONErr(c, Unauthorized, ErrUnauthorized)
			}
			c.Set(CtxAdminID, adminID)
			return next(c)
		}
	}
}

func HandleError(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}
	code := InternalServerError
	out := ErrInternal
	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
	}
	if code == NotFound {
		out = ErrNotFound
	}
	_ = JSONErr(c, code, out)
}