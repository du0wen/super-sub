# 08. Developer & Extension Guide

English | [简体中文](08-development-and-extension.zh-CN.md) | [Back to README](../README.md)

## Local Development Workflow

```bash
# Run with live static Web UI in full mode
make run-full

# Run static analysis and race-enabled test suite
make vet
make test-race

# Build production binary
make build
```

## Extending the Backend

### 1. Adding a New Target Producer
1. Create a package under `internal/producer/<target>/` implementing `producer.Producer`:
   - `Name() string`
   - `ContentType() string`
   - `Supports(model.ProxyType) bool`
   - `Produce(proxies []model.Proxy, options opts.ProduceOptions) ([]byte, error)`
2. Register the producer and its aliases in `NewRegistry()` inside `internal/producer/registry.go`.
3. Update `DetectTargetFromUA` if the client has a distinct `User-Agent` signature, and add tests in `internal/producer/`.

### 2. Adding a New Parser
1. Implement parsing logic under `internal/parser/<format>/` returning `[]model.Proxy`.
2. Wire format detection in `internal/parser/registry.go` and add sample fixtures under `testdata/subs/`.

### 3. Adding a Pipeline Processor
1. Implement `pipeline.Processor` (`Name()` and `Process(ctx, []model.Proxy)`) in `internal/pipeline/filter/` or `internal/pipeline/operator/`.
2. Wire it into `pipeline.BuildFromOptions` (`internal/pipeline/pipeline.go`) and `StatefulService` step execution (`internal/service/stateful.go`).

## Extending the Zero-Build Web Console (`web/`)

- `web/` uses native ES Modules (`web/main.js`, `web/core/routes.js`, `web/pages/*.js`) with **no Node.js or build step**.
- To add a page:
  1. Create `web/pages/<page>.js` exporting `renderPage()`.
  2. Register the route and navigation item in `web/core/routes.js` and `web/core/shell.js`.
  3. Only use CSS classes already defined in `web/styles.css` (or add explicit CSS rules in `web/styles.css`).

## CI & Release Process

- **CI** (`.github/workflows/ci.yml`): Runs `go vet ./...`, `go test -race ./...`, `go build ./...`, and `docker build` on every push/PR to `main`.
- **Release** (`.github/workflows/release.yml`): Pushing a `v*` tag builds cross-platform archives (`linux`, `darwin`, `windows`), generates `checksums.txt`, and publishes a GitHub Release.
