# PrimitiveLayers Python SDK

Python SDK for defining, composing, and validating composable software primitives.

## Installation

```bash
pip install primitivelayers
```

## Quick Start

```python
from primitivelayers import define_primitive, Schema, Constraint, Intent, Port

# Define a primitive
metric_card = define_primitive(
    id="metric-card",
    version="1.0.0",
    kind="ui",
    intent=Intent.create(
        primary="display",
        description="Displays a single metric value",
    ),
    schema={
        "config": Schema.object({
            "title": Schema.string().required().describe("Metric title"),
            "value": Schema.number().describe("Metric value"),
        }).to_json()
    },
    constraints=Constraint.builder()
        .allowed_in("layout-*")
        .build(),
)
```

## Features

- **Primitive Definition**: Define primitives with schemas, constraints, and intents
- **Schema Builder**: Fluent API for building JSON Schema definitions
- **Constraint Builder**: Composition constraint definitions
- **Composition Validation**: Validate composition trees locally
- **HTTP Client**: Discover and interact with PL servers
