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

### `Schema`

Fluent builder for JSON Schema generation:

```typescript
Schema.string()                            // { type: "string" }
Schema.string().required()                 // Marks as required in parent object
Schema.number().min(0).max(100)            // { type: "number", minimum: 0, maximum: 100 }
Schema.integer().min(1).max(12).default(2) // { type: "integer", ... }
Schema.boolean().default(false)            // { type: "boolean", default: false }
Schema.enum(['a', 'b', 'c']).default('a')  // { type: "string", enum: [...] }
Schema.object({ name: Schema.string() })   // { type: "object", properties: {...} }
Schema.array(Schema.string())              // { type: "array", items: {...} }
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
})).describe('External data input');

Port.output('selected', Schema.object({
  id: Schema.string().required(),
})).describe('Emitted on selection');
```

### `createValidator(primitives)`

Creates a composition validator from an array of primitive definitions:

```typescript
import { createValidator } from '@primitivelayers/sdk';

const validator = createValidator([MetricCard, GridLayout]);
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
