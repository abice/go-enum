# Contributing to go-enum

Thanks for contributing to `abice/go-enum`. Before opening a PR, skim [`REVIEW.md`](./REVIEW.md) for code-generator invariants and intentional non-goals. Coding agents working in this repo should also read [`AGENTS.md`](./AGENTS.md).

## Setup

- **Go 1.26.0+** (see `go.mod`; CI tests Go 1.26 and 1.27)
- **`make`**
- **`golangci-lint` v2** (CI runs v2.16)

Always build `bin/go-enum` via `make build` rather than bare `go build` before running `go generate`. `make build` stamps canonical `-ldflags` (`version=example`, `commit=example`, `date=example`, `builtBy=example`) so regenerated headers under `example/` stay deterministic.

## Common Commands

- **`make generate`** — Builds `bin/go-enum` and regenerates `./example` and `./example/globs` with `--tags=example`.
- **`make test`** — Runs `generate`, then runs `-race -shuffle on` tests across `.`, `./generator`, `./example/...`, and `--tags=example ./example/...`.
- **`make vet`** — Runs `go vet ./...` and `go vet --tags=example ./example/...`.
- **`make verify`** — Runs `make test`, `make vet`, and `make assert-no-changes` (fails on any dirty `git status --porcelain`). Run `make test && make vet` while iterating, then `make verify` on a clean/committed tree.
- **`golangci-lint run`** — Enforces `.golangci.yml`, which sets `run.build-tags: [example]`, `exclusions.generated: disable` (generated code is linted), and enables `modernize` (`any`, not `interface{}`).
- **`make update-snapshots`** — Updates golden snapshots locally (`UPDATE_SNAPSHOTS=true go test ./generator`; no Docker needed).
- **`make bench`** — Runs local benchmarks (override `BENCH`, `BENCH_SKIP`, `BENCH_PKGS`, `BENCH_COUNT`, `BENCH_TIME`; install `benchstat` with `make bin/benchstat`). See [`.github/workflows/benchmark.yml`](./.github/workflows/benchmark.yml).

Never hand-edit `generator/.snapshots/*` or generated files under `example/` (`*_enum.go`, `*.gen.go`, `*.gen_test.go`, `go_enum_enum_test.go`, `*_mock_test.go`).

## Adding Flags, Templates, and Examples

### Adding or modifying a CLI flag

1. Wire the flag in `main.go` (`rootT`, `newApp`, incompatible-flag checks, and `GeneratorConfig` construction).
2. Add the field and documented `With*` option in `generator/options.go`.
3. Implement parsing, validation, lookup, or template-context changes in `generator/generator.go` (plus `generator/validate.go`, `generator/lookup.go`, and `generator/template_funcs.go` as needed).
4. Keep `generator/enum.tmpl`, `generator/enum_string.tmpl`, and `generator/go_enum_shared.tmpl` behaviorally aligned (see [`REVIEW.md`](./REVIEW.md)).
5. Keep `README.md` (`## Command options` and `## Custom templates`), `doc.go`, and [`llms.txt`](./llms.txt) in sync.

### Working with templates

Treat the `header` context, per-enum template context map in `generator/generator.go`, and exported `Enum`/`EnumValue` fields as a public API for custom `--template` users. See [`REVIEW.md`](./REVIEW.md) and the `## Custom templates` section of [`README.md`](./README.md).

### Tests and examples

- Prefer inline AST or `t.TempDir()` temporary-module tests in `generator/*_test.go` (with `GOWORK=off` on `cmd.Env` for subprocess `go test`) over modifying `generator/example_test.go`, unless snapshot churn in `generator/.snapshots/*` is intended.
- For new runnable examples (including flag-specific examples), place them in `example/` with a `//go:generate ../bin/go-enum ...` directive, run `make generate`, add `*_test.go` coverage, and verify `golangci-lint run`. Reserve `example/globs/` for glob-expansion examples generated collectively by `example/globs/gen.go` (`-f=*.go`) without per-file `//go:generate` directives (otherwise `gen.go` will regenerate and overwrite per-file flags).

## Commits & Pull Requests

- Use **Conventional Commits** (`feat:`, `fix:`, `docs:`, `chore:`, `perf:`, `refactor:`, `test:`). Note that `.goreleaser.yml` excludes `docs:` and `test:` from release changelogs.
- Open pull requests against `master` and complete the checklist in [`.github/PULL_REQUEST_TEMPLATE.md`](./.github/PULL_REQUEST_TEMPLATE.md).
