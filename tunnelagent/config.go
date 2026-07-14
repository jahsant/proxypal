package main

import (
	"errors"
	"time"
)

const (
	ConfigFileName = "proxypalagent_config.json"
	LocalHost      = "127.0.0.1"

	DefaultReconnectMin = 1 * time.Second
	DefaultReconnectMax = 60 * time.Second
	DefaultDialTimeout  = 15 * time.Second
	DefaultLocalTimeout = 0

	PromptServer = "server URL (e.g. wss://example.com:4040/_tunnel)"
	PromptToken  = "customer token"

	WireAuthHeader = "Authorization"
	WireAuthScheme = "Bearer "

	WireHandshakeTimeout       = 10 * time.Second
	WireKeepAliveInterval      = 15 * time.Second
	WireConnectionWriteTimeout = 30 * time.Second
	WireMaxStreamWindowSize    = uint32(1 << 20)

	WireWSReadBufferSize  = 4096
	WireWSWriteBufferSize = 4096
	WireWSReadLimit       = int64(8 << 20)
)

var (
	ErrMissingPort  = errors.New("missing port argument (usage: proxypalagent <port>)")
	ErrBadPort      = errors.New("invalid port, must be 1-65535")
	ErrServerEmpty  = errors.New("server URL cannot be empty")
	ErrBadServerURL = errors.New("invalid server URL, expected wss:// or ws://")
	ErrTokenEmpty   = errors.New("token cannot be empty")
)

type Config struct {
	Server string `json:"server"`
	Token  string `json:"token"`
}