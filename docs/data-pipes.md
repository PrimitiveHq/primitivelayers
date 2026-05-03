# Data Pipes

Data pipes connect the output of one primitive instance to the input of another within a composition tree, enabling reactive data flow between components.

## Structure

A data pipe has three parts: a **from** endpoint, a **to** endpoint, and an optional **transform**.

```json
{
  "data_pipes": [
    {
      "from": { "instance_id": "datasource_1", "port": "rows" },
      "to":   { "instance_id": "table_1", "port": "data" },
      "transform": {
        "type": "jmespath",
        "expression": "records[?status == 'active']"
      }
    }
  ]
}
```

## PipeEndpoint

Each endpoint references a specific port on a primitive instance in the composition tree.

| Field | Type | Required | Description |
|---|---|---|---|
| `instance_id` | string | yes | The `instance_id` of a primitive in the composition tree |
| `port` | string | yes | Name of an input or output port defined on the primitive |

The `instance_id` must match a node in the composition tree. If a primitive instance does not set an explicit `instance_id`, the engine auto-generates one during resolution (format: `<primitive_id>_<uuid8>`).

## PipeTransform

An optional transformation applied to data as it flows through the pipe.

| Field | Type | Required | Description |
|---|---|---|---|
| `type` | string | yes | Transform type: `jmespath`, `jsonpath`, or `identity` |
| `expression` | string | yes | The transform expression (max 1024 characters) |

### Transform Types

| Type | Description | Example Expression |
|---|---|---|
| `jmespath` | [JMESPath](https://jmespath.org/) query language for JSON | `records[?status == 'active'].name` |
| `jsonpath` | [JSONPath](https://goessner.net/articles/JsonPath/) query syntax | `$.records[*].name` |
| `identity` | Pass-through — data is forwarded unchanged | (expression is ignored) |

### Expression Length Limit

Transform expressions are capped at **1024 characters** to prevent excessive memory use and potential ReDoS in downstream expression evaluators. Expressions exceeding this limit produce an `EXPRESSION_TOO_LONG` validation error.

## Validation

The composition engine validates data pipes during the `checkDataPipes` stage (enabled when `options.check_data_types` is `true`). Checks include:

1. **Instance existence** — both `from.instance_id` and `to.instance_id` must refer to nodes in the composition tree (`INVALID_PIPE` error).
2. **Port existence** — `from.port` must be a declared output port on the source primitive, and `to.port` must be a declared input port on the target primitive (`INVALID_PORT` error).
3. **Transform type** — if a transform is present, its `type` must be one of `jmespath`, `jsonpath`, or `identity` (`INVALID_TRANSFORM_TYPE` error).
4. **Expression length** — transform expressions must not exceed 1024 characters (`EXPRESSION_TOO_LONG` error).

## Example

```json
{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "config": { "columns": 2 },
      "children": [
        {
          "slot": "default",
          "primitive": "api-data-source",
          "instance_id": "api_1",
          "config": { "url": "/api/metrics" }
        },
        {
          "slot": "default",
          "primitive": "data-table",
          "instance_id": "table_1",
          "config": { "page_size": 10 }
        }
      ]
    },
    "data_pipes": [
      {
        "from": { "instance_id": "api_1", "port": "response" },
        "to":   { "instance_id": "table_1", "port": "data" },
        "transform": {
          "type": "jmespath",
          "expression": "data.items"
        }
      }
    ]
  }
}
```

## Related

- [Sales Dashboard Example](../examples/dashboard/compositions/sales-dashboard.json) for a runnable composition with data pipes
- [API Reference — Error Codes](api.md#error-code-reference) for pipe-related error codes
- [API Reference — POST /compose/validate](api.md#post-composevalidate) for composition validation
