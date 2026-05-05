---
sidebar_position: 1
title: "Discovery Endpoints"
description: "HTTP discovery protocol reference for PrimitiveLayers servers."
---

All PrimitiveLayers HTTP endpoints are mounted under:

```text
/.well-known/primitivelayers
```

This page documents the read-only discovery endpoints plus the health endpoint. Validation is covered in [Composition Validation](./composition-validation).

## Endpoint summary

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/discover` | Return the discovery manifest |
| `GET` | `/primitives` | List registered primitives |
| `GET` | `/primitives/{id}` | Return one primitive definition |
| `GET` | `/primitives/{id}/schema` | Return one primitive schema object |
| `GET` | `/primitives/{id}/versions` | Return registered versions for one primitive ID |
| `GET` | `/constraints` | Return constraints for all registered primitives |
| `GET` | `/constraints/{id}` | Return constraints for one primitive |
| `GET` | `/health` | Return basic server health |

## `GET /discover`

**Full path**

```http
GET /.well-known/primitivelayers/discover
```

### Query parameters

None.

### Request body

None.

### Response body

The response shape is produced by the discovery handler in `internal/server/server.go`.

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
      {
        "id": "layout-grid",
        "version": "1.0.0",
        "kind": "layout",
        "intent": "arrange-children-in-grid"
      },
      {
        "id": "metric-card",
        "version": "1.2.0",
        "kind": "ui",
        "intent": "display-single-metric"
      }
    ]
  },
  "constraints_url": "/.well-known/primitivelayers/constraints",
  "compose_url": "/.well-known/primitivelayers/compose",
  "authentication": {
    "required": false
  }
}
```

### Error responses

None in normal operation.

## `GET /primitives`

**Full path**

```http
GET /.well-known/primitivelayers/primitives
```

### Query parameters

| Parameter | Type | Default | Notes |
| --- | --- | --- | --- |
| `kind` | string | none | Exact match against the registered primitive kind |
| `intent` | string | none | Exact match against `intent.primary` |
| `page` | integer | `1` | Invalid numbers return `400`; values `< 1` clamp to `1` |
| `per_page` | integer | `20` | Invalid numbers return `400`; values outside `1..100` reset to `20` |

`kind` and `intent` are both limited to 256 characters and must match `^[a-zA-Z0-9_-]+$`.

### Request body

None.

### Response body

Unlike `/discover`, this endpoint returns full primitive objects, not summaries.

```json
{
  "primitives": [
    {
      "id": "metric-card",
      "version": "1.2.0",
      "kind": "ui",
      "intent": {
        "primary": "display-single-metric",
        "description": "Displays a single numeric metric with optional trend indicator and sparkline",
        "categories": ["visualization", "metrics", "dashboard"]
      },
      "schema": {
        "config": {
          "type": "object",
          "required": ["metric"],
          "properties": {
            "metric": {
              "type": "string",
              "description": "The metric identifier to display"
            },
            "label": {
              "type": "string",
              "description": "Display label for the metric"
            },
            "format": {
              "type": "string",
              "enum": ["number", "currency", "percentage", "duration", "bytes"],
              "default": "number"
            }
          }
        },
        "input_ports": [
          { "name": "data", "description": "External data input" }
        ],
        "output_ports": [
          { "name": "selected_metric", "description": "Emitted when clicked" }
        ]
      },
      "constraints": {
        "allowed_in": ["layout-*", "dashboard-*"],
        "max_instances": 20
      },
      "metadata": {
        "display_name": "Metric Card",
        "tags": ["dashboard", "metrics", "kpi", "visualization"],
        "author": "PrimitiveLayers Core"
      }
    }
  ],
  "total": 4,
  "page": 1,
  "per_page": 20
}
```

### Pagination behavior

The implementation in `internal/server/server.go` behaves like this:

- `page` defaults to `1`
- `per_page` defaults to `20`
- `per_page < 1` or `per_page > 100` resets to `20`
- `page < 1` clamps to `1`
- `page > totalPages` clamps to the last page, rather than returning an out-of-range error
- if there are no primitives, `total` is `0` and `primitives` is empty or `null`

The current registry iteration order is not explicitly sorted, so clients should not rely on a stable sort order.

### Error responses

**Invalid filter characters**

```json
{ "error": "kind parameter contains invalid characters" }
```

**Filter too long**

```json
{ "error": "intent parameter too long" }
```

**Invalid pagination value**

```json
{ "error": "invalid 'per_page' parameter: must be a number" }
```

## `GET /primitives/{id}`

**Full path**

```http
GET /.well-known/primitivelayers/primitives/metric-card
```

### Query parameters

None.

### Request body

None.

### Response body

```json
{
  "id": "metric-card",
  "version": "1.2.0",
  "kind": "ui",
  "intent": {
    "primary": "display-single-metric",
    "description": "Displays a single numeric metric with optional trend indicator and sparkline",
    "categories": ["visualization", "metrics", "dashboard"]
  },
  "schema": {
    "config": {
      "type": "object",
      "required": ["metric"],
      "properties": {
        "metric": {
          "type": "string",
          "description": "The metric identifier to display"
        },
        "label": {
          "type": "string",
          "description": "Display label for the metric"
        },
        "format": {
          "type": "string",
          "enum": ["number", "currency", "percentage", "duration", "bytes"],
          "default": "number"
        },
        "show_trend": {
          "type": "boolean",
          "default": false
        },
        "show_sparkline": {
          "type": "boolean",
          "default": false
        },
        "size": {
          "type": "string",
          "enum": ["small", "medium", "large"],
          "default": "medium"
        }
      }
    },
    "input_ports": [
      { "name": "data", "description": "External data input" }
    ],
    "output_ports": [
      { "name": "selected_metric", "description": "Emitted when clicked" }
    ],
    "events": [
      { "name": "metric-click", "description": "Fired when the metric card is clicked" },
      { "name": "threshold-breached", "description": "Fired when a threshold is crossed" }
    ]
  },
  "constraints": {
    "allowed_in": ["layout-*", "dashboard-*"],
    "max_instances": 20
  },
  "metadata": {
    "display_name": "Metric Card",
    "tags": ["dashboard", "metrics", "kpi", "visualization"],
    "author": "PrimitiveLayers Core"
  },
  "_links": {
    "self": "/.well-known/primitivelayers/primitives/metric-card",
    "schema": "/.well-known/primitivelayers/primitives/metric-card/schema",
    "constraints": "/.well-known/primitivelayers/constraints/metric-card",
    "versions": "/.well-known/primitivelayers/primitives/metric-card/versions"
  }
}
```

### Error responses

```json
{ "error": "primitive not found" }
```

## `GET /primitives/{id}/schema`

**Full path**

```http
GET /.well-known/primitivelayers/primitives/metric-card/schema
```

### Query parameters

None.

### Request body

None.

### Response body

This endpoint returns the full `schema` object for the primitive, not just `schema.config`.

```json
{
  "config": {
    "type": "object",
    "required": ["metric"],
    "properties": {
      "metric": {
        "type": "string",
        "description": "The metric identifier to display"
      },
      "label": {
        "type": "string",
        "description": "Display label for the metric"
      }
    }
  },
  "input_ports": [
    { "name": "data", "description": "External data input" }
  ],
  "output_ports": [
    { "name": "selected_metric", "description": "Emitted when clicked" }
  ],
  "events": [
    { "name": "metric-click", "description": "Fired when the metric card is clicked" }
  ]
}
```

### Error responses

```json
{ "error": "primitive not found" }
```

## `GET /primitives/{id}/versions`

**Full path**

```http
GET /.well-known/primitivelayers/primitives/metric-card/versions
```

### Query parameters

None.

### Request body

None.

### Response body

The current registry stores one version per ID, so most real responses contain a single entry.

```json
{
  "id": "metric-card",
  "versions": [
    {
      "version": "1.2.0",
      "deprecated": false
    }
  ]
}
```

### Error responses

```json
{ "error": "primitive not found" }
```

## `GET /constraints`

**Full path**

```http
GET /.well-known/primitivelayers/constraints
```

### Query parameters

None.

### Request body

None.

### Response body

```json
{
  "constraints": {
    "layout-grid": {
      "can_contain": ["*"],
      "allowed_in": ["layout-*", "root", "data-*"],
      "min_children": 1,
      "max_children": 50
    },
    "metric-card": {
      "allowed_in": ["layout-*", "dashboard-*"],
      "max_instances": 20
    }
  }
}
```

### Error responses

None in normal operation.

## `GET /constraints/{id}`

**Full path**

```http
GET /.well-known/primitivelayers/constraints/metric-card
```

### Query parameters

None.

### Request body

None.

### Response body

```json
{
  "id": "metric-card",
  "constraints": {
    "allowed_in": ["layout-*", "dashboard-*"],
    "max_instances": 20
  }
}
```

If the primitive exists but has no constraints, the response is:

```json
{
  "id": "no-constraints",
  "constraints": null
}
```

### Error responses

```json
{ "error": "primitive not found" }
```

## `GET /health`

**Full path**

```http
GET /.well-known/primitivelayers/health
```

### Query parameters

None.

### Request body

None.

### Response body

```json
{
  "status": "ok",
  "primitives": 7
}
```

### Error responses

None in normal operation.

## Error reference

### HTTP error responses

| Status | When it happens | Example body |
| --- | --- | --- |
| `400 Bad Request` | malformed `kind`, `intent`, `page`, or `per_page` query values | `{ "error": "invalid 'page' parameter: must be a number" }` |
| `404 Not Found` | primitive ID not found on `GET /primitives/{id}`, `/schema`, `/versions`, or `/constraints/{id}` | `{ "error": "primitive not found" }` |

### Composition validation error codes

These codes come from `internal/compose/types.go` and are returned by `POST /compose/validate`.

| Code | Meaning |
| --- | --- |
| `UNKNOWN_PRIMITIVE` | the requested primitive is not registered or a requested version cannot be resolved |
| `MISSING_PRIMITIVE` | a composition node omitted the `primitive` field |
| `MAX_DEPTH_EXCEEDED` | the composition is deeper than the configured maximum |
| `MAX_PRIMITIVES_EXCEEDED` | the composition exceeds the configured total-instance limit |
| `MAX_INSTANCES_EXCEEDED` | a primitive exceeds its `max_instances` constraint |
| `CONSTRAINT_VIOLATION` | `allowed_in`, `can_contain`, `requires`, `min_children`, or `max_children` failed |
| `CONFLICT` | two primitives listed in `conflicts_with` are present together |
| `INVALID_PIPE` | a data pipe references an unknown `instance_id` |
| `INVALID_PORT` | a data pipe references a missing input or output port |
| `INVALID_TRANSFORM_TYPE` | a pipe transform is not `jmespath`, `jsonpath`, or `identity` |
| `EXPRESSION_TOO_LONG` | a transform expression is longer than 1024 characters |
| `CANCELLED` | validation was cancelled by context shutdown |
| `DEPRECATED_PRIMITIVE` | warning: a deprecated primitive is still before its sunset date |
| `SUNSET_PRIMITIVE` | error: a deprecated primitive is now past its sunset date |

For request and response details, see [Composition Validation](./composition-validation).
