package tunnel

import "errors"

var (
	ErrTokenMissing    = errors.New("missing token")
	ErrTokenInvalid    = errors.New("invalid token")
	ErrSubdomainBusy   = errors.New("subdomain already has an active tunnel")
	ErrTunnelNotFound  = errors.New("tunnel not found")
	ErrTunnelDead      = errors.New("tunnel session closed")
	ErrUpgradeRequired = errors.New("websocket upgrade required")
	ErrBadHost         = errors.New("invalid host")
)