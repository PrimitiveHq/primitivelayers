# Lifecycle Hooks

Lifecycle hooks allow primitives to react to composition events. They are declared as string identifiers in the `lifecycle` field of a primitive definition and are resolved by the runtime at composition time.

## `LifecycleHooks` Interface

```typescript
interface LifecycleHooks {
  on_compose?: string;
  on_decompose?: string;
  on_config_change?: string;
  on_data_receive?: string;
}
```

## Hook Reference

| Hook | Fires When | Description |
|---|---|---|
| `on_compose` | The primitive is added to a composition tree | Use for initialization logic — allocating resources, subscribing to data sources, or setting initial state. |
| `on_decompose` | The primitive is removed from a composition tree | Use for cleanup — releasing resources, unsubscribing, or persisting state. |
| `on_config_change` | The primitive's configuration is updated at runtime | Use to react to dynamic config changes without recomposition — e.g. re-fetching data when a URL changes. |
| `on_data_receive` | New data arrives on one of the primitive's input ports | Use to process incoming data pipe values — e.g. transforming, filtering, or forwarding data. |

## Usage

Lifecycle hooks are declared as part of the primitive definition:

```typescript
import { definePrimitive, Schema, Intent } from '@primitivelayers/sdk';

const LiveData = definePrimitive({
  id: 'live-data',
  version: '1.0.0',
  kind: 'data-source',
  intent: Intent.create({ primary: 'stream-data', description: 'Streams live data' }),
  schema: {
    config: Schema.object({
      url: Schema.string().required().describe('WebSocket endpoint'),
    }),
  },
  lifecycle: {
    on_compose: 'initWebSocket',
    on_decompose: 'closeWebSocket',
    on_config_change: 'reconnectWebSocket',
    on_data_receive: 'handleIncoming',
  },
});
```

The string values (e.g. `'initWebSocket'`) are identifiers resolved by the host runtime. The resolution mechanism is runtime-specific — a browser runtime might map them to registered JavaScript functions, while a server runtime might use them as RPC method names.

## Related

- [SDK README — `definePrimitive`](../sdk/typescript/README.md#defineprimitivedefinition) for the full definition API
- [Data Pipes](data-pipes.md) for how data flows between primitives
