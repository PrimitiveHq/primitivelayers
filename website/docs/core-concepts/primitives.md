---
sidebar_position: 1
title: Primitives
---

A **primitive** is the atomic building block in PrimitiveLayers. It is the unit an agent discovers, reasons about, and composes: a widget, a layout container, a data source, a piece of logic, or a higher-level reusable composite.

## The five primitive kinds

| Kind | What it represents | Real examples in the repo |
| --- | --- | --- |
| `ui` | Visual or interactive building blocks | `metric-card`, `timeseries-chart`, `data-table`, `filter-bar` in `examples/dashboard/main.go` |
| `layout` | Containers that arrange children | `layout-grid`, `layout-stack` |
| `data_source` | Providers that fetch or expose data to other primitives | `api-data-source` |
| `logic` | Non-visual behavior and orchestration primitives | First-class kind in `pkg/primitives` via `primitives.KindLogic` |
| `composite` | Reusable bundles made from other primitives | First-class kind in `pkg/primitives` via `primitives.KindComposite` |

The dashboard example focuses on `ui`, `layout`, and `data_source`, but the public type system supports all five.

## Anatomy of a primitive definition

Every primitive definition is built from the same core fields:

- **`id`** — stable identifier such as `metric-card`
- **`version`** — semantic version string such as `1.2.0`
- **`kind`** — one of `ui`, `layout`, `data_source`, `logic`, or `composite`
- **`intent`** — what the primitive is for in agent-friendly language
- **`schema`** — structural contract for config, slots, ports, and events
- **`constraints`** — composition rules such as placement, limits, and conflicts
- **`metadata`** — human-facing details such as display name, tags, authorship, and lifecycle state

## Intent system

Intent gives agents semantic context beyond the primitive ID.

- **`primary`** — the main machine-readable purpose, such as `display-single-metric`
- **`description`** — a short explanation for humans and agents
- **`categories`** — tags that help search, grouping, and ranking

Example from `metric-card`:

```json
"intent": {
  "primary": "display-single-metric",
  "description": "Displays a single numeric metric with optional trend indicator and sparkline",
  "categories": ["visualization", "metrics", "dashboard"]
}
```

## Schema

The schema is the primitive contract.

- **`config`** — JSON Schema that describes allowed configuration
- **`input_ports`** — named inputs that can receive data pipes
- **`output_ports`** — named outputs that can send data pipes
- **`events`** — emitted events such as clicks or threshold breaches
- **`slots`** — named insertion points for children

Examples from the repo:

- `metric-card` exposes `input_ports` and `output_ports`
- `layout-grid` exposes a `default` slot with `allowed_kinds`
- `api-data-source` exposes an output port named `data`

## Metadata

Metadata helps humans understand and govern primitives.

Common fields include:

- **`display_name`**
- **`tags`**
- **`author`**
- **`license`**
- **`deprecated`**

In the Go runtime, display and deprecation fields are modeled directly on `PrimitiveMetadata`; the TypeScript SDK and CLI templates also use richer metadata such as `license`.

## Example: full `metric-card` primitive in JSON

This is the dashboard example from `examples/dashboard/primitives/metric-card.json`.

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
  }
}
```

## Example: defining the same primitive in Go

This mirrors the `metric-card` registration in `examples/dashboard/main.go`.

```go
package main

import "github.com/primitivelayers/primitivelayers/pkg/primitives"

func registerMetricCard(reg *primitives.Registry) {
	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.2.0",
		Kind:    primitives.KindUI,
		Intent: primitives.Intent{
			Primary:     "display-single-metric",
			Description: "Displays a single numeric metric with optional trend indicator and sparkline",
			Categories:  []string{"visualization", "metrics", "dashboard"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type":     "object",
				"required": []string{"metric"},
				"properties": map[string]interface{}{
					"metric":         map[string]interface{}{"type": "string", "description": "The metric identifier to display"},
					"label":          map[string]interface{}{"type": "string", "description": "Display label for the metric"},
					"format":         map[string]interface{}{"type": "string", "enum": []string{"number", "currency", "percentage", "duration", "bytes"}, "default": "number"},
					"show_trend":     map[string]interface{}{"type": "boolean", "default": false},
					"show_sparkline": map[string]interface{}{"type": "boolean", "default": false},
					"size":           map[string]interface{}{"type": "string", "enum": []string{"small", "medium", "large"}, "default": "medium"},
				},
			},
			InputPorts: []primitives.Port{{Name: "data", Description: "External data input"}},
			OutputPorts: []primitives.Port{{Name: "selected_metric", Description: "Emitted when clicked"}},
			Events: []primitives.EventDeclaration{
				{Name: "metric-click", Description: "Fired when the metric card is clicked"},
				{Name: "threshold-breached", Description: "Fired when a threshold is crossed"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn:    []string{"layout-*", "dashboard-*"},
			MaxInstances: 20,
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "Metric Card",
			Tags:        []string{"dashboard", "metrics", "kpi", "visualization"},
			Author:      "PrimitiveLayers Core",
		},
	})
}
```

Next up: [Compositions](./compositions.md) and [Constraints](./constraints.md).
