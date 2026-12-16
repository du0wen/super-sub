# 01. 系统架构与设计

[English](01-architecture.md) | 简体中文 | [返回 README](../README.zh-CN.md)

## 概述

`super-sub` 是基于 Go 构建的一体化代理订阅管理与转换服务，将两条核心工作流统一到同一套引擎中：
- **无状态转换**（参考 `subconverter`）：拉取上游订阅地址，将节点归一化为内部中间表示（IR），执行节点处理流水线，结合规则方案与基础模板渲染输出目标客户端配置。
- **完整托管模式**（参考 `Sub-Store`）：使用 SQLite 持久化托管订阅、组合订阅、可复用脚本、规则集、规则方案与分享链接，同时提供管理 REST API（`/api/v1/*`）与短链分发接口（`/s/{token}/*`）。

## 分层架构

```mermaid
flowchart TB
    Client["代理客户端 / 浏览器 / curl"] --> Router["chi HTTP 路由 (internal/server)"]
    Router --> WebUI["零构建 Web 控制台 (web/)"]
    Router --> Stateless["无状态转换接口 (/convert/*)"]
    Router --> Share["分享分发接口 (/s/{token}/*)"]
    Router --> Admin["管理接口 (/api/v1/*)"]

    Stateless --> ConvertSvc["ConvertService (internal/service)"]
    Share --> StatefulSvc["StatefulService (internal/service)"]
    Admin --> StatefulSvc
    StatefulSvc --> ConvertSvc
    StatefulSvc --> Store["SQLite 存储层 (internal/store/sqlite)"]

    ConvertSvc --> Fetcher["并发拉取器 + SSRF 防护 + singleflight + TTL 缓存"]
    ConvertSvc --> Parser["解析器: URI / Clash YAML / Surge"]
    ConvertSvc --> Pipeline["节点处理流水线 + goja JS 沙箱"]
    ConvertSvc --> Profile["规则方案引擎 + 规则合并 + Pongo2 渲染器"]
    ConvertSvc --> Producer["输出器: Mihomo / Sing-box / Surge / QuanX / URI / JSON"]
```

## 双运行模式

| 对比项 | 无状态模式（`-mode stateless`） | 完整模式（`-mode full`） |
| :--- | :--- | :--- |
| 数据库 | 无需数据库 | SQLite（纯 Go `modernc.org/sqlite`，无 CGO 依赖） |
| 无状态转换接口（`/convert/*`） | 启用 | 启用 |
| 分享链接（`/s/{token}/*`） | 未挂载 | 启用 |
| 管理接口（`/api/v1/*`） | 仅 `/api/v1/cache/flush` | 完整增删改查、实时预览与缓存清理 |
| Web 控制台（`-web-dir web`） | 总览、快速转换、工具实验室、帮助文档 | 全部 10 个功能页面可用 |

## 核心子系统

### 1. 统一中间表示（`internal/model`）
- **`Proxy`**：与具体客户端解耦的标准节点模型，覆盖 `ProxyType`（`ss`、`ssr`、`vmess`、`vless`、`trojan`、`tuic`、`hysteria`、`hysteria2`、`wireguard`、`snell`、`anytls`、`mieru`、`socks5`、`http`、`https`）、三态布尔 `TriBool`（`TriUnset`、`TriTrue`、`TriFalse`）、传输层 `TransportConfig`、`TLSConfig`（含 `RealityConfig`）及各协议扩展字段。
- **`Rule` 与 `Ruleset`**：标准化规则条目（`DOMAIN`、`DOMAIN-SUFFIX`、`DOMAIN-KEYWORD`、`IP-CIDR`、`IP-CIDR6`、`GEOIP`、`MATCH` 等）与有序规则集引用。
- **`Profile`**：策略组定义、有序规则集绑定及可选基础模板配置。
- **`SubInfo`**：解析并透传上游 `Subscription-Userinfo` 流量与到期时间元数据。

### 2. 并发拉取器与安全防护（`internal/fetcher`）
- **SSRF 防护**：默认解析目标主机并拦截回环、内网、链路本地等私网 IP 段（`allow_private_ip: false`）。
- **请求合并（`singleflight`）**：同一 URL 并发请求时自动合并上游拉取，避免重复请求。
- **TTL 缓存**：分别控制订阅缓存（`sub_ttl`，默认 `60s`）与规则集缓存（`ruleset_ttl`，默认 `6h`），并限制单次下载体积（`max_download_size`，默认 `10MB`）。

### 3. 解析、流水线、JS 沙箱与输出器
- **解析器（`internal/parser`）**：自动识别并解析 Base64/明文 URI 列表、Clash/Mihomo YAML 及 Surge `.conf` 配置。
- **流水线（`internal/pipeline`）**：按顺序执行 `Processor` 链（`Process(ctx, []model.Proxy)`）。
- **JS 沙箱（`internal/jsruntime`）**：在隔离的 `goja` 运行时中执行用户脚本，支持执行超时控制（`js.timeout`，默认 `2s`）。
- **输出器（`internal/producer`）**：生成各目标客户端配置，并在 `target=auto` 或省略时依据 HTTP `User-Agent` 自动推断客户端格式。

### 4. SQLite 持久化层（`internal/store/sqlite`）
在 `full` 模式下通过数据库迁移（`001_init.sql`、`002_rulesets.sql`）维护六张核心表：
- `subscriptions`：托管订阅（远程地址或本地节点文本，`operators_json` 存储节点处理步骤快照）。
- `collections`：组合订阅（聚合多个订阅并叠加组合级节点处理步骤）。
- `operators`：脚本管理（可复用的 JS 脚本定义、`kind`、`spec_json` 与说明）。
- `rulesets`：规则集（支持自定义规则与远程规则集，并通过 `extra_rules_json` 支持规则合并）。
- `profiles`：规则方案（`profile_json` 保存策略组、有序规则集列表及基础模板）。
- `share_tokens`：分享链接（将订阅/组合订阅与规则方案、默认目标格式及可选过期时间绑定）。

### 5. 零构建 Web 控制台（`web/`）
前端采用浏览器原生 ES Modules（`web/main.js`、`web/core/*`、`web/pages/*`）与预编译 `web/styles.css`，不依赖 Node.js 或打包工具；在启动时指定 `-web-dir` 即可由 `chi` 直接托管。
