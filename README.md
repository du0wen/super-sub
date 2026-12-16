# super-sub

A unified proxy subscription manager and converter written in Go, combining the modern protocol support & pipeline orchestration of Sub-Store with the stateless conversion & rule engine capabilities of subconverter.

## Architecture (Phase 1)

- `internal/model`: Canonical Proxy IR, SubscriptionInfo, Profile & Rule IR
- `internal/fetcher`: Concurrent HTTP fetcher with SSRF protection, `singleflight`, and TTL cache
- `internal/parser`: Multi-protocol & multi-format parsers (URI, Clash/Mihomo YAML, Surge)
- `internal/pipeline`: Node processing pipeline (filters & operators)
- `internal/producer`: Target format producers (Mihomo/Clash, Sing-box, Surge, URI/V2Ray/Mixed, JSON)
- `internal/service`: Unified conversion service
- `internal/server`: `chi`-based HTTP server (`/convert/*`, `/s/{token}/*`, `/api/v1/*`)

## Quickstart

```bash
# Build
make build

# Run in stateless mode
./bin/super-sub -mode stateless -port 25500
```

### Example `/convert/config` Request

```bash
curl "http://127.0.0.1:25500/convert/config?target=mihomo&url=ss%3A%2F%2FYWVzLTEyOC1nY206dGVzdA%3D%3D%40192.0.2.1%3A8888%23HK-Node&emoji=true"
```
