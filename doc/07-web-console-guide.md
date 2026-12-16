# 07. Web Console User Guide

English | [简体中文](07-web-console-guide.zh-CN.md) | [Back to README](../README.md)

The Web Console is served directly from `web/` whenever `-web-dir web` is passed at startup (default URL: `http://127.0.0.1:25500`).

## Pages & Capabilities

| Page | Mode | Description |
| :--- | :--- | :--- |
| **Overview** | Both | Service mode, version, resource counters, quick actions, and cache flush |
| **Quick Converter** | Both | Stateless conversion builder supporting target selection, processing options, and generated URL/curl |
| **Managed Subscriptions** | `full` | Add, edit, clone, refresh, and preview remote or local subscriptions with traffic/expiry stats |
| **Collections** | `full` | Combine multiple subscriptions and attach collection-level node processing steps |
| **Script Management** | `full` | Create and maintain reusable `operator(proxies, args)` JavaScript scripts |
| **Rulesets** | `full` | Manage custom and remote rulesets, preview rules with live search, and configure rule merging |
| **Rule Profiles** | `full` | Define proxy groups, drag-and-drop ruleset order, import third-party profiles, and configure base templates |
| **Share Links** | `full` | Bind a subscription/collection with a rule profile, generate `/s/{token}/*` links and QR codes |
| **Tool Lab** | Both | Test Pongo2 base template rendering and inspect conversion behavior |
| **Docs & OpenAPI** | Both | Built-in usage guide and interactive OpenAPI 3.1 viewer |

## Domain Separation Principle

In `super-sub`:
- **Managed Subscriptions** and **Collections** manage **nodes only** (fetching + node processing steps). They do **not** bind a default rule profile.
- **Share Links** (and **Quick Converter**) are where a node source is paired with a **Rule Profile** and target client format.

## Backend Settings in the Browser

If the server uses `api_token`, click **Backend Settings** in the top-right header to store your API base URL and Bearer token in `localStorage` for `/api/v1/*` requests.
