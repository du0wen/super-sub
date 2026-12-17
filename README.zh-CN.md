# super-sub

[![CI](https://github.com/du0wen/super-sub/actions/workflows/ci.yml/badge.svg)](https://github.com/du0wen/super-sub/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/du0wen/super-sub?display_name=tag)](https://github.com/du0wen/super-sub/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/du0wen/super-sub)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | 简体中文

基于 Go 编写的一体化代理订阅管理与转换服务，融合了 Sub-Store 的多协议解析与节点处理流水线能力，以及 subconverter 的无状态订阅转换与规则引擎能力。

## 核心特性

- **双运行模式**：
  - **无状态模式（`stateless`）**：无需数据库即可通过 `/convert/*` 接口完成订阅转换、节点提取、规则集转换与模板渲染。
  - **完整模式（`full`）**：基于 SQLite 持久化管理托管订阅、组合订阅、脚本管理、规则集、规则方案与带 Token 的分享链接（`/s/{token}/*` + `/api/v1/*`）。
- **多协议解析与多目标格式输出**：
  - 支持解析 URI 列表（`ss`、`ssr`、`vmess`、`vless`、`trojan`、`hysteria2` 等）、Clash/Mihomo YAML 以及 Surge 配置。
  - 支持输出 Mihomo（Clash Meta）、Sing-box、Surge / Surfboard、Quantumult X、Mixed/V2Ray（Base64 URI）、纯 URI 列表及 JSON 格式，并支持根据请求头 `User-Agent` 自动识别客户端格式。
- **可编排的节点处理与 JS 脚本沙箱**：
  - 内置常用节点处理步骤：过滤无效节点、地区/协议/正则筛选、添加或移除国旗 Emoji、正则重命名、追加协议标签、节点去重、名称排序与协议参数覆写。
  - 内置基于 `goja` 的 JavaScript 沙箱与超时控制，支持通过 `operator(proxies, args)` 编写节点过滤、节点改写及自定义脚本。
- **规则集、规则方案与模板渲染**：
  - 支持远程规则集与自定义规则集，支持规则合并与按顺序匹配。
  - 支持导入第三方规则配置（如 ACL4SSR / Clash / Surge / Sing-box）及使用 Pongo2 基础模板进行配置渲染。
- **零构建 Web 控制台**：
  - `web/` 目录采用原生 ES Modules 与预编译样式表，无需 Node.js 或任何前端构建步骤即可直接提供服务，并在帮助文档页面内置 OpenAPI 接口展示。
- **安全与性能**：
  - 并发 HTTP 拉取器内置 SSRF 私网 IP 防护、`singleflight` 请求去重与可配置 TTL 缓存，并支持通过 `api_token` 保护 `/api/v1/*` 管理接口。

## 支持的目标格式

| 目标格式（`target`） | 别名 | 适用客户端 / 输出形态 |
| :--- | :--- | :--- |
| `mihomo` | `clash`, `clashmeta`, `clash.meta`, `meta`, `stash` | Mihomo / Clash Meta / Clash Verge / Stash（YAML） |
| `singbox` | `sing-box` | sing-box（JSON） |
| `surge` | `surfboard` | Surge / Surfboard |
| `quanx` | `quantumultx`, `qx` | Quantumult X |
| `mixed` | `v2ray`, `v2`, `shadowrocket` | Base64 编码的 URI 列表（V2Ray / Shadowrocket / NekoBox） |
| `uri` | — | 明文 URI 列表（每行一个节点） |
| `json` | — | 结构化 JSON 节点列表 |

## 快速开始

### 从源码编译运行

需要 Go `1.26+`。

```bash
# 编译二进制文件到 bin/super-sub
make build

# 以完整模式启动（含 Web 控制台、SQLite、/s/{token} 与 /api/v1/*）
./bin/super-sub -mode full -port 25500 -web-dir web

# 或以无状态模式启动（含 Web 控制台）
./bin/super-sub -mode stateless -port 25500 -web-dir web
```

也可直接使用 `Makefile` 快捷命令：

```bash
make run-full       # go run ./cmd/super-sub -mode full -web-dir web
make run-stateless  # go run ./cmd/super-sub -mode stateless -web-dir web
```

启动后在浏览器访问 `http://127.0.0.1:25500` 即可打开 Web 控制台。

### Docker / Docker Compose 部署

```bash
# 直接拉取 GHCR 多架构镜像运行（main 分支最新构建可使用 :edge 标签）
docker run -d --name super-sub -p 25500:25500 -v "$(pwd)/data:/data" ghcr.io/du0wen/super-sub:latest

# 或使用 Docker Compose 启动（SQLite 数据持久化到 ./data）
docker compose up -d
```

或从本地源码构建镜像：

```bash
docker build -t super-sub:latest .
docker run -d --name super-sub -p 25500:25500 -v "$(pwd)/data:/data" super-sub:latest
```

## 配置与命令行参数

完整配置示例请参考 [`configs/config.example.yaml`](configs/config.example.yaml)。命令行参数会覆盖 YAML 配置文件中的对应项：

| 参数 | 默认值 / 示例 | 说明 |
| :--- | :--- | :--- |
| `-config` | `""` | YAML 配置文件路径 |
| `-mode` | `stateless` | 服务运行模式：`stateless`（无状态模式）或 `full`（完整模式） |
| `-listen` | `0.0.0.0` | 监听地址 |
| `-port` | `25500` | 监听端口 |
| `-web-dir` | `""` | 静态 Web 控制台目录路径（例如 `web`） |
| `-db` | `./super-sub.db` | SQLite 数据库文件路径（仅完整模式使用） |
| `-allow-private-ip` | `false` | 允许拉取器访问私网/本地 IP（关闭 SSRF 私网 IP 拦截） |

## 接口概览

完整的 OpenAPI 3.1 规范位于 [`api/openapi.yaml`](api/openapi.yaml)（服务启动后也可直接访问 `GET /openapi.yaml`）。

### 无状态与系统接口

- `GET /healthz` — 健康检查
- `GET /version` — 版本与运行模式信息
- `GET /openapi.yaml` — OpenAPI 3.1 接口规范
- `GET|HEAD /convert/config` — 将订阅链接转换为目标客户端配置
- `GET|HEAD /convert/nodes` — 仅提取并处理节点列表
- `GET|HEAD /convert/rules` — 拉取并转换规则集
- `POST /convert/template` — 使用节点与规则渲染自定义 Pongo2 基础模板

`/convert/config` 请求示例：

```bash
curl "http://127.0.0.1:25500/convert/config?target=mihomo&url=ss%3A%2F%2FYWVzLTEyOC1nY206dGVzdA%3D%3D%40192.0.2.1%3A8888%23HK-Node&emoji=true"
```

### 完整模式接口（`-mode full`）

- `GET|HEAD /s/{token}/` — 获取分享链接配置（支持根据 `User-Agent` 或 `?target=` 自动匹配客户端格式）
- `GET|HEAD /s/{token}/nodes` — 获取分享链接处理后的节点列表
- `GET|HEAD /s/{token}/rules` — 获取分享链接关联的规则内容
- `/api/v1/*` — 管理 REST API（托管订阅、组合订阅、脚本管理、规则集、规则方案、分享链接以及 `POST /api/v1/cache/flush`；配置 `api_token` 后受鉴权保护）

## 项目结构

```text
.
├── api/openapi.yaml               # OpenAPI 3.1 接口规范
├── cmd/super-sub/main.go          # 程序入口
├── configs/config.example.yaml    # YAML 配置示例
├── internal/
│   ├── config/                    # 配置加载与命令行参数覆盖
│   ├── fetcher/                   # 并发 HTTP 拉取器、SSRF 防护与 TTL 缓存
│   ├── jsruntime/                 # goja JS 沙箱与脚本执行
│   ├── model/                     # Proxy、Rule、Profile、SubInfo 内部模型
│   ├── parser/                    # URI、Clash/Mihomo YAML、Surge 解析器
│   ├── pipeline/                  # 节点过滤与处理步骤流水线
│   ├── producer/                  # Mihomo、Sing-box、Surge、QuanX、URI、JSON 输出器
│   ├── profile/                   # 规则方案引擎、第三方配置导入与 Pongo2 渲染
│   ├── ruleset/                   # 规则集解析与格式转换
│   ├── server/                    # chi HTTP 路由、处理器与中间件
│   ├── service/                   # 无状态与完整模式转换服务
│   └── store/sqlite/              # SQLite 持久化与表结构迁移
├── testdata/                      # 示例订阅、规则集与规则配置
└── web/                           # 零构建原生 ES Module Web 控制台
```

## 开发与测试

```bash
make vet        # 运行静态检查（go vet ./...）
make test       # 运行全部单元测试与集成测试（go test -v ./...）
make test-race  # 开启竞态检测运行测试（go test -race -v ./...）
make tidy       # 整理 Go 模块依赖
```

## 参与贡献、安全与开源协议

- **参与贡献**：请参阅 [CONTRIBUTING.md](CONTRIBUTING.md) 了解开发环境与提交流程。
- **安全政策**：请参阅 [SECURITY.md](SECURITY.md) 了解内置安全防护与漏洞私密报告方式。
- **更新日志**：请参阅 [CHANGELOG.md](CHANGELOG.md) 查看版本变更记录。
- **开源协议**：基于 [MIT License](LICENSE) 开源。

## 项目文档

| 编号 | 文档 | 说明 |
| :--- | :--- | :--- |
| 01 | [系统架构与设计](doc/01-architecture.zh-CN.md) | 分层架构、双运行模式、IR 模型、拉取器与 SQLite 表结构 |
| 02 | [功能清单与协议兼容矩阵](doc/02-features.zh-CN.md) | 完整功能清单、协议支持矩阵与 User-Agent 自动识别 |
| 03 | [节点处理流水线与脚本开发指南](doc/03-pipeline-and-scripts.zh-CN.md) | 内置处理步骤顺序与 `goja` JS `operator(proxies, args)` 指南 |
| 04 | [规则集、规则方案与基础模板](doc/04-rules-profiles-and-templates.zh-CN.md) | 规则合并、第三方配置导入与 Pongo2 模板渲染 |
| 05 | [HTTP 接口参考](doc/05-api-reference.zh-CN.md) | 系统、`/convert/*`、`/s/{token}/*` 与 `/api/v1/*` 接口说明 |
| 06 | [部署与配置指南](doc/06-deployment-and-configuration.zh-CN.md) | Docker、`systemd`、反向代理、配置项与命令行参数 |
| 07 | [Web 控制台使用指南](doc/07-web-console-guide.zh-CN.md) | 各页面功能说明、领域边界与后端鉴权设置 |
| 08 | [二次开发与扩展指南](doc/08-development-and-extension.zh-CN.md) | 扩展解析器、输出器、流水线步骤与 Web 页面 |
| 09 | [客户端导入指南](doc/09-client-import-guide.zh-CN.md) | 各分流客户端导入方式、URL Scheme 边界与常见问题 |
