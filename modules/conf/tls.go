package conf

import (
	"crypto/tls"
	"fmt"
	"os"
	"sync"
	"time"
)

type tlsCache struct {
	mu    sync.RWMutex
	cert  *tls.Certificate
	mtime time.Time
}

var defaultTLSCache tlsCache

func LoadTLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:     tls.VersionTLS12,
		GetCertificate: getCertificate,
	}
}

func getCertificate(_ *tls.ClientHelloInfo) (*tls.Certificate, error) {
	info, err := os.Stat(TLSCertPath)
	if err != nil {
		return nil, fmt.Errorf("stat cert: %w", err)
	}

	defaultTLSCache.mu.RLock()
	if defaultTLSCache.cert != nil && info.ModTime().Equal(defaultTLSCache.mtime) {
		cert := defaultTLSCache.cert
		defaultTLSCache.mu.RUnlock()
		return cert, nil
	}
	defaultTLSCache.mu.RUnlock()

	defaultTLSCache.mu.Lock()
	defer defaultTLSCache.mu.Unlock()

	if defaultTLSCache.cert != nil && info.ModTime().Equal(defaultTLSCache.mtime) {
		return defaultTLSCache.cert, nil
	}

	pair, err := tls.LoadX509KeyPair(TLSCertPath, TLSKeyPath)
	if err != nil {
		return nil, fmt.Errorf("load keypair: %w", err)
	}
	defaultTLSCache.cert = &pair
	defaultTLSCache.mtime = info.ModTime()
	return defaultTLSCache.cert, nil
}