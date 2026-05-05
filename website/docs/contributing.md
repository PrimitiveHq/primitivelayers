---
sidebar_position: 10
title: "Contributing"
description: "How to contribute to PrimitiveLayers."
---

# Contributing to PrimitiveLayers

Thank you for your interest in contributing! This guide covers the workflow, conventions, and standards we follow.

## Getting Started

1. Fork and clone the repository.
2. Install prerequisites: **Go 1.23+** and **Node.js 18+** (for the TypeScript SDK).
3. Run the one-command setup:
   ```bash
   make setup
   ```
   This copies `.env.example` → `.env` (if not present), installs git hooks, and builds everything.

## Development Workflow

1. Create a feature branch from `main`:
   ```bash
   git checkout -b feature/my-feature
   ```
2. Make your changes with tests.
3. Run the full quality check before pushing:
   ```bash
   make check     # fmt + lint + all tests
   ```
4. Commit with a clear, descriptive message (see below).
5. Push and open a pull request against `main`.

## Commit Messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: add streaming support to composition validator
fix: handle nil config in metric-card primitive
docs: update API endpoint examples in README
test: add edge-case tests for breaking-change detection
chore: upgrade Go dependencies
```

## Coding Standards

### Go

- Follow standard Go conventions (`gofmt`, `go vet`).
- Use `go test -race` to catch data races.
- Keep packages focused — one responsibility per package.
- Return errors rather than panicking.
- Add table-driven tests for non-trivial logic.

### TypeScript (SDK)

- Use TypeScript strict mode.
- Write tests with [Vitest](https://vitest.dev/).
- Export public types from `src/index.ts`.

## Pull Request Process

1. Ensure CI passes (build, lint, test).
2. Keep PRs focused — one feature or fix per PR.
3. Update documentation if your change affects public APIs or configuration.
4. A maintainer will review and may request changes before merging.

## Reporting Issues

- Use GitHub Issues for bug reports and feature requests.
- Include reproduction steps, expected vs actual behavior, and environment details.

## Troubleshooting

### Port already in use

If the dev server fails with "address already in use", specify a different port:

```bash
make serve-dev                # default: 4200
go run ./cmd/pl/ serve --port 4201
```

### No primitive definition files found

The CLI looks for JSON files in `src/primitives/` then falls back to the current directory. Make sure you're running commands from a PrimitiveLayers project root, or run `pl init` to scaffold one.

### golangci-lint not installed

`make lint` will print a warning and continue if `golangci-lint` is not installed. To install it:

```bash
# See https://golangci-lint.run/welcome/install/
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](https://github.com/primitivelayers/primitivelayers/blob/main/LICENSE).
