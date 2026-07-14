package admin

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"proxypal/modules/conf"
	"proxypal/modules/cookies"
	"proxypal/modules/cryptoutil"
	"proxypal/modules/dbutil"
	"proxypal/modules/middleware"
	"proxypal/modules/random"
	"proxypal/modules/session"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type createCustomerReq struct {
	Username  string `json:"username"`
	Subdomain string `json:"subdomain"`
}

func sessionCookieOpts() cookies.Options {
	return cookies.Options{
		Domain:   cookies.DomainAttr(conf.Domain),
		Path:     "/",
		Secure:   conf.Secure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func (s *Service) Login(c echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return middleware.JSONErr(c, middleware.BadRequest, ErrInvalidRequest)
	}
	if err := ValidateUsername(req.Username); err != nil {
		return middleware.JSONErr(c, middleware.BadRequest, err)
	}
	if err := ValidatePassword(req.Password); err != nil {
		return middleware.JSONErr(c, middleware.BadRequest, err)
	}

	admin, err := s.getAdminByUsername(req.Username)
	if dbutil.IsNoRows(err) {
		return middleware.JSONErr(c, middleware.Unauthorized, ErrInvalidCredentials)
	}
	if err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	if !cryptoutil.Verify(req.Password, admin.PasswordHash) {
		return middleware.JSONErr(c, middleware.Unauthorized, ErrInvalidCredentials)
	}

	sessID, err := s.session.Create(c, admin.ID)
	if err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}

	opts := sessionCookieOpts()
	opts.MaxAge = int(session.Duration.Seconds())
	cookies.Set(c, session.CookieName, sessID, opts)

	return c.JSON(middleware.OK, admin)
}

func (s *Service) Logout(c echo.Context) error {
	if sid, err := cookies.Get(c, session.CookieName); err == nil && sid != "" {
		_ = s.session.Invalidate(sid)
	}
	cookies.Clear(c, session.CookieName, sessionCookieOpts())
	return c.JSON(middleware.OK, echo.Map{"ok": true})
}

func (s *Service) Me(c echo.Context) error {
	adminID, _ := c.Get(middleware.CtxAdminID).(string)
	if adminID == "" {
		return middleware.JSONErr(c, middleware.Unauthorized, ErrUnauthorized)
	}
	admin, err := s.getAdminByID(adminID)
	if err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	return c.JSON(middleware.OK, admin)
}

func (s *Service) ListCustomers(c echo.Context) error {
	customers, err := s.listCustomers()
	if err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	if customers == nil {
		customers = []*Customer{}
	}
	return c.JSON(middleware.OK, customers)
}

func (s *Service) CreateCustomer(c echo.Context) error {
	var req createCustomerReq
	if err := c.Bind(&req); err != nil {
		return middleware.JSONErr(c, middleware.BadRequest, ErrInvalidRequest)
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Subdomain = strings.ToLower(strings.TrimSpace(req.Subdomain))
	if req.Subdomain == "" {
		req.Subdomain = strings.ToLower(req.Username)
	}

	if err := ValidateUsername(req.Username); err != nil {
		return middleware.JSONErr(c, middleware.BadRequest, err)
	}
	if err := ValidateSubdomain(req.Subdomain); err != nil {
		return middleware.JSONErr(c, middleware.BadRequest, err)
	}

	exists, err := s.customerUsernameExists(req.Username)
	if err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	if exists {
		return middleware.JSONErr(c, middleware.Conflict, ErrUsernameTaken)
	}

	exists, err = s.subdomainExists(req.Subdomain)
	if err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	if exists {
		return middleware.JSONErr(c, middleware.Conflict, ErrSubdomainTaken)
	}

	cu := &Customer{
		ID:        random.String(CustomerIDLength, random.Digit),
		Username:  req.Username,
		Subdomain: req.Subdomain,
		Token:     random.String(TokenLength, random.URLSafe),
		CreatedAt: time.Now().Unix(),
	}
	if err := s.insertCustomer(cu); err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	return c.JSON(middleware.OK, cu)
}

func (s *Service) DeleteCustomer(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return middleware.JSONErr(c, middleware.BadRequest, ErrInvalidRequest)
	}
	_, err := s.getCustomerByID(id)
	if dbutil.IsNoRows(err) {
		return middleware.JSONErr(c, middleware.NotFound, ErrCustomerNotFound)
	}
	if err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	if err := s.deleteCustomer(id); err != nil {
		return middleware.JSONErr(c, middleware.InternalServerError, ErrServerError)
	}
	return c.JSON(middleware.OK, echo.Map{"ok": true})
}