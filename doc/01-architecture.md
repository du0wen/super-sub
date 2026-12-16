# 01. System Architecture & Design

English | [简体中文](01-architecture.zh-CN.md) | [Back to README](../README.md)

## Overview

`super-sub` is a Go-based proxy subscription manager and converter. It unifies two complementary workflows:
- **Stateless Conversion** (inspired by `subconverter`): fetch upstream subscription URLs, normalize nodes into an intermediate representation (IR), run a processing pipeline, apply a rule profile / base template, and emit a client-ready configuration.
- **Stateful Management** (inspired by `Sub-Store`): persist managed subscriptions, collections, reusable JS scripts, rulesets, rule profiles, and share tokens in SQLite, exposing both REST management APIs (`/api/v1/*`) and short share endpoints (`/s/{token}/*`).

## High-Level Layered Architecture

```mermaid
flowchart TB
    Client["Proxy Clients / Browsers / curl"] --> Router["chi HTTP Router (internal/server)"]
    Router --> WebUI["Zero-Build Web Console (web/)"]
    Router --> Stateless["Stateless Endpoints (/convert/*)"]
    Router --> Share["Share Endpoints (/s/{token}/*)"]
    Router --> Admin["Management API (/api/v1/*)"]

    Stateless --> ConvertSvc["ConvertService (internal/service)"]
    Share --> StatefulSvc["StatefulService (internal/service)"]
    Admin --> StatefulSvc
    StatefulSvc --> ConvertSvc
    StatefulSvc --> Store["SQLite Store (internal/store/sqlite)"]

    ConvertSvc --> Fetcher["HTTP Fetcher + SSRF Guard + singleflight + TTL Cache"]
    ConvertSvc --> Parser["Parsers: URI / Clash YAML / Surge"]
    ConvertSvc --> Pipeline["Processing Pipeline + goja JS Sandbox"]
    ConvertSvc --> Profile["Rule Profile Engine + Ruleset Merger + Pongo2 Renderer"]
    ConvertSvc --> Producer["Producers: Mihomo / Sing-box / Surge / QuanX / URI / JSON"]
```

## Dual Operating Modes

| Aspect | Stateless Mode (`-mode stateless`) | Full Mode (`-mode full`) |
| :--- | :--- | :--- |
| Database | Not required | SQLite (`modernc.org/sqlite`, pure Go, no CGO) |
| Conversion API (`/convert/*`) | Enabled | Enabled |
| Share Links (`/s/{token}/*`) | Disabled | Enabled |
| Management API (`/api/v1/*`) | Only `/api/v1/cache/flush` | Full CRUD + preview + cache flush |
| Web Console (`-web-dir web`) | Overview, Quick Converter, Tool Lab, Docs | All 10 pages enabled |

## Core Subsystems

### 1. Canonical Intermediate Representation (`internal/model`)
- **`Proxy`**: Protocol-agnostic node model covering `ProxyType` (`ss`, `ssr`, `vmess`, `vless`, `trojan`, `tuic`, `hysteria`, `hysteria2`, `wireguard`, `snell`, `anytls`, `mieru`, `socks5`, `http`, `https`), `TriBool` (`TriUnset`, `TriTrue`, `TriFalse`), `TransportConfig`, `TLSConfig` (including `RealityConfig`), and protocol-specific option structs.
- **`Rule` & `Ruleset`**: Normalized rule entries (`DOMAIN`, `DOMAIN-SUFFIX`, `DOMAIN-KEYWORD`, `IP-CIDR`, `IP-CIDR6`, `GEOIP`, `MATCH`, etc.) and ordered ruleset references.
- **`Profile`**: Proxy groups, ordered ruleset bindings, and optional base template reference.
- **`SubInfo`**: Upstream `Subscription-Userinfo` metadata (upload, download, total, expire).

### 2. Concurrent Fetcher & Security (`internal/fetcher`)
- **SSRF Protection**: Resolves hostnames and blocks loopback, private, and link-local IP ranges by default (`allow_private_ip: false`).
- **Request Deduplication (`singleflight`)**: Prevents duplicate upstream HTTP fetches under concurrent requests for the same URL.
- **TTL Cache**: Separate configurable TTLs for subscriptions (`sub_ttl`, default `60s`) and rulesets (`ruleset_ttl`, default `6h`), plus download size limits (`max_download_size`, default `10MB`).

### 3. Parsers, Pipeline, JS Sandbox & Producers
- **Parsers (`internal/parser`)**: Auto-detects and decodes Base64/plain URI lists, Clash/Mihomo YAML, and Surge `.conf` profiles.
- **Pipeline (`internal/pipeline`)**: Chains `Processor` stages sequentially (`Process(ctx, []model.Proxy)`).
- **JS Sandbox (`internal/jsruntime`)**: Runs user scripts in an isolated `goja` VM with configurable execution timeout (`js.timeout`, default `2s`).
- **Producers (`internal/producer`)**: Emits target client formats and infers targets from HTTP `User-Agent` when `target=auto` or omitted.

### 4. SQLite Persistence (`internal/store/sqlite`)
In `full` mode, migrations (`001_init.sql`, `002_rulesets.sql`) initialize six core tables:
- `subscriptions`: Managed remote or local node sources (`operators_json` stores snapshot processing steps).
- `collections`: Aggregated views combining multiple subscriptions with collection-level processing steps.
- `operators`: Reusable JavaScript scripts (`kind`, `spec_json`, `description`).
- `rulesets`: Custom or remote rulesets with `extra_rules_json` for rule merging.
- `profiles`: Rule profiles (`profile_json`) containing proxy groups, ordered rulesets, and base template configuration.
- `share_tokens`: Tokenized distribution links binding a subscription or collection with a target rule profile and optional expiration.

### 5. Zero-Build Web Console (`web/`)
The frontend uses native browser ES Modules (`web/main.js`, `web/core/*`, `web/pages/*`) and precompiled `web/styles.css` with zero Node.js or bundler dependencies, served directly by `chi` when `-web-dir` is configured.
