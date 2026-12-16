# 02. Feature List & Compatibility Matrix

English | [简体中文](02-features.zh-CN.md) | [Back to README](../README.md)

## Feature Checklist

### Core Subscription Conversion
- [x] Stateless URL-to-config conversion (`GET/HEAD /convert/config`)
- [x] Multi-subscription URL aggregation (`|`-separated or repeated `url` parameters)
- [x] Node-only extraction & processing (`GET/HEAD /convert/nodes`)
- [x] Ruleset fetching & format conversion (`GET/HEAD /convert/rules`)
- [x] Custom Pongo2 base template rendering (`POST /convert/template`)
- [x] Automatic `User-Agent` client target detection (`target=auto` or omitted)
- [x] Upstream `Subscription-Userinfo` header parsing & forwarding

### Managed Subscriptions & Collections (Full Mode)
- [x] Remote & local (manual URI/YAML) subscription management
- [x] Live node preview modal with search filtering and upstream traffic/expiry display
- [x] Subscription cloning, refresh, editing, and deletion
- [x] Collections combining multiple subscriptions with collection-level processing steps
- [x] Clean domain separation: subscriptions/collections handle nodes only; rule profiles are bound at Share Links or Quick Converter

### Node Processing & Scripting
- [x] Ordered visual step pipeline: useless node filter, regex include/exclude, type filter, region filter, flag emoji add/remove, regex rename, append protocol type, deduplication, name sort, protocol parameter overrides (`udp`, `tfo`, `scv`)
- [x] JavaScript sandbox (`goja`) with timeout protection (`js.timeout`)
- [x] Unified `operator(proxies, args)` script interface for filtering, rewriting, and custom logic
- [x] Snapshot-on-reference semantics (editing a global script does not silently mutate existing subscriptions)

### Rulesets, Rule Profiles & Templates
- [x] Custom rulesets and remote rulesets
- [x] Rule merge capability (`extra_rules`) layered on top of remote rulesets
- [x] Ordered ruleset matching with drag-and-drop reordering in Rule Profiles
- [x] Third-party profile import (ACL4SSR `.ini`, Clash/Mihomo YAML, Surge `.conf`, Sing-box JSON)
- [x] Pongo2 base template presets & custom template rendering

### Share Distribution & Operations
- [x] Tokenized share links (`/s/{token}/`, `/s/{token}/nodes`, `/s/{token}/rules`)
- [x] Client target selector (`auto`, `mihomo`, `singbox`, `surge`, `quanx`, `mixed`, `uri`, `json`) & QR code generation
- [x] Optional token expiration (`expires_at`)
- [x] Built-in OpenAPI 3.1 contract (`/openapi.yaml`) and interactive Docs page
- [x] Cache flush API (`POST /api/v1/cache/flush`) & optional `api_token` protection

## Protocol Support Matrix

| Protocol | `ProxyType` | URI Parser | Clash/Mihomo | Sing-box | Surge | QuanX |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: |
| Shadowsocks | `ss` | Yes | Yes | Yes | Yes | Yes |
| ShadowsocksR | `ssr` | Yes | Yes | — | — | Yes |
| VMess | `vmess` | Yes | Yes | Yes | Yes | Yes |
| VLESS | `vless` | Yes | Yes | Yes | — | Yes |
| Trojan | `trojan` | Yes | Yes | Yes | Yes | Yes |
| Hysteria2 | `hysteria2` | Yes | Yes | Yes | Yes | — |
| Hysteria | `hysteria` | — | Yes | Yes | — | — |
| TUIC | `tuic` | — | Yes | Yes | Yes | — |
| WireGuard | `wireguard` | — | Yes | Yes | Yes | — |
| Snell | `snell` | — | Yes | — | Yes | — |
| AnyTLS | `anytls` | — | Yes | Yes | — | — |
| Mieru | `mieru` | — | Yes | — | — | — |
| SOCKS5 / HTTP / HTTPS | `socks5`, `http`, `https` | — | Yes | Yes | Yes | Yes |

## Output Targets & User-Agent Auto-Detection

| Target | Aliases | Matched `User-Agent` Keywords |
| :--- | :--- | :--- |
| `mihomo` | `clash`, `clashmeta`, `clash.meta`, `meta`, `stash` | `clash`, `mihomo`, `stash`, `verge`, `flclash` |
| `singbox` | `sing-box` | `sing-box`, `sfa`, `sfi`, `sfm`, `sft` |
| `surge` | `surfboard` | `surge`, `surfboard` |
| `quanx` | `quantumultx`, `qx` | `quantumult`, `quanx` |
| `mixed` | `v2ray`, `v2`, `shadowrocket` | `shadowrocket`, `v2ray`, `nekobox`, `nekoray` (and default fallback) |
| `uri` | — | Explicit `?target=uri` |
| `json` | — | Explicit `?target=json` |
