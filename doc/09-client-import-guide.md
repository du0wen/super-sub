# Client Import Guide

This guide explains how to import `super-sub` share links into each supported proxy client, along with URL Scheme capabilities and common troubleshooting notes.

---

## 1. Core Concepts: Distribution Endpoints & Client Capabilities

### 1.1 Endpoint Overview

| Endpoint | Contents | When to Use |
| :--- | :--- | :--- |
| `/s/{token}` (**Full Config**) | Proxies + Policy Groups + Routing Rules + Base Template | Default choice for most users: one-step complete setup |
| `/s/{token}/nodes` (**Nodes Only**) | Proxies only (no policy groups or rules) | Advanced use: attach as `proxy-providers` / `policy-path` / `server_remote` in an existing config |
| `/s/{token}/rules` (**Rules Only**) | Profile rules only (no proxies or policy groups) | Kept for API compatibility; omitted from the share modal because rules are tightly coupled to group names |

> With `target=auto` (default), `super-sub` detects the client format from the request `User-Agent`. Selecting a specific target at the top of the share modal adapts the links and one-click import actions for that client.

### 1.2 Client Capability Matrix

| Client | `target` | Recommended Import | URL Scheme One-Click Support | Remote Policy Groups |
| :--- | :--- | :--- | :--- | :---: |
| **Clash / Mihomo** (Verge / FlClash / Stash) | `mihomo` | Full Config (1 step) | ✅ `clash://install-config` (full YAML) | ❌ |
| **sing-box** (SFA / SFI / SFM) | `singbox` | Full Config (1 step) | ✅ `sing-box://import-remote-profile` (full JSON) | ❌ |
| **Surge / Surfboard** | `surge` | Full Config (1 step) | ✅ `surge:///install-config` (full `.conf`) | ❌ |
| **Shadowrocket** | `mixed` + `surge` | Nodes + Full `.conf` (2 steps) | ✅ `shadowrocket://add/sub://` (nodes) + `shadowrocket://config/add/` (config) | ❌ |
| **Quantumult X** | `quanx` | Paste Full Config in app, or import nodes only | ⚠️ `add-resource` / `update-configuration` only (no full `.conf` deep link) | ❌ |
| **V2Ray / NekoBox / Generic** | `mixed` / `uri` / `json` | Nodes subscription | Copy URL or scan QR code | ❌ |

---

## 2. Per-Client Import Instructions

### 2.1 Clash / Mihomo (Clash Verge / FlClash / Stash)

- **Standard (Recommended)**: Switch to `mihomo` in the share modal and click **Clash / Mihomo** (`clash://install-config?url=<full-config>&name=<name>`), or copy the Full Config URL into your client's Profiles view. Nodes, `proxy-groups`, and rules are imported together.
- **Advanced**: Expand **External Node Source** (`/nodes?target=mihomo`) to mount nodes under `proxy-providers` in your own YAML config.

### 2.2 Shadowrocket

Shadowrocket separates **Home node subscriptions** from **Config `.conf` files**:
- Node subscriptions (`shadowrocket://add/sub://...`) only manage servers on the Home tab and do **not** create policy groups or routing rules.
- A `.conf` file (Surge-compatible) under the Config tab defines `[General]`, `[Proxy Group]`, and `[Rule]`.

**Recommended Two-Step Import**:
1. Switch to `mixed` and click **Shadowrocket 节点** (`shadowrocket://add/sub://<base64(target=mixed)>?remark=<name>`) to add the node subscription.
2. If a routing profile is bound, click **Shadowrocket 配置** (`shadowrocket://config/add/<target=surge-full-config>`) to download and enable the `.conf` with all policy groups and rules.

> Do not use `/s/{token}/rules` for step 2—plain rule lists lack `[Proxy Group]` definitions, so group targets in rules will not resolve.

### 2.3 Quantumult X

Quantumult X officially supports URL Schemes only for **remote resources** and **task galleries**:
- `quantumult-x:///add-resource?remote-resource=<URL-encoded JSON>`: appends resources without removing existing ones.
- `quantumult-x:///update-configuration?remote-resource=<URL-encoded JSON>`: replaces existing resources under the specified keys.
- Supported JSON keys: `server_remote`, `filter_remote`, `rewrite_remote`.
- **Not supported**: one-click full `.conf` installation via URL Scheme, or remote `[policy]` subscription URLs.

**Two Supported Workflows**:
1. **Lossless Append (Keep local `[dns]` / `[rewrite]` / `[mitm]`, recommended for existing configs)**:
   - Switch to `quanx` and click **一键追加节点与分流** (`add-resource` appends both `server_remote` and `filter_remote` without overwriting any local section).
   - If a routing profile is bound, click **复制 [policy] 策略段** (pre-built with `server-tag-regex` rules) and paste it into your `[policy]` section under **Settings → Config → Edit**.
2. **Full Config Managed (Overwrites local `.conf`)**:
   - Put any local `[dns]`, `[rewrite_local]`, `[task_local]`, or `[mitm]` blocks you want to keep into the **`quanx` Base Template** of your routing profile.
   - Copy the **Full Config** URL (`/s/{token}?target=quanx`) and paste it into Quantumult X **Settings → Config → Download**.

### 2.4 Surge / Surfboard

- **Standard (Recommended)**: Switch to `surge` and click **Surge** (`surge:///install-config?url=<full-config>`) to import `[Proxy]`, `[Proxy Group]`, and `[Rule]` in one step.
- **Advanced**: Expand **External Node Source** (`/nodes?target=surge`) to reference nodes via `policy-path` in an existing Surge configuration.

### 2.5 sing-box (SFA / SFI / SFM)

- **Standard (Recommended)**: Switch to `singbox` and click **sing-box** (`sing-box://import-remote-profile?url=<full-config>#<name>`), or copy the Full Config URL to import the complete JSON profile.

### 2.6 V2Ray / NekoBox / NekoRay / Generic

- **`mixed`**: Base64-encoded URI list for V2RayN, V2RayNG, Shadowrocket node subscriptions, and NekoBox.
- **`uri`**: Plain-text newline-separated node URIs.
- **`json`**: Structured JSON proxy array for scripts and programmatic consumers.

---

## 3. FAQ

### Why does Shadowrocket require importing twice?
Shadowrocket manages node subscriptions (Home) and routing configs (Config `.conf`) separately. Importing the node subscription gives you auto-updating servers, while importing the `.conf` gives you policy groups and routing rules.

### Why do I only see `proxy / direct / reject` in Quantumult X after importing `/nodes` and `/rules` separately?
Neither `server_remote` (`/nodes`) nor `filter_remote` (`/rules`) contains `[policy]` definitions. Those three options come from your existing default config. Either download the **Full Config** (`target=quanx`) under **Settings → Config → Download**, or add `server-tag-regex` rules to your own `[policy]` section.

### Why is there no standalone "Policy Groups" URL?
No mainstream proxy client (Clash, sing-box, Surge, Quantumult X, Shadowrocket) supports subscribing to policy groups via a standalone remote URL, and routing rules are tightly coupled to exact policy group names.
