---
sidebar_position: 2
title: "Composition Validation"
description: "Reference for POST /compose/validate, including request shape, limits, and validation error codes."
---

`POST /compose/validate` is the main write-side API in PrimitiveLayers. It checks a composition tree against the registered primitive set, composition constraints, version compatibility, deprecation state, and optionally data pipes.

## Endpoint

```http
POST /.well-known/primitivelayers/compose/validate
Content-Type: application/json
```

## Limits and guardrails

The HTTP handler in `internal/server/server.go` enforces two limits before validation runs:

- **100 concurrent requests** via `middleware.Throttle(100)`
- **1 MB request body limit** via `http.MaxBytesReader(..., 1<<20)`

If you exceed the concurrency limit, Chi's throttle middleware rejects the request. If the body is too large or not valid JSON, the handler returns `400`.

## Request body format

The request type is `compose.ValidateRequest`.

```json
{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "version": "1.0.0",
      "instance_id": "grid-1",
      "config": {
        "columns": 2,
        "gap": "16px"
      },
      "children": [
        {
          "slot": "default",
          "primitive": "metric-card",
          "instance_id": "revenue-card",
          "config": {
            "metric": "total_revenue",
            "format": "currency"
          }
        }
      ]
    },
    "data_pipes": [
      {
        "from": { "instance_id": "api-1", "port": "data" },
        "to": { "instance_id": "revenue-card", "port": "data" },
        "transform": {
          "type": "identity",
          "expression": "rows"
        }
      }
    ],
    "metadata": {
      "name": "Sales Dashboard",
      "description": "Executive overview",
      "created_by": "docs-example",
      "tags": ["sales", "dashboard"]
    }
  },
  "options": {
    "strict": false,
    "check_data_types": true,
    "resolve_versions": true
  }
}
```

### Top-level fields

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `composition` | object | yes | The composition tree to validate |
| `options` | object | no | Optional validation flags |

### `composition.root`

The root node uses `compose.PrimitiveInstance`.

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `primitive` | string | yes | Primitive ID |
| `version` | string | no | Requested version or major line |
| `instance_id` | string | no | Explicit instance ID; if omitted, the engine generates one |
| `config` | object | no | Primitive config payload |
| `children` | array | no | Child assignments |

### `children[]`

Each child entry uses `compose.ChildAssignment`.

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `slot` | string | yes | Target slot name on the parent |
| `primitive` | string | yes | Child primitive ID |
| `version` | string | no | Requested version or major line |
| `instance_id` | string | no | Explicit instance ID |
| `config` | object | no | Child config |
| `children` | array | no | Nested children |

### `data_pipes[]`

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `from.instance_id` | string | yes | Source node instance ID |
| `from.port` | string | yes | Source output port |
| `to.instance_id` | string | yes | Target node instance ID |
| `to.port` | string | yes | Target input port |
| `transform.type` | string | no | `jmespath`, `jsonpath`, or `identity` |
| `transform.expression` | string | no | Transform expression, max 1024 chars |

### `metadata`

| Field | Type |
| --- | --- |
| `name` | string |
| `description` | string |
| `created_by` | string |
| `tags` | string[] |

### `options`

| Field | Type | What it does |
| --- | --- | --- |
| `strict` | boolean | accepted by the API and CLI; the current engine does not branch on it yet |
| `check_data_types` | boolean | enables data-pipe validation (`INVALID_PIPE`, `INVALID_PORT`, `INVALID_TRANSFORM_TYPE`, `EXPRESSION_TOO_LONG`) |
| `resolve_versions` | boolean | accepted by the request type; versions are resolved during validation regardless |

## Response format

The response type is `compose.ValidateResponse`.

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

### Fields

| Field | Type | Meaning |
| --- | --- | --- |
| `valid` | boolean | `true` when there are no errors |
| `errors` | array | blocking validation failures |
| `warnings` | array | non-blocking issues such as deprecations |
| `resolved_versions` | object | primitive ID → resolved registered version |
| `composition_id` | string | generated only when validation succeeds |

Notes:

- `composition_id` is generated as `comp_` plus the first 8 characters of a UUID.
- `resolved_versions` is keyed by primitive ID, not by `instance_id`.
- The response type also has an optional `score` field, but the current validation handler does not populate it.

## HTTP-level error responses

### Unsupported content type

```json
{ "error": "Content-Type must be application/json" }
```

### Invalid JSON or oversized body

```json
{ "error": "invalid request body" }
```

## Valid example: dashboard composition with data pipes

This example uses only real primitives from the bundled dashboard example.

```json
{
  "composition": {
    "root": {
      "primitive": "layout-stack",
      "instance_id": "dashboard-root",
      "config": { "gap": "24px", "padding": "16px" },
      "children": [
        {
          "slot": "default",
          "primitive": "filter-bar",
          "instance_id": "dashboard-filters",
          "config": {
            "filters": [
              { "field": "region", "type": "select" },
              { "field": "date", "type": "date-range" }
            ]
          }
        },
        {
          "slot": "default",
          "primitive": "api-data-source",
          "instance_id": "sales-api",
          "config": {
            "url": "/api/sales/metrics",
            "method": "GET",
            "refresh_interval": 30
          }
        },
        {
          "slot": "default",
          "primitive": "layout-grid",
          "config": { "columns": 1, "gap": "16px" },
          "children": [
            {
              "slot": "default",
              "primitive": "metric-card",
              "instance_id": "revenue-card",
              "config": {
                "metric": "total_revenue",
                "format": "currency"
              }
            }
          ]
        }
      ]
    },
    "data_pipes": [
      {
        "from": { "instance_id": "sales-api", "port": "data" },
        "to": { "instance_id": "dashboard-filters", "port": "data" }
      },
      {
        "from": { "instance_id": "dashboard-filters", "port": "filtered_data" },
        "to": { "instance_id": "revenue-card", "port": "data" }
      }
    ]
  },
  "options": {
    "check_data_types": true
  }
}
```

Example success response:

```json
{
  "valid": true,
  "errors": [],
  "warnings": [],
  "resolved_versions": {
    "layout-stack": "1.0.0",
    "filter-bar": "1.0.0",
    "api-data-source": "1.0.0",
    "layout-grid": "1.0.0",
    "metric-card": "1.2.0"
  },
  "composition_id": "comp_4b3c2d1a"
}
```

## Invalid example: unknown primitive

```json
{
  "composition": {
    "root": {
      "primitive": "nonexistent-widget"
    }
  }
}
```

Response:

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

## Invalid example: constraint violation

This puts `metric-card` directly inside `api-data-source`, which fails because `metric-card` is only allowed inside `layout-*` or `dashboard-*` parents.

```json
{
  "composition": {
    "root": {
      "primitive": "api-data-source",
      "children": [
        {
          "slot": "content",
          "primitive": "metric-card",
          "config": { "metric": "total_revenue" }
        }
      ]
    }
  }
}
```

Response excerpt:

```json
{
  "code": "CONSTRAINT_VIOLATION",
  "path": "$.root.children[0]",
  "message": "Primitive \"metric-card\" is not allowed inside \"api-data-source\"",
  "primitive": "metric-card",
  "constraint": "allowed_in",
  "suggestion": "Place \"metric-card\" inside one of: layout-*, dashboard-*"
}
```

## Invalid example: bad data pipe

```json
{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "children": [
        {
          "slot": "default",
          "primitive": "metric-card",
          "instance_id": "revenue-card",
          "config": { "metric": "total_revenue" }
        }
      ]
    },
    "data_pipes": [
      {
        "from": { "instance_id": "missing-source", "port": "data" },
        "to": { "instance_id": "revenue-card", "port": "data" }
      }
    ]
  },
  "options": {
    "check_data_types": true
  }
}
```

Response excerpt:

```json
{
  "code": "INVALID_PIPE",
  "path": "$.data_pipes[0].from",
  "message": "Instance "missing-source" not found in composition"
}
```

## Validation error codes

These constants come from `internal/compose/types.go`.

| Code | Type | Example |
| --- | --- | --- |
| `UNKNOWN_PRIMITIVE` | error | `Primitive "nonexistent-widget" is not registered` |
| `MISSING_PRIMITIVE` | error | `Primitive ID is required` |
| `MAX_DEPTH_EXCEEDED` | error | `Composition exceeds maximum depth of 10` |
| `MAX_PRIMITIVES_EXCEEDED` | error | `Composition has 101 primitive instances but maximum is 100` |
| `MAX_INSTANCES_EXCEEDED` | error | `Primitive "metric-card" has 21 instances but max is 20` |
| `CONSTRAINT_VIOLATION` | error | `Primitive "metric-card" is not allowed inside "api-data-source"` |
| `CONFLICT` | error | `Primitive "prim-a" conflicts with "prim-b"` |
| `INVALID_PIPE` | error | `Instance "missing-source" not found in composition` |
| `INVALID_PORT` | error | `Primitive "metric-card" has no input port "rows"` |
| `INVALID_TRANSFORM_TYPE` | error | `Unknown transform type "jq"; allowed: jmespath, jsonpath, identity` |
| `EXPRESSION_TOO_LONG` | error | `Transform expression is 1500 characters but maximum is 1024` |
| `CANCELLED` | error | `Validation cancelled` |
| `DEPRECATED_PRIMITIVE` | warning | `Primitive "legacy-card" is deprecated (sunset: 2026-12-31)` |
| `SUNSET_PRIMITIVE` | error | `Primitive "legacy-card" has passed its sunset date and must not be used` |

## Relationship to CLI validation

`pl validate --composition file.json` uses the same engine under the hood. If your JSON file includes the top-level `options` object, the CLI forwards it directly into validation.

## Related

- [Discovery Endpoints](./discovery-protocol)
- [Building a Dashboard](../guides/building-a-dashboard)
