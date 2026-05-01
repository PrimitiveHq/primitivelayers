# Architecture

PrimitiveLayers uses a layered architecture separating public API types from internal engine logic.

## High-Level Overview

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

## Dual-Model System

PrimitiveLayers maintains two separate models for primitives:

### 1. Public SDK Types (`pkg/primitives/`)

The `pkg/primitives` package defines the **public-facing** Go types used by consumers:
- `Primitive` — the canonical primitive definition with ID, version, kind, intent, schema, constraints, and metadata.
- `Registry` — a thread-safe in-memory registry for registering, querying, and versioning primitives.
- Consumers import these types to define primitives programmatically (see `examples/dashboard/`).

### 2. Internal Domain Types (`internal/model/`)

The `internal/model` package defines types used by the **composition engine**:
- Composition trees, data pipes, and validation results.
- These types are not exported and are only used within `internal/compose/` and `internal/composition/`.

### Why Two Models?

- **Separation of concerns**: Public types are stable and minimal; internal types can evolve freely.
- **Composition vs. definition**: Defining a primitive (public) is different from validating a composition tree (internal).

## Key Packages

| Package | Responsibility |
|---|---|
| `cmd/pl` | CLI tool (init, validate, serve, version) |
| `cmd/server` | Standalone HTTP server |
| `internal/server` | Discovery protocol server with full endpoint suite |
| `internal/compose` | Composition engine with data pipe validation |
| `internal/composition` | Tree-based composition validation |
| `internal/config` | Environment-based configuration |
| `internal/schema` | JSON Schema validation |
| `internal/version` | Semver breaking-change detection |
| `internal/store` | PostgreSQL persistence (optional) |
| `internal/registry` | Registry service layer |
| `pkg/primitives` | Public SDK types and thread-safe registry |
| `sdk/typescript` | TypeScript SDK with builder API |

## Discovery Protocol

All endpoints are served under `/.well-known/primitivelayers/`:

- `GET /discover` — Full manifest with app info, runtime, and primitive summaries
- `GET /primitives` — List primitives with filtering and pagination
- `GET /primitives/{id}` — Primitive detail with HATEOAS links
- `GET /primitives/{id}/schema` — Primitive schema
- `GET /primitives/{id}/versions` — Version history
- `GET /constraints` — All constraints
- `GET /constraints/{id}` — Per-primitive constraints
- `POST /compose/validate` — Composition validation
- `GET /health` — Health check

## Composition Engines

The project contains two composition validation packages:

| Package | Status | Used By | Type System |
|---|---|---|---|
| `internal/compose` | **Active** | `internal/server`, `cmd/pl` | `pkg/primitives` (public SDK types) |
| `internal/composition` | **Deprecated** | `internal/api`, `internal/discovery` | `internal/model` (internal domain types) |

**`internal/compose`** is the primary engine. It validates composition trees using the public `pkg/primitives.Registry`, supports data pipe validation, constraint checking, and generates composition IDs. New code should use this engine.

**`internal/composition`** is a legacy engine that operates on `internal/model` types. It is retained because `internal/api` and `internal/discovery` depend on `internal/model.Composition` trees. It should not be used in new code.

## Storage

PrimitiveLayers supports two storage modes:

- **In-memory** (default): Primitives are loaded from JSON files or registered programmatically. No database required.
- **PostgreSQL** (optional): Set `PL_DATABASE_URL` to enable persistent storage via `internal/store`.
