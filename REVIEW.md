# Code Review Guidelines

This document defines review expectations for human reviewers and automated review tools (including CodeRabbit) on `abice/go-enum`.

## Review Focus & Non-Goals

- **Focus on substance:** correctness, edge cases, CLI/generator flag interactions, numeric/string template parity, public template-context contracts, dead or redundant logic, and test coverage.
- **Leave formatting and mechanical lint rules to tooling:** `gofmt`, `goimports`, and `.golangci.yml` cover formatting and standard static checks. Do not add purely cosmetic style nits.
- **Intentional architectural non-goals (do not flag as defects):**
  - **AST-only parsing:** `go-enum` inspects Go source files using `go/parser` and `go/ast` without `go/types`, and matches predeclared types (such as `"string"`, `"int8"`, `"uint64"`) by identifier spelling. Do not require `go/types` resolution for shadowed predeclared identifiers.
  - **Standard-library imports via `goimports`:** Generated code relies on `golang.org/x/tools/imports` (`imports.Process`) to add and prune standard-library imports. Do not suggest aliasing standard-library packages (`fmt`, `errors`, `math`, `strconv`, `strings`) to defend against package-level type name collisions.
  - **Predeclared identifiers in generated code (including `any`):** Generated methods intentionally use Go predeclared identifiers (`any`, `string`, `bool`, `byte`, `error`, etc.) — including `any` in `Scan`, `Get`, `NewNull<Enum>`, `NewNull<Enum>Str`, and `UnmarshalJSON` to satisfy `golangci-lint`'s `modernize` check (`exclusions.generated: disable`). Do not flag package-local shadowing of `any` (or other predeclared identifiers) or suggest reverting `any` to `interface{}`.

## Generated Artifacts & Snapshots

- `example/**/*_enum.go`, `example/**/*.gen.go`, `example/**/*.gen_test.go`, `example/go_enum_enum_test.go`, `example/**/*_mock_test.go`, and `generator/.snapshots/*` are generated artifacts checked into git (excluded from CodeRabbit reviews via `.coderabbit.yaml`; CI enforces `make assert-no-changes` and `golangci-lint`).
- Never ask contributors to hand-edit generated files. Always trace defects or linter findings in generated examples back to `generator/*.tmpl`, `generator/generator.go`, or `generator/template_funcs.go`.
- `make build` stamps canonical `-ldflags` (`version=example`, `commit=example`, `date=example`, `builtBy=example`) into `bin/go-enum` so regenerated example headers remain deterministic.

## Code-Generator Invariants

- **Template parity:** Keep numeric (`generator/enum.tmpl`), string (`generator/enum_string.tmpl`), and any shared template (`generator/go_enum_shared.tmpl`) behaviorally aligned across shared features (`Null<Enum>.Scan`/`Value`, `Set`/`Valid` fields, overflow/`NaN`/`Inf` checks, `AppendText` value receiver, and error wrapping).
- **Flag interactions:** Verify combinations of `--sql`, `--sqlint`, `--sqlnullstr`, `--sqlnullint`, `--noparse`, `--mustparse`, `--marshal`, `--flag`, `--names`, `--values`, `--no-iota`, `--noprefix`, `--nocase`, `--forcelower`, and `--forceupper` cannot emit duplicate methods, unused variables/helpers/imports, or dead guard branches.
- **Custom `--template` contract:** Treat the per-enum template `data` map in `generator/generator.go` (`enum`, `name`, `anySQLEnabled`, `generateParse`, `parseIsPublic`, `parseName`, `generateError`, etc.), the `header` template context (`package`, `version`, `revision`, `buildDate`, `builtBy`, `buildTags`, `jsonpkg`), and exported `Enum`/`EnumValue` fields as a public API for custom user templates. Per-enum computed booleans must agree with what is actually generated for that enum type.
- **Generated identifier hygiene:** Local variable and helper names inside generated methods must not shadow user enum type names.
- **CLI, options, and docs sync:** Keep CLI flags, aliases, and defaults in `main.go`, `With*` option doc comments in `generator/options.go`, `README.md` (`## Command options` and custom-template documentation), and `doc.go` in sync.

## Testing Expectations

- Verify each test exercises and asserts against the intended enum type (watch for copy-pasted enum types or expectations from other test files).
- Changes to flag or code-generation logic should include coverage for:
  1. An isolated single-enum file proving `imports.Process` succeeds cleanly with no unused imports or dead helpers.
  2. Mixed numeric + string enum files when flag behavior differs by underlying type.
  3. Interacting flag combinations (for example `--noparse` combined with `--sql`, `--sqlint`, `--sqlnullint`, `--sqlnullstr`, `--marshal`, or `--flag`).
- Subprocess `go test` helpers running inside temporary modules (such as `generator/sql_integer_test.go`) must set `GOWORK=off` on `cmd.Env`.
