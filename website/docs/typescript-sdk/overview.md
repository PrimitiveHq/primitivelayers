---
sidebar_position: 1
title: "SDK Overview"
description: "What the @primitivelayers/sdk package provides and how to get started quickly."
---

`@primitivelayers/sdk` is the TypeScript package for defining primitives and validating compositions without leaving your TypeScript project.

It provides:

- `definePrimitive()` to build primitive definitions
- `Schema` builders to generate JSON Schema fragments
- `Constraint` builders for composition rules
- `Intent` helpers for discovery metadata
- `Port` builders for input/output ports
- `createValidator()` for client-side composition validation

## Installation and setup

From this repository:

```bash
cd sdk/typescript
npm install
npm run build
```

## Quick example

```typescript
import {
  definePrimitive,
  Schema,
  Intent,
  Constraint,
  createValidator,
} from '@primitivelayers/sdk';

const metricCard = definePrimitive({
  id: 'metric-card',
  version: '1.2.0',
  kind: 'ui',
  intent: Intent.create({
    primary: 'display-single-metric',
    description: 'Displays a single numeric metric',
    categories: ['visualization', 'metrics'],
  }),
  schema: {
    config: Schema.object({
      metric: Schema.string().required(),
      format: Schema.enum(['number', 'currency']).default('number'),
    }),
  },
  constraints: Constraint.builder()
    .allowedIn('layout-*')
    .maxInstances(20)
    .build(),
});

const validator = createValidator({
  primitives: [metricCard],
});

const result = validator.validate({
  root: {
    primitive: 'metric-card',
    config: { metric: 'total_revenue', format: 'currency' },
  },
});

console.log(result.valid);
```

## Full guide

For a deeper walkthrough, including `Port.input()`, `Port.output()`, `Constraint.builder()`, and a multi-primitive validation example, see [Using the TypeScript SDK](../guides/typescript-sdk).

## API reference

| Export | What it does |
| --- | --- |
| `definePrimitive` | Build a complete primitive definition from typed builders |
| `Schema` | Create config and payload schemas (`string`, `number`, `boolean`, `enum`, `object`, `array`, and more) |
| `Constraint` | Build composition rules such as `allowed_in`, `can_contain`, and `max_instances` |
| `Intent` | Create discovery metadata with `primary`, `description`, `categories`, and examples |
| `Port` | Create input and output port definitions |
| `createValidator` | Create an in-memory validator for composition trees |
