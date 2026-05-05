---
sidebar_position: 2
title: Compositions
---

A **composition** is a tree of primitive instances connected by slots and optional data pipes. It is the structure an agent submits to PrimitiveLayers when it wants to assemble a dashboard, workflow, or tool surface from discovered primitives.

## Composition tree structure

A composition has three main parts:

- **`root`** — the top-level primitive instance
- **`children`** — nested instances assigned to named `slot`s
- **`config`** — per-instance configuration for each primitive

At the document level, a composition can also include:

- **`data_pipes`** — reactive connections between instance ports
- **`metadata`** — optional name, description, `created_by`, and tags

## Instance IDs

Primitive instances can have explicit IDs:

```json
"instance_id": "revenue-card"
```

If you omit `instance_id`, the resolver auto-generates one in the form:

```text
<primitive_id>_<uuid8>
```

That behavior comes from `internal/compose/resolver.go`, which assigns IDs such as `metric-card_a1b2c3d4` during resolution.

## The validation pipeline

At a high level, PrimitiveLayers models composition validation around four checks:

1. **Resolve primitives** — make sure every referenced primitive exists and capture resolved versions
2. **Check schema** — use each primitive's schema as the contract for config, slots, ports, and events
3. **Check constraints** — enforce placement rules, limits, requirements, and conflicts
4. **Validate data pipes** — verify instance IDs, ports, transform types, and expression length

In the current Go engine, resolution, constraint checking, deprecation handling, and optional data-pipe validation are the active runtime stages; primitive schemas remain the contract agents build against and servers expose via `/primitives/{id}/schema`.

```mermaid
flowchart LR
  A[Resolve primitives] --> B[Check schema]
  B --> C[Check constraints]
  C --> D[Validate data pipes]
  D --> E[Return result]
```

## Validation response

`POST /.well-known/primitivelayers/compose/validate` returns a structured result:

- **`valid`** — overall pass/fail
- **`errors`** — blocking problems with codes, paths, and suggestions
- **`warnings`** — non-blocking issues such as deprecations
- **`resolved_versions`** — the concrete version chosen for each primitive ID
- **`composition_id`** — generated for successful validations

A successful response looks like this:

```json
{
  "valid": true,
  "errors": [],
  "warnings": [],
  "resolved_versions": {
    "layout-grid": "1.0.0",
    "metric-card": "1.2.0",
    "timeseries-chart": "2.0.0"
  },
  "composition_id": "comp_a1b2c3d4"
}
```

## Example: 3-primitive dashboard composition

This example is derived from the dashboard primitives and the `sales-dashboard.json` example.

```json
{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "instance_id": "overview-grid",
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
            "label": "Total Revenue",
            "format": "currency",
            "show_trend": true,
            "size": "medium"
          }
        },
        {
          "slot": "default",
          "primitive": "timeseries-chart",
          "instance_id": "revenue-chart",
          "config": {
            "metrics": ["daily_revenue", "daily_orders"],
            "range": "30d",
            "chart_type": "line"
          }
        }
      ]
    },
    "data_pipes": [],
    "metadata": {
      "name": "Overview Dashboard",
      "description": "A minimal dashboard composition",
      "created_by": "docs",
      "tags": ["dashboard", "overview"]
    }
  }
}
```

Related reading: [Primitives](./primitives.md), [Constraints](./constraints.md), and [Data Pipes](./data-pipes.md).
