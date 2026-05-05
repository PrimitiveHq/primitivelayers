---
sidebar_position: 3
title: Constraints
---

Constraints are the guardrails that restrict how primitives can be composed. They let you encode rules like where a primitive may appear, how many times it may be used, what it can contain, and what it must not coexist with.

## What constraints do

Without constraints, discovery only tells an agent **what exists**. Constraints tell it **what is valid**.

Typical uses include:

- preventing a primitive from being dropped into the wrong parent
- limiting singleton controls such as global filters
- enforcing required supporting primitives
- blocking incompatible combinations
- keeping layouts within child-count limits

## Constraint types

| Constraint | Purpose | Example |
| --- | --- | --- |
| `allowed_in` | Restricts which parent primitive IDs may contain this primitive | `"allowed_in": ["layout-*", "dashboard-*"]` |
| `can_contain` | Restricts which child primitive IDs this primitive may hold | `"can_contain": ["*"]` |
| `max_instances` | Limits total instances of a primitive per composition | `"max_instances": 20` |
| `min_children` / `max_children` | Limits the number of direct children on a parent | `"min_children": 1`, `"max_children": 50` |
| `requires` | Declares primitives that must be present | `"requires": [{ "primitive_id": "data-source", "relationship": "ancestor" }]` |
| `conflicts_with` | Blocks incompatible primitives from appearing together | `"conflicts_with": ["legacy-chart"]` |

## Examples from the repo

### `allowed_in`

The dashboard `metric-card` primitive can only be placed inside layout- or dashboard-style parents:

```json
"constraints": {
  "allowed_in": ["layout-*", "dashboard-*"],
  "max_instances": 20
}
```

### `can_contain`

`layout-grid` and `layout-stack` both use broad containment rules:

```json
"constraints": {
  "can_contain": ["*"]
}
```

`can_contain` is matched against **primitive IDs**, not kinds. If you want kind-based control such as `ui` vs `layout`, use `schema.slots[].allowed_kinds`.

### `max_instances`

The dashboard `filter-bar` is intentionally a singleton:

```json
{
  "id": "filter-bar",
  "constraints": {
    "allowed_in": ["layout-*"],
    "max_instances": 1
  }
}
```

### `min_children` and `max_children`

`layout-grid` requires at least one child and caps itself at fifty:

```json
{
  "id": "layout-grid",
  "constraints": {
    "can_contain": ["*"],
    "allowed_in": ["layout-*", "root", "data-*"],
    "min_children": 1,
    "max_children": 50
  }
}
```

### `requires`

The test suite uses a generic `data-source` requirement to express ancestor dependencies:

```json
"requires": [
  {
    "primitive_id": "data-source",
    "relationship": "ancestor"
  }
]
```

### `conflicts_with`

The composition tests define `legacy-chart` as incompatible with `timeseries-chart`:

```json
"conflicts_with": ["timeseries-chart"]
```

## Wildcard patterns

PrimitiveLayers uses glob-style matching for ID patterns.

- `*` matches anything
- `layout-*` matches `layout-grid` and `layout-stack`
- `metric-*` would match any primitive whose ID starts with `metric-`

Use wildcards for parent and child ID families, not for semantic categories.

## Error codes for constraint violations

Constraint failures surface as structured validation errors:

| Code | When it appears |
| --- | --- |
| `CONSTRAINT_VIOLATION` | `allowed_in`, `can_contain`, `requires`, `min_children`, or `max_children` fails |
| `MAX_INSTANCES_EXCEEDED` | A primitive appears more times than `max_instances` allows |
| `CONFLICT` | A primitive listed in `conflicts_with` is also present |

## Example: constrain a `filter-bar` to one instance

This matches the dashboard example in `examples/dashboard/main.go`:

```json
{
  "id": "filter-bar",
  "version": "1.0.0",
  "kind": "ui",
  "intent": {
    "primary": "filter-data-source",
    "description": "Global filter controls for data-driven dashboards",
    "categories": ["filter", "controls", "data"]
  },
  "constraints": {
    "allowed_in": ["layout-*"],
    "max_instances": 1
  }
}
```

If a composition adds a second `filter-bar`, validation returns `MAX_INSTANCES_EXCEEDED`.

Continue with [Data Pipes](./data-pipes.md) or [Discovery Protocol](./discovery-protocol.md).
