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
    "required": false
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

**Pagination Behavior**:

- Results are sorted by primitive `id` in ascending order.
- `per_page` values above 100 are clamped to 100.
- If `page` exceeds the total number of pages, an empty `primitives` array is returned with the correct `total` count.
- Default page is 1 and default per_page is 20 when not specified.

**Response** `200 OK`:

```json
{
  "primitives": [ ... ],
  "total": 7,
  "page": 1,
  "per_page": 20
}
```

**Response** `400 Bad Request` (invalid or overlong `kind`/`intent` parameter):

```json
{ "error": "kind parameter contains invalid characters" }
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

**Response** `200 OK`: Returns the JSON schema object for the primitive.

**Response** `404 Not Found`:

```json
{ "error": "primitive not found" }
```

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

**Response** `404 Not Found`:

```json
{ "error": "primitive not found" }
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

**Response** `200 OK`:

```json
{
  "id": "metric-card",
  "constraints": {
    "allowed_in": ["layout-*", "dashboard-*"],
    "max_instances": 20
  }
}
```

**Response** `404 Not Found`:

```json
{ "error": "primitive not found" }
```

## Composition

### `POST /compose/validate`

Validate a composition tree against registered primitives.

> **Rate limiting:** This endpoint is throttled to 100 concurrent requests. When the limit is exceeded, the server responds with `503 Service Unavailable`.
>
> **Body size limit:** Request body is limited to 1 MB. Requests exceeding this limit will receive a `400 Bad Request` response.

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

**Response** `200 OK` (validation failure — unknown primitive):

```json
{
  "valid": false,
  "errors": [
    {
      "code": "UNKNOWN_PRIMITIVE",
      "path": "$.root",
      "message": "Primitive \"nonexistent-widget\" is not registered",
      "primitive": "nonexistent-widget",
      "suggestion": "Register the primitive before using it in a composition"
    }
  ],
  "warnings": []
}
```

**Response** `200 OK` (validation failure — constraint violation):

```json
{
  "valid": false,
  "errors": [
    {
      "code": "CONSTRAINT_VIOLATION",
      "path": "$.root.children[0]",
      "message": "Primitive \"metric-card\" is not allowed inside \"data-source\"",
      "primitive": "metric-card",
      "constraint": "allowed_in",
      "suggestion": "Place \"metric-card\" inside one of: layout-*, dashboard-*"
    }
  ],
  "warnings": []
}
```

**Response** `200 OK` (validation failure — conflict):

```json
{
  "valid": false,
  "errors": [
    {
      "code": "CONFLICT",
      "path": "$",
      "message": "Primitive \"legacy-chart\" conflicts with \"timeseries-chart\"",
      "primitive": "legacy-chart",
      "constraint": "conflicts_with",
      "suggestion": "Remove either \"legacy-chart\" or \"timeseries-chart\" from the composition"
    }
  ],
  "warnings": []
}
```

**Response** `415 Unsupported Media Type`:

```json
{ "error": "Content-Type must be application/json" }
```

**Response** `400 Bad Request`:

```json
{ "error": "invalid request body" }
```

### Error Code Reference

| Code | Description |
|---|---|
| `UNKNOWN_PRIMITIVE` | Referenced primitive is not registered |
| `MISSING_PRIMITIVE` | Primitive ID field is empty |
| `MAX_DEPTH_EXCEEDED` | Composition tree exceeds maximum nesting depth |
| `MAX_PRIMITIVES_EXCEEDED` | Total primitive instances exceed configured limit |
| `MAX_INSTANCES_EXCEEDED` | A single primitive type exceeds its `max_instances` constraint |
| `CONSTRAINT_VIOLATION` | A composition constraint (`allowed_in`, `can_contain`, `requires`, `min_children`, `max_children`) was violated |
| `CONFLICT` | Two incompatible primitives are used in the same composition |
| `INVALID_PIPE` | A data pipe references a non-existent instance |
| `INVALID_PORT` | A data pipe references a non-existent port |
| `INVALID_TRANSFORM_TYPE` | Unknown transform type in a data pipe |
| `EXPRESSION_TOO_LONG` | Transform expression exceeds 1024 characters |
| `CANCELLED` | Validation was cancelled via context |

## Health

### `GET /health`

**Response** `200 OK`:

```json
{
  "status": "ok",
  "primitives": 7
}
```
