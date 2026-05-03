# @primitivelayers/sdk

Type-safe TypeScript SDK for defining, composing, and validating [PrimitiveLayers](https://github.com/primitivelayers/primitivelayers) primitives.

## Installation

```bash
npm install @primitivelayers/sdk
```

## Quick Start

```typescript
import { definePrimitive, Schema, Constraint, Intent, Port } from '@primitivelayers/sdk';

const MetricCard = definePrimitive({
  id: 'metric-card',
  version: '1.0.0',
  kind: 'ui',
  intent: Intent.create({
    primary: 'display-single-metric',
    description: 'Displays a single numeric metric',
    categories: ['visualization'],
  }),
  schema: {
    config: Schema.object({
      metric: Schema.string().required().describe('Metric identifier'),
      format: Schema.enum(['number', 'currency', 'percentage']).default('number'),
    }),
  },
  constraints: Constraint.builder()
    .allowedIn('layout-*', 'dashboard-*')
    .maxInstances(20)
    .build(),
});
```

## API Reference

### `definePrimitive(definition)`

Creates a validated primitive definition. Accepts an object with `id`, `version`, `kind`, `intent`, `schema`, `constraints`, and optional `metadata`.

#### `render` and `execute` hooks

`definePrimitive` also accepts optional `render` and `execute` callback hooks for server-side or renderable primitives:

```typescript
const MyWidget = definePrimitive({
  id: 'my-widget',
  version: '1.0.0',
  kind: 'ui',
  intent: Intent.create({ primary: 'show-widget' }),
  schema: { config: Schema.object({ label: Schema.string() }) },
  render: (config, ports, context) => {
    // Called when the primitive needs to produce a visual representation.
    // `config` — resolved configuration values
    // `ports` — current port data
    // `context` — runtime context provided by the host
    return { html: `<div>${config.label}</div>` };
  },
  execute: async (config, ports, context) => {
    // Called when the primitive runs server-side logic (e.g. data fetching).
    // Must return a promise with the result.
    const data = await fetch(config.url);
    return { result: data };
  },
});
```

| Hook | Signature | Description |
|---|---|---|
| `render` | `(config, ports, context) => unknown` | Synchronous render callback for UI output |
| `execute` | `(config, ports, context) => Promise<unknown>` | Async execution callback for server-side logic |

### `defineLayout(definition)`

Convenience wrapper around `definePrimitive` that forces `kind: 'layout'`. Accepts the same options as `definePrimitive`.

```typescript
import { defineLayout, Schema, Constraint } from '@primitivelayers/sdk';

const GridLayout = defineLayout({
  id: 'layout-grid',
  version: '1.0.0',
  kind: 'layout', // overridden to 'layout' regardless
  intent: Intent.create({ primary: 'grid-layout', description: 'Arranges children in a grid' }),
  schema: {
    config: Schema.object({ columns: Schema.integer().min(1).max(12).default(2) }),
  },
  constraints: Constraint.builder().canContain('*').minChildren(1).build(),
});
```

### `defineLogic(definition)`

Convenience wrapper around `definePrimitive` that forces `kind: 'logic'`. Accepts the same options as `definePrimitive`.

```typescript
import { defineLogic, Schema, Intent } from '@primitivelayers/sdk';

const Filter = defineLogic({
  id: 'filter-rule',
  version: '1.0.0',
  kind: 'logic', // overridden to 'logic' regardless
  intent: Intent.create({ primary: 'filter-data', description: 'Filters data based on rules' }),
  schema: {
    config: Schema.object({ field: Schema.string().required(), operator: Schema.enum(['eq', 'gt', 'lt']) }),
  },
});
```

### `Schema`

Fluent builder for JSON Schema generation:

```typescript
Schema.string()                            // { type: "string" }
Schema.string().required()                 // Marks as required in parent object
Schema.string().maxLength(100)             // { type: "string", maxLength: 100 }
Schema.string().pattern('^[a-z]+$')        // { type: "string", pattern: "^[a-z]+$" }
Schema.number().min(0).max(100)            // { type: "number", minimum: 0, maximum: 100 }
Schema.integer().min(1).max(12).default(2) // { type: "integer", ... }
Schema.boolean().default(false)            // { type: "boolean", default: false }
Schema.enum(['a', 'b', 'c']).default('a')  // { type: "string", enum: [...] }
Schema.object({ name: Schema.string() })   // { type: "object", properties: {...} }
Schema.array(Schema.string())              // { type: "array", items: {...} }
Schema.dateTime()                          // String with ISO 8601 date-time pattern
```

### `Constraint`

Builder for composition constraints:

```typescript
Constraint.builder()
  .canContain('*')
  .allowedIn('layout-*', 'root')
  .requires('data-source', { relationship: 'ancestor' })
  .conflictsWith('competing-widget')
  .maxInstances(5)
  .minChildren(1)
  .maxChildren(20)
  .build();
```

### `Intent`

Describes the purpose of a primitive:

```typescript
Intent.create({
  primary: 'display-single-metric',
  description: 'Displays a single numeric metric with trend indicator',
  categories: ['visualization', 'metrics'],
});
```

### `Port`

Defines input/output data ports for data pipes:

```typescript
Port.input('data', Schema.object({
  value: Schema.number().required(),
})).required().describe('External data input');

Port.output('selected', Schema.object({
  id: Schema.string().required(),
})).optional().describe('Emitted on selection');
```

Ports support the following chained methods:

| Method | Description |
|---|---|
| `.required()` | Marks the port as required (must be connected) |
| `.optional()` | Marks the port as optional (default) |
| `.describe(text)` | Sets a human-readable description |

### `createValidator(options)`

Creates a composition validator from an options object containing primitive definitions:

```typescript
import { createValidator } from '@primitivelayers/sdk';

const validator = createValidator({ primitives: [MetricCard, GridLayout] });
const result = validator.validate({
  root: {
    primitive: 'layout-grid',
    config: { columns: 2 },
    children: [
      { slot: 'default', primitive: 'metric-card', config: { metric: 'revenue' } },
    ],
  },
  data_pipes: [],
});

console.log(result.valid);    // true
console.log(result.errors);   // []
```

### `Validator`

The `Validator` class performs client-side composition validation. It is created via `createValidator()` or instantiated directly.

```typescript
import { Validator, PrimitiveDefinition } from '@primitivelayers/sdk';

const validator = new Validator([MetricCard, GridLayout]);
const result = validator.validate(compositionTree);
```

#### `validator.validate(tree: CompositionTree): ValidationResult`

Validates a composition tree in three stages:
1. **Resolve primitives** — verifies all referenced primitives are registered
2. **Check constraints** — enforces `allowed_in`, `can_contain`, `max_instances`, `conflicts_with`, `min_children`, `max_children`
3. **Check data pipes** — validates pipe endpoint instance IDs exist in the tree

Returns a `ValidationResult`:

```typescript
interface ValidationResult {
  valid: boolean;              // true if no errors
  errors: ValidationError[];   // list of validation errors
  warnings: ValidationWarning[];
  resolved_versions?: Record<string, string>;
}

interface ValidationError {
  code: string;       // e.g. 'UNKNOWN_PRIMITIVE', 'CONSTRAINT_VIOLATION'
  path: string;       // JSONPath to the error location (e.g. '$.root.children[0]')
  message: string;    // Human-readable description
  primitive?: string;  // Primitive ID involved
  constraint?: string; // Constraint that was violated
  suggestion?: string; // Suggested fix
}
```

### Error Codes

The validator returns errors with the following codes. See the [full API error code reference](../../docs/api.md#error-code-reference) for details.

| Code | Description |
|---|---|
| `UNKNOWN_PRIMITIVE` | Referenced primitive is not registered |
| `MISSING_PRIMITIVE` | Primitive ID field is empty |
| `MAX_DEPTH_EXCEEDED` | Composition tree exceeds maximum nesting depth |
| `MAX_PRIMITIVES_EXCEEDED` | Total primitive instances exceed configured limit |
| `MAX_INSTANCES_EXCEEDED` | A single primitive type exceeds its `max_instances` constraint |
| `CONSTRAINT_VIOLATION` | A composition constraint (`allowed_in`, `can_contain`, `requires`, `min_children`, `max_children`) was violated |
| `CONFLICT` | Two incompatible primitives are used in the same composition |
| `INVALID_PIPE` | A data pipe references a non-existent instance |
| `INVALID_PORT` | A data pipe references a non-existent port |
| `INVALID_TRANSFORM_TYPE` | Unknown transform type in a data pipe |
| `EXPRESSION_TOO_LONG` | Transform expression exceeds 1024 characters |
| `CANCELLED` | Validation was cancelled via context |

## Development

```bash
npm install
npm run build
npm test
```

## License

MIT — see [LICENSE](../../LICENSE) for details.

Part of the [PrimitiveLayers](https://github.com/primitivelayers/primitivelayers) project.
