# 02. 功能清单与协议兼容矩阵

[English](02-features.md) | 简体中文 | [返回 README](../README.zh-CN.md)

## 功能清单

### 核心订阅转换
- [x] 无状态订阅转换（`GET/HEAD /convert/config`）
- [x] 多订阅地址聚合（支持 `|` 分隔或重复 `url` 参数）
- [x] 纯节点提取与处理（`GET/HEAD /convert/nodes`）
- [x] 规则集拉取与格式转换（`GET/HEAD /convert/rules`）
- [x] 自定义 Pongo2 基础模板渲染（`POST /convert/template`）
- [x] 根据 `User-Agent` 自动识别目标客户端（`target=auto` 或省略）
- [x] 上游 `Subscription-Userinfo` 流量与到期时间解析与透传

### 托管订阅与组合订阅（完整模式）
- [x] 远程订阅与本地节点订阅管理
- [x] 实时节点预览弹窗（支持关键字筛选、处理前后节点统计与上游流量/到期展示）
- [x] 订阅克隆、手动刷新、编辑与删除
- [x] 组合订阅：聚合多个托管订阅并附加组合级节点处理步骤
- [x] 清晰的领域边界：托管订阅与组合订阅仅负责节点本身，规则方案在「分享链接」与「快速转换」中装配

### 节点处理与脚本扩展
- [x] 可视化有序处理步骤：过滤无效节点、正则筛选/排除、协议筛选、地区筛选、国旗 Emoji 添加/移除、正则重命名、追加协议标签、节点去重、名称排序、协议参数覆写（`udp`、`tfo`、`scv`）
- [x] 内置 `goja` JavaScript 沙箱与执行超时保护（`js.timeout`）
- [x] 统一 `operator(proxies, args)` 脚本入口，支持节点过滤、节点改写及自定义处理
- [x] 引用快照语义：订阅引入脚本时保存一份副本，后续修改脚本库不会静默影响既有订阅

### 规则集、规则方案与模板
- [x] 自定义规则集与远程规则集管理
- [x] 规则合并（`extra_rules`）：在远程规则集基础上叠加自定义规则
- [x] 规则集按顺序匹配，支持在规则方案中拖拽调整匹配顺序
- [x] 第三方规则配置导入（ACL4SSR `.ini`、Clash/Mihomo YAML、Surge `.conf`、Sing-box JSON）
- [x] Pongo2 基础模板预设与自定义模板渲染

### 分享分发与运维能力
- [x] 带 Token 的订阅分享链接（`/s/{token}/`、`/s/{token}/nodes`、`/s/{token}/rules`）
- [x] 多客户端分发链接与二维码生成（`auto`、`mihomo`、`singbox`、`surge`、`quanx`、`mixed`、`uri`、`json`）
- [x] 可选分享链接过期时间（`expires_at`）
- [x] 内置 OpenAPI 3.1 规范（`/openapi.yaml`）与 Web 帮助文档页交互式查看
- [x] 缓存清理接口（`POST /api/v1/cache/flush`）与可选 `api_token` 接口鉴权

## 协议支持矩阵

| 协议 | `ProxyType` | URI 解析 | Clash/Mihomo | Sing-box | Surge | QuanX |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: |
| Shadowsocks | `ss` | 支持 | 支持 | 支持 | 支持 | 支持 |
| ShadowsocksR | `ssr` | 支持 | 支持 | — | — | 支持 |
| VMess | `vmess` | 支持 | 支持 | 支持 | 支持 | 支持 |
| VLESS | `vless` | 支持 | 支持 | 支持 | — | 支持 |
| Trojan | `trojan` | 支持 | 支持 | 支持 | 支持 | 支持 |
| Hysteria2 | `hysteria2` | 支持 | 支持 | 支持 | 支持 | — |
| Hysteria | `hysteria` | — | 支持 | 支持 | — | — |
| TUIC | `tuic` | — | 支持 | 支持 | 支持 | — |
| WireGuard | `wireguard` | — | 支持 | 支持 | 支持 | — |
| Snell | `snell` | — | 支持 | — | 支持 | — |
| AnyTLS | `anytls` | — | 支持 | 支持 | — | — |
| Mieru | `mieru` | — | 支持 | — | — | — |
| SOCKS5 / HTTP / HTTPS | `socks5`, `http`, `https` | — | 支持 | 支持 | 支持 | 支持 |

## 目标格式与 User-Agent 自动识别

| 目标格式 | 别名 | 匹配的 `User-Agent` 关键字 |
| :--- | :--- | :--- |
| `mihomo` | `clash`, `clashmeta`, `clash.meta`, `meta`, `stash` | `clash`, `mihomo`, `stash`, `verge`, `flclash` |
| `singbox` | `sing-box` | `sing-box`, `sfa`, `sfi`, `sfm`, `sft` |
| `surge` | `surfboard` | `surge`, `surfboard` |
| `quanx` | `quantumultx`, `qx` | `quantumult`, `quanx` |
| `mixed` | `v2ray`, `v2`, `shadowrocket` | `shadowrocket`, `v2ray`, `nekobox`, `nekoray`（及默认兜底） |
| `uri` | — | 显式传入 `?target=uri` |
| `json` | — | 显式传入 `?target=json` |
