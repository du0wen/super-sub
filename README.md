# super-sub

[![CI](https://github.com/du0wen/super-sub/actions/workflows/ci.yml/badge.svg)](https://github.com/du0wen/super-sub/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/du0wen/super-sub?display_name=tag)](https://github.com/du0wen/super-sub/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/du0wen/super-sub)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

English | [简体中文](README.zh-CN.md)

A unified proxy subscription manager and converter written in Go, combining the modern protocol support & pipeline orchestration of Sub-Store with the stateless conversion & rule engine capabilities of subconverter.

## Features

- **Dual Operating Modes**:
  - **Stateless Mode (`stateless`)**: Zero-database subscription conversion, node extraction, ruleset conversion, and template rendering via `/convert/*`.
  - **Full Mode (`full`)**: SQLite-backed management for managed subscriptions, collections, processing scripts, rulesets, rule profiles, and tokenized share links (`/s/{token}/*` + `/api/v1/*`).
- **Multi-Protocol & Multi-Target Support**:
  - Parses URI lists (`ss`, `ssr`, `vmess`, `vless`, `trojan`, `hysteria2`, etc.), Clash/Mihomo YAML, and Surge configurations.
  - Produces configurations for Mihomo (Clash Meta), Sing-box, Surge / Surfboard, Quantumult X, Mixed/V2Ray (Base64 URI), plain URI, and JSON, with automatic `User-Agent` target detection.
- **Composable Node Processing Pipeline & JS Sandbox**:
  - Built-in filters and steps: useless node filtering, region/type/regex filtering, flag emoji add/remove, regex rename, append protocol type, deduplication, sorting, and protocol parameter overrides.
  - Built-in `goja` JavaScript sandbox with timeout control, supporting custom `operator(proxies, args)` scripts.
- **Rulesets, Rule Profiles & Templates**:
  - Supports remote & custom rulesets with rule merging and ordered matching.
  - Supports importing third-party rule profiles (e.g., ACL4SSR / Clash / Surge / Sing-box) and rendering configurations with Pongo2 base templates.
- **Zero-Build Web Console**:
  - Native ES Modules + precompiled CSS served directly from `web/` (no Node.js or build step required), including an interactive OpenAPI viewer in the Docs page.
- **Security & Performance**:
  - Concurrent HTTP fetcher with SSRF private-IP protection, `singleflight` deduplication, configurable TTL cache, and optional API token protection for `/api/v1/*`.

## Supported Target Formats

| Target (`target`) | Aliases | Client / Format |
| :--- | :--- | :--- |
| `mihomo` | `clash`, `clashmeta`, `clash.meta`, `meta`, `stash` | Mihomo / Clash Meta / Clash Verge / Stash (YAML) |
| `singbox` | `sing-box` | sing-box (JSON) |
| `surge` | `surfboard` | Surge / Surfboard |
| `quanx` | `quantumultx`, `qx` | Quantumult X |
| `mixed` | `v2ray`, `v2`, `shadowrocket` | Base64-encoded URI list (V2Ray / Shadowrocket / NekoBox) |
| `uri` | — | Plain-text URI list (one node per line) |
| `json` | — | Structured JSON node list |

## Quick Start

### Build from Source

Requires Go `1.26+`.

```bash
# Build binary to bin/super-sub
make build

# Run in Full Mode with Web Console (SQLite + /s/{token} + /api/v1/*)
./bin/super-sub -mode full -port 25500 -web-dir web

# Or run in Stateless Mode with Web Console
./bin/super-sub -mode stateless -port 25500 -web-dir web
```

Using `Makefile` shortcuts directly:

```bash
make run-full       # go run ./cmd/super-sub -mode full -web-dir web
make run-stateless  # go run ./cmd/super-sub -mode stateless -web-dir web
```

Once started, open `http://127.0.0.1:25500` in your browser to access the Web Console.

### Docker & Docker Compose

```bash
# Pull & run the multi-arch image from GHCR (use :edge for main branch builds)
docker run -d --name super-sub -p 25500:25500 -v "$(pwd)/data:/data" ghcr.io/du0wen/super-sub:latest

# Or start with Docker Compose (persists SQLite data to ./data)
docker compose up -d
```

Or build locally from source:

```bash
docker build -t super-sub:latest .
docker run -d --name super-sub -p 25500:25500 -v "$(pwd)/data:/data" super-sub:latest
```

## Configuration & CLI Flags

See [`configs/config.example.yaml`](configs/config.example.yaml) for a full configuration example. CLI flags override values from the YAML config file:

| Flag | Default / Example | Description |
| :--- | :--- | :--- |
| `-config` | `""` | Path to YAML configuration file |
| `-mode` | `stateless` | Server mode: `stateless` or `full` |
| `-listen` | `0.0.0.0` | Listen host |
| `-port` | `25500` | Listen port |
| `-web-dir` | `""` | Path to static Web UI directory (e.g. `web`) |
| `-db` | `./super-sub.db` | SQLite database path (`full` mode only) |
| `-allow-private-ip` | `false` | Allow fetcher to access private/local IPs (disables SSRF private IP block) |

## API Overview

Full OpenAPI 3.1 specification is available at [`api/openapi.yaml`](api/openapi.yaml) (and served at `GET /openapi.yaml` when running).

### Stateless & System Endpoints

- `GET /healthz` — Health check
- `GET /version` — Build & mode info
- `GET /openapi.yaml` — OpenAPI 3.1 contract
- `GET|HEAD /convert/config` — Convert subscription URL(s) into a target client configuration
- `GET|HEAD /convert/nodes` — Extract and process node list only
- `GET|HEAD /convert/rules` — Fetch and convert ruleset(s)
- `POST /convert/template` — Render a custom Pongo2 base template with proxies and rules

Example `/convert/config` request:

```bash
curl "http://127.0.0.1:25500/convert/config?target=mihomo&url=ss%3A%2F%2FYWVzLTEyOC1nY206dGVzdA%3D%3D%40192.0.2.1%3A8888%23HK-Node&emoji=true"
```

### Full Mode Endpoints (`-mode full`)

- `GET|HEAD /s/{token}/` — Serve shared subscription config (auto-detects client from `User-Agent` or `?target=`)
- `GET|HEAD /s/{token}/nodes` — Serve processed nodes for a share token
- `GET|HEAD /s/{token}/rules` — Serve rules for a share token
- `/api/v1/*` — Management REST API (subscriptions, collections, scripts, rulesets, profiles, share tokens, and `POST /api/v1/cache/flush`; protected by `api_token` when configured)

## Project Structure

```text
.
├── api/openapi.yaml               # OpenAPI 3.1 specification
├── cmd/super-sub/main.go          # Application entrypoint
├── configs/config.example.yaml    # Example YAML configuration
├── internal/
│   ├── config/                    # Config loading & CLI overrides
│   ├── fetcher/                   # Concurrent HTTP fetcher, SSRF guard, TTL cache
│   ├── jsruntime/                 # goja JS sandbox & hook execution
│   ├── model/                     # Canonical Proxy, Rule, Profile, SubInfo IR
│   ├── parser/                    # URI, Clash/Mihomo YAML, Surge parsers
│   ├── pipeline/                  # Filters & node processing steps
│   ├── producer/                  # Mihomo, Sing-box, Surge, QuanX, URI, JSON producers
│   ├── profile/                   # Rule profile engine, third-party import, Pongo2 renderer
│   ├── ruleset/                   # Ruleset parser & converter
│   ├── server/                    # chi HTTP router, handlers, middleware
│   ├── service/                   # Stateless & stateful conversion services
│   └── store/sqlite/              # SQLite persistence & migrations
├── testdata/                      # Sample subscriptions, rulesets & profiles
└── web/                           # Zero-build ES Module Web Console
```

## Development & Testing

```bash
make vet        # Run static analysis (go vet ./...)
make test       # Run all unit & integration tests (go test -v ./...)
make test-race  # Run tests with Go race detector (go test -race -v ./...)
make tidy       # Tidy Go module dependencies
```

## Contributing, Security & License

- **Contributing**: See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines and pull request workflow.
- **Security**: See [SECURITY.md](SECURITY.md) for security controls and how to report vulnerabilities privately.
- **Changelog**: See [CHANGELOG.md](CHANGELOG.md) for notable changes.
- **License**: Released under the [MIT License](LICENSE).

## Documentation

| # | Document | Description |
| :--- | :--- | :--- |
| 01 | [System Architecture & Design](doc/01-architecture.md) | Layered architecture, dual modes, IR, fetcher, SQLite schema |
| 02 | [Feature List & Compatibility Matrix](doc/02-features.md) | Feature checklist, protocol matrix, UA auto-detection |
| 03 | [Node Processing Pipeline & Scripting](doc/03-pipeline-and-scripts.md) | Built-in pipeline steps and `goja` JS `operator(proxies, args)` guide |
| 04 | [Rulesets, Rule Profiles & Base Templates](doc/04-rules-profiles-and-templates.md) | Ruleset merging, third-party imports, Pongo2 rendering |
| 05 | [HTTP API Reference](doc/05-api-reference.md) | System, `/convert/*`, `/s/{token}/*`, and `/api/v1/*` endpoints |
| 06 | [Deployment & Configuration Guide](doc/06-deployment-and-configuration.md) | Docker, `systemd`, reverse proxy, config & CLI flags |
| 07 | [Web Console User Guide](doc/07-web-console-guide.md) | Console pages, domain separation, and backend token setup |
| 08 | [Developer & Extension Guide](doc/08-development-and-extension.md) | Extending parsers, producers, pipeline steps, and Web UI |
| 09 | [Client Import Guide](doc/09-client-import-guide.md) | Per-client import steps, URL Schemes, and troubleshooting |
