---
sidebar_position: 2
title: "Using the TypeScript SDK"
description: "Define primitives and validate compositions with the official TypeScript SDK."
---

The TypeScript SDK in `sdk/typescript/src/` gives you a typed builder API for primitive definitions and a lightweight in-process validator for composition trees.

## Install and build the SDK

From the repository root:

```bash
cd sdk/typescript
npm install
npm run build
```

The package entrypoint exports:

- `definePrimitive`
- `Schema`
- `Constraint`
- `Intent`
- `Port`
- `createValidator`

## `definePrimitive()`

`definePrimitive()` turns builder objects into the JSON shape expected by PrimitiveLayers.

```typescript
import { definePrimitive, Schema, Constraint, Intent, Port } from '@primitivelayers/sdk';

const metricCard = definePrimitive({
  id: 'metric-card',
  version: '1.2.0',
  kind: 'ui',
  intent: Intent.create({
    primary: 'display-single-metric',
    description: 'Displays a single numeric metric with optional trend indicator and sparkline',
    categories: ['visualization', 'metrics', 'dashboard'],
    capabilities: ['render-metric', 'show-trend'],
    examples: [
      {
        description: 'Revenue KPI card',
        config: { metric: 'total_revenue', format: 'currency' },
      },
    ],
  }),
  schema: {
    config: Schema.object({
      metric: Schema.string().required().describe('The metric identifier to display'),
      label: Schema.string().describe('Display label for the metric'),
      format: Schema.enum(['number', 'currency', 'percentage']).default('number'),
      show_trend: Schema.boolean().default(false),
    }),
    inputPorts: [
      Port.input(
        'data',
        Schema.object({
          value: Schema.number().required(),
          previous_value: Schema.number(),
        }),
      ).describe('External data input'),
    ],
    outputPorts: [
      Port.output(
        'selected_metric',
        Schema.object({
          metric_id: Schema.string().required(),
        }),
      ).describe('Emitted when the card is clicked'),
    ],
    events: [
      {
        name: 'metric-click',
        description: 'Fired when the metric card is clicked',
      },
    ],
  },
  constraints: Constraint.builder()
    .allowedIn('layout-*', 'dashboard-*')
    .maxInstances(20)
    .build(),
  metadata: {
    display_name: 'Metric Card',
    tags: ['dashboard', 'metrics', 'kpi'],
    author: 'PrimitiveLayers Core',
    license: 'MIT',
  },
});
```

A few details are worth calling out:

- `schema.config` must be a `SchemaNode`, usually `Schema.object(...)`.
- `inputPorts` and `outputPorts` expect `Port.input(...)` / `Port.output(...)` builders.
- The SDK emits snake_case JSON fields such as `input_ports`, `allowed_in`, and `max_instances`.

## Schema builder

The schema factory lives in `src/define/schema.ts` and supports the fluent methods below.

```typescript
import { Schema } from '@primitivelayers/sdk';

const text = Schema.string()
  .required()
  .maxLength(100)
  .pattern('^[a-z0-9-]+$')
  .describe('A slug');

const amount = Schema.number()
  .min(0)
  .max(1000)
  .default(0)
  .describe('Numeric value');

const flag = Schema.boolean()
  .default(false)
  .describe('Feature toggle');

const variant = Schema.enum(['line', 'bar', 'area'])
  .default('line')
  .describe('Chart type');

const filter = Schema.object({
  field: Schema.string().required(),
  type: Schema.enum(['text', 'select', 'date-range']).required(),
});

const filters = Schema.array(filter)
  .describe('Available dashboard filters');
```

Supported factories:

| Builder | What it produces |
| --- | --- |
| `Schema.string()` | `{ type: "string" }` |
| `Schema.number()` | `{ type: "number" }` |
| `Schema.boolean()` | `{ type: "boolean" }` |
| `Schema.enum([...])` | `{ type: "string", enum: [...] }` |
| `Schema.object({...})` | `{ type: "object", properties: {...} }` |
| `Schema.array(node)` | `{ type: "array", items: node }` |

Also available: `Schema.integer()` and `Schema.dateTime()`.

## Constraint builder

`Constraint.builder()` is the fluent API for composition rules.

```typescript
import { Constraint } from '@primitivelayers/sdk';

const constraints = Constraint.builder()
  .allowedIn('layout-*', 'root')
  .canContain('*')
  .maxInstances(50)
  .minChildren(1)
  .maxChildren(20)
  .requires('api-data-source', { relationship: 'ancestor' })
  .conflictsWith('legacy-chart')
  .build();
```

Methods implemented in `src/define/constraint.ts`:

- `.allowedIn(...patterns)`
- `.canContain(...patterns)`
- `.maxInstances(n)`
- `.minChildren(n)`
- `.maxChildren(n)`
- `.requires(primitiveId, { relationship })`
- `.conflictsWith(...primitiveIds)`
- `.build()`

The TypeScript SDK currently supports `relationship: 'ancestor' | 'anywhere'`.

## `Intent.create()` with categories

`Intent.create()` is a thin factory that returns the intent object used in primitive discovery.

```typescript
import { Intent } from '@primitivelayers/sdk';

const intent = Intent.create({
  primary: 'display-time-series-data',
  description: 'Interactive time-series chart with multiple series support',
  categories: ['visualization', 'charts', 'time-series'],
  capabilities: ['zoom', 'pan', 'compare-series'],
  examples: [
    {
      description: 'Revenue chart',
      config: { metrics: ['daily_revenue'], chart_type: 'line' },
    },
  ],
});
```

## `Port.input()` and `Port.output()`

The SDK exports `Port` as an alias for `PortFactory`.

```typescript
import { Port, Schema } from '@primitivelayers/sdk';

const input = Port.input(
  'data',
  Schema.object({
    rows: Schema.array(
      Schema.object({
        id: Schema.string().required(),
      }),
    ).required(),
  }),
)
  .required()
  .describe('Incoming dataset');

const output = Port.output(
  'filtered_data',
  Schema.object({
    rows: Schema.array(
      Schema.object({
        id: Schema.string().required(),
      }),
    ).required(),
  }),
).describe('Filtered dataset');
```

When `definePrimitive()` runs, those builders become port objects with `name`, `type_schema`, `required`, and `description`.

## `createValidator()`

`createValidator()` creates the SDK validator from a set of in-memory primitive definitions.

```typescript
import { createValidator } from '@primitivelayers/sdk';

const validator = createValidator({
  primitives: [metricCard],
});
```

The validator covers:

- primitive existence
- `allowed_in`
- `can_contain`
- `max_instances`
- `conflicts_with`
- `min_children` / `max_children`
- data-pipe instance ID existence

If you need the full server-side behavior for port checks, transform checks, request limits, or HTTP responses, use [`POST /compose/validate`](../api-reference/composition-validation).

## End-to-end example: define two primitives and validate a composition

```typescript
import {
  definePrimitive,
  Schema,
  Constraint,
  Intent,
  Port,
  createValidator,
} from '@primitivelayers/sdk';

const layoutGrid = definePrimitive({
  id: 'layout-grid',
  version: '1.0.0',
  kind: 'layout',
  intent: Intent.create({
    primary: 'arrange-children-in-grid',
    description: 'Arranges child primitives in a responsive CSS grid layout',
    categories: ['layout', 'grid', 'responsive'],
  }),
  schema: {
    config: Schema.object({
      columns: Schema.integer().min(1).max(12).default(2).describe('Number of grid columns'),
      gap: Schema.string().default('16px').describe('Gap between grid items'),
    }),
    slots: [
      {
        name: 'default',
        allowedKinds: ['ui', 'layout', 'composite'],
      },
    ],
  },
  constraints: Constraint.builder()
    .canContain('*')
    .allowedIn('layout-*', 'root', 'data-*')
    .minChildren(1)
    .maxChildren(50)
    .build(),
});

const metricCard = definePrimitive({
  id: 'metric-card',
  version: '1.2.0',
  kind: 'ui',
  intent: Intent.create({
    primary: 'display-single-metric',
    description: 'Displays a single numeric metric with optional trend indicator and sparkline',
    categories: ['visualization', 'metrics', 'dashboard'],
  }),
  schema: {
    config: Schema.object({
      metric: Schema.string().required().describe('The metric identifier to display'),
      label: Schema.string().describe('Display label for the metric'),
      format: Schema.enum(['number', 'currency', 'percentage']).default('number'),
      show_trend: Schema.boolean().default(false),
    }),
    inputPorts: [
      Port.input(
        'data',
        Schema.object({
          value: Schema.number().required(),
          previous_value: Schema.number(),
        }),
      ).describe('External data input'),
    ],
  },
  constraints: Constraint.builder()
    .allowedIn('layout-*', 'dashboard-*')
    .maxInstances(20)
    .build(),
});

const validator = createValidator({
  primitives: [layoutGrid, metricCard],
});

const result = validator.validate({
  root: {
    primitive: 'layout-grid',
    config: { columns: 2, gap: '16px' },
    children: [
      {
        slot: 'default',
        primitive: 'metric-card',
        instance_id: 'revenue-card',
        config: {
          metric: 'total_revenue',
          label: 'Total Revenue',
          format: 'currency',
          show_trend: true,
        },
      },
    ],
  },
  data_pipes: [],
});

console.log(result.valid);
console.log(result.errors);
console.log(result.warnings);
console.log(result.resolved_versions);
```

Expected result:

```typescript
// true
// []
// []
// { 'layout-grid': '1.0.0', 'metric-card': '1.2.0' }
```

Next step: see the end-to-end guide for a larger example with seven real dashboard primitives and data pipes: [Building a Dashboard](./building-a-dashboard).
