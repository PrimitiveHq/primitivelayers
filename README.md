# PrimitiveLayers

**A composable-primitive discovery and composition engine for AI agents and design tools.**

Define atomic UI, logic, and data primitives with schemas and constraints. Validate compositions against rules. Serve everything over a standards-based discovery protocol. Let AI agents safely compose interfaces by querying what's available, what's allowed, and what's valid.

[![CI](https://github.com/primitivelayers/primitivelayers/actions/workflows/ci.yml/badge.svg)](https://github.com/primitivelayers/primitivelayers/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go)](https://go.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-SDK-3178C6?logo=typescript)](https://www.typescriptlang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

---

## Features

- **Primitive Registry** — Register, version, and discover primitives by type (ui, layout, data\_source, logic, composite)
- **Composition Engine** — Validate compositions against schemas, layout constraints, instance limits, conflict rules, and data pipes
- **Discovery Protocol** — Standards-based `/.well-known/primitivelayers/` endpoints for agent discovery
- **JSON Schema Validation** — Config payloads checked against primitive input schemas at composition time
- **Breaking-Change Detection** — Compare primitive versions for removed properties, type changes, new required fields
- **Data Pipes** — Connect output ports to input ports across primitive instances with optional transforms
- **TypeScript SDK** — Type-safe builder API for defining primitives, schemas, constraints, and validating compositions
- **CLI Tooling** — `pl init`, `pl validate`, `pl serve` for local development workflows

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    PrimitiveLayers                       │
│                                                         │
│  ┌───────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │   CLI (pl)    │  │  Go Server   │  │  TS SDK      │  │
│  │  init/validate│  │  REST API    │  │  define/     │  │
│  │  serve        │  │  discovery   │  │  validate    │  │
│  └───────┬───────┘  └──────┬───────┘  └──────────────┘  │
│          │                 │                             │
│  ┌───────▼─────────────────▼───────┐                    │
│  │        Core Engine              │                    │
│  │  ┌──────────┐ ┌──────────────┐  │                    │
│  │  │ Registry │ │ Composition  │  │                    │
│  │  │          │ │  Validator   │  │                    │
│  │  └──────────┘ └──────────────┘  │                    │
│  │  ┌──────────┐ ┌──────────────┐  │                    │
│  │  │ Schema   │ │  Version     │  │                    │
│  │  │ Validator│ │  Detection   │  │                    │
│  │  └──────────┘ └──────────────┘  │                    │
│  └─────────────────────────────────┘                    │
└─────────────────────────────────────────────────────────┘
```

## Quick Start

### Prerequisites

- **Go 1.23+** (for the server and CLI)
- **Node.js 18+** (for the TypeScript SDK, optional)

### Build Everything

```bash
git clone https://github.com/primitivelayers/primitivelayers.git
cd primitivelayers
make build-all    # Builds Go binaries + TypeScript SDK
make test-all     # Runs all Go + TypeScript tests
```

### Run the Example Dashboard

```bash
make serve
# → ExampleDashboard running at http://localhost:8080
# → Discovery: http://localhost:8080/.well-known/primitivelayers/discover
```

### Using the CLI

```bash
# Build the CLI
go build -o bin/pl ./cmd/pl/

# Initialize a new project
./bin/pl init --template dashboard my-dashboard

# Validate primitive definitions
./bin/pl validate --strict

# Start a local dev server
./bin/pl serve --port 4200
```

## Project Structure

```
primitivelayers/
├── cmd/
│   ├── pl/                  # CLI tool (init, validate, serve, version)
│   └── server/              # Standalone HTTP server
├── internal/
│   ├── compose/             # Composition engine with data pipes
│   ├── config/              # Environment-based configuration
│   ├── server/              # Discovery server with full endpoint suite
│   └── version/             # Semver change detection and bumping
├── pkg/
│   └── primitives/          # Public SDK types and thread-safe registry
├── sdk/
│   └── typescript/          # TypeScript SDK (@primitivelayers/sdk)
│       ├── src/
│       │   ├── core/        # Core type definitions
│       │   ├── define/      # definePrimitive, Schema, Constraint, Intent, Port
│       │   └── validate/    # Composition validator
│       └── test/            # Vitest test suite
├── examples/
│   └── dashboard/           # Reference dashboard application
│       ├── main.go          # Dashboard server with 7 registered primitives
│       ├── primitives/      # Individual primitive definition files
│       └── compositions/    # Sample composition files
├── Dockerfile               # Multi-stage Docker build
├── docker-compose.yml       # Docker Compose configuration
├── Makefile                 # Build, test, lint, serve targets
└── go.mod                   # Go module definition
```

## CLI Usage

### `pl init`

Scaffolds a new PrimitiveLayers project:

```bash
pl init my-project                       # Basic template
pl init --template dashboard my-project  # Dashboard template
pl init --sdk go my-project              # Use Go SDK instead of TypeScript
pl init --no-git my-project              # Skip git initialization
```

| Flag | Default | Description |
|---|---|---|
| `--template` | `basic` | Project template (`basic`, `dashboard`) |
| `--sdk` | `typescript` | SDK language (`typescript`, `go`) |
| `--no-git` | `false` | Skip git initialization |

Creates the directory structure, `pl.config.json`, example primitives, and a quickstart README.

#### Template Differences

**`basic`** (default): Generates a minimal project with a single `example-widget` primitive that has a `title` config field and an `allowed_in: ["layout-*"]` constraint. Best for getting started.

**`dashboard`**: Generates a richer project with a `metric-card` primitive that includes multiple config fields (`metric`, `label`, `format`, `show_trend`), dashboard-oriented constraints (`allowed_in: ["layout-*", "dashboard-*"]`, `max_instances: 20`), and metadata with tags. Best for exploring the full feature set.

### `pl validate`

Validates primitive definitions against the schema:

```bash
pl validate                              # Validates src/primitives/*.json
pl validate --strict                     # Strict mode — treats warnings as errors
pl validate --json                       # Output results as JSON
pl validate --dir path/to/primitives     # Custom primitives directory
pl validate --composition comp.json      # Validate a composition file
```

| Flag | Default | Description |
|---|---|---|
| `--strict` | `false` | Treat warnings as errors |
| `--json` | `false` | Output results as JSON |
| `--dir` | `src/primitives` | Directory containing primitive JSON files |
| `--composition` | | Validate a specific composition file |

### `pl serve`

Starts a local discovery server for development:

```bash
pl serve                                 # Default: localhost:4200
pl serve --port 8080                     # Custom port
pl serve --host 0.0.0.0                  # Bind to all interfaces
pl serve --dir path/to/primitives        # Custom primitives directory
```

| Flag | Default | Description |
|---|---|---|
| `--port` | `4200` | Port number |
| `--host` | `localhost` | Host to bind to |
| `--dir` | `src/primitives` | Directory containing primitive JSON files |

Serves the discovery protocol at `/.well-known/primitivelayers/`.

### `pl version`

Prints the CLI version:

```bash
pl version
# → pl version 0.1.0
```

### Standalone Server

The `cmd/server/` binary runs a standalone HTTP discovery server without the CLI. It loads primitive JSON files from a directory and serves the discovery protocol.

```bash
# Build the standalone server
go build -o bin/server ./cmd/server/

# Run with defaults (port 8080, current directory)
./bin/server

# Custom port, host, and primitives directory
./bin/server -port 3000 -host 0.0.0.0 -primitives ./my-primitives/
```

**Flags:**

| Flag | Default | Description |
|---|---|---|
| `-port` | `8080` | HTTP listen port |
| `-host` | `localhost` | Bind address |
| `-primitives` | `.` | Directory containing primitive `*.json` files |

The server mounts all discovery endpoints under `/.well-known/primitivelayers/`.

## API Endpoints

All discovery endpoints are served under `/.well-known/primitivelayers/`:

### Discovery

```http
GET /.well-known/primitivelayers/discover
```

Returns the full discovery manifest with app info, runtime capabilities, and primitive summaries:

```json
{
  "protocol_version": "1.0.0",
  "app": {
    "name": "ExampleDashboard",
    "version": "1.0.0",
    "description": "A composable dashboard application with PrimitiveLayers",
    "publisher": "@primitivelayers"
  },
  "runtime": {
    "version": "1.0.0",
    "render_targets": ["html", "json-tree"],
    "max_composition_depth": 10,
    "max_primitives_per_composition": 100
  },
  "primitives": {
    "count": 7,
    "list_url": "/.well-known/primitivelayers/primitives",
    "summary": [
      { "id": "layout-grid", "version": "1.0.0", "kind": "layout", "intent": "arrange-children-in-grid" },
      { "id": "metric-card", "version": "1.2.0", "kind": "ui", "intent": "display-single-metric" }
    ]
  },
  "constraints_url": "/.well-known/primitivelayers/constraints",
  "compose_url": "/.well-known/primitivelayers/compose"
}
```

### List Primitives

```http
GET /.well-known/primitivelayers/primitives
GET /.well-known/primitivelayers/primitives?kind=ui
GET /.well-known/primitivelayers/primitives?intent=display-single-metric
```

### Get Primitive Detail

```http
GET /.well-known/primitivelayers/primitives/{id}
GET /.well-known/primitivelayers/primitives/{id}/schema
GET /.well-known/primitivelayers/primitives/{id}/versions
```

### Constraints

```http
GET /.well-known/primitivelayers/constraints
GET /.well-known/primitivelayers/constraints/{id}
```

### Composition Validation

```http
POST /.well-known/primitivelayers/compose/validate
Content-Type: application/json

{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "config": { "columns": 3 },
      "children": [
        {
          "slot": "default",
          "primitive": "metric-card",
          "config": { "metric": "revenue", "format": "currency", "show_trend": true }
        },
        {
          "slot": "default",
          "primitive": "metric-card",
          "config": { "metric": "users", "format": "number" }
        }
      ]
    },
    "data_pipes": []
  }
}
```

Response:

```json
{
  "valid": true,
  "errors": [],
  "warnings": [],
  "resolved_versions": {
    "layout-grid": "1.0.0",
    "metric-card": "1.2.0"
  },
  "composition_id": "comp_a1b2c3d4"
}
```

### Health

```http
GET /.well-known/primitivelayers/health
→ { "status": "ok", "primitives": 7 }
```

## TypeScript SDK

The `@primitivelayers/sdk` package provides a type-safe builder API for defining primitives and validating compositions.

### Installation

```bash
cd sdk/typescript
npm install
npm run build
```

### Defining Primitives

```typescript
import { definePrimitive, Schema, Constraint, Intent, Port } from '@primitivelayers/sdk';

const MetricCard = definePrimitive({
  id: 'metric-card',
  version: '1.2.0',
  kind: 'ui',
  intent: Intent.create({
    primary: 'display-single-metric',
    description: 'Displays a single numeric metric with trend indicator',
    categories: ['visualization', 'metrics'],
  }),
  schema: {
    config: Schema.object({
      metric: Schema.string().required().describe('The metric identifier'),
      label: Schema.string().describe('Display label'),
      format: Schema.enum(['number', 'currency', 'percentage']).default('number'),
      show_trend: Schema.boolean().default(false),
    }),
    inputPorts: [
      Port.input('data', Schema.object({
        value: Schema.number().required(),
        previous_value: Schema.number(),
      })).describe('External data input'),
    ],
    outputPorts: [
      Port.output('selected_metric', Schema.object({
        metric_id: Schema.string().required(),
      })).describe('Emitted when clicked'),
    ],
    events: [
      { name: 'metric-click', description: 'Fired when clicked' },
    ],
  },
  constraints: Constraint.builder()
    .allowedIn('layout-*', 'dashboard-*')
    .maxInstances(20)
    .build(),
  metadata: {
    display_name: 'Metric Card',
    tags: ['dashboard', 'metrics'],
    author: 'PrimitiveLayers Core',
    license: 'MIT',
  },
});
```

### Schema Builder

The `Schema` factory provides fluent builders for JSON Schema generation:

```typescript
Schema.string()                            // { type: "string" }
Schema.string().required()                 // Marks as required in parent object
Schema.number().min(0).max(100)            // { type: "number", minimum: 0, maximum: 100 }
Schema.integer().min(1).max(12).default(2) // { type: "integer", ... }
Schema.boolean().default(false)            // { type: "boolean", default: false }
Schema.enum(['a', 'b', 'c']).default('a')  // { type: "string", enum: [...] }
Schema.object({ name: Schema.string() })   // { type: "object", properties: {...} }
Schema.array(Schema.string())              // { type: "array", items: {...} }
```

### Constraint Builder

```typescript
Constraint.builder()
  .canContain('*')                          // Accept any child
  .allowedIn('layout-*', 'root')            // Only allowed in layout containers
  .requires('data-source', { relationship: 'ancestor' })
  .conflictsWith('competing-widget')
  .maxInstances(5)
  .minChildren(1)
  .maxChildren(20)
  .build();
```

### Validating Compositions

```typescript
import { createValidator } from '@primitivelayers/sdk';

const validator = createValidator([MetricCard, GridLayout, DataSource]);

const result = validator.validate({
  root: {
    primitive: 'layout-grid',
    config: { columns: 2 },
    children: [
      { slot: 'default', primitive: 'metric-card', config: { metric: 'revenue' } },
    ],
  },
  data_pipes: [],
});

console.log(result.valid);    // true
console.log(result.errors);   // []
console.log(result.warnings); // []
```

## Reference Dashboard

The `examples/dashboard/` directory contains a fully working reference application with 7 registered primitives:

| Primitive | Kind | Intent |
|---|---|---|
| `layout-grid` | layout | Arrange children in a responsive CSS grid |
| `layout-stack` | layout | Arrange children in a vertical stack |
| `metric-card` | ui | Display a single metric with trend indicator |
| `timeseries-chart` | ui | Interactive time series chart with zoom/pan |
| `data-table` | ui | Sortable, filterable data table |
| `filter-bar` | ui | Global filter controls for data-driven dashboards |
| `api-data-source` | data\_source | Connect to REST/GraphQL APIs for data |

Run it:

```bash
make serve
# Visit http://localhost:8080
# Discovery at http://localhost:8080/.well-known/primitivelayers/discover
```

## Docker Deployment

### Build and Run

```bash
# Build the Docker image
docker build -t primitivelayers .

# Run the container
docker run -p 8080:8080 primitivelayers
```

### Docker Compose

```bash
docker compose up --build
```

The container exposes port 8080 with a health check at `/.well-known/primitivelayers/health`.

### Configuration

| Variable | Default | Description |
|---|---|---|
| `PL_PORT` | `8080` | HTTP listen port |
| `PL_HOST` | `0.0.0.0` | Bind address |
| `PL_DATABASE_URL` | — | PostgreSQL connection string (optional) |
| `PL_LOG_LEVEL` | `info` | Log verbosity |
| `PL_ENV` | `development` | Environment name |

CORS: When no origins are configured, the server defaults to allowing `http://localhost:4200`. Configure `cors_origins` in the server config to customize allowed origins.

## Development

### Makefile Targets

```bash
make build        # Build CLI + dashboard binaries → bin/
make test         # Run Go tests with -race
make test-cover   # Run Go tests with coverage report (outputs coverage.html)
make lint         # Run go vet
make serve        # Build and start example dashboard
make serve-dev    # Start dev server via CLI (port 4200)
make dev          # Start dev server with hot-reload (requires air)

make sdk-install  # Install TypeScript dependencies
make sdk-build    # Build TypeScript SDK
make sdk-test     # Run TypeScript tests

make test-all     # Run all tests (Go + TypeScript)
make build-all    # Build everything (Go + TypeScript)

make docker-build # Build Docker image
make docker-run   # Build and run Docker container

make clean        # Remove build artifacts
make help         # Show all targets
```

### Running Tests

```bash
# Go tests only
go test ./... -v -race

# TypeScript SDK tests only
cd sdk/typescript && npm test

# Everything
make test-all
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/my-feature`)
3. Write tests for new functionality
4. Ensure all tests pass (`make test-all`)
5. Run the linter (`make lint`)
6. Commit your changes with clear messages
7. Push and open a pull request

## License

MIT
