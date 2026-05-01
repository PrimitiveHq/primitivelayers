# API Reference

All discovery endpoints are served under `/.well-known/primitivelayers/`.

## Discovery

### `GET /discover`

Returns the full discovery manifest.

**Response** `200 OK`:

```json
{
  "protocol_version": "1.0.0",
  "app": {
    "name": "ExampleDashboard",
    "version": "1.0.0",
    "description": "A composable dashboard application",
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
      { "id": "layout-grid", "version": "1.0.0", "kind": "layout", "intent": "arrange-children-in-grid" }
    ]
  },
  "constraints_url": "/.well-known/primitivelayers/constraints",
  "compose_url": "/.well-known/primitivelayers/compose",
  "authentication": {
    "required": false,
    "methods": ["bearer", "api-key"],
    "scopes": ["compose:read", "compose:write", "compose:render"]
  }
}
```

## Primitives

### `GET /primitives`

List all primitives with optional filtering and pagination.

**Query Parameters**:

| Parameter | Type | Description |
|---|---|---|
| `kind` | string | Filter by kind (`ui`, `layout`, `data_source`, `logic`, `composite`) |
| `intent` | string | Filter by primary intent |
| `page` | int | Page number (default: 1) |
| `per_page` | int | Items per page (default: 20, max: 100) |

**Response** `200 OK`:

```json
{
  "primitives": [ ... ],
  "total": 7,
  "page": 1,
  "per_page": 20
}
```

### `GET /primitives/{id}`

Get full primitive definition.

**Response** `200 OK`:

```json
{
  "id": "metric-card",
  "version": "1.2.0",
  "kind": "ui",
  "intent": { "primary": "display-single-metric", ... },
  "schema": { ... },
  "constraints": { ... },
  "metadata": { ... },
  "_links": {
    "self": "/.well-known/primitivelayers/primitives/metric-card",
    "schema": "/.well-known/primitivelayers/primitives/metric-card/schema",
    "constraints": "/.well-known/primitivelayers/constraints/metric-card",
    "versions": "/.well-known/primitivelayers/primitives/metric-card/versions"
  }
}
```

**Response** `404 Not Found`:

```json
{ "error": "primitive not found" }
```

### `GET /primitives/{id}/schema`

Get primitive JSON schema.

### `GET /primitives/{id}/versions`

Get version history for a primitive.

**Response** `200 OK`:

```json
{
  "id": "metric-card",
  "versions": [
    { "version": "1.2.0", "deprecated": false }
  ]
}
```

## Constraints

### `GET /constraints`

Get all primitive constraints.

**Response** `200 OK`:

```json
{
  "constraints": {
    "metric-card": {
      "allowed_in": ["layout-*", "dashboard-*"],
      "max_instances": 20
    }
  }
}
```

### `GET /constraints/{id}`

Get constraints for a specific primitive.

## Composition

### `POST /compose/validate`

Validate a composition tree against registered primitives.

**Request Body**:

```json
{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "config": { "columns": 3 },
      "children": [
        {
          "slot": "default",
          "primitive": "metric-card",
          "config": { "metric": "revenue", "format": "currency" }
        }
      ]
    },
    "data_pipes": []
  }
}
```

**Response** `200 OK`:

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

## Health

### `GET /health`

**Response** `200 OK`:

```json
{
  "status": "ok",
  "primitives": 7
}
```
