#!/usr/bin/env bash
set -euo pipefail

# proxypal server setup — Debian/Ubuntu VPS
# usage: sudo ./setup.sh example.com you@example.com

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DOMAIN="${1:-}"
EMAIL="${2:-}"
RUN_USER="${SUDO_USER:-$(whoami)}"

log()  { printf '\033[36m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[33m warn\033[0m %s\n' "$*"; }
die()  { printf '\033[31merror\033[0m %s\n' "$*" >&2; exit 1; }

[[ $EUID -eq 0 ]] || die "run as root: sudo ./setup.sh <domain> <email>"
[[ -n "$DOMAIN" ]] || die "usage: sudo ./setup.sh <domain> <email>"
[[ -n "$EMAIL"  ]] || die "usage: sudo ./setup.sh <domain> <email>"

# ---------------------------------------------------------------- dependencies
log "installing dependencies"
apt-get update -qq
apt-get install -y -qq curl git build-essential certbot

if ! command -v go >/dev/null 2>&1; then
  log "installing go"
  GO_VER=1.25.0
  ARCH=$(dpkg --print-architecture)
  curl -fsSL "https://go.dev/dl/go${GO_VER}.linux-${ARCH}.tar.gz" -o /tmp/go.tgz
  rm -rf /usr/local/go && tar -C /usr/local -xzf /tmp/go.tgz && rm /tmp/go.tgz
  ln -sf /usr/local/go/bin/go /usr/local/bin/go
fi
log "go: $(go version)"

if ! command -v node >/dev/null 2>&1; then
  log "installing node"
  curl -fsSL https://deb.nodesource.com/setup_20.x | bash -
  apt-get install -y -qq nodejs
fi
log "node: $(node --version)"

# ------------------------------------------------------------------------ certs
LIVE="/etc/letsencrypt/live/$DOMAIN"

if [[ ! -f "$LIVE/fullchain.pem" ]]; then
  log "requesting wildcard certificate for $DOMAIN + *.$DOMAIN"
  echo
  warn "wildcard certs require the DNS-01 challenge."
  warn "certbot will print a TXT record. add it at your DNS provider,"
  warn "wait for it to propagate, THEN press enter."
  echo
  certbot certonly --manual --preferred-challenges dns \
    --agree-tos --no-eff-email -m "$EMAIL" \
    -d "$DOMAIN" -d "*.$DOMAIN"
else
  log "certificate already exists, skipping issuance"
fi

# renewal hook: certbot renews -> copy into assets/certs -> tls.go picks up the
# new mtime on the next handshake, no restart required.
HOOK=/etc/letsencrypt/renewal-hooks/deploy/proxypal.sh
mkdir -p "$(dirname "$HOOK")"
cat > "$HOOK" <<EOF
#!/usr/bin/env bash
set -e
install -D -m 0644 "$LIVE/fullchain.pem" "$ROOT/assets/certs/fullchain.pem"
install -D -m 0600 "$LIVE/privkey.pem"   "$ROOT/assets/certs/privkey.pem"
chown -R $RUN_USER:$RUN_USER "$ROOT/assets/certs"
EOF
chmod +x "$HOOK"
log "installed renewal hook -> $HOOK"

"$HOOK"
log "certs copied to assets/certs/"

# ------------------------------------------------------------------------ build
log "building frontend"
sudo -u "$RUN_USER" npm install --silent --prefix "$ROOT"
sudo -u "$RUN_USER" npm run build --prefix "$ROOT"

log "building server"
cd "$ROOT" && sudo -u "$RUN_USER" go build -o proxypal .

log "building agent"
cd "$ROOT/tunnelagent" && sudo -u "$RUN_USER" go build -o proxypalagent .
cd "$ROOT"

# bind :443 without running as root
setcap 'cap_net_bind_service=+ep' "$ROOT/proxypal"
log "granted cap_net_bind_service"

# ---------------------------------------------------------------------- systemd
cat > /etc/systemd/system/proxypal.service <<EOF
[Unit]
Description=proxypal
After=network.target

[Service]
Type=simple
User=$RUN_USER
WorkingDirectory=$ROOT
ExecStart=$ROOT/proxypal
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
log "installed systemd unit"

echo
log "setup complete."
echo
warn "1. set  Domain = \"$DOMAIN\"  in modules/conf/server.go, then rebuild:"
echo "        go build -o proxypal . && sudo setcap 'cap_net_bind_service=+ep' ./proxypal"
warn "2. first run is INTERACTIVE (it prompts to create the admin account):"
echo "        ./proxypal"
warn "3. once the admin exists, hand it to systemd:"
echo "        sudo systemctl enable --now proxypal"
echo "        journalctl -u proxypal -f"
echo
warn "DNS: both  $DOMAIN  and  *.$DOMAIN  must have A records pointing here."
warn "firewall: ports 443 and 4040 must be open."