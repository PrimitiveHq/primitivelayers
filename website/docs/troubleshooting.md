---
sidebar_position: 9
title: "Troubleshooting"
description: "Common PrimitiveLayers problems, their causes, and the fastest fixes."
---

This page collects the most common issues from the contributor workflow and the runtime behavior of the CLI, server, and TypeScript SDK.

## Port already in use

**Problem**

`pl serve`, `make serve-dev`, or `make serve` fails with an address-in-use error.

**Cause**

Another process is already listening on the same port.

**Solution**

Use a different port:

```bash
go run ./cmd/pl/ serve --port 4201
```

Or for the example dashboard:

```bash
./bin/pl serve --port 4300
```

## No primitive definition files found

**Problem**

`pl validate` prints `No primitive definition files found.`

**Cause**

The command looks in `src/primitives/*.json` first and then falls back to `*.json` in the current directory. If neither location has primitive files, validation has nothing to load.

**Solution**

- run the command from a PrimitiveLayers project root
- confirm that `src/primitives/` contains JSON files
- scaffold a project if you do not have one yet

```bash
pl init my-project
cd my-project
pl validate
```

## `golangci-lint` is not installed

**Problem**

`make lint` prints a message about `golangci-lint` being skipped.

**Cause**

The Makefile treats `golangci-lint` as optional.

**Solution**

Install it, then rerun the linter:

```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
make lint
```

## Composition validation returns `UNKNOWN_PRIMITIVE`

**Problem**

Validation fails with:

```json
{ "code": "UNKNOWN_PRIMITIVE" }
```

**Cause**

The composition references a primitive that is not loaded into the registry, or the requested version cannot be resolved.

**Solution**

- make sure the primitive JSON file exists in the directory you passed to `--dir`
- confirm the `id` exactly matches the composition
- if you specify `version`, keep it on the same major version as the registered primitive

Useful check:

```bash
curl http://localhost:4200/.well-known/primitivelayers/primitives
```

## Composition validation returns `CONSTRAINT_VIOLATION`

**Problem**

Validation fails because a primitive is not allowed in its parent, has too many children, or violates another composition rule.

**Cause**

The engine enforces `allowed_in`, `can_contain`, `requires`, `min_children`, and `max_children` from the primitive definitions.

**Solution**

- inspect the primitive with `GET /primitives/{id}` or `GET /constraints/{id}`
- move the primitive under a compatible parent
- add any missing required ancestor or composition-wide dependency

Example:

- `metric-card` must live inside a `layout-*` or `dashboard-*` parent
- `filter-bar` has `max_instances: 1`

## TypeScript SDK build issues

**Problem**

`npm run build` fails inside `sdk/typescript/`.

**Cause**

The usual causes are missing dependencies, an unsupported Node/npm toolchain, or TypeScript compile errors in local edits.

**Solution**

```bash
cd sdk/typescript
npm install
npm run build
```

If you changed the SDK, also run the tests:

```bash
npm test
```

## TypeScript validator result looks different from the server

**Problem**

A composition passes in the SDK but fails against `POST /compose/validate`, or vice versa.

**Cause**

The client-side validator in `sdk/typescript/src/validate/validator.ts` is intentionally lighter-weight than the full Go server. The server performs version resolution, deprecation checks, request-size checks, and optional port/transform checks for data pipes.

**Solution**

Use the SDK validator for fast local feedback, then confirm important compositions with the server endpoint:

```bash
curl -X POST http://localhost:4200/.well-known/primitivelayers/compose/validate   -H 'Content-Type: application/json'   --data-binary @compositions/sales-dashboard.json
```

## Docker build issues

**Problem**

`docker build -t primitivelayers .` fails or the container does not start.

**Cause**

Common causes include Docker not running, building from the wrong directory, or stale local state.

**Solution**

- run the command from the repository root, where `Dockerfile`, `go.mod`, and source files exist
- confirm Docker is running
- rebuild without reusing an old container if needed

```bash
docker build -t primitivelayers .
docker run -p 8080:8080 primitivelayers
```

## The example dashboard starts but primitives are missing

**Problem**

`make serve` runs, but the primitive set is smaller than expected.

**Cause**

The example dashboard first tries to load `examples/dashboard/primitives/*.json`. If those files are missing or invalid, it falls back to the hard-coded definitions in `examples/dashboard/main.go`. Only four JSON copies exist in that directory today, so the remaining primitives come from the Go registration path.

**Solution**

This fallback is expected. If you want all seven primitive definitions as JSON, add the missing files to your own project and validate them with `pl validate`.

## `pl serve` ignores `serve.port` from `pl.config.json`

**Problem**

You changed `serve.port` in `pl.config.json`, but the server still listens on the flag default or whatever you passed on the command line.

**Cause**

The current implementation reads `name` and `version` from `pl.config.json`, but it does not read `serve.port` yet.

**Solution**

Pass the port explicitly:

```bash
pl serve --port 4300
```

## Need more detail?

- [CLI Reference](./cli-reference)
- [Configuration](./configuration)
- [Composition Validation](./api-reference/composition-validation)
- [Contributing](./contributing)
