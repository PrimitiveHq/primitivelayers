---
sidebar_position: 7
title: "Configuration"
description: "Project configuration, environment variables, CORS, and storage modes for PrimitiveLayers."
---

PrimitiveLayers has two main configuration surfaces:

1. **`pl.config.json`** for project metadata and scaffolded settings
2. **environment variables** for server-style deployments

## `pl.config.json`

`pl init` writes `pl.config.json` to the project root.

### Example

```json
{
  "name": "my-dashboard",
  "version": "0.1.0",
  "primitives": {
    "include": ["src/primitives/**/*.json"]
  },
  "validation": {
    "strict": true,
    "require_descriptions": true
  },
  "serve": {
    "port": 4200
  }
}
```

### Fields

| Field | Type | Default | Meaning |
| --- | --- | --- | --- |
| `name` | string | project directory name | Project name used by `pl serve` in the discovery manifest |
| `version` | string | `0.1.0` | Project version used by `pl serve` in the discovery manifest |
| `primitives.include` | string[] | `['src/primitives/**/*.json']` | Project convention for where primitive files live |
| `validation.strict` | boolean | `true` | Scaffolded validation preference |
| `validation.require_descriptions` | boolean | `true` | Scaffolded documentation preference |
| `serve.port` | number | `4200` | Suggested local port in generated projects |

### Current runtime behavior

`pl.config.json` is scaffolded by `cmd/pl/init.go`, but the current CLI reads only part of it:

- `pl serve` reads `name` and `version`
- `pl validate` does not currently read `validation.*`
- `pl serve` does not currently read `serve.port`; use `--port` on the command line

That makes `pl.config.json` a mix of active metadata and project conventions.

## Environment variables

Environment-based config lives in `internal/config/config.go` and `.env.example`.

| Variable | Default | Meaning |
| --- | --- | --- |
| `PL_PORT` | `8080` | HTTP listen port |
| `PL_HOST` | `0.0.0.0` | Bind address |
| `PL_DATABASE_URL` | empty | PostgreSQL connection string; when empty, the app stays in in-memory mode |
| `PL_LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `PL_ENV` | `development` | Environment label: `development`, `staging`, `production` |

### Validation rules

`internal/config.Config.Validate()` enforces a few safety checks:

- `PL_PORT` must parse as an integer
- out-of-range ports fall back to `8080`
- invalid log levels fall back to `info`
- invalid environments fall back to `development`

## `.env.example`

The repository root includes `.env.example`:

```dotenv
PL_PORT=8080
PL_HOST=0.0.0.0
# PL_DATABASE_URL=postgres://user:password@localhost:5432/primitivelayers?sslmode=disable
PL_LOG_LEVEL=info
PL_ENV=development
```

A common local workflow is:

```bash
cp .env.example .env
```

`make setup` does that for you automatically if `.env` does not exist yet.

## CORS configuration

CORS is handled by `internal/server/server.go`.

### Default behavior

If you do not provide any CORS origins, the server allows:

```text
http://localhost:4200
```

### Custom origins

The HTTP server config supports a `cors_origins` array (Go field: `server.Config.CORSOrigins`).

```json
{
  "cors_origins": [
    "http://localhost:4200",
    "https://design.example.com"
  ]
}
```

### Allow all origins

```json
{
  "cors_origins": ["*"]
}
```

The middleware also sets:

- `Access-Control-Allow-Methods: GET, POST, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type, Authorization`
- `Access-Control-Max-Age: 86400` for preflight responses

## Storage modes

### In-memory mode (current default)

This is the active mode used by the CLI and example server today.

- primitives are loaded from JSON files on disk
- the registry lives in memory
- restarting the process rebuilds the registry from those files

This is the behavior you get when:

- `PL_DATABASE_URL` is empty
- you run `pl serve`
- you run `cmd/server/`
- you run the example dashboard

### PostgreSQL mode

PrimitiveLayers exposes `PL_DATABASE_URL` and documents PostgreSQL in the README and changelog, but the main discovery flows in this repository still load primitives from JSON into the in-memory registry.

Use the environment variable like this:

```bash
export PL_DATABASE_URL='postgres://user:password@localhost:5432/primitivelayers?sslmode=disable'
```

Today, treat this as deployment-oriented configuration rather than the primary local-development path.

## Docker and Compose

The root `docker-compose.yml` shows the standard container setup:

```yaml
services:
  dashboard:
    build: .
    ports:
      - "8080:8080"
    environment:
      - PL_PORT=8080
```

The Docker image runs the example dashboard binary by default:

```dockerfile
CMD ["dashboard"]
```

## Practical recommendations

- keep `pl.config.json` in the project root so `pl serve` can pick up `name` and `version`
- use command-line flags for `pl serve` and `pl validate` when you need to override defaults today
- use `.env.example` as the source of truth for deployment environment variables
- set `cors_origins` explicitly when serving requests from browser-based agent or design-tool clients

## Related

- [CLI Reference](./cli-reference)
- [Troubleshooting](./troubleshooting)
