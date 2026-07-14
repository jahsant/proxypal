package tunnel

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hashicorp/yamux"
	"github.com/labstack/echo/v4"

	"proxypal/modules/conf"
	"proxypal/modules/logger"
	"proxypal/modules/middleware"
	"proxypal/modules/random"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:   WSReadBufferSize,
	WriteBufferSize:  WSWriteBufferSize,
	HandshakeTimeout: HandshakeTimeout,
	CheckOrigin:      func(r *http.Request) bool { return true },
}

func (s *Service) Handshake(c echo.Context) error {
	req := c.Request()

	auth := req.Header.Get(AuthHeader)
	if !strings.HasPrefix(auth, AuthScheme) {
		return middleware.JSONErr(c, middleware.Unauthorized, ErrTokenMissing)
	}
	token := strings.TrimPrefix(auth, AuthScheme)
	if token == "" {
		return middleware.JSONErr(c, middleware.Unauthorized, ErrTokenMissing)
	}

	customer, err := s.admin.GetCustomerByToken(token)
	if err != nil {
		return middleware.JSONErr(c, middleware.Unauthorized, ErrTokenInvalid)
	}

	s.mu.RLock()
	if existing, ok := s.bySubdomain[customer.Subdomain]; ok && existing.IsAlive() {
		s.mu.RUnlock()
		return middleware.JSONErr(c, middleware.Conflict, ErrSubdomainBusy)
	}
	s.mu.RUnlock()

	ws, err := upgrader.Upgrade(c.Response(), req, nil)
	if err != nil {
		return nil
	}
	ws.SetReadLimit(WSReadLimit)

	netConn := newWSConn(ws)

	yc := yamux.DefaultConfig()
	yc.EnableKeepAlive = true
	yc.KeepAliveInterval = KeepAliveInterval
	yc.ConnectionWriteTimeout = ConnectionWriteTimeout
	yc.MaxStreamWindowSize = MaxStreamWindowSize
	yc.LogOutput = io.Discard

	session, err := yamux.Server(netConn, yc)
	if err != nil {
		_ = ws.Close()
		return nil
	}

	t := &Tunnel{
		ID:          random.String(TunnelIDLength, TunnelIDCharset),
		CustomerID:  customer.ID,
		Subdomain:   customer.Subdomain,
		Session:     session,
		ConnectedAt: time.Now(),
		RemoteAddr:  c.RealIP(),
	}

	if err := s.Register(t); err != nil {
		_ = session.Close()
		return nil
	}

	logger.Info("tunnel up",
		"id", t.ID,
		"customer", t.CustomerID,
		"subdomain", t.Subdomain,
		"remote", t.RemoteAddr,
	)

	<-session.CloseChan()

	s.Deregister(t)
	logger.Info("tunnel down",
		"id", t.ID,
		"subdomain", t.Subdomain,
	)
	return nil
}

func (s *Service) ProxyHandler() echo.HandlerFunc {
	return func(c echo.Context) error {
		req := c.Request()

		subdomain, ok := extractSubdomain(req.Host)
		if !ok {
			return middleware.JSONErr(c, middleware.NotFound, ErrBadHost)
		}

		t, ok := s.GetBySubdomain(subdomain)
		if !ok {
			c.Response().Status = http.StatusBadGateway
			return c.File("assets/public/tunnel_offline.html")
		}

		if isWebSocketUpgrade(req) {
			return s.proxyWebSocket(c, t)
		}
		return s.proxyHTTP(c, t)
	}
}

func (s *Service) proxyHTTP(c echo.Context, t *Tunnel) error {
	target := &url.URL{Scheme: "http", Host: "tunnel"}

	rp := &httputil.ReverseProxy{
		Director: func(r *http.Request) {
			r.URL.Scheme = target.Scheme
			r.URL.Host = target.Host
			r.Host = target.Host
		},
		Transport: &yamuxTransport{session: t.Session},
		ModifyResponse: func(resp *http.Response) error {
			if resp.Header.Get(LocalDownHeader) == "" {
				return nil
			}
			body, err := os.ReadFile(OfflinePagePath)
			if err != nil {
				return nil
			}
			resp.Body.Close()
			resp.Body = io.NopCloser(bytes.NewReader(body))
			resp.ContentLength = int64(len(body))
			resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
			resp.Header.Set("Content-Type", "text/html; charset=utf-8")
			resp.Header.Del(LocalDownHeader)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			w.WriteHeader(http.StatusBadGateway)
		},
		FlushInterval: -1,
	}

	rp.ServeHTTP(c.Response(), c.Request())
	return nil
}

func (s *Service) proxyWebSocket(c echo.Context, t *Tunnel) error {
	stream, err := t.Session.OpenStream()
	if err != nil {
		return c.NoContent(http.StatusBadGateway)
	}

	req := c.Request().Clone(context.Background())
	req.URL.Scheme = "http"
	req.URL.Host = "tunnel"
	req.Host = "tunnel"
	appendForwardedFor(req, c.RealIP())

	if err := req.Write(stream); err != nil {
		_ = stream.Close()
		return c.NoContent(http.StatusBadGateway)
	}

	hj, ok := c.Response().Writer.(http.Hijacker)
	if !ok {
		_ = stream.Close()
		return c.NoContent(http.StatusInternalServerError)
	}
	clientConn, clientBuf, err := hj.Hijack()
	if err != nil {
		_ = stream.Close()
		return nil
	}
	defer clientConn.Close()
	defer stream.Close()

	respReader := bufio.NewReader(stream)
	resp, err := http.ReadResponse(respReader, req)
	if err != nil {
		return nil
	}
	if err := resp.Write(clientConn); err != nil {
		return nil
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		return nil
	}

	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(stream, clientBuf)
		_ = stream.Close()
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(clientConn, respReader)
		_ = clientConn.Close()
		done <- struct{}{}
	}()
	<-done
	return nil
}

type yamuxTransport struct {
	session *yamux.Session
}

func (t *yamuxTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	stream, err := t.session.OpenStream()
	if err != nil {
		return nil, fmt.Errorf("open stream: %w", err)
	}

	if err := req.Write(stream); err != nil {
		_ = stream.Close()
		return nil, fmt.Errorf("write request: %w", err)
	}

	resp, err := http.ReadResponse(bufio.NewReader(stream), req)
	if err != nil {
		_ = stream.Close()
		return nil, fmt.Errorf("read response: %w", err)
	}
	resp.Body = &streamBody{ReadCloser: resp.Body, stream: stream}
	return resp, nil
}

type streamBody struct {
	io.ReadCloser
	stream *yamux.Stream
}

func (b *streamBody) Close() error {
	err := b.ReadCloser.Close()
	_ = b.stream.Close()
	return err
}

func appendForwardedFor(req *http.Request, ip string) {
	if ip == "" {
		return
	}
	if prior := req.Header.Get("X-Forwarded-For"); prior != "" {
		req.Header.Set("X-Forwarded-For", prior+", "+ip)
		return
	}
	req.Header.Set("X-Forwarded-For", ip)
}

func extractSubdomain(host string) (string, bool) {
	if i := strings.IndexByte(host, ':'); i >= 0 {
		host = host[:i]
	}
	apex := conf.Domain
	if host == apex {
		return "", false
	}
	suffix := "." + apex
	if !strings.HasSuffix(host, suffix) {
		return "", false
	}
	sub := strings.TrimSuffix(host, suffix)
	if sub == "" || strings.Contains(sub, ".") {
		return "", false
	}
	return sub, true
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

type wsConn struct {
	ws      *websocket.Conn
	readBuf []byte
}

func newWSConn(ws *websocket.Conn) net.Conn {
	return &wsConn{ws: ws}
}

func (c *wsConn) Read(p []byte) (int, error) {
	if len(c.readBuf) == 0 {
		_, data, err := c.ws.ReadMessage()
		if err != nil {
			return 0, err
		}
		c.readBuf = data
	}
	n := copy(p, c.readBuf)
	c.readBuf = c.readBuf[n:]
	return n, nil
}

func (c *wsConn) Write(p []byte) (int, error) {
	if err := c.ws.WriteMessage(websocket.BinaryMessage, p); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (c *wsConn) Close() error                       { return c.ws.Close() }
func (c *wsConn) LocalAddr() net.Addr                { return c.ws.LocalAddr() }
func (c *wsConn) RemoteAddr() net.Addr               { return c.ws.RemoteAddr() }
func (c *wsConn) SetDeadline(t time.Time) error      { _ = c.ws.SetReadDeadline(t); return c.ws.SetWriteDeadline(t) }
func (c *wsConn) SetReadDeadline(t time.Time) error  { return c.ws.SetReadDeadline(t) }
func (c *wsConn) SetWriteDeadline(t time.Time) error { return c.ws.SetWriteDeadline(t) }