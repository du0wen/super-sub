# 06. 部署与配置指南

[English](06-deployment-and-configuration.md) | 简体中文 | [返回 README](../README.zh-CN.md)

## 部署方式

### 1. Docker / Docker Compose 部署（推荐）

```bash
# 直接拉取 GHCR 多架构镜像运行（main 分支最新构建可使用 :edge 标签）
docker run -d --name super-sub -p 25500:25500 -v "$(pwd)/data:/data" ghcr.io/du0wen/super-sub:latest

# 或使用 Docker Compose 启动
docker compose up -d
```

默认将宿主机 `./data` 挂载到容器 `/data` 持久化 `super-sub.db`，容器内以非 root 用户 `supersub` 运行并自带 `/healthz` 健康检查。

### 2. 二进制 + `systemd` 部署

执行 `make build` 编译后，将 `bin/super-sub`、`web/`、`api/openapi.yaml` 与 `config.yaml` 放入 `/opt/super-sub`：

```ini
[Unit]
Description=super-sub subscription service
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=/opt/super-sub
ExecStart=/opt/super-sub/super-sub -config /opt/super-sub/config.yaml -mode full -web-dir /opt/super-sub/web
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
```

### 3. 反向代理（Nginx 示例）

```nginx
server {
    listen 443 ssl http2;
    server_name sub.example.com;

    location / {
        proxy_pass http://127.0.0.1:25500;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## 配置项参考

完整示例见 [`../configs/config.example.yaml`](../configs/config.example.yaml)。命令行参数优先级高于 YAML 配置。

| YAML 配置项 | 命令行参数 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `mode` | `-mode` | `stateless` | 运行模式：`stateless` 或 `full` |
| `listen` | `-listen` | `0.0.0.0` | 监听地址 |
| `port` | `-port` | `25500` | 监听端口 |
| `db_path` | `-db` | `./super-sub.db` | SQLite 数据库路径（完整模式） |
| `web_dir` | `-web-dir` | `""` | 静态 Web 控制台目录（如 `web`） |
| `api_token` | — | `""` | 保护 `/api/v1/*` 的 Bearer Token |
| `log_level` | — | `info` | 日志级别：`debug`、`info`、`warn`、`error` |
| `cors_allowed_origins` | — | `["*"]` | 允许的 CORS 来源列表 |
| `fetcher.timeout` | — | `15s` | 上游 HTTP 请求超时 |
| `fetcher.max_download_size` | — | `10485760` | 单次下载上限（10MB） |
| `fetcher.allow_private_ip` | `-allow-private-ip` | `false` | 是否允许拉取私网/回环 IP |
| `fetcher.proxy_url` | — | `""` | 可选上游 HTTP/SOCKS5 代理 |
| `fetcher.user_agent` | — | `clash.meta/1.18.0` | 拉取上游订阅的默认 `User-Agent` |
| `cache.enabled` | — | `true` | 是否开启内存 TTL 缓存 |
| `cache.sub_ttl` | — | `60s` | 订阅缓存有效期 |
| `cache.ruleset_ttl` | — | `6h` | 规则集缓存有效期 |
| `js.enabled` | — | `true` | 是否启用 `goja` JS 沙箱 |
| `js.timeout` | — | `2s` | 单次脚本执行超时 |
| `profile.max_rulesets` | — | `64` | 单个规则方案最大规则集数量 |
| `profile.max_rules` | — | `50000` | 单个规则方案最大规则条目数 |

## 生产环境安全清单

1. **务必配置 `api_token`**：对外开放服务时，防止 `/api/v1/*` 管理接口被未授权访问。
2. **保持 `fetcher.allow_private_ip: false`**：除非明确需要拉取局域网或本机订阅地址。
3. **通过反向代理启用 HTTPS**：公网分发 `/s/{token}/*` 时建议使用 Nginx / Caddy / Traefik 终止 TLS。
4. **定期备份 `./data/super-sub.db`**：妥善保存完整模式下的订阅与规则配置数据。
