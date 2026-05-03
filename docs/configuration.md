# Configuration Reference

## `pl.config.json`

The `pl.config.json` file is the project-level configuration for PrimitiveLayers. It is created automatically by `pl init` and must live in the project root directory.

### Example

```json
{
  "name": "my-project",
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

| Field | Type | Default | Description |
|---|---|---|---|
| `name` | `string` | Project directory name | The project name, used in discovery manifests. |
| `version` | `string` | `"0.1.0"` | Semver version of the project. |
| `primitives.include` | `string[]` | `["src/primitives/**/*.json"]` | Glob patterns specifying where primitive JSON files are located. |
| `validation.strict` | `boolean` | `true` | When `true`, `pl validate` treats warnings as errors. |
| `validation.require_descriptions` | `boolean` | `true` | When `true`, validation fails if primitives lack `intent.description`. |
| `serve.port` | `integer` | `4200` | Port used by `pl serve` for the local development server. |

### How It Affects Behavior

- **`pl validate`** uses `primitives.include` to find primitive files and `validation.*` to configure strictness.
- **`pl serve`** uses `serve.port` as the default listen port (overridden by `--port` flag).
- **`pl init`** generates a default `pl.config.json` based on the selected `--template`.

## Environment Variables

The standalone server and Docker deployments use environment variables instead of `pl.config.json`.

| Variable | Default | Description |
|---|---|---|
| `PL_PORT` | `8080` | HTTP listen port. |
| `PL_HOST` | `0.0.0.0` | Bind address. |
| `PL_DATABASE_URL` | _(empty)_ | PostgreSQL connection string. When empty, the server uses in-memory storage. |
| `PL_LOG_LEVEL` | `info` | Log verbosity: `debug`, `info`, `warn`, `error`. |
| `PL_ENV` | `development` | Environment name: `development`, `staging`, `production`. |

### CORS

The server supports configurable CORS origins via `cors_origins` in the server config (or `Config.CORSOrigins` in the Go API). When no origins are configured, the server defaults to allowing `http://localhost:4200`. Set `cors_origins` to `["*"]` to allow all origins.

See `.env.example` in the repository root for a ready-to-use template.

## Database / Storage

PrimitiveLayers supports two storage modes:

### In-Memory Mode (default)

When `PL_DATABASE_URL` is empty or unset, the server stores primitives in memory. Primitives are loaded from JSON files at startup and lost when the process exits. This is the recommended mode for development and most deployments.

### PostgreSQL Mode

Set `PL_DATABASE_URL` to a PostgreSQL connection string to enable persistent storage:

```bash
PL_DATABASE_URL=postgres://user:password@localhost:5432/primitivelayers?sslmode=disable
```

**Note:** The PostgreSQL storage layer is provisioned for future use. The current implementation uses in-memory storage exclusively. When PostgreSQL support is fully implemented, migrations will be managed automatically at startup.
