---
sidebar_position: 4
title: Data Pipes
---

Data pipes are the reactive connections between primitive instance ports. They let one primitive publish data and another consume it without hardwiring those relationships into the primitive definitions themselves.

This page adapts the repository reference in `docs/data-pipes.md` for the Docusaurus docs.

## What a data pipe is

A data pipe connects one instance's output port to another instance's input port.

```json
{
  "from": { "instance_id": "api_1", "port": "data" },
  "to": { "instance_id": "table_1", "port": "data" },
  "transform": {
    "type": "jmespath",
    "expression": "data.items"
  }
}
```

## Structure

A pipe is made of three parts:

- **`from`** — source endpoint (`instance_id` + output `port`)
- **`to`** — destination endpoint (`instance_id` + input `port`)
- **`transform`** *(optional)* — data shaping between source and destination

## Transform types

| Type | Description | Example |
| --- | --- | --- |
| `jmespath` | Query and reshape JSON payloads | `data.items` |
| `jsonpath` | Select values with JSONPath syntax | `$.data.items[*]` |
| `identity` | Pass data through unchanged | `""` |

## Expression length limit

Transform expressions are capped at **1024 characters**. Expressions that exceed the limit return `EXPRESSION_TOO_LONG`.

## Validation rules

When data-pipe validation is enabled (`"check_data_types": true`), the engine checks:

1. **Instance existence** — both `from.instance_id` and `to.instance_id` must exist in the composition
2. **Port existence** — the source port must be a declared output and the destination port must be a declared input
3. **Transform type** — only `jmespath`, `jsonpath`, and `identity` are accepted
4. **Expression length** — transform expressions must stay within 1024 characters

## Full example: `api-data-source` → `data-table`

This example uses real primitives from `examples/dashboard/main.go`.

```json
{
  "composition": {
    "root": {
      "primitive": "layout-stack",
      "instance_id": "dashboard-root",
      "config": {
        "gap": "16px",
        "padding": "16px"
      },
      "children": [
        {
          "slot": "default",
          "primitive": "api-data-source",
          "instance_id": "api_1",
          "config": {
            "url": "/api/metrics",
            "method": "GET",
            "refresh_interval": 60
          }
        },
        {
          "slot": "default",
          "primitive": "layout-grid",
          "instance_id": "grid_1",
          "config": {
            "columns": 1,
            "gap": "16px"
          },
          "children": [
            {
              "slot": "default",
              "primitive": "data-table",
              "instance_id": "table_1",
              "config": {
                "page_size": 10,
                "sortable": true,
                "filterable": true
              }
            }
          ]
        }
      ]
    },
    "data_pipes": [
      {
        "from": { "instance_id": "api_1", "port": "data" },
        "to": { "instance_id": "table_1", "port": "data" },
        "transform": {
          "type": "jmespath",
          "expression": "data.items"
        }
      }
    ]
  },
  "options": {
    "check_data_types": true
  }
}
```

```mermaid
flowchart LR
  API[api-data-source\noutput: data] -->|jmespath: data.items| TABLE[data-table\ninput: data]
```

Related reading: [Compositions](./compositions.md) and [Discovery Protocol](./discovery-protocol.md).
