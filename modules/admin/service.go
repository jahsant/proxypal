package admin

import (
	"time"

	"github.com/labstack/echo/v4"

	"proxypal/modules/conf"
	"proxypal/modules/cryptoutil"
	"proxypal/modules/dbutil"
	"proxypal/modules/logger"
	"proxypal/modules/middleware"
	"proxypal/modules/random"
	"proxypal/modules/session"
)

type Service struct {
	db      *dbutil.Service
	session *session.Service
}

func NewService(e *echo.Echo, db *dbutil.Service, sessionSvc *session.Service) *Service {
	s := &Service{db: db, session: sessionSvc}
	middleware.SetSessionResolver(sessionSvc.Resolve)
	s.registerRoutes(e, conf.APIPrefix())
	return s
}

func (s *Service) createAdminAccount(username, password string) (*Admin, error) {
	if err := ValidateUsername(username); err != nil {
		return nil, err
	}
	if err := ValidatePassword(password); err != nil {
		return nil, err
	}

	exists, err := s.adminUsernameExists(username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUsernameTaken
	}

	pwHash, err := cryptoutil.Hash(password)
	if err != nil {
		return nil, err
	}

	a := &Admin{
		ID:           random.String(AdminIDLength, random.Digit),
		Username:     username,
		PasswordHash: pwHash,
		CreatedAt:    time.Now().Unix(),
	}
	if err := s.insertAdmin(a); err != nil {
		return nil, err
	}
	return a, nil
}

func EnsureAdmin(db *dbutil.Service) error {
	s := &Service{db: db}
	n, err := s.countAdmins()
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	logger.Info("setup", "msg", MsgSetupNoAdmin)
	for {
		username := logger.Prompt("admin username")
		password := logger.PromptSecret("admin password")
		confirm := logger.PromptSecret("confirm password")
		if password != confirm {
			logger.Warn(MsgSetupPasswordMismatch)
			continue
		}
		a, err := s.createAdminAccount(username, password)
		if err != nil {
			logger.Warn(MsgSetupFailed, "err", err.Error())
			continue
		}
		logger.Info(MsgSetupSucceeded, "id", a.ID, "username", a.Username)
		return nil
	}
}