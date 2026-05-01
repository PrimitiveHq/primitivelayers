# Contributing to PrimitiveLayers

Thank you for your interest in contributing! This guide covers the workflow, conventions, and standards we follow.

## Getting Started

1. Fork and clone the repository.
2. Install prerequisites: **Go 1.23+** and **Node.js 18+** (for the TypeScript SDK).
3. Copy `.env.example` to `.env` and adjust if needed.
4. Run `make build-all && make test-all` to verify everything works.

## Development Workflow

1. Create a feature branch from `main`:
   ```bash
   git checkout -b feature/my-feature
   ```
2. Make your changes with tests.
3. Run the full check suite:
   ```bash
   make fmt          # Format Go code
   make lint         # Run linters
   make test-all     # Run Go + TypeScript tests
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

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
