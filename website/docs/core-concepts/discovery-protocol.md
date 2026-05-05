---
sidebar_position: 5
title: Discovery Protocol
---

PrimitiveLayers uses a discovery protocol so agents can inspect a running system without out-of-band configuration. Instead of hardcoding primitive IDs or endpoint conventions, an agent can ask the server what it supports and follow the links it returns.

## Why a discovery protocol exists

The discovery protocol makes PrimitiveLayers agent-friendly:

- **Zero-config discovery** — an agent only needs the base URL
- **Machine-readable capabilities** — primitives, runtime limits, and constraints are exposed as JSON
- **Safer composition** — agents can validate plans before trying to render or execute them
- **Version-aware navigation** — responses expose versions and related resources directly

## The `/.well-known/primitivelayers/` convention

PrimitiveLayers mounts its protocol under:

```text
/.well-known/primitivelayers/
```

That follows the RFC 8615 `/.well-known/` convention for predictable service discovery.

## Endpoint overview

| Endpoint | Purpose |
| --- | --- |
| `GET /.well-known/primitivelayers/discover` | Return the discovery manifest |
| `GET /.well-known/primitivelayers/primitives` | List registered primitives |
| `GET /.well-known/primitivelayers/constraints` | Return all published constraints |
| `POST /.well-known/primitivelayers/compose/validate` | Validate a composition against the registry |
| `GET /.well-known/primitivelayers/health` | Return health status and primitive count |

The server also exposes primitive detail resources such as `/primitives/{id}`, `/primitives/{id}/schema`, and `/primitives/{id}/versions`.

## Discovery manifest structure

`GET /discover` returns a manifest with four high-value sections:

- **`protocol_version`** — current protocol version
- **`app`** — application name, version, description, publisher
- **`runtime`** — server limits and render targets
- **`primitives`** — primitive count, list URL, and lightweight summaries

Example:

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

## HATEOAS links in responses

Primitive detail responses include `_links` so clients can keep following the protocol instead of reconstructing URLs themselves.

Example from `GET /primitives/{id}`:

```json
"_links": {
  "self": "/.well-known/primitivelayers/primitives/metric-card",
  "schema": "/.well-known/primitivelayers/primitives/metric-card/schema",
  "constraints": "/.well-known/primitivelayers/constraints/metric-card",
  "versions": "/.well-known/primitivelayers/primitives/metric-card/versions"
}
```

## How an AI agent uses discovery

A typical agent flow looks like this:

1. **Fetch `/discover`** to learn protocol version, runtime limits, and the primitives list URL
2. **Fetch `/primitives`** to see what building blocks are available
3. **Fetch `/primitives/{id}`** for the primitives it wants to use, then follow `_links` to schema and constraints
4. **Draft a composition** that respects available slots, ports, and placement rules
5. **POST `/compose/validate`** before rendering or execution
6. **Adjust and retry** until validation succeeds

```mermaid
sequenceDiagram
  participant Agent
  participant Server

  Agent->>Server: GET /.well-known/primitivelayers/discover
  Server-->>Agent: Manifest + runtime + primitive summary
  Agent->>Server: GET /.well-known/primitivelayers/primitives
  Server-->>Agent: Primitive list
  Agent->>Server: GET /.well-known/primitivelayers/primitives/metric-card
  Server-->>Agent: Primitive detail + _links
  Agent->>Server: POST /.well-known/primitivelayers/compose/validate
  Server-->>Agent: Validation result
```

See also [Compositions](./compositions.md), [Constraints](./constraints.md), and [Data Pipes](./data-pipes.md).
