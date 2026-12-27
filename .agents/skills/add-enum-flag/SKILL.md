---
name: add-enum-flag
description: >-
  End-to-end checklist for adding or wiring a new CLI flag or generator option
  in abice/go-enum. Use when introducing a new CLI flag, GeneratorConfig field,
  With* option, or option-controlled enum generation behavior.
---

# Add an Enum Flag

Follow this checklist whenever adding or changing a CLI flag or generator option in `abice/go-enum`.

## Steps

1. **Read repository contracts first**
   - Review `AGENTS.md` (`## Architecture Map`, `## Development & CI Commands`, `## Key Conventions`) and `REVIEW.md` (`## Code-Generator Invariants`, `## Testing Expectations`).

2. **Add the option in `generator/options.go`**
   - Add the field (with a `json` struct tag) to `GeneratorConfig`.
   - Set any non-zero default in `NewGeneratorConfig` (and mirror it in `main.go`, since `Action` constructs `GeneratorConfig` directly).
   - Add a functional `With*()` `Option` with an accurate GoDoc comment describing the `GeneratorConfig` field it sets and the generated behavior it enables.

3. **Wire the CLI flag in `main.go`**
   - Add the destination field to `rootT`.
   - Register the `cli.Flag` (and alias, if appropriate) in `newApp`, setting its `Value` (or an `Action` fallback, as done for `JSONPkg`) consistently with `NewGeneratorConfig` whenever an option has a non-zero default so CLI and library defaults match.
   - Add incompatible-flag validation (alongside the `--noparse` + `--mustparse` check) or CLI parsing/validation helpers (following `ParseAliases` / `ParseInitialisms`) if needed.
   - Map the flag value into `generator.GeneratorConfig` inside `Action`.

4. **Update `generator/generator.go`**
   - Wire the option into `Generate`, `parseEnum`, or `sqlModeFor` as appropriate.
   - Expose raw option booleans and any per-enum computed booleans in the `header` context or per-enum template `data` map. Treat both maps and exported `Enum`/`EnumValue` fields as a public `--template` API contract (`REVIEW.md`).

5. **Update supporting generator files (if applicable)**
   - `generator/validate.go`: add built-in validation (guarded by `g.usesBuiltinTemplate(enum.Type)`).
   - `generator/lookup.go`: update `numericLookupSpec` or `parseLookupSpec` if lookup strategy changes.
   - `generator/template_funcs.go`: add helpers and register them in `NewGeneratorWithConfig`.

6. **Update all relevant templates**
   - Update `generator/enum.tmpl`, `generator/enum_string.tmpl`, and `generator/go_enum_shared.tmpl` while keeping numeric and string behavior aligned. Follow `REVIEW.md` for numeric/string template parity, `_go_enum_*` internal block naming, and generated-code lint rules.

7. **Add tests**
   - `main_test.go`: test flag parsing, aliases, defaults (especially non-zero defaults), and invalid or incompatible combinations via `newTestApp` (which calls the real `newApp`).
   - `generator/*_test.go`: test library defaults via `NewGenerator` / `NewGeneratorConfig` when non-zero, and cover (a) an isolated single-enum file confirming clean `imports.Process` output with no unused imports or dead helpers, (b) mixed numeric + string files when behavior differs by underlying type, and (c) interacting flags (such as `--noparse`, `--sql`, `--sqlint`, `--sqlnullstr`, `--sqlnullint`, `--marshal`, and `--flag`).
   - Prefer inline AST or `t.TempDir()` temporary-module tests (setting `GOWORK=off` on `cmd.Env` for subprocess `go test`) over editing `generator/example_test.go` unless snapshot churn is intended.
   - `example/`: add a runnable example (`//go:generate ../bin/go-enum ...`) and `*_test.go` fixture if the flag warrants end-to-end coverage.

8. **Sync documentation**
   - Keep CLI flags, aliases, defaults, `With*` option doc comments, `README.md`, `llms.txt`, and `doc.go` in sync:
   - `README.md`: update `## Command options` verbatim from `./bin/go-enum --help` (after `make build`), plus feature notes and `## Custom templates` if template context keys or helpers changed.
   - `llms.txt`: update `## Common CLI Flags`, `## Exact Generated API`, and `## Common Pitfalls` / `## Flag Recipes` as needed.
   - `doc.go`: update package documentation if the flag adds notable usage or programmatic behavior (see `# Initialisms`).

9. **Regenerate and verify**
   - Build and regenerate with `make build && make generate` (never bare `go build`, so canonical `example` `-ldflags` are stamped).
   - If built-in template output intentionally changed, run `make update-snapshots` and audit `git diff generator/.snapshots/ example/`.
   - Verify with `make test && make vet && golangci-lint run`, then run `make verify` on a clean/committed tree.
