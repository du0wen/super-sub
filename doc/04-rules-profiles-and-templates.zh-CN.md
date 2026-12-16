# 04. 规则集、规则方案与基础模板

[English](04-rules-profiles-and-templates.md) | 简体中文 | [返回 README](../README.zh-CN.md)

## 规则集（`internal/ruleset`）

规则集为规则方案提供分流匹配条目（如 `DOMAIN`、`DOMAIN-SUFFIX`、`DOMAIN-KEYWORD`、`IP-CIDR`、`IP-CIDR6`、`GEOIP`、`MATCH` 等）。

### 自定义规则集与远程规则集
- **自定义规则集**：直接在本地 SQLite 中维护的规则文本。
- **远程规则集**：从远程 URL 拉取（兼容 Clash YAML `payload:` 格式、Surge / ACL4SSR `.list` 格式等），并受 `ruleset_ttl`（默认 `6h`）缓存控制。

### 规则合并（`extra_rules`）
对于远程规则集，`super-sub` 支持**规则合并**能力：可以在远程规则集基础上叠加自定义增补规则（`extra_rules_json`），无需为了加几条域名去单独维护一份远程分支。

### 顺序匹配与拖拽排序
分流规则遵循自上而下的顺序匹配原则。在规则方案编辑界面中，支持通过拖拽直接调整各规则集的匹配优先级顺序。

## 规则方案（`internal/profile`）

**规则方案**用于定义最终配置的分流骨架，包含：
- **策略组**：如手动选择（`select`）、自动测速（`url-test`）、故障转移（`fallback`）、负载均衡（`load-balance`）及节点正则筛选。
- **有序规则集绑定**：将规则集或内联规则按顺序映射到目标策略组。
- **可选基础模板**：目标客户端的基础配置骨架。

### 导入第三方规则配置
通过 `POST /api/v1/profiles/import`（及兼容接口 `/api/v1/profiles/import-acl4ssr`），可直接导入常见第三方规则配置：
- **ACL4SSR / subconverter `.ini`**
- **Clash / Mihomo YAML**
- **Surge `.conf`**
- **Sing-box JSON**

## 基础模板与 Pongo2 渲染

基础模板用于提供客户端顶层配置（如 DNS、TUN、通用参数等），渲染时将处理后的 `proxies`、`proxy_groups` 与 `rules` 注入模板中。

`super-sub` 采用隔离的内存态 **Pongo2**（兼容 Jinja2 / Inja 语法）模板渲染器（`internal/profile/template.go`）：
- 出于安全考虑，已禁用文件系统 `{% include %}`（`noopLoader`）。
- 内置安全辅助函数：
  - `default(val, fallback)`：当值为空或空白字符串时返回默认值
  - `trim(str)`：去除首尾空白
  - `lower(str)`：转为小写
  - `upper(str)`：转为大写

可通过 `POST /convert/template` 接口直接渲染自定义基础模板。
