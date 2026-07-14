package main

import (
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"tunnelagent/logger"
)

func main() {
	logger.Banner("proxypalagent", "0.0.1")

	port, err := parsePortArg(os.Args)
	if err != nil {
		logger.Fatal("args", "err", err.Error())
	}

	cfg := loadOrPromptConfig()

	serverURL, err := url.Parse(cfg.Server)
	if err != nil {
		logger.Fatal("config", "err", ErrBadServerURL.Error())
	}
	localURL := &url.URL{Scheme: "http", Host: fmt.Sprintf("%s:%d", LocalHost, port)}

	logger.Info("config", "server", serverURL.String(), "local", localURL.String())

	f := newForwarder(localURL)

	stop := make(chan struct{})
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		logger.Info("shutting down")
		close(stop)
	}()

	runReconnectLoop(serverURL, cfg.Token, f, stop)
}

func parsePortArg(args []string) (int, error) {
	if len(args) < 2 {
		return 0, ErrMissingPort
	}
	n, err := strconv.Atoi(args[1])
	if err != nil || n < 1 || n > 65535 {
		return 0, ErrBadPort
	}
	return n, nil
}