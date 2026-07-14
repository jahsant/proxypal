<div align="center">

<img src="img/img1.png" alt="proxypal" width="720">

# proxypal

**your local reverse-proxy hub**

Expose a service running on `localhost` to the public internet under your own domain,
through a tunnel you own end to end.

</div>

---

## What it is

proxypal is a self-hosted tunneling service — the ngrok pattern, but you run the server.

It's two binaries:

- **`proxypal`** — the server. Runs on your VPS, holds the wildcard TLS cert, serves an admin
  panel, and reverse-proxies public traffic into connected agents.
- **`proxypalagent`** — the client. Runs on the machine with the thing you want to expose.
  One argument: the local port.

```
proxypalagent 3000
```

…and `https://yourname.example.com` now serves whatever is on `localhost:3000`.

## How it works

```
                    :443                              :4040
  browser ──────────────────► proxypal ◄───────────────────── proxypalagent
   HTTPS                       server        wss + yamux            │
                                 │                                  │ HTTP
                                 │                                  ▼
                            SQLite (customers,                 localhost:3000
                             admins, sessions)
```

1. The agent dials `wss://<domain>:4040/_tunnel` with `Authorization: Bearer <token>`.
2. The server looks the token up in the `customers` table, resolving it to a **subdomain**.
3. The WebSocket is wrapped as a `net.Conn` and handed to [yamux](https://github.com/hashicorp/yamux),
   which multiplexes many logical streams over the single connection.
4. Public request to `foo.example.com` → host middleware matches the subdomain → server opens a
   yamux stream → `httputil.ReverseProxy` writes the request into it.
5. The agent accepts the stream, replays the request against `127.0.0.1:<port>`, writes the
   response back.

WebSocket upgrades through the tunnel are handled on a separate hijack path, so realtime apps
work too. One subdomain, one live tunnel — a second agent with the same token is rejected with
`409` until the first drops.

If the agent is connected but the local service is down, it flags the response with
`X-Proxypal-Local-Down` and the server swaps in `assets/public/tunnel_offline.html`.
If no agent is connected at all, the same page is served with `502`.

## Features

- **Wildcard subdomain routing** — one tunnel per customer, keyed on subdomain
- **Token auth** — 48-char URL-safe tokens, issued from the admin panel, revoked by deleting the customer
- **WebSocket passthrough** — full-duplex, not just plain HTTP
- **React admin panel** — create/list/delete customers, copy tokens, dark & light themes
- **Session auth** — HttpOnly + Secure cookies, bcrypt-hashed admin passwords, 7-day sessions
- **Hot cert reload** — the TLS cert is re-read from disk when its mtime changes, so certbot renewals land without a restart
- **Automatic SQLite backups** — `VACUUM INTO` on an interval *and* after N writes, with pruning
- **Auto-reconnect** — the agent retries with exponential backoff (1s → 60s)
- **Zero-config agent** — prompts for server URL + token on first run, caches to a JSON file beside itself

## Requirements

**Server**
- Go 1.25+
- Node 18+ (to build the frontend bundles)
- A domain with a **wildcard DNS A record** — both `example.com` and `*.example.com` → your VPS
- A **wildcard TLS certificate** (`*.example.com`) — Let's Encrypt via DNS-01 challenge
- Ports **443** and **4040** open

**Agent**
- Go 1.25+ to build. Nothing else — no config, no deps at runtime.

## Quickstart

### VPS (automated)

```bash
git clone git@github.com:jahsant/proxypal.git
cd proxypal
sudo ./setup.sh example.com you@example.com
```

Installs Go, Node, and certbot; issues a wildcard cert via DNS-01; builds both binaries; installs a systemd unit and a certbot renewal hook.

### Server

```bash
git clone https://github.com/jahsant/proxypal.git
cd proxypal

# frontend bundles → assets/public/
npm install
npm run build

# certs (wildcard!)
mkdir -p assets/certs
cp /etc/letsencrypt/live/example.com/fullchain.pem assets/certs/
cp /etc/letsencrypt/live/example.com/privkey.pem   assets/certs/

go build -o proxypal .
sudo ./proxypal
```

On first run there are no admins, so it prompts on the terminal for a username and password and
creates one. Then visit `https://example.com` and log in.

> `:443` needs root, or grant the binary the capability instead:
> `sudo setcap 'cap_net_bind_service=+ep' ./proxypal`

Create a customer in the panel — you get a **subdomain** and a **token**. Hand the token to
whoever is running the agent.

### Agent

```bash
cd tunnelagent
go build -o proxypalagent .

./proxypalagent 3000
```

First run prompts for:

- **server URL** — `wss://example.com:4040/_tunnel`
- **token** — the one from the admin panel

Both are saved to `proxypalagent_config.json` next to the binary (mode `0600`), so subsequent
runs are just `./proxypalagent 3000`.

## Configuration

Server settings live in `modules/conf/server.go`:

| Setting | Default | What it does |
| --- | --- | --- |
| `HTTPAddr` | `:443` | admin panel + public subdomain traffic |
| `AgentAddr` | `:4040` | tunnel handshake listener |
| `Domain` | `proxypal.site` | **apex domain — you must change this** |
| `Secure` | `true` | `Secure` flag on the session cookie |
| `Mode` | `debug` | `debug` = verbose logs; anything else = INFO and up |
| `TLSCertPath` / `TLSKeyPath` | `assets/certs/…` | wildcard cert + key |
| `TunnelPath` | `/_tunnel` | agent handshake endpoint |
| `DBPath` / `SchemaPath` / `BackupDir` | `database/…` | SQLite paths |
| `BackupIntervalSec` | `21600` | time-based backup (6h) |
| `BackupOpsEvery` | `1000` | write-count-based backup trigger |
| `BackupKeep` | `50` | backups retained before pruning |

Per-module tunables (timeouts, buffer sizes, ID lengths, validation bounds, bcrypt cost) live in
each package's own `config.go`.

## API

All under `/api/v1`. Everything except `/login` requires the session cookie.

| Method | Path | Purpose |
| --- | --- | --- |
| `POST` | `/login` | admin login → sets session cookie |
| `POST` | `/logout` | invalidate session |
| `GET` | `/me` | current admin |
| `GET` | `/customers` | list customers |
| `POST` | `/customers` | create customer → returns token |
| `DELETE` | `/customers/:id` | delete customer (kills their access) |
| `GET` | `/uiprefs` | read UI prefs |
| `PUT` | `/uiprefs/theme` | set theme |

Agent-facing (port 4040): `GET /_tunnel` — WebSocket upgrade, Bearer token.

## Project layout

```
main.go                  wires both Echo servers, graceful shutdown
modules/
  admin/                 admins, customers, login, token issuance
  tunnel/                WS handshake, yamux, reverse proxy, WS passthrough
  session/               cookie sessions
  middleware/            auth, host routing, HSTS, recover, request logs
  conf/                  server settings + TLS cert cache
  dbutil/                SQLite, schema, backups
  cryptoutil/            bcrypt
  random/                CSPRNG ID + token generation
  logger/                levelled colour logger, prompts, banner
  router/                declarative route registration
  cookies/ uiprefs/
assets/
  src/                   React + Tailwind source
  public/                built bundles (served by the server)
  certs/                 TLS cert + key (gitignored)
database/
  schema.sql             applied on boot, idempotent
tunnelagent/             the client — separate Go module, separate binary
```

## Development

```bash
npm run dev     # esbuild + tailwind in watch mode
go run .
```

## Security

- Admin passwords are bcrypt (cost 12); the hash never leaves the server.
- Customer tokens are 48 chars of CSPRNG URL-safe alphabet. They are shown in the panel because
  the customer needs them — treat them as passwords.
- Session cookies are `HttpOnly`, `SameSite=Lax`, and `Secure`, scoped to the apex domain.
- HSTS is set on the admin server.
- **Anyone with a token can expose any local port through your domain.** Only issue tokens to
  people you trust, and delete the customer to revoke.
- Don't commit `assets/certs/`, `database/`, or `tunnelagent/proxypalagent_config.json`.
  The included `.gitignore` covers all three.

## License

MIT