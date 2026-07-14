package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/yamux"

	"tunnelagent/logger"
)

type forwarder struct {
	localURL *url.URL
	dialer   *net.Dialer
	client   *http.Client
}

func newForwarder(local *url.URL) *forwarder {
	d := &net.Dialer{Timeout: DefaultDialTimeout}
	return &forwarder{
		localURL: local,
		dialer:   d,
		client: &http.Client{
			Timeout: DefaultLocalTimeout,
			Transport: &http.Transport{
				DialContext:           d.DialContext,
				MaxIdleConns:          100,
				IdleConnTimeout:       90 * time.Second,
				DisableCompression:    true,
				ResponseHeaderTimeout: 0,
			},
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (f *forwarder) serve(session *yamux.Session) {
	for {
		stream, err := session.AcceptStream()
		if err != nil {
			return
		}
		go f.handle(stream)
	}
}

func (f *forwarder) handle(stream *yamux.Stream) {
	defer stream.Close()

	req, err := http.ReadRequest(bufio.NewReader(stream))
	if err != nil {
		return
	}

	method := req.Method
	path := req.URL.Path
	ip := clientIP(req)
	start := time.Now()

	req.URL.Scheme = f.localURL.Scheme
	req.URL.Host = f.localURL.Host
	req.Host = f.localURL.Host
	req.RequestURI = ""

	if isWebSocketUpgrade(req) {
		f.handleUpgrade(stream, req)
		logRequest(method, path, "upgrade", time.Since(start), ip)
		return
	}

	resp, err := f.client.Do(req.WithContext(context.Background()))
	if err != nil {
		writeErrorResponse(stream, http.StatusBadGateway)
		logRequest(method, path, http.StatusBadGateway, time.Since(start), ip)
		return
	}
	defer resp.Body.Close()

	status := resp.StatusCode
	if err := resp.Write(stream); err != nil {
		return
	}
	logRequest(method, path, status, time.Since(start), ip)
}

func (f *forwarder) handleUpgrade(stream *yamux.Stream, req *http.Request) {
	addr := f.localURL.Host
	if !strings.Contains(addr, ":") {
		if f.localURL.Scheme == "https" {
			addr += ":443"
		} else {
			addr += ":80"
		}
	}

	localConn, err := f.dialer.Dial("tcp", addr)
	if err != nil {
		writeErrorResponse(stream, http.StatusBadGateway)
		return
	}
	defer localConn.Close()

	if err := req.Write(localConn); err != nil {
		return
	}

	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(localConn, stream)
		_ = localConn.Close()
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(stream, localConn)
		_ = stream.Close()
		done <- struct{}{}
	}()
	<-done
}

func writeErrorResponse(w io.Writer, status int) {
	resp := &http.Response{
		StatusCode: status,
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header: http.Header{
			"Content-Length":          {"0"},
			"Connection":              {"close"},
			"X-Proxypal-Local-Down":   {"1"},
		},
		ContentLength: 0,
		Body:          http.NoBody,
	}
	_ = resp.Write(w)
}

func isWebSocketUpgrade(r *http.Request) bool {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return false
	}
	for _, v := range r.Header.Values("Connection") {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), "upgrade") {
				return true
			}
		}
	}
	return false
}

func clientIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff == "" {
		return ""
	}
	if i := strings.IndexByte(xff, ','); i >= 0 {
		return strings.TrimSpace(xff[:i])
	}
	return strings.TrimSpace(xff)
}

func logRequest(method, path string, status any, dur time.Duration, ip string) {
	fields := []any{
		"method", method,
		"path", path,
		"status", status,
		"dur", dur.Truncate(time.Microsecond).String(),
	}
	if ip != "" {
		fields = append(fields, "ip", ip)
	}
	switch s := status.(type) {
	case int:
		if s >= 500 {
			logger.Error("request", fields...)
		} else if s >= 400 {
			logger.Warn("request", fields...)
		} else {
			logger.Info("request", fields...)
		}
	default:
		logger.Info("request", fields...)
	}
}