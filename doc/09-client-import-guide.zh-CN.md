# 客户端导入指南

本文说明如何在各主流代理客户端中正确导入 `super-sub` 生成的订阅与配置，并解释各客户端的 URL Scheme 能力边界与常见疑问。

---

## 1. 核心概念：分发链接与客户端能力总览

### 1.1 分发端点说明

| 端点 | 包含内容 | 适用场景 |
| :--- | :--- | :--- |
| `/s/{token}`（**完整配置**） | 节点 + 策略组 + 分流规则 + 基础模板 | 绝大多数用户：直接导入即可完成全套配置 |
| `/s/{token}/nodes`（**纯节点列表**） | 仅节点（无策略组、无规则） | 自建主配置时挂载外部节点源（`proxy-providers` / `policy-path` / `server_remote`） |
| `/s/{token}/rules`（**纯规则集**） | 仅方案内分流规则（无节点、无策略组） | 仅作 API 兼容保留；由于规则强依赖策略组名，分享弹窗不再平级展示 |

> 当 `target=auto`（默认）时，服务端会根据客户端的 `User-Agent` 自动识别输出格式；切换分享弹窗顶部的目标平台，可直接生成对应客户端的专属链接与一键导入按钮。

### 1.2 各客户端能力对比

| 客户端 | `target` | 推荐导入方式 | URL Scheme 一键导入能力 | 远程策略组 |
| :--- | :--- | :--- | :--- | :---: |
| **Clash / Mihomo**（Verge / FlClash / Stash） | `mihomo` | 完整配置（一次完成） | ✅ `clash://install-config`（整套 YAML） | ❌ |
| **sing-box**（SFA / SFI / SFM） | `singbox` | 完整配置（一次完成） | ✅ `sing-box://import-remote-profile`（整套 JSON） | ❌ |
| **Surge / Surfboard** | `surge` | 完整配置（一次完成） | ✅ `surge:///install-config`（整套 `.conf`） | ❌ |
| **Shadowrocket**（小火箭） | `mixed` + `surge` | 节点订阅 + 完整配置（需两步） | ✅ `shadowrocket://add/sub://`（节点）+ `shadowrocket://config/add/`（配置） | ❌ |
| **Quantumult X**（圈 X） | `quanx` | 完整配置手动下载，或仅导入节点 | ⚠️ 仅支持 `add-resource` / `update-configuration` 导入资源（不支持一键下载整份 `.conf`） | ❌ |
| **V2Ray / NekoBox / 通用** | `mixed` / `uri` / `json` | 纯节点订阅 | 复制链接或扫码 | ❌ |

---

## 2. 分客户端导入详解

### 2.1 Clash / Mihomo（含 Clash Verge / FlClash / Stash）

- **标准用法（推荐）**：在分享弹窗切换到 `mihomo`，点击 **一键导入 Clash / Mihomo**（调用 `clash://install-config?url=<完整配置>&name=<名称>`），或复制完整配置链接到客户端「配置 / Profiles」下载。节点、`proxy-groups` 和分流规则会一次全部就位。
- **高级用法（自建主配置）**：展开「外部节点源」，复制 `/s/{token}/nodes?target=mihomo` 填入自己配置的 `proxy-providers` 中。

### 2.2 Shadowrocket（小火箭）

Shadowrocket 原生将**「首页节点订阅」**与**「配置页规则文件（`.conf`）」**拆分为两个独立模块：
- 首页的节点订阅（`shadowrocket://add/sub://...`）只负责拉取并更新服务器节点，**不会**生成策略组与分流规则。
- 配置页的 `.conf` 文件（兼容 Surge 格式）才包含 `[General]`、`[Proxy Group]`（策略组）和 `[Rule]`（分流规则）。

**推荐导入步骤（两步）**：
1. 在分享弹窗切换到 `mixed`，点击 **Shadowrocket 节点**（`shadowrocket://add/sub://<base64(target=mixed)>?remark=<名称>`），将节点订阅添加到小火箭首页。
2. 若该分享链接绑定了规则方案，接着点击 **Shadowrocket 配置**（`shadowrocket://config/add/<target=surge 完整配置链接>`），在配置页下载并启用该 `.conf` 文件。

> 注意：不要用 `/s/{token}/rules`（纯规则集）替代第二步，因为纯规则集不含 `[Proxy Group]` 策略组定义，会导致规则目标无法匹配。

### 2.3 Quantumult X（圈 X）

Quantumult X 官方支持的导入类 URL Scheme 仅限**远程资源**与**任务仓库**：
- `quantumult-x:///add-resource?remote-resource=<URL编码JSON>`：追加资源，保留现有配置。
- `quantumult-x:///update-configuration?remote-resource=<URL编码JSON>`：覆盖对应字段下的现有资源。
- JSON 支持字段仅限：`server_remote`（节点订阅）、`filter_remote`（分流规则）、`rewrite_remote`（重写）。
- **不支持**通过 URL Scheme 一键下载整份 `.conf` 主配置文件，也**不支持**独立的远程策略组（`policy_remote`）。

**因此有两种标准用法**：
1. **无损追加（保留本地 `[dns]` / `[rewrite]` / `[mitm]`，推荐已有主配置的用户）**：
   - 在分享弹窗切换到 `quanx`，点击 **一键追加节点与分流**（调用 `add-resource` 一次性追加 `server_remote` 和 `filter_remote`，不会覆盖本地原有段落）。
   - 若绑定了规则方案，点击 **复制 [policy] 策略段**（已自动生成带 `server-tag-regex` 的动态策略），粘贴到 QuanX **设置 → 配置文件 → 编辑** 的 `[policy]` 段中即可生效。
2. **整套托管（覆盖本地配置）**：
   - 先把你想保留的 `[dns]`、`[rewrite_local]`、`[task_local]`、`[mitm]` 等内容放进 `super-sub` 规则方案的 **`quanx` 基础模板**。
   - 复制上方 **完整配置** 链接（`/s/{token}?target=quanx`），打开 QuanX **设置 → 配置文件 → 下载**，粘贴链接并应用。

### 2.4 Surge / Surfboard

- **标准用法（推荐）**：切换到 `surge`，点击 **一键导入 Surge**（`surge:///install-config?url=<完整配置>`）或复制完整配置链接，整套 `[Proxy]`、`[Proxy Group]`、`[Rule]` 一次导入。
- **高级用法**：如需将节点挂载到已有 Surge 配置的策略组中，可展开「外部节点源」复制 `/s/{token}/nodes?target=surge` 填入 `policy-path`。

### 2.5 sing-box（SFA / SFI / SFM）

- **标准用法（推荐）**：切换到 `singbox`，点击 **一键导入 sing-box**（`sing-box://import-remote-profile?url=<完整配置>#<名称>`），或复制链接到客户端导入远程 Profile（完整 JSON 配置，含 `outbounds` 与 `route`）。

### 2.6 V2Ray / NekoBox / NekoRay / 通用客户端

- **`mixed`（Base64 订阅）**：输出 Base64 编码的通用节点 URI 列表，适合 V2RayN、V2RayNG、Shadowrocket 节点订阅、NekoBox 等。
- **`uri`（纯文本 URI）**：每行一条原始节点链接，方便直接查看或二次处理。
- **`json`（结构化 JSON）**：输出解析后的标准节点数组，适合脚本或程序消费。

---

## 3. 常见问题（FAQ）

### Q1：为什么 Shadowrocket 要导入两次？
因为小火箭将「节点订阅」和「分流配置（`.conf`）」分开管理：第一次导入节点订阅到首页，第二次导入 `.conf` 完整配置到配置页。两步完成后，节点更新与策略组/分流规则才能同时生效。

### Q2：为什么 QuanX 分别导入节点和规则后，首页自定义策略里只有 `proxy / direct / reject`？
QuanX 的节点订阅（`server_remote`）和分流订阅（`filter_remote`）都不包含 `[policy]` 策略组定义。你在首页看到的策略组是你原有主配置里自带的默认组。需要整套策略组请复制 `target=quanx` 的**完整配置**到 **设置 → 配置文件 → 下载**；若保留自有主配置，请在主配置 `[policy]` 段使用 `server-tag-regex` 关联远程节点。

### Q3：为什么不提供单独的「策略组链接」？
因为目前所有主流代理客户端（Clash、sing-box、Surge、Quantumult X、Shadowrocket）均不支持通过 URL 远程订阅纯策略组；同时规则方案中的分流规则与策略组名称强绑定，单独拆分会导致规则找不到对应策略。
