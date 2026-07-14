package tunnel

import (
	"time"

	"proxypal/modules/random"
)

const (
	TunnelIDLength  = 16
	TunnelIDCharset = random.AlphanumericLower

	AuthHeader       = "Authorization"
	AuthScheme       = "Bearer "
	HandshakeTimeout = 10 * time.Second

	KeepAliveInterval      = 15 * time.Second
	ConnectionWriteTimeout = 30 * time.Second
	MaxStreamWindowSize    = uint32(1 << 20)

	ProxyDialTimeout    = 5 * time.Second
	ProxyRequestTimeout = 0

	WSReadBufferSize  = 4096
	WSWriteBufferSize = 4096
	WSReadLimit       = int64(8 << 20)

	LocalDownHeader = "X-Proxypal-Local-Down"
	OfflinePagePath = "assets/public/tunnel_offline.html"
)