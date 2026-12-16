# 05. HTTP 接口参考

[English](05-api-reference.md) | 简体中文 | [返回 README](../README.zh-CN.md)

完整 OpenAPI 3.1 规范位于 [`../api/openapi.yaml`](../api/openapi.yaml)，服务启动后可通过 `GET /openapi.yaml` 直接访问。

## 接口鉴权（`/api/v1/*`）

当配置文件中设置了 `api_token` 时，所有 `/api/v1/*` 管理接口均需携带请求头：
- `Authorization: Bearer <api_token>`

无状态转换接口（`/convert/*`）与分享链接（`/s/{token}/*`）不使用 `api_token`。

## 系统接口

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `GET` | `/healthz` | 健康检查，返回 `{"status":"ok"}` |
| `GET` | `/version` | 返回版本号与当前运行模式（`super-sub <ver> (mode=<mode>)`） |
| `GET` | `/openapi.yaml` | 返回 OpenAPI 3.1 规范文件 |

## 无状态转换接口

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `GET`, `HEAD` | `/convert/config` | 拉取订阅、处理节点、应用规则方案/模板并输出目标客户端配置 |
| `GET`, `HEAD` | `/convert/nodes` | 仅拉取并处理节点列表 |
| `GET`, `HEAD` | `/convert/rules` | 拉取并转换规则集 |
| `POST` | `/convert/template` | 渲染自定义 Pongo2 基础模板 |

### 常用查询参数（`/convert/config`、`/convert/nodes`）

| 参数 | 示例 | 说明 |
| :--- | :--- | :--- |
| `target` | `mihomo`, `singbox`, `surge`, `quanx`, `mixed`, `uri`, `json`, `auto` | 目标格式（为 `auto` 或省略时根据 `User-Agent` 自动识别） |
| `url` | URL 编码字符串 | 上游订阅地址，多个地址可用 `\|` 分隔或重复传递 `url` 参数 |
| `include` / `exclude` | `HK\|SG` | 正则保留 / 正则排除 |
| `rename` | `old@new` | 正则重命名规则 |
| `emoji` | `true` / `false` | 添加或移除国旗 Emoji |
| `append_type` | `true` / `false` | 节点名称末尾追加协议标签 |
| `dedup` | `true` / `false` | 节点去重 |
| `sort` | `true` / `false` | 按节点名称排序 |
| `remove_useless` | `true` / `false` | 过滤无效提示节点 |
| `udp` / `tfo` / `scv` | `true` / `false` | 覆写 UDP、TCP Fast Open、跳过证书验证 |
| `ua` | `clash.meta/1.18.0` | 拉取上游订阅时使用的自定义 `User-Agent` |

请求示例：

```bash
curl "http://127.0.0.1:25500/convert/config?target=mihomo&url=https%3A%2F%2Fexample.com%2Fsub&emoji=true&remove_useless=true"
```

## 分享分发接口（`-mode full`）

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `GET`, `HEAD` | `/s/{token}/` | 获取分享订阅配置（支持 `?target=`，未指定时使用链接默认格式或根据 `User-Agent` 推断） |
| `GET`, `HEAD` | `/s/{token}/nodes` | 获取分享链接处理后的节点列表 |
| `GET`, `HEAD` | `/s/{token}/rules` | 获取分享链接绑定的规则内容 |

## 管理 REST API（`/api/v1/*`）

除 `POST /api/v1/cache/flush` 在双模式均可用外，其余接口仅在 `-mode full` 启用：

- **缓存**：`POST /api/v1/cache/flush`
- **托管订阅**：`GET/POST /api/v1/subscriptions`、`GET/PUT/DELETE /api/v1/subscriptions/{id}`、`POST /api/v1/subscriptions/{id}/preview`
- **组合订阅**：`GET/POST /api/v1/collections`、`GET/PUT/DELETE /api/v1/collections/{id}`
- **脚本管理**：`GET/POST /api/v1/operators`、`GET/PUT/DELETE /api/v1/operators/{id}`
- **规则集**：`GET/POST /api/v1/rulesets`、`GET/PUT/DELETE /api/v1/rulesets/{id}`、`POST /api/v1/rulesets/{id}/preview`
- **规则方案**：`GET/POST /api/v1/profiles`、`POST /api/v1/profiles/import`、`POST /api/v1/profiles/import-acl4ssr`、`GET/PUT/DELETE /api/v1/profiles/{id}`
- **分享链接**：`GET/POST /api/v1/shares`、`DELETE /api/v1/shares/{id}`
