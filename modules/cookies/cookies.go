package cookies

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

type Options struct {
	MaxAge   int
	Domain   string
	Path     string
	Secure   bool
	HttpOnly bool
	SameSite http.SameSite
}

func Set(c echo.Context, name, value string, opts Options) {
	c.SetCookie(build(name, value, opts, opts.MaxAge))
}

func Get(c echo.Context, name string) (string, error) {
	ck, err := c.Cookie(name)
	if err != nil || ck.Value == "" {
		return "", ErrMissingCookie
	}
	return ck.Value, nil
}

func Clear(c echo.Context, name string, opts Options) {
	c.SetCookie(build(name, "", opts, -1))
}

func build(name, value string, opts Options, maxAge int) *http.Cookie {
	path := opts.Path
	if path == "" {
		path = "/"
	}
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Domain:   opts.Domain,
		HttpOnly: opts.HttpOnly,
		Secure:   opts.Secure,
		SameSite: opts.SameSite,
		MaxAge:   maxAge,
	}
}

func DomainAttr(raw string) string {
	d := strings.TrimSpace(raw)
	if d == "" || d == "localhost" || !strings.Contains(d, ".") {
		return ""
	}
	if strings.HasPrefix(d, ".") {
		return d
	}
	return "." + d
}