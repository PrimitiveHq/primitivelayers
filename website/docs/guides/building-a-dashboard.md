---
sidebar_position: 1
title: "Building a Dashboard"
description: "Build a metrics dashboard with PrimitiveLayers using the real example primitives and composition format."
---

This guide builds a sales dashboard with the same primitive shapes used by the example app in `examples/dashboard/main.go`. It starts from the bundled dashboard composition in `examples/dashboard/compositions/sales-dashboard.json`, then extends it with a data source, a filter bar, a table, and data pipes.

Related reading:

- [Data Pipes](../core-concepts/data-pipes)
- [Discovery Endpoints](../api-reference/discovery-protocol)
- [Composition Validation](../api-reference/composition-validation)

## What you are building

You will end up with a composition that uses all seven dashboard primitives:

- `layout-stack`
- `layout-grid`
- `metric-card`
- `timeseries-chart`
- `data-table`
- `filter-bar`
- `api-data-source`

```mermaid
flowchart TD
    root[layout-stack
dashboard-root]
    filters[filter-bar
dashboard-filters]
    api[api-data-source
sales-api]
    kpis[layout-grid
kpi-grid]
    charts[layout-grid
chart-grid]
    table[data-table
sales-table]
    revenue[metric-card
revenue-card]
    orders[metric-card
orders-card]
    conversion[metric-card
conversion-card]
    avg[metric-card
avg-order-card]
    revChart[timeseries-chart
revenue-chart]
    traffic[timeseries-chart
traffic-chart]

    root --> filters
    root --> api
    root --> kpis
    root --> charts
    root --> table
    kpis --> revenue
    kpis --> orders
    kpis --> conversion
    kpis --> avg
    charts --> revChart
    charts --> traffic

    api -. data .-> filters
    filters -. filtered_data .-> revenue
    filters -. filtered_data .-> orders
    filters -. filtered_data .-> conversion
    filters -. filtered_data .-> avg
    filters -. filtered_data .-> revChart
    filters -. filtered_data .-> traffic
    filters -. filtered_data .-> table
```

## Prerequisites

- Go 1.23+
- A clone of the PrimitiveLayers repository

Build the CLI once from the repository root:

```bash
go build -o bin/pl ./cmd/pl/
```

## Step 1: Create a new project

Initialize a dashboard project and remove the single scaffolded example primitive so you can replace it with the real dashboard set:

```bash
./bin/pl init --template dashboard my-dashboard
cd my-dashboard
rm src/primitives/example.json
mkdir -p compositions
```

The generated `pl.config.json` gives you a predictable project shape, and `src/primitives/` is where `pl validate` and `pl serve` look by default.

## Step 2: Define `layout-grid` and `layout-stack`

PrimitiveLayers already ships JSON copies of the layout primitives used by the example dashboard, so the fastest way to stay aligned with `examples/dashboard/main.go` is to copy them directly:

```bash
cp ../examples/dashboard/primitives/layout-grid.json src/primitives/layout-grid.json
cp ../examples/dashboard/primitives/layout-stack.json src/primitives/layout-stack.json
```

These are the key behaviors you just copied:

| Primitive | Real config fields | Real constraints |
| --- | --- | --- |
| `layout-grid` | `columns`, `gap` | `can_contain: ["*"]`, `allowed_in: ["layout-*", "root", "data-*"]`, `min_children: 1`, `max_children: 50` |
| `layout-stack` | `gap`, `padding` | `can_contain: ["*"]`, `allowed_in: ["layout-*", "root", "data-*"]` |

## Step 3: Define `metric-card`, `timeseries-chart`, and `data-table`

Copy the primitives that already exist as JSON files:

```bash
cp ../examples/dashboard/primitives/metric-card.json src/primitives/metric-card.json
cp ../examples/dashboard/primitives/timeseries-chart.json src/primitives/timeseries-chart.json
```

Create `src/primitives/data-table.json` with the same definition that `registerDashboardPrimitives()` registers in the example app:

```json title="src/primitives/data-table.json"
{
  "id": "data-table",
  "version": "1.0.0",
  "kind": "ui",
  "intent": {
    "primary": "display-tabular-data",
    "description": "Sortable, filterable data table for displaying structured data",
    "categories": ["visualization", "table", "data"]
  },
  "schema": {
    "config": {
      "type": "object",
      "properties": {
        "columns": {
          "type": "array",
          "items": { "type": "object" }
        },
        "page_size": {
          "type": "integer",
          "default": 20
        },
        "sortable": {
          "type": "boolean",
          "default": true
        },
        "filterable": {
          "type": "boolean",
          "default": true
        }
      }
    },
    "input_ports": [
      { "name": "data", "description": "Table data" }
    ]
  },
  "constraints": {
    "allowed_in": ["layout-*"]
  },
  "metadata": {
    "display_name": "Data Table",
    "tags": ["table", "data", "visualization"],
    "author": "PrimitiveLayers Core"
  }
}
```

## Step 4: Define `api-data-source` and `filter-bar`

These two primitives are defined directly in `examples/dashboard/main.go`, so add them to your project as JSON files.

```json title="src/primitives/filter-bar.json"
{
  "id": "filter-bar",
  "version": "1.0.0",
  "kind": "ui",
  "intent": {
    "primary": "filter-data-source",
    "description": "Global filter controls for data-driven dashboards",
    "categories": ["filter", "controls", "data"]
  },
  "schema": {
    "config": {
      "type": "object",
      "properties": {
        "filters": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "field": { "type": "string" },
              "type": {
                "type": "string",
                "enum": ["text", "select", "multi-select", "date-range"]
              }
            }
          }
        }
      }
    },
    "input_ports": [
      { "name": "data", "description": "Unfiltered data" }
    ],
    "output_ports": [
      { "name": "filtered_data", "description": "Filtered data output" }
    ]
  },
  "constraints": {
    "allowed_in": ["layout-*"],
    "max_instances": 1
  },
  "metadata": {
    "display_name": "Filter Bar",
    "tags": ["filter", "controls"],
    "author": "PrimitiveLayers Core"
  }
}
```

```json title="src/primitives/api-data-source.json"
{
  "id": "api-data-source",
  "version": "1.0.0",
  "kind": "data_source",
  "intent": {
    "primary": "fetch-api-data",
    "description": "Connects to REST or GraphQL APIs to fetch data for descendant primitives",
    "categories": ["data", "api", "rest"]
  },
  "schema": {
    "config": {
      "type": "object",
      "properties": {
        "url": {
          "type": "string",
          "description": "API endpoint URL"
        },
        "method": {
          "type": "string",
          "enum": ["GET", "POST"],
          "default": "GET"
        },
        "refresh_interval": {
          "type": "integer",
          "description": "Refresh interval in seconds"
        }
      }
    },
    "output_ports": [
      { "name": "data", "description": "Fetched data output" }
    ],
    "slots": [
      { "name": "content" }
    ]
  },
  "constraints": {
    "can_contain": ["*"]
  },
  "metadata": {
    "display_name": "API Data Source",
    "tags": ["data", "api"],
    "author": "PrimitiveLayers Core"
  }
}
```

## Step 5: Create the composition file and connect everything with data pipes

The bundled example composition is a great starting point:

```bash
cp ../examples/dashboard/compositions/sales-dashboard.json compositions/sales-dashboard.base.json
```

Now create an expanded composition that keeps the original KPI-card and chart structure, then adds the data source, the filter bar, the table, and the pipe graph.

```json title="compositions/sales-dashboard.json"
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
          "instance_id": "kpi-grid",
          "config": { "columns": 4, "gap": "16px" },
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
              "primitive": "metric-card",
              "instance_id": "orders-card",
              "config": {
                "metric": "total_orders",
                "label": "Total Orders",
                "format": "number",
                "show_trend": true
              }
            },
            {
              "slot": "default",
              "primitive": "metric-card",
              "instance_id": "conversion-card",
              "config": {
                "metric": "conversion_rate",
                "label": "Conversion Rate",
                "format": "percentage",
                "show_trend": true
              }
            },
            {
              "slot": "default",
              "primitive": "metric-card",
              "instance_id": "avg-order-card",
              "config": {
                "metric": "avg_order_value",
                "label": "Avg Order Value",
                "format": "currency",
                "show_sparkline": true
              }
            }
          ]
        },
        {
          "slot": "default",
          "primitive": "layout-grid",
          "instance_id": "chart-grid",
          "config": { "columns": 2, "gap": "16px" },
          "children": [
            {
              "slot": "default",
              "primitive": "timeseries-chart",
              "instance_id": "revenue-chart",
              "config": {
                "metrics": ["daily_revenue", "daily_orders"],
                "range": "30d",
                "chart_type": "line"
              }
            },
            {
              "slot": "default",
              "primitive": "timeseries-chart",
              "instance_id": "traffic-chart",
              "config": {
                "metrics": ["page_views", "unique_visitors"],
                "range": "30d",
                "chart_type": "area"
              }
            }
          ]
        },
        {
          "slot": "default",
          "primitive": "data-table",
          "instance_id": "sales-table",
          "config": {
            "columns": [
              { "name": "date", "label": "Date" },
              { "name": "region", "label": "Region" },
              { "name": "revenue", "label": "Revenue" }
            ],
            "page_size": 20,
            "sortable": true,
            "filterable": true
          }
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
      },
      {
        "from": { "instance_id": "dashboard-filters", "port": "filtered_data" },
        "to": { "instance_id": "orders-card", "port": "data" }
      },
      {
        "from": { "instance_id": "dashboard-filters", "port": "filtered_data" },
        "to": { "instance_id": "conversion-card", "port": "data" }
      },
      {
        "from": { "instance_id": "dashboard-filters", "port": "filtered_data" },
        "to": { "instance_id": "avg-order-card", "port": "data" }
      },
      {
        "from": { "instance_id": "dashboard-filters", "port": "filtered_data" },
        "to": { "instance_id": "revenue-chart", "port": "data" }
      },
      {
        "from": { "instance_id": "dashboard-filters", "port": "filtered_data" },
        "to": { "instance_id": "traffic-chart", "port": "data" }
      },
      {
        "from": { "instance_id": "dashboard-filters", "port": "filtered_data" },
        "to": { "instance_id": "sales-table", "port": "data" }
      }
    ],
    "metadata": {
      "name": "Sales Dashboard",
      "description": "Executive sales overview with key metrics, charts, filters, and a table",
      "created_by": "primitivelayers-examples",
      "tags": ["sales", "dashboard", "executive"]
    }
  },
  "options": {
    "check_data_types": true,
    "resolve_versions": true
  }
}
```

## Step 6: Validate the composition

Run validation from the project directory:

```bash
../bin/pl validate --composition compositions/sales-dashboard.json --dir src/primitives
```

For machine-readable output, add `--json`:

```bash
../bin/pl validate --composition compositions/sales-dashboard.json --dir src/primitives --json
```

With the `options.check_data_types` flag enabled in the request file, the engine checks:

- primitive existence
- parent/child composition rules
- max-instance and child-count rules
- data-pipe instance IDs
- input/output port names

## Step 7: Serve and test

Start a local discovery server from your project:

```bash
../bin/pl serve --dir src/primitives --port 4200
```

Then verify the important endpoints:

```bash
curl http://localhost:4200/.well-known/primitivelayers/discover
curl http://localhost:4200/.well-known/primitivelayers/primitives
curl http://localhost:4200/.well-known/primitivelayers/health
curl -X POST http://localhost:4200/.well-known/primitivelayers/compose/validate   -H 'Content-Type: application/json'   --data-binary @compositions/sales-dashboard.json
```

If you want to compare your project against the bundled demo app, go back to the repository root and run:

```bash
make serve
```

That launches the example dashboard at `http://localhost:8080` using the same primitive family you just defined.
