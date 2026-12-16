# 08. 二次开发与扩展指南

[English](08-development-and-extension.md) | 简体中文 | [返回 README](../README.zh-CN.md)

## 本地开发流程

```bash
# 以完整模式启动开发服务（直接挂载 web/ 静态目录）
make run-full

# 运行静态检查与竞态测试
make vet
make test-race

# 编译二进制文件
make build
```

## 扩展后端能力

### 1. 新增目标格式输出器（Producer）
1. 在 `internal/producer/<target>/` 下实现 `producer.Producer` 接口：
   - `Name() string`
   - `ContentType() string`
   - `Supports(model.ProxyType) bool`
   - `Produce(proxies []model.Proxy, options opts.ProduceOptions) ([]byte, error)`
2. 在 `internal/producer/registry.go` 的 `NewRegistry()` 中注册该输出器及其别名。
3. 如客户端有独立 `User-Agent` 特征，可同步补充到 `DetectTargetFromUA`，并在 `internal/producer/` 下添加单元测试。

### 2. 新增订阅格式解析器（Parser）
1. 在 `internal/parser/<format>/` 下实现解析逻辑并返回 `[]model.Proxy`。
2. 在 `internal/parser/registry.go` 中接入格式自动识别，并在 `testdata/subs/` 添加测试样例。

### 3. 新增节点处理步骤（Processor）
1. 在 `internal/pipeline/filter/` 或 `internal/pipeline/operator/` 下实现 `pipeline.Processor` 接口（`Name()` 与 `Process(ctx, []model.Proxy)`）。
2. 在 `internal/pipeline/pipeline.go` 的 `BuildFromOptions` 及 `internal/service/stateful.go` 中接入该步骤。

## 扩展零构建 Web 控制台（`web/`）

- `web/` 采用浏览器原生 ES Modules（`web/main.js`、`web/core/routes.js`、`web/pages/*.js`），**不依赖 Node.js 或构建工具**。
- 新增页面步骤：
  1. 在 `web/pages/<page>.js` 中导出页面渲染函数。
  2. 在 `web/core/routes.js` 与 `web/core/shell.js` 中注册路由与侧边栏导航项。
  3. 仅使用 `web/styles.css` 中已有的样式类与 CSS 变量（如需新样式请在 `web/styles.css` 中显式编写）。

## CI 与版本发布

- **CI**（`.github/workflows/ci.yml`）：每次向 `main` 分支推送或发起 PR 时，自动执行 `go vet ./...`、`go test -race ./...`、`go build ./...` 与 Docker 构建检查。
- **发布**（`.github/workflows/release.yml`）：推送 `v*` 标签后自动交叉编译 `linux`、`darwin`、`windows` 多平台压缩包，生成 `checksums.txt` 并发布 GitHub Release。
