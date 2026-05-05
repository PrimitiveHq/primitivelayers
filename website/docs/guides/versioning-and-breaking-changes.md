---
sidebar_position: 4
title: "Versioning & Breaking Changes"
description: "How PrimitiveLayers detects semantic version changes and what those changes mean for compositions."
---

PrimitiveLayers follows semantic-versioning rules, and the implementation lives in `internal/version/`. The key entry points are:

- `DetectChanges(old, new)`
- `RecommendedBump(changes)`
- `GenerateMigrationPlan(changes, primitiveID, fromVersion, toVersion)`
- `Migrate(tree, plan, dryRun)`

## Semantic versioning in PrimitiveLayers

Use semantic versions on every primitive definition:

- **major**: existing compositions may break
- **minor**: additive, backward-compatible change
- **patch**: non-structural change

The easiest way to run the detector is:

```bash
pl version check old.json new.json
```

## What `DetectChanges()` actually compares

`DetectChanges()` inspects these areas:

- `schema.config`
- `schema.input_ports`
- `schema.output_ports`
- `schema.events`
- `constraints.allowed_in`
- `intent.primary`
- `intent.description`

## Breaking changes (major)

These changes are classified as **major** today:

| Change | Why it is breaking |
| --- | --- |
| Removed config property | Existing compositions may still send that property |
| Added required config property | Existing instances may not provide it |
| Made an existing property required | Existing optional usage becomes invalid |
| Removed input port | Upstream data pipes can no longer connect |
| Removed output port | Downstream data pipes lose their source |
| Removed event | Consumers can no longer rely on that event |
| Removed an `allowed_in` pattern | A placement that used to be legal may now fail |
| Changed `intent.primary` | Agents and tools discover the primitive differently |

### Example: removed config property

If `metric-card` drops `format`, `DetectChanges()` emits:

```json
{
  "type": "major",
  "description": "Removed config property \"format\"",
  "primitive": "metric-card",
  "path": "schema.config.properties.format"
}
```

### Example: removed output port

If a data source removes an output port named `data`, the detector emits a major change under `schema.output_ports`.

## Type changes are still breaking, but the current detector is narrower

As an authoring rule, changing a property's JSON Schema type is a breaking change.

However, the current `DetectChanges()` implementation does **not** diff nested JSON Schema type metadata. It directly detects removed properties, newly required properties, removed ports, removed events, `allowed_in` changes, and intent changes.

In practice, you should still publish a major version for a type change even if the automatic detector does not flag it.

## Additive changes (minor)

These changes are classified as **minor**:

| Change | Example |
| --- | --- |
| Added optional config property | `show_sparkline` on `metric-card` |
| Added output port | `metadata` on an API primitive |
| Added event | a new `metric-click`-style notification |
| Added an `allowed_in` pattern | permitting a primitive in more containers |

### Example: added optional property

```json
{
  "type": "minor",
  "description": "Added optional config property \"show_sparkline\"",
  "primitive": "metric-card",
  "path": "schema.config.properties.show_sparkline"
}
```

## Non-breaking editorial changes (patch)

If there are no major or minor changes and only `intent.description` changed, the detector recommends a **patch** bump.

Example:

```json
{
  "type": "patch",
  "description": "Updated intent description",
  "primitive": "metric-card",
  "path": "intent.description"
}
```

## How compositions handle version compatibility

Version compatibility is enforced in `pkg/primitives.Registry.ResolveVersion()`.

Rules:

- if the composition does not specify a version, the registered version is used
- if it specifies the exact registered version, validation continues
- if it specifies a different version with the **same major version**, validation still resolves to the registered primitive
- if it specifies a **different major version**, validation fails

That means a composition asking for `1.0.0` can still resolve to a registered `1.2.0`, but a composition asking for `2.0.0` will not resolve against a registered `1.2.0`.

## Automated detection with `DetectChanges()`

The detector is intentionally explicit. It does not rely on changelog text or commit history.

A typical workflow is:

1. load the old and new primitive JSON files
2. run `DetectChanges(old, new)`
3. run `RecommendedBump(changes)`
4. compare the recommended bump with the version you published

The CLI wraps that flow for you:

```bash
pl version check v1/metric-card.json v2/metric-card.json --json
```

## Migration planning

`GenerateMigrationPlan()` turns detected changes into a `MigrationPlan` with field-level transformations.

Transformation types include:

- `rename`
- `type_coerce`
- `default_fill`
- `remove`
- `add`
- `port_add`
- `port_remove`
- `constraint_modify`

Then `Migrate(tree, plan, dryRun)` applies those transformations to a `compose.CompositionTree`.

This is especially useful when you add optional fields that can be backfilled automatically.

## Deprecation and sunset dates

Deprecation metadata lives on `PrimitiveMetadata` in `pkg/primitives/types.go`:

```json
{
  "metadata": {
    "deprecated": true,
    "sunset_date": "2026-12-31",
    "replacement_id": "metric-card-v2"
  }
}
```

Runtime behavior:

- `deprecated: true` with no sunset date → warning (`DEPRECATED_PRIMITIVE`)
- `deprecated: true` with a future sunset date → warning until the date passes
- sunset date in the past → validation error (`SUNSET_PRIMITIVE`)

`sunset_date` accepts either:

- RFC 3339 timestamps
- `YYYY-MM-DD`

## Best practices for safe primitive evolution

1. **Add before you remove.** Prefer adding optional fields in a minor release before removing old ones in the next major release.
2. **Keep port contracts stable.** Removing ports is one of the fastest ways to break compositions with data pipes.
3. **Use deprecation metadata early.** Mark a primitive deprecated before you sunset it, and always include `replacement_id` when you have one.
4. **Run `pl version check` in CI.** It catches accidental breaking changes before release.
5. **Treat type changes as major even if the current detector misses them.** That keeps agents and compositions safe.
6. **Publish migration plans for common upgrades.** `GenerateMigrationPlan()` and `Migrate()` are a better experience than forcing manual edits everywhere.

## Related

- [Composition Validation](../api-reference/composition-validation)
- [CLI Reference](../cli-reference)
