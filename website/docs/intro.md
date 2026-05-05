---
sidebar_position: 1
slug: /
title: Introduction
---

PrimitiveLayers is a composable-primitive discovery and composition engine for AI agents and design tools. It gives agents and platform teams a shared way to define atomic building blocks, describe how they fit together, and validate compositions before anything is rendered, executed, or shipped.

## What PrimitiveLayers does

With PrimitiveLayers, you can:

- publish primitives with machine-readable intent, schema, constraints, and metadata
- expose them through a zero-config discovery protocol at `/.well-known/primitivelayers/`
- validate compositions before an agent assembles a UI, workflow, or dashboard
- reuse the same primitive model from the CLI, server, and SDKs
- track versions and reason about compatibility over time

## Who it is for

- **AI and agent developers** building systems that need to discover capabilities and compose safe outputs dynamically
- **Design system teams** standardizing reusable UI and layout primitives for internal tools and product surfaces
- **Platform engineers** exposing validated composition APIs, governance rules, and primitive registries across teams

## Why teams use it

- **Agent-safe discovery** — agents can ask what exists instead of relying on hardcoded assumptions
- **Composition guardrails** — constraints, limits, and conflicts are validated before runtime
- **Portable primitive contracts** — JSON definitions and SDK types stay aligned across tooling
- **Version-aware evolution** — primitives can change without breaking every downstream composer
- **Fast local workflows** — define, validate, and serve primitives with a small CLI + server footprint

## Architecture

```mermaid
flowchart TB
  CLI[CLI\npl init · validate · serve]
  Server[Server\nDiscovery + validation API]
  SDK[SDK\nGo + TypeScript]

  subgraph Core[Core Engine]
    Registry[Registry]
    Compose[Composition Validator]
    Schema[Schema Validator]
    Version[Version Detection]
  end

  CLI --> Core
  Server --> Core
  SDK --> Core
```

## Quick install

Requires **Go 1.23+**.

```bash
git clone https://github.com/primitivelayers/primitivelayers.git
cd primitivelayers
make build-all
```

## Start here

- [Getting Started](./getting-started.md)
- [Core Concepts](./core-concepts/primitives.md)
- [API Reference](./core-concepts/discovery-protocol.md)
