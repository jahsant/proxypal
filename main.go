package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"

	"proxypal/modules/admin"
	"proxypal/modules/conf"
	"proxypal/modules/dbutil"
	"proxypal/modules/logger"
	"proxypal/modules/middleware"
	"proxypal/modules/session"
	"proxypal/modules/tunnel"
	"proxypal/modules/uiprefs"
)

func main() {
	logger.ASCIIArt()

	db, err := dbutil.NewService()
	if err != nil {
		logger.Fatal("db init failed", "err", err)
	}

	adminEcho := echo.New()
	adminEcho.HideBanner = true
	adminEcho.HidePort = true
	adminEcho.HTTPErrorHandler = middleware.HandleError
	adminEcho.Use(middleware.Recover())
	adminEcho.Use(middleware.Request())
	adminEcho.Use(middleware.HSTS())
	adminEcho.Use(middleware.Host())

	agentEcho := echo.New()
	agentEcho.HideBanner = true
	agentEcho.HidePort = true
	agentEcho.HTTPErrorHandler = middleware.HandleError
	agentEcho.Use(middleware.Recover())
	agentEcho.Use(middleware.Request())

	sessionSvc := session.NewService(db)
	adminSvc := admin.NewService(adminEcho, db, sessionSvc)
	uiprefs.NewService(adminEcho, db)
	tunnelSvc := tunnel.NewService(agentEcho, adminSvc)
	middleware.SetProxyHandler(tunnelSvc.ProxyHandler())

	adminEcho.Static("/css", "assets/public/css")
	adminEcho.Static("/js", "assets/public/js")
	for _, p := range []string{"/", "/login", "/admin"} {
		adminEcho.GET(p, func(c echo.Context) error { return c.File("assets/public/index.html") })
	}

	if err := admin.EnsureAdmin(db); err != nil {
		logger.Fatal("admin setup failed", "err", err)
	}

	tlsCfg := conf.LoadTLSConfig()
	adminSrv := &http.Server{
		Addr:      conf.HTTPAddr,
		Handler:   adminEcho,
		TLSConfig: tlsCfg,
	}
	agentSrv := &http.Server{
		Addr:      conf.AgentAddr,
		Handler:   agentEcho,
		TLSConfig: tlsCfg,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		logger.Info("shutting down")
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(conf.ShutdownTimeoutSec)*time.Second)
		defer cancel()
		_ = adminSrv.Shutdown(ctx)
		_ = agentSrv.Shutdown(ctx)
		if err := db.Close(); err != nil {
			logger.Warn("db close error", "err", err)
		}
		os.Exit(0)
	}()

	go func() {
		logger.Info("listening", "role", "agent", "addr", conf.AgentAddr)
		if err := agentSrv.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
			logger.Fatal("agent server stopped", "err", err)
		}
	}()

	logger.Info("listening", "role", "admin", "addr", conf.HTTPAddr)
	if err := adminSrv.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
		logger.Fatal("admin server stopped", "err", err)
	}
}