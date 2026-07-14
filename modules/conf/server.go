package conf

var (
	Version = "0.0.1"
	Tagline = "your local reverse-proxy hub"
	Mode    = "debug"

	HTTPAddr   = ":443"
	AgentAddr  = ":4040"
	APIVersion = "v1"
	Domain     = "proxypal.site"
	Secure     = true

	TLSCertPath = "assets/certs/fullchain.pem"
	TLSKeyPath  = "assets/certs/privkey.pem"
	TunnelPath  = "/_tunnel"

	DBPath            = "database/db.sql"
	SchemaPath        = "database/schema.sql"
	BackupDir         = "database/backups"
	BackupOpsEvery    int64 = 1000
	BackupKeep        = 50
	BackupIntervalSec = 21600
	DBMaxOpenConns    = 1
	DBMaxIdleConns    = 1

	ShutdownTimeoutSec = 10
)

func APIPrefix() string {
	return "/api/" + APIVersion
}