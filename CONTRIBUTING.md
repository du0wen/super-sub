# Contributing to super-sub

Thank you for considering contributing to **super-sub**!

## Development Setup

### Prerequisites

- Go `1.26+`
- SQLite is embedded via pure-Go `modernc.org/sqlite` (no CGO required)
- No Node.js or frontend build toolchain is required (`web/` uses native browser ES Modules)

### Common Commands

```bash
# Run full server in development mode (with Web Console)
make run-full

# Run stateless mode in development mode
make run-stateless

# Run unit & integration tests
make test

# Run tests with race detector
make test-race

# Run static analysis
make vet

# Build binary
make build
```

## Coding Guidelines

1. **Go Backend**:
   - Follow standard `gofmt` formatting and ensure `go vet ./...` passes cleanly.
   - Add or update unit/integration tests for parser, producer, pipeline, profile, ruleset, and server changes.
   - Keep SSRF protections, `goja` sandbox timeouts, and `api_token` middleware intact.
2. **Web Console (`web/`)**:
   - Keep `web/` **zero-Node / zero-build**: use native browser ES Modules (`.js`) with explicit relative imports and existing classes/variables in `web/styles.css`.
   - Do not introduce `package.json`, React, TypeScript, or bundler configs.
   - Keep API changes aligned with [`api/openapi.yaml`](api/openapi.yaml).

## Pull Request Process

1. Fork the repository and create your branch from `main` (e.g., `feat/my-feature` or `fix/issue-123`).
2. Ensure `make vet` and `make test-race` pass before opening a PR.
3. Use clear, concise commit messages (Conventional Commits such as `feat:`, `fix:`, `docs:`, `chore:` are preferred).
4. Fill out the Pull Request template with context and verification steps.
