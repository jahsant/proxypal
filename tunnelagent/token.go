package main

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"tunnelagent/logger"
)

func configFilePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), ConfigFileName), nil
}

func readConfigFile() (*Config, bool) {
	path, err := configFilePath()
	if err != nil {
		return nil, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, false
	}
	cfg.Server = strings.TrimSpace(cfg.Server)
	cfg.Token = strings.TrimSpace(cfg.Token)
	if cfg.Server == "" || cfg.Token == "" {
		return nil, false
	}
	return &cfg, true
}

func writeConfigFile(cfg *Config) error {
	path, err := configFilePath()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

func validateServerURL(raw string) error {
	if raw == "" {
		return ErrServerEmpty
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ErrBadServerURL
	}
	if u.Scheme != "wss" && u.Scheme != "ws" {
		return ErrBadServerURL
	}
	if u.Host == "" {
		return ErrBadServerURL
	}
	return nil
}

func promptServer() string {
	for {
		s := strings.TrimSpace(logger.Prompt(PromptServer))
		if err := validateServerURL(s); err != nil {
			logger.Warn(err.Error())
			continue
		}
		return s
	}
}

func promptToken() string {
	for {
		t := strings.TrimSpace(logger.PromptSecret(PromptToken))
		if t == "" {
			logger.Warn(ErrTokenEmpty.Error())
			continue
		}
		return t
	}
}

func loadOrPromptConfig() *Config {
	if cfg, ok := readConfigFile(); ok {
		return cfg
	}
	cfg := &Config{
		Server: promptServer(),
		Token:  promptToken(),
	}
	if err := writeConfigFile(cfg); err != nil {
		logger.Warn("config file write failed", "err", err.Error())
	}
	return cfg
}