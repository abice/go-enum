# AGENTS.md

Contributor guide for coding agents working **in** `abice/go-enum`.

- For projects **using** `go-enum` (flags, recipes, generated API), see [`llms.txt`](./llms.txt) and [`README.md`](./README.md).
- For code-generator invariants, intentional architectural non-goals, and review criteria, see [`REVIEW.md`](./REVIEW.md) (source of truth — do not duplicate those rules here).

## Architecture Map

Pipeline from CLI invocation to formatted Go output:

1. **`main.go`** — CLI flag definitions (`rootT`, `newApp` via `urfave/cli/v2`), incompatible-flag validation (e.g. `--noparse` + `--mustparse`), `globFilenames`, output path handling (`_enum.go`, `_enum_test.go`, `--output-suffix`), and `initializeVersion` build info.
2. **`generator/options.go`** — `GeneratorConfig`, `NewGeneratorConfig`, and functional `Option` (`With*`) helpers.
3. **`generator/generator.go`** — `Generator` (`NewGenerator`, `NewGeneratorWithConfig`), `GenerateFromFile`/`Generate`, AST-only `ENUM(...)` comment parsing (`inspect`, `parseEnum`), `sqlModeFor`, per-enum template context map, custom user template loading (`processUserTemplates`), and `imports.Process` formatting.
4. **Validation, lookup, and helpers**
   - **`generator/validate.go`** — Built-in template validation: duplicate serialized and case-folded names, duplicate numeric/float/SQL-int values, same-file constant identifier collisions when `--initialism` is enabled, and (when default `<Enum>Iter()` or `--len` is active) rendered helper, same-file iterator/length declaration, and `*_test.go` `Test*`/`Benchmark*`/`Fuzz*`/`Example*` function-name checks.
   - **`generator/lookup.go`** — `numericLookupSpec` and `parseLookupSpec` lookup selection (`contiguous`, `dense_slots`, `small_array` up to 8 entries for Go 1.26 SwissTable maps, or `map` fallback).
   - **`generator/template_funcs.go`** — Template helpers (`Stringify`, `mapifyForEnum`, `unmapifyForEnum`, `namifyForEnum`, `Offset`, `DirectValue`, `intSpec`, `localVar`, etc.). Note that `generator/generator.go` binds `quote` to `strconv.Quote`, overriding Sprig's variadic `quote`.
5. **Embedded templates (`generator/embedded.go`)** — Loaded via `//go:embed`:
   - **`generator/enum.tmpl`** — `header`, `enum`, numeric `stringer`, `sqlIntValue`, `_go_enum_formatInvalid`.
   - **`generator/enum_string.tmpl`** — `enum_string`.
   - **`generator/go_enum_shared.tmpl`** — Shared partials (`_go_enum_errInvalid`, `_go_enum_names`, `_go_enum_values`, `_go_enum_mustparse`, `_go_enum_ptr`, `_go_enum_appendText`, `_go_enum_flag`, and `Null<Enum>`/`Null<Enum>Str` helpers).
6. **Examples and tests**
   - **`example/` & `example/globs/`** — End-to-end generated examples and integration tests, including `//go:build example` files such as `example/buildtag.go`.
   - **`main_test.go` & `generator/*_test.go`** — CLI tests, golden snapshots (`generator/generator_test.go` + `generator/.snapshots/*`), validation/lookup/SQL tests (`validate_test.go`, `lookup_test.go`, `sql_integer_test.go`, `sql_modes_test.go`), and benchmarks (`lookup_bench_test.go`).

## Development & CI Commands

Requires Go 1.26.0+ (`go.mod`). CI runs Go 1.26 and 1.27 (`.github/workflows/build_and_test.yml`).

- **Build before generating:** Always build `bin/go-enum` via `make build` before running `go generate` (never bare `go build`) so canonical `-ldflags` (`version=example`, `commit=example`, `date=example`, `builtBy=example`) are stamped into generated headers. Use `make generate` to build and regenerate `./example` and `./example/globs` with `--tags=example`.
- **Full verification (CI parity):**
  - `make verify` — runs `make test`, `make vet`, and `make assert-no-changes`.
  - While iterating with uncommitted changes, run `make test && make vet` (since `make assert-no-changes` fails on any dirty `git status --porcelain`), then run `make verify` on the clean/committed tree.
  - Direct race tests without regenerating:
    - `go test -race ./...`
    - `go test -race -tags=example ./example/...`
- **Lint:** `golangci-lint run` (CI uses v2.16 with `.golangci.yml`).
  - `.golangci.yml` sets `run.build-tags: [example]`, `exclusions.generated: disable` (generated outputs are linted too), and enables `modernize` (generated signatures must use `any`, not `interface{}`).
- **Snapshots & generated files:**
  - Update snapshots locally via `make update-snapshots` (`UPDATE_SNAPSHOTS=true go test ./generator`, no Docker needed) only when snapshot changes are intentional.
  - Never hand-edit `generator/.snapshots/*` or generated files under `example/` (`*_enum.go`, `*.gen.go`, `*.gen_test.go`, `go_enum_enum_test.go`, `*_mock_test.go`).
- **Benchmarks:** Run `make bench` (supports `BENCH`, `BENCH_SKIP`, `BENCH_PKGS`, `BENCH_COUNT`, `BENCH_TIME`; install `benchstat` with `make bin/benchstat`). See [`.github/workflows/benchmark.yml`](./.github/workflows/benchmark.yml); allocation regressions are gated in unit tests via `testing.AllocsPerRun`.

## Key Conventions

- Follow [`REVIEW.md`](./REVIEW.md) for code-generator invariants (numeric/string/shared template parity, flag-combination safety, custom `--template` context contract, identifier hygiene) and intentional non-goals (AST-only parsing without `go/types`, `goimports` stdlib imports, predeclared `any`).
- Keep `main.go` flags/defaults, `generator/options.go` `With*` doc comments, `doc.go`, `README.md` (`## Command options` and `## Custom templates`), and [`llms.txt`](./llms.txt) in sync when CLI flags, generated API, or template context keys change.
- Prefer inline AST or `t.TempDir()` temporary-module tests in `generator/*_test.go` (setting `GOWORK=off` on `cmd.Env` for subprocess `go test`) over modifying `generator/example_test.go`, unless snapshot churn in `generator/.snapshots/*` is intended.
- Use Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`, `perf:`, `refactor:`, `test:`).
