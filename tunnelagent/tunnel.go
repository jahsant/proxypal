package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hashicorp/yamux"

	"tunnelagent/logger"
)

func dialAndServe(serverURL *url.URL, token string, f *forwarder, stop <-chan struct{}) error {
	dialer := websocket.Dialer{
		HandshakeTimeout: WireHandshakeTimeout,
		ReadBufferSize:   WireWSReadBufferSize,
		WriteBufferSize:  WireWSWriteBufferSize,
		TLSClientConfig:  &tls.Config{},
	}

	header := http.Header{}
	header.Set(WireAuthHeader, WireAuthScheme+token)

	ws, resp, err := dialer.Dial(serverURL.String(), header)
	if err != nil {
		if resp != nil {
			return fmt.Errorf("dial: %w (status %d)", err, resp.StatusCode)
		}
		return fmt.Errorf("dial: %w", err)
	}
	defer ws.Close()
	ws.SetReadLimit(WireWSReadLimit)

	logger.Info("connected", "server", serverURL.String())

	netConn := newWSConn(ws)

	yc := yamux.DefaultConfig()
	yc.EnableKeepAlive = true
	yc.KeepAliveInterval = WireKeepAliveInterval
	yc.ConnectionWriteTimeout = WireConnectionWriteTimeout
	yc.MaxStreamWindowSize = WireMaxStreamWindowSize
	yc.LogOutput = io.Discard

	session, err := yamux.Client(netConn, yc)
	if err != nil {
		return fmt.Errorf("yamux client: %w", err)
	}
	defer session.Close()

	done := make(chan struct{})
	go func() {
		select {
		case <-stop:
			_ = session.Close()
		case <-done:
		}
	}()

	f.serve(session)
	close(done)

	return errors.New("session closed")
}

func runReconnectLoop(serverURL *url.URL, token string, f *forwarder, stop <-chan struct{}) {
	backoff := DefaultReconnectMin
	for {
		select {
		case <-stop:
			return
		default:
		}

		err := dialAndServe(serverURL, token, f, stop)
		if err != nil {
			select {
			case <-stop:
				return
			default:
				logger.Warn("disconnected", "err", err.Error())
			}
		}

		select {
		case <-stop:
			return
		case <-time.After(backoff):
		}

		backoff *= 2
		if backoff > DefaultReconnectMax {
			backoff = DefaultReconnectMax
		}
	}
}