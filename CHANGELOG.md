# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.8] - 2026-12-20

### Added
- Live client config preview endpoint (`POST /api/v1/profiles/preview`) and「配置预览」tab in the routing profile editor (replacing the internal IR source view), supporting `mihomo` / `singbox` / `surge` / `quanx` previews against real subscriptions/collections or built-in sample nodes.
- One-click「复制方案」(clone profile) action on routing profile cards (`web/pages/profiles.js`).
- Cross-client base template sync (`web/core/template_sync.js`,「同步到其他平台」) for DNS, IPv6, and log-level across `mihomo` / `singbox` / `surge` / `quanx`, with `#policy` suffix stripping, `dhcp://` filtering, and QuanX DoH bootstrap fallback (`server=223.5.5.5`).

### Fixed
- Added `?nocache=true` cache-bypass support to `POST /api/v1/rulesets/{id}/preview` and `POST /api/v1/subscriptions/{id}/preview`, plus explicit success/error toast feedback on manual refresh, converter file download, template clear, and manual profile preview refresh.

## [0.1.7] - 2026-12-17

### Added
- Bilingual client import guides (`doc/09-client-import-guide.md`, `doc/09-client-import-guide.zh-CN.md`) and a dedicated「客户端导入指南」tab in the Web Console (`web/pages/docs.js`).
- Lossless-append workflow for Quantumult X in the share distribution modal (`web/pages/shares.js`): one-click `add-resource` (`server_remote` + `filter_remote`) plus a「复制 `[policy]` 策略段」button generating `server-tag-regex` policy groups without overwriting local QuanX configs.

### Changed
- Automatically populated default per-client `BaseTemplates` (`mihomo`, `singbox`, `surge`, and `quanx` including `[general]` + `[dns]`) on profile create/import/update and in the Web Console editor (`internal/model/profile.go`, `internal/service/stateful.go`, `web/pages/profiles.js`).
- Kept `quanx.Producer` strictly compositional at fetch time by removing implicit `[general]`/`[dns]` fallback injection (`internal/producer/quanx/quanx.go`).

## [0.1.6] - 2026-12-17

### Changed
- Refactored the share distribution modal (`web/pages/shares.js`) to dynamically adapt links, rule-expand toggle, and one-click client import actions (Clash / Mihomo, sing-box, Surge, Quantumult X, Shadowrocket) to the selected target platform; defaulted to a single primary link card with a collapsible external node source (`/nodes`) toggle and removed the standalone `/rules` row from the UI.

## [0.1.5] - 2026-12-17

### Fixed
- Fixed Quantumult X `[policy]` syntax errors when `url-latency-benchmark` / `available` / `round-robin` groups contain `direct`, `reject`, or unsupported protocol proxies by filtering invalid members and degrading empty auto-selection groups to `static=<name>, direct`.

## [0.1.4] - 2026-12-17

### Added
- Separate one-click **Shadowrocket 配置** (`shadowrocket://config/add/...`) import button alongside **Shadowrocket 节点** in the share distribution modal when a routing profile is bound.

### Changed
- Refreshed Web Console visual theme with a Linear-inspired neutral obsidian/paper-white surface ladder, recessed input depth, weight-600 display ceiling, tightened `6/8/12/16px` corner radii, and restrained protocol badges.
- Refactored `Dockerfile` (multi-stage `runtime-base` / `prebuilt` / `final`) and `.github/workflows/release.yml` so CI compiles Go binaries once in the `release` job and reuses prebuilt Linux binaries to build multi-arch GHCR Docker images.

### Fixed
- Fixed Quantumult X one-click import link in the share distribution modal by using valid `quantumult-x:///add-resource` (`server_remote`) instead of the unsupported `update-configuration` `{ configuration }` payload.

## [0.1.3] - 2026-12-16

### Fixed
- Normalize equivalent rule types (`DEST-PORT`/`DST-PORT`, `HOST-WILDCARD`/`DOMAIN-WILDCARD`, `SRC-IP`/`SRC-IP-CIDR`, etc.) and filter unsupported client-specific rule types (such as `URL-REGEX` and `USER-AGENT` for Clash/Mihomo) across Clash/Mihomo, Surge, and Quantumult X outputs.

## [0.1.2] - 2026-12-16

### Added
- Collection node preview endpoint (`POST /api/v1/collections/{id}/preview`) and preview modal in the Web Console showing node counts, merged traffic info, and upstream source labels.
- Multi-ruleset binding (`ruleset_ids`) per policy group in routing profiles (supported in both `inline` and `provider` modes).
- Optional "Save rulesets to library" (`save_rulesets`) when importing profiles, automatically deduplicating remote rulesets by URL and merging consecutive refs targeting the same policy group.
- One-click Quantumult X import link in share distribution modal.
- CLI version (`-v`, `--version`, `version`) and structured help (`-h`, `--help`, `help`) output.

### Changed
- Unified UI copy ("添加规则集", "导入方案") and added `Content-Disposition` filename header (using share name) on `/s/{token}` responses.
- Optimized GitHub Actions workflows with `paths-ignore` for doc-only changes and Buildx GHA caching.

### Fixed
- Fixed one-click client import links in share modal using the currently selected preview target instead of each client's native target format.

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

[Unreleased]: https://github.com/du0wen/super-sub/compare/v0.1.8...HEAD
[0.1.8]: https://github.com/du0wen/super-sub/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/du0wen/super-sub/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/du0wen/super-sub/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/du0wen/super-sub/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/du0wen/super-sub/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/du0wen/super-sub/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/du0wen/super-sub/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/du0wen/super-sub/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/du0wen/super-sub/releases/tag/v0.1.0
