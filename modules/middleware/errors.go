package middleware

import "errors"

var (
	ErrUnauthorized          = errors.New("unauthorized")
	ErrNotFound              = errors.New("not found")
	ErrInternal              = errors.New("internal server error")
	ErrSessionResolverNotSet = errors.New("session resolver not set")
)