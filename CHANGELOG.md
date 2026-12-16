# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.1] - 2026-12-16

### Added
- Bilingual documentation suite (`doc/` and `docs/`) and automated multi-arch (`linux/amd64`, `linux/arm64`) GHCR Docker image publishing on `main` and release tags.

### Removed
- Internal `web-functional-design.md` draft from repository.

## [0.1.0] - 2026-12-16

### Added
- Dual operating modes: `stateless` (`/convert/*`) and `full` (SQLite persistence, `/s/{token}/*`, `/api/v1/*`).
- Multi-protocol parsers for URI lists (`ss`, `ssr`, `vmess`, `vless`, `trojan`, `hysteria2`, etc.), Clash/Mihomo YAML, and Surge configurations.
- Target format producers for Mihomo (`mihomo`/`clash`), Sing-box (`singbox`), Surge (`surge`/`surfboard`), Quantumult X (`quanx`), Mixed/V2Ray Base64 (`mixed`), plain URI (`uri`), and JSON (`json`), with `User-Agent` auto-detection.
- Composable node processing pipeline (filters, emoji, regex rename, deduplication, sort, protocol overrides) and `goja` JavaScript sandbox (`operator(proxies, args)`).
- Ruleset & rule profile engine with third-party profile import (ACL4SSR / Clash / Surge / Sing-box), rule merging, ordered ruleset matching, and Pongo2 base template rendering.
- Zero-build native ES Module Web Console (`web/`) with interactive OpenAPI 3.1 documentation viewer.
- Concurrent HTTP fetcher with SSRF protection, `singleflight` deduplication, and TTL caching.

[Unreleased]: https://github.com/du0wen/super-sub/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/du0wen/super-sub/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/du0wen/super-sub/releases/tag/v0.1.0
