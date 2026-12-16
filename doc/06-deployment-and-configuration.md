# 06. Deployment & Configuration Guide

English | [简体中文](06-deployment-and-configuration.zh-CN.md) | [Back to README](../README.md)

## Deployment Options

### 1. Docker & Docker Compose (Recommended)

```bash
# Pull prebuilt multi-arch image from GHCR (use :edge for main branch builds)
docker run -d --name super-sub -p 25500:25500 -v "$(pwd)/data:/data" ghcr.io/du0wen/super-sub:latest

# Or start with Docker Compose
docker compose up -d
```

Default volume mapping `./data:/data` persists `super-sub.db` across container restarts, and the container runs as non-root user `supersub` with built-in `/healthz` checks.

### 2. Binary Deployment (`systemd`)

Build the binary (`make build`) and place `bin/super-sub`, `web/`, `api/openapi.yaml`, and `config.yaml` in `/opt/super-sub`:

```ini
[Unit]
Description=super-sub subscription service
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=/opt/super-sub
ExecStart=/opt/super-sub/super-sub -config /opt/super-sub/config.yaml -mode full -web-dir /opt/super-sub/web
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
```

### 3. Reverse Proxy (Nginx Example)

```nginx
server {
    listen 443 ssl http2;
    server_name sub.example.com;

    location / {
        proxy_pass http://127.0.0.1:25500;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Configuration Reference

Full example: [`../configs/config.example.yaml`](../configs/config.example.yaml). CLI flags override YAML settings.

| YAML Key | CLI Flag | Default | Description |
| :--- | :--- | :--- | :--- |
| `mode` | `-mode` | `stateless` | `stateless` or `full` |
| `listen` | `-listen` | `0.0.0.0` | Listen address |
| `port` | `-port` | `25500` | Listen port |
| `db_path` | `-db` | `./super-sub.db` | SQLite database path (`full` mode) |
| `web_dir` | `-web-dir` | `""` | Static Web UI directory (e.g. `web`) |
| `api_token` | — | `""` | Bearer token protecting `/api/v1/*` |
| `log_level` | — | `info` | `debug`, `info`, `warn`, `error` |
| `cors_allowed_origins` | — | `["*"]` | Allowed CORS origins |
| `fetcher.timeout` | — | `15s` | Upstream HTTP request timeout |
| `fetcher.max_download_size` | — | `10485760` | Max upstream response size (10MB) |
| `fetcher.allow_private_ip` | `-allow-private-ip` | `false` | Allow private/loopback IP fetching |
| `fetcher.proxy_url` | — | `""` | Optional upstream HTTP/SOCKS5 proxy |
| `fetcher.user_agent` | — | `clash.meta/1.18.0` | Default upstream `User-Agent` |
| `cache.enabled` | — | `true` | Enable in-memory TTL cache |
| `cache.sub_ttl` | — | `60s` | Subscription cache TTL |
| `cache.ruleset_ttl` | — | `6h` | Ruleset cache TTL |
| `js.enabled` | — | `true` | Enable `goja` JS sandbox |
| `js.timeout` | — | `2s` | Script execution timeout |
| `profile.max_rulesets` | — | `64` | Max rulesets per profile |
| `profile.max_rules` | — | `50000` | Max total rules per profile |

## Production Security Checklist

1. **Set `api_token`** whenever exposing `super-sub` beyond localhost so `/api/v1/*` cannot be modified anonymously.
2. **Keep `fetcher.allow_private_ip: false`** unless you explicitly need to fetch LAN/localhost subscriptions.
3. **Terminate TLS at a reverse proxy** (Nginx/Caddy/Traefik) when serving `/s/{token}/*` over the public internet.
4. **Back up `./data/super-sub.db`** periodically in `full` mode.
