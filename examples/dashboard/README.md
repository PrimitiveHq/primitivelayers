# Dashboard Example

A reference PrimitiveLayers application that registers 7 composable dashboard primitives and serves them via the discovery protocol.

## Running

```bash
# From the repository root
make serve

# Or directly
go run ./examples/dashboard/
```

The server starts at `http://localhost:8080` with:

- **Landing page**: `http://localhost:8080/`
- **Discovery**: `http://localhost:8080/.well-known/primitivelayers/discover`
- **Primitives list**: `http://localhost:8080/.well-known/primitivelayers/primitives`
- **Health check**: `http://localhost:8080/.well-known/primitivelayers/health`

## Registered Primitives

| Primitive | Kind | Description |
|---|---|---|
| `layout-grid` | layout | Responsive CSS grid with configurable columns, gap, and child limits |
| `layout-stack` | layout | Vertical stacking layout |
| `metric-card` | ui | KPI display with trend indicator, sparkline, and format options |
| `timeseries-chart` | ui | Time series visualization with zoom/pan, line/bar/area types |
| `data-table` | ui | Sortable, filterable data grid with pagination |
| `filter-bar` | ui | Global filters (text, select, multi-select, date-range) |
| `api-data-source` | data_source | REST/GraphQL data fetching with configurable refresh interval |

## How It Works

1. **Primitive loading**: `main.go` first tries to load primitives from JSON files in the `primitives/` directory. If none are found, it falls back to hardcoded Go definitions.
2. **Registration**: Each primitive is registered in a thread-safe `primitives.Registry`.
3. **Server**: A `chi` router mounts the discovery protocol handler at `/.well-known/primitivelayers` and serves a landing page at `/`.

## Project Structure

```
examples/dashboard/
├── main.go              # Server setup, primitive registration (hardcoded fallback)
├── primitives/          # JSON primitive definitions
│   ├── layout-grid.json
│   ├── layout-stack.json
│   ├── metric-card.json
│   └── timeseries-chart.json
├── compositions/        # Sample composition files
│   └── sales-dashboard.json
├── primitives.json      # Combined primitive definitions
└── primitives.yaml      # YAML variant of combined definitions
```

## Modifying Primitives

### Via JSON files (recommended)

Edit or add JSON files in `primitives/`. Each file follows the primitive schema:

```json
{
  "id": "my-widget",
  "version": "1.0.0",
  "kind": "ui",
  "intent": { "primary": "do-something", "description": "..." },
  "schema": { "config": { "type": "object", "properties": { ... } } },
  "constraints": { "allowed_in": ["layout-*"] }
}
```

Restart the server to pick up changes.

### Via Go code

Add a new primitive in `main.go` inside the `registerDashboardPrimitives` function using the `primitives.Primitive` struct and call `reg.Register(&p)`.

## Docker

```bash
# From the repository root
docker compose up --build
```

This builds the dashboard and exposes it on port 8080.
