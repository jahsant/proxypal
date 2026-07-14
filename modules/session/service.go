package session

import (
	"time"

	"github.com/labstack/echo/v4"

	"proxypal/modules/dbutil"
	"proxypal/modules/random"
)

type Service struct {
	db *dbutil.Service
}

func NewService(db *dbutil.Service) *Service {
	return &Service{db: db}
}

func (s *Service) Create(c echo.Context, adminID string) (string, error) {
	id := random.Hex(32)
	expiresAt := time.Now().Add(Duration)
	if err := s.insertRow(id, adminID, c.RealIP(), c.Request().UserAgent(), expiresAt); err != nil {
		return "", err
	}
	return id, nil
}

func (s *Service) Resolve(sessionID string) (adminID string, ok bool) {
	r, err := s.getRow(sessionID)
	if err != nil {
		return "", false
	}
	if time.Now().Unix() >= r.ExpiresAt {
		_ = s.Invalidate(r.ID)
		return "", false
	}
	return r.AdminID, true
}

func (s *Service) Invalidate(sessionID string) error {
	return s.deleteRow(sessionID)
}