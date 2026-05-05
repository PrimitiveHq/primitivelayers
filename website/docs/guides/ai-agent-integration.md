---
sidebar_position: 3
title: "AI Agent Integration"
description: "How PrimitiveLayers exposes primitives to AI agents over the discovery protocol and MCP."
---

PrimitiveLayers is designed for agentic composition. An agent can discover primitives over HTTP, inspect their schemas and constraints, and then switch to the MCP bridge to work with the same primitives as tools.

## Two integration surfaces

PrimitiveLayers gives agents two complementary interfaces:

1. **HTTP discovery endpoints** under `/.well-known/primitivelayers/`
2. **The MCP bridge** in `internal/mcp/bridge.go` and `internal/mcp/types.go`

A typical agent uses both:

- start with `GET /.well-known/primitivelayers/discover`
- inspect `GET /primitives` and `GET /constraints/{id}`
- validate candidate trees with `POST /compose/validate`
- or connect through MCP so every primitive becomes a callable tool

## What the MCP bridge does

The bridge wraps the registry and the composition engine and translates JSON-RPC 2.0 messages into PrimitiveLayers operations.

From `internal/mcp/bridge.go`, it provides five built-in tools:

- `pl_discover`
- `pl_list_primitives`
- `pl_get_primitive`
- `pl_validate_composition`
- `pl_get_constraints`

Then it adds one tool per registered primitive. Primitive IDs are sanitized by replacing dashes with underscores:

- `metric-card` → `pl_use_metric_card`
- `layout-grid` → `pl_use_layout_grid`
- `api-data-source` → `pl_use_api_data_source`

Each per-primitive tool accepts a `config` object and returns the primitive definition, schema, and a hint to run `pl_validate_composition` afterward.

## JSON-RPC 2.0 methods

The bridge implements these methods exactly:

| Method | Meaning |
| --- | --- |
| `initialize` | Handshake; returns protocol version, capabilities, and server info |
| `notifications/initialized` | One-way client notification; no response |
| `tools/list` | Returns built-in tools and generated primitive tools |
| `tools/call` | Calls a tool by name |
| `ping` | Health check; returns `{}` |

The protocol version constant is `2024-11-05`.

### Initialize request

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "initialize",
  "params": {}
}
```

### Initialize response

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "protocolVersion": "2024-11-05",
    "capabilities": {
      "tools": {
        "listChanged": false
      }
    },
    "serverInfo": {
      "name": "primitivelayers",
      "version": "0.1.0"
    }
  }
}
```

### `tools/list`

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/list",
  "params": {}
}
```

### `tools/call`

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "pl_list_primitives",
    "arguments": {
      "kind": "ui"
    }
  }
}
```

Tool results come back as `content` blocks. The bridge JSON-encodes the actual result into a text block, which keeps the payload compatible with MCP clients that expect textual tool output.

## How primitives become MCP tools

`primitiveToTool()` in `bridge.go` builds one tool per registry entry:

- the tool name is `pl_use_` + primitive ID with `-` replaced by `_`
- the tool description is `[kind]` plus the primitive intent description
- the tool input schema exposes a `config` object and, when available, the primitive's `schema.config.properties`

That means agents do not need hard-coded knowledge of your primitive library. If a new primitive is registered, it automatically appears in the next `tools/list` response.

## Discovery flow for autonomous agents

Before an agent commits to a composition, it can inspect the HTTP manifest and schema endpoints directly.

1. `GET /.well-known/primitivelayers/discover`
2. Follow `primitives.list_url`
3. Filter with `kind` or `intent`
4. Fetch a full primitive definition or constraint document
5. Build a tree
6. Validate the result

```mermaid
sequenceDiagram
    participant Agent
    participant Server as PrimitiveLayers server
    participant MCP as MCP bridge
    participant Engine as Composition engine

    Agent->>Server: GET /.well-known/primitivelayers/discover
    Server-->>Agent: app info + primitive summary + URLs
    Agent->>Server: GET /.well-known/primitivelayers/primitives?kind=ui
    Server-->>Agent: primitive definitions

    Agent->>MCP: initialize
    MCP-->>Agent: protocolVersion + capabilities + serverInfo
    Agent->>MCP: tools/list
    MCP-->>Agent: built-in tools + pl_use_* tools
    Agent->>MCP: tools/call { name: "pl_get_primitive", arguments: { id: "layout-grid" } }
    MCP-->>Agent: full primitive definition
    Agent->>MCP: tools/call { name: "pl_validate_composition", arguments: { composition: {...} } }
    MCP->>Engine: Validate composition tree
    Engine-->>MCP: valid/errors/warnings/resolved_versions
    MCP-->>Agent: tool result
```

## Example: an agent composing a dashboard step by step

A dashboard-building agent typically does this:

1. **Discover the server**
   - `GET /.well-known/primitivelayers/discover`
   - read `primitives.count`, `list_url`, `constraints_url`, and `compose_url`
2. **Find useful primitives**
   - `GET /.well-known/primitivelayers/primitives?kind=layout`
   - `GET /.well-known/primitivelayers/primitives?kind=ui`
3. **Inspect schema details**
   - `pl_get_primitive` for `layout-stack`, `layout-grid`, `metric-card`, `timeseries-chart`
4. **Draft a composition**
   - build a root `layout-stack`
   - place `layout-grid` containers under it
   - add `metric-card` and `timeseries-chart` children
5. **Add data plumbing**
   - add `api-data-source`
   - add `filter-bar`
   - wire `data_pipes` from `api-data-source.data` to `filter-bar.data`, then into charts/cards/tables
6. **Validate**
   - call `pl_validate_composition`
   - inspect `errors`, `warnings`, and `resolved_versions`
7. **Iterate**
   - if a `CONSTRAINT_VIOLATION` says `metric-card` is not allowed inside the wrong parent, move it under a `layout-*` primitive and try again

## Running the MCP bridge

The CLI command in `cmd/pl/mcp.go` supports two transports.

### Stdio

```bash
pl mcp --transport stdio --dir .
```

This is the best fit for local MCP clients that spawn the server and talk over stdin/stdout.

### SSE

```bash
pl mcp --transport sse --port 3001 --dir .
```

This serves:

- `GET /mcp/sse`
- `POST /mcp/message`
- `GET /mcp/health`

The SSE endpoint immediately sends an `endpoint` event telling the client to post JSON-RPC messages to `/mcp/message`.

## JSON-RPC error codes

`internal/mcp/types.go` defines the standard JSON-RPC errors returned by the bridge:

| Code | Meaning |
| --- | --- |
| `-32700` | Parse error |
| `-32600` | Invalid request |
| `-32601` | Method not found |
| `-32602` | Invalid params |
| `-32603` | Internal error |

## Next steps

- [Discovery Endpoints](../api-reference/discovery-protocol)
- [Composition Validation](../api-reference/composition-validation)
- [Building a Dashboard](./building-a-dashboard)
