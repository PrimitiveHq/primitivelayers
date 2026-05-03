# Test Data

This directory contains JSON fixture files used by the Go test suite to validate primitive and composition parsing.

## Files

| File | Purpose |
|---|---|
| `valid-primitive.json` | A well-formed primitive definition (`test-button`) with all required fields |
| `valid-composition.json` | A well-formed composition with a `layout-grid` root and two `metric-card` children |
| `invalid-primitive-missing-id.json` | A primitive missing the required `id` field — used to test validation error handling |

## Naming Convention

- `valid-<type>.json` — files that should pass validation
- `invalid-<type>-<reason>.json` — files that should fail validation, with the failure reason in the name

## Adding New Test Cases

1. Create a JSON file following the naming convention above.
2. Reference it in the relevant `_test.go` file using `os.ReadFile("../../testdata/<filename>.json")` (path relative to the test package).
3. For valid fixtures, ensure all required fields (`id`, `version`, `kind`, `intent`) are present.
4. For invalid fixtures, omit or malform exactly one aspect to test a specific error path.
