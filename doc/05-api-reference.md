# 05. HTTP API Reference

English | [简体中文](05-api-reference.zh-CN.md) | [Back to README](../README.md)

The authoritative OpenAPI 3.1 contract is maintained at [`../api/openapi.yaml`](../api/openapi.yaml) and served live at `GET /openapi.yaml`.

## Authentication (`/api/v1/*`)

When `api_token` is configured in `config.yaml`, all `/api/v1/*` endpoints require authentication via:
- `Authorization: Bearer <api_token>`

Stateless conversion (`/convert/*`) and share links (`/s/{token}/*`) do not use `api_token`.

## System Endpoints

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/healthz` | Returns `{"status":"ok"}` |
| `GET` | `/version` | Returns version and running mode (`super-sub <ver> (mode=<mode>)`) |
| `GET` | `/openapi.yaml` | Serves the OpenAPI 3.1 specification |

## Stateless Conversion Endpoints

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET`, `HEAD` | `/convert/config` | Fetch subscription URL(s), process nodes, apply profile/template, emit client config |
| `GET`, `HEAD` | `/convert/nodes` | Fetch and process nodes only |
| `GET`, `HEAD` | `/convert/rules` | Fetch and convert rulesets |
| `POST` | `/convert/template` | Render a custom Pongo2 template |

### Common Query Parameters (`/convert/config`, `/convert/nodes`)

| Parameter | Example | Description |
| :--- | :--- | :--- |
| `target` | `mihomo`, `singbox`, `surge`, `quanx`, `mixed`, `uri`, `json`, `auto` | Output client format (auto-detected from `User-Agent` when `auto` or omitted) |
| `url` | URL-encoded string | Upstream subscription URL(s), separated by `\|` or repeated `url` params |
| `include` / `exclude` | `HK\|SG` | Regex include/exclude filters |
| `rename` | `old@new` | Regex rename expressions |
| `emoji` | `true` / `false` | Add or remove regional flag emojis |
| `append_type` | `true` / `false` | Append protocol tag to node names |
| `dedup` | `true` / `false` | Deduplicate nodes |
| `sort` | `true` / `false` | Sort nodes by name |
| `remove_useless` | `true` / `false` | Filter informational/invalid nodes |
| `udp` / `tfo` / `scv` | `true` / `false` | Override UDP, TCP Fast Open, or Skip Cert Verify |
| `ua` | `clash.meta/1.18.0` | Custom `User-Agent` for fetching upstream URLs |

Example:

```bash
curl "http://127.0.0.1:25500/convert/config?target=mihomo&url=https%3A%2F%2Fexample.com%2Fsub&emoji=true&remove_useless=true"
```

## Share Distribution Endpoints (`-mode full`)

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET`, `HEAD` | `/s/{token}/` | Serve shared subscription config (`?target=` optional; falls back to token default or `User-Agent`) |
| `GET`, `HEAD` | `/s/{token}/nodes` | Serve processed nodes for the share token |
| `GET`, `HEAD` | `/s/{token}/rules` | Serve rules bound to the share token |

## Management REST API (`/api/v1/*`)

Available in `-mode full` (except `POST /api/v1/cache/flush`, which is available in both modes):

- **Cache**: `POST /api/v1/cache/flush`
- **Subscriptions**: `GET/POST /api/v1/subscriptions`, `GET/PUT/DELETE /api/v1/subscriptions/{id}`, `POST /api/v1/subscriptions/{id}/preview`
- **Collections**: `GET/POST /api/v1/collections`, `GET/PUT/DELETE /api/v1/collections/{id}`
- **Scripts (Operators)**: `GET/POST /api/v1/operators`, `GET/PUT/DELETE /api/v1/operators/{id}`
- **Rulesets**: `GET/POST /api/v1/rulesets`, `GET/PUT/DELETE /api/v1/rulesets/{id}`, `POST /api/v1/rulesets/{id}/preview`
- **Rule Profiles**: `GET/POST /api/v1/profiles`, `POST /api/v1/profiles/import`, `POST /api/v1/profiles/import-acl4ssr`, `GET/PUT/DELETE /api/v1/profiles/{id}`
- **Share Tokens**: `GET/POST /api/v1/shares`, `DELETE /api/v1/shares/{id}`
