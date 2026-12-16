# 04. Rulesets, Rule Profiles & Base Templates

English | [简体中文](04-rules-profiles-and-templates.zh-CN.md) | [Back to README](../README.md)

## Rulesets (`internal/ruleset`)

A ruleset supplies routing rules (`DOMAIN`, `DOMAIN-SUFFIX`, `DOMAIN-KEYWORD`, `IP-CIDR`, `IP-CIDR6`, `GEOIP`, `MATCH`, etc.) to a Rule Profile.

### Custom vs. Remote Rulesets
- **Custom Rulesets**: Manually maintained rule lists stored directly in SQLite.
- **Remote Rulesets**: Fetched from upstream URLs (Clash YAML `payload:`, Surge/ACL4SSR `.list`, etc.) with TTL caching (`ruleset_ttl`, default `6h`).

### Rule Merging (`extra_rules`)
On top of any remote ruleset, `super-sub` supports **Rule Merging**: you can append/overlay custom rules (`extra_rules_json`) directly on the remote ruleset without forking the upstream repository.

### Ordered Matching
Rule evaluation is order-sensitive (top-to-bottom first match). In the Web Console's Rule Profile editor, you can drag-and-drop ruleset bindings to adjust their exact matching priority.

## Rule Profiles (`internal/profile`)

A **Rule Profile** defines:
- **Proxy Groups**: e.g., `select`, `url-test`, `fallback`, `load-balance`, with member filters/regexes.
- **Ordered Ruleset Bindings**: maps each ruleset (or inline rule) to a target proxy group / policy.
- **Optional Base Template**: client-specific skeleton configuration.

### Importing Third-Party Profiles
`super-sub` can import external rule configurations via `POST /api/v1/profiles/import` (and `/api/v1/profiles/import-acl4ssr`) from:
- **ACL4SSR / subconverter `.ini`**
- **Clash / Mihomo YAML**
- **Surge `.conf`**
- **Sing-box JSON**

## Base Templates & Pongo2 Rendering

Base templates provide the top-level client configuration skeleton (DNS, tun, general settings, etc.) into which generated `proxies`, `proxy_groups`, and `rules` are injected.

`super-sub` uses an isolated, memory-only **Pongo2** (`Jinja2`/`Inja`-compatible) renderer (`internal/profile/template.go`):
- Filesystem `{% include %}` is disabled (`noopLoader`) for security.
- Built-in safe helper functions:
  - `default(val, fallback)` — returns `fallback` when `val` is `nil` or blank string
  - `trim(str)` — `strings.TrimSpace`
  - `lower(str)` — `strings.ToLower`
  - `upper(str)` — `strings.ToUpper`

You can test or render custom templates directly via `POST /convert/template`.
