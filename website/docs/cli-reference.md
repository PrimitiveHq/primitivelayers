---
sidebar_position: 6
title: "CLI Reference"
description: "Reference for the core PrimitiveLayers CLI commands and the standalone server."
---

The `pl` binary is defined in `cmd/pl/`. This page focuses on the four core commands used throughout the docs site: `init`, `validate`, `serve`, and `version`.

> `pl` also contains additional subcommands such as `mcp`, `lint`, `snapshot`, `migrate`, `registry`, and `preview`. Those commands are available in the source tree, but the core workflow starts here.

## Build the CLI

```bash
go build -o bin/pl ./cmd/pl/
```

## Global flag

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--verbose` | `-v` | `false` | Enable debug-style logging on stderr |

## `pl init`

Initialize a new PrimitiveLayers project.

### Usage

```bash
pl init [project-name]
```

### Description

`pl init` creates:

- `src/primitives/`
- `src/tests/compositions/`
- `schemas/`
- `pl.config.json`
- a starter `README.md`
- `src/primitives/example.json`

The default project name is `my-primitives`.

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--template` | `basic` | Template to scaffold: `basic` or `dashboard` |
| `--sdk` | `typescript` | SDK language label to print in the scaffold summary: `typescript` or `go` |
| `--no-git` | `false` | Accepted flag; current implementation does not initialize Git either way |

### Examples

```bash
pl init my-project
pl init --template dashboard my-dashboard
pl init --template dashboard --sdk go my-dashboard
pl init --no-git my-project
```

### Notes

- project names must be relative paths and may not contain `..`
- the `dashboard` template writes a `metric-card` example primitive, not the full dashboard primitive set
- `--sdk` and `--no-git` are currently surfaced in the UX, but `runInit()` does not branch on them beyond printing the chosen SDK label

## `pl validate`

Validate primitive definitions or a composition file.

### Usage

```bash
pl validate [flags]
```

### Description

Without `--composition`, the command validates primitive JSON files.

With `--composition`, it:

1. loads primitives from `--dir`
2. builds an in-memory registry
3. parses the composition request
4. runs the composition engine from `internal/compose`

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--strict` | `false` | Forward `options.strict` when validating a composition |
| `--json` | `false` | Print JSON output instead of human-readable output |
| `--dir` | `src/primitives` | Directory containing primitive JSON files |
| `--composition` | empty | Path to a composition request JSON file |

### Examples

```bash
pl validate
pl validate --strict
pl validate --json
pl validate --dir examples/dashboard/primitives
pl validate --composition compositions/sales-dashboard.json --dir src/primitives
```

### Behavior details

- primitive validation looks for `*.json` in `--dir`
- if none are found, it falls back to `*.json` in the current directory
- if it still finds nothing, it prints a friendly hint to run `pl init`
- composition files are parsed as `compose.ValidateRequest`, so they can include both `composition` and `options`

### Typical output

Primitive validation:

```text
✓ src/primitives/layout-grid.json (layout-grid v1.0.0) — valid
✓ src/primitives/metric-card.json (metric-card v1.2.0) — valid

2 of 2 primitives valid.
```

Composition validation:

```text
✓ Composition compositions/sales-dashboard.json — valid
```

JSON output:

```json
{
  "results": [
    {
      "file": "src/primitives/metric-card.json",
      "valid": true,
      "id": "metric-card",
      "version": "1.2.0"
    }
  ],
  "summary": {
    "total": 1,
    "valid": 1,
    "invalid": 0
  }
}
```

## `pl serve`

Start a local development server with the discovery endpoints.

### Usage

```bash
pl serve [flags]
```

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--port` | `4200` | Port number |
| `--host` | `localhost` | Bind host |
| `--dir` | `src/primitives` | Directory containing primitive JSON files |

### Examples

```bash
pl serve
pl serve --port 8080
pl serve --host 0.0.0.0 --port 4200
pl serve --dir examples/dashboard/primitives
```

### What it does

- loads `*.json` primitives from `--dir`
- falls back to `*.json` in the current directory if the directory is empty
- reads `pl.config.json` when present and uses `name` and `version` in the discovery manifest
- mounts the HTTP API under `/.well-known/primitivelayers`

### Sample startup output

```text
PrimitiveLayers Dev Server
├─ Discovery: http://localhost:4200/.well-known/primitivelayers/discover
├─ Primitives: http://localhost:4200/.well-known/primitivelayers/primitives
└─ 3 primitives loaded

Listening... (press Ctrl+C to stop)
```

### Important note about `pl.config.json`

The current implementation reads `name` and `version` from `pl.config.json`, but it does **not** currently read `serve.port`. Use the `--port` flag to change the listen port.

## `pl version`

Print the CLI version string.

### Usage

```bash
pl version
```

### Example output

```text
pl version dev
```

In release builds, `main.version` is usually injected with `-ldflags`.

### Related subcommand: `pl version check`

`pl version` also includes a `check` subcommand for semver analysis.

```bash
pl version check old.json new.json
pl version check old.json new.json --json
```

It compares two primitive JSON files, runs `internal/version.DetectChanges()`, and prints the recommended bump.

## Standalone server (`cmd/server/`)

The standalone server is a separate binary from the CLI. It loads primitive JSON files from a directory and serves the discovery API.

### Build

```bash
go build -o bin/server ./cmd/server/
```

### Usage

```bash
./bin/server -port 8080 -host localhost -primitives .
```

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-port` | `8080` | HTTP listen port |
| `-host` | `localhost` | Bind address |
| `-primitives` | `.` | Directory containing primitive JSON files |

### Examples

```bash
./bin/server
./bin/server -port 3000 -host 0.0.0.0 -primitives ./examples/dashboard/primitives
```

### Notes

- the server rejects `-primitives` paths containing `..`
- it logs every successfully loaded primitive
- unlike `pl serve`, it does not read `pl.config.json`; it serves as `PrimitiveLayers Server` version `0.1.0`

## Related

- [Configuration](./configuration)
- [Discovery Endpoints](./api-reference/discovery-protocol)
