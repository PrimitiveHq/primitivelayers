---
sidebar_position: 2
title: Getting Started
---

This walkthrough takes you from a fresh clone to a running local discovery server.

## Prerequisites

- **Go 1.23+**
- **Node.js 18+** *(optional, only needed if you also want the TypeScript SDK build from `make build-all`)*

## Step 1: Clone and build

```bash
git clone https://github.com/primitivelayers/primitivelayers.git
cd primitivelayers
make build-all
```

## Step 2: Initialize a project

```bash
./bin/pl init --template dashboard my-dashboard
mkdir -p my-dashboard/bin
cp ./bin/pl my-dashboard/bin/pl
cd my-dashboard
```

## Step 3: Define a primitive

Replace the generated example with a `metric-card` primitive based on the dashboard example in this repo:

```bash
cat > src/primitives/example.json <<'EOF'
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
        }
      }
    },
    "input_ports": [
      {
        "name": "data",
        "description": "External data input"
      }
    ],
    "output_ports": [
      {
        "name": "selected_metric",
        "description": "Emitted when clicked"
      }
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
EOF
```

## Step 4: Validate it

```bash
./bin/pl validate --strict
```

## Step 5: Start the server

Run this in your current terminal and keep it running:

```bash
./bin/pl serve --port 4200
```

## Step 6: Test discovery

In a second terminal:

```bash
curl -sS http://localhost:4200/.well-known/primitivelayers/discover
```

## Step 7: Validate a composition

This sends a small composition to the server and asks the engine to validate it:

```bash
curl -sS -X POST http://localhost:4200/.well-known/primitivelayers/compose/validate \
  -H 'Content-Type: application/json' \
  -d '{
    "composition": {
      "root": {
        "primitive": "metric-card",
        "config": {
          "metric": "total_revenue",
          "label": "Total Revenue",
          "format": "currency",
          "show_trend": true
        }
      }
    }
  }'
```

## Next Steps

- Read [Core Concepts: Primitives](./core-concepts/primitives.md)
- Continue with [Core Concepts: Compositions](./core-concepts/compositions.md)
