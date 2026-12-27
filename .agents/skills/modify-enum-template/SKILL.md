---
name: modify-enum-template
description: >-
  Guide for safely editing generator/enum.tmpl, generator/enum_string.tmpl,
  generator/go_enum_shared.tmpl, generator/lookup.go, or
  generator/template_funcs.go in abice/go-enum. Use when changing generated enum
  code, lookup tables, or template helpers.
---

# Modify Enum Templates

Use this workflow when editing built-in templates, lookup generation, or template helper functions so generated code stays correct, lint-clean, and compatible with custom user templates.

## Steps

1. **Read repository contracts first**
   - Review `REVIEW.md` (`## Code-Generator Invariants`, `## Review Focus & Non-Goals`) and `AGENTS.md` (`## Architecture Map`, `## Development & CI Commands`).

2. **Preserve template parity and block naming**
   - Keep numeric (`generator/enum.tmpl`), string (`generator/enum_string.tmpl`), and shared (`generator/go_enum_shared.tmpl`) templates behaviorally aligned across shared features (e.g., `Null<Enum>.Scan`/`Value`, `Set`/`Valid`, overflow/`NaN`/`Inf` checks, `AppendText` value receiver, and error wrapping).
   - Prefix internal/shared `define` blocks with `_go_enum_` (for example `_go_enum_errInvalid`, `_go_enum_flag`, `_go_enum_nullScan`, `_go_enum_formatInvalid`) to avoid colliding with user `--template` (`-t`) definitions.
   - Preserve existing public override hooks (`header`, `enum`, `enum_string`, `stringer`, `sqlIntValue`) and the template context contract documented in `README.md` (`## Custom templates`).

3. **Check flag and underlying-type interactions**
   - **`--noparse`:** Gate parse functions and `ErrInvalid<Enum>` on `.generateParse`, `.parseIsPublic`, `.parseName` (`"Parse"` vs `"parse"`), and `.generateError` so no unused unexported helpers or error vars are emitted.
   - **SQL mode booleans:** Use the per-enum computed keys from `sqlModeFor` (`anySQLEnabled`/`sqlEnabled`, `sqlScanInt`, `sqlValueAsInt`, `sqlNullEnabled`, `sqlNullValueAsInt`, `sqlNullStrEnabled`) so overlapping `--sql`, `--sqlint`, `--sqlnullstr`, and `--sqlnullint` combinations emit exactly one `Scan`/`Value` pair per enum.
   - **Other flags and types:** Verify `--no-iota`, `--nocomments`, `--marshal`, `--flag`, `--names`, `--values`, `--lower`/`--nocase`, `--forcelower`/`--forceupper`, and all supported underlying types (`int*`, `uint*`, `byte`, `rune`, `uintptr`, `float32`, `float64`, `string`, and custom non-fixed-width integer types).
   - **Lookups (`generator/lookup.go`):** Confirm `numericLookupSpec` (`contiguous`, `dense_slots`, `small_array` up to 8 entries, `map`) and `parseLookupSpec` handle skipped `_`, negative, `uint64`, and float values cleanly without allocation regressions (unit tests gate allocations via `testing.AllocsPerRun`; run `make bench` for hot-path changes).

4. **Maintain identifier hygiene, imports, and lint compliance**
   - Wrap generated receivers, parameters, and local variable names with `localVar` (from `generator/template_funcs.go`, e.g., `localVar "x" .enum.Name`) so locals never shadow user enum type names.
   - Emit Go string literals with `quote` (`strconv.Quote`, overriding Sprig's variadic `quote`) or `printf "%q"`.
   - Rely on `imports.Process` to add and prune standard-library imports (do not alias stdlib packages — see `REVIEW.md`), and verify isolated single-enum output has no unused imports or dead helpers.
   - Ensure generated code passes `.golangci.yml` (`exclusions.generated: disable`): `modernize` requires `any` (not `interface{}`), `recvcheck` enforces consistent receiver kinds (only `*.Scan`, `*.Set`, `*.Get`, `*.Type` are excluded), plus `errcheck`, `errorlint`, and `staticcheck`.

5. **Test, regenerate, and audit diffs**
   - Add or update isolated single-enum, mixed numeric + string, and interacting-flag tests in `generator/*_test.go` (set `GOWORK=off` on `cmd.Env` for subprocess `go test` inside temporary modules).
   - Run `make build && make generate`, then `make update-snapshots` if snapshot output intentionally changed.
   - Audit `git diff generator/.snapshots/ example/` line by line (never hand-edit snapshots or generated files).
   - Run `make test && make vet && golangci-lint run`, then run `make verify` on a clean/committed tree.
