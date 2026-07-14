package admin

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidRequest      = errors.New("invalid request")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrServerError         = errors.New("server error")
	ErrUsernameTaken       = errors.New("username taken")
	ErrUsernameEmpty       = errors.New("username is required")
	ErrPasswordEmpty       = errors.New("password is required")
	ErrUsernameInvalid     = errors.New("username can only contain letters, digits, and underscore")
	ErrSubdomainTaken      = errors.New("subdomain taken")
	ErrSubdomainEmpty      = errors.New("subdomain is required")
	ErrSubdomainInvalid    = errors.New("subdomain can only contain lowercase letters, digits, and hyphens")
	ErrSubdomainEdgeHyphen = errors.New("subdomain cannot start or end with a hyphen")
	ErrCustomerNotFound    = errors.New("customer not found")
)

var (
	MsgSetupNoAdmin          = "no admin found, create one now"
	MsgSetupPasswordMismatch = "passwords do not match, try again"
	MsgSetupFailed           = "setup failed"
	MsgSetupSucceeded        = "admin created"
)

func ErrUsernameTooShort() error {
	return fmt.Errorf("username too short, min %d", MinUsername)
}

func ErrUsernameTooLong() error {
	return fmt.Errorf("username too long, max %d", MaxUsername)
}

func ErrPasswordTooShort() error {
	return fmt.Errorf("password too short, min %d", MinPassword)
}

func ErrPasswordTooLong() error {
	return fmt.Errorf("password too long, max %d", MaxPassword)
}

func ErrSubdomainTooLong() error {
	return fmt.Errorf("subdomain too long, max %d", SubdomainMax)
}