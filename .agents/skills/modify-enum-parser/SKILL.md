---
name: modify-enum-parser
description: >-
  Guide for modifying ENUM(...) comment parsing, value parsing/overflow checks,
  validation, casing/initialisms, or alias sanitization in generator/generator.go
  and generator/validate.go. Use when changing how go-enum discovers, parses,
  sanitizes, or validates enum declarations.
---

# Modify the Enum Parser & Validator

Use this guide when changing `ENUM(...)` discovery, comment parsing, identifier derivation, overflow handling, or validation logic.

## Steps

1. **Respect the AST-only boundary**
   - Review `REVIEW.md` (`## Review Focus & Non-Goals`, `## Code-Generator Invariants`) and `AGENTS.md`.
   - `go-enum` uses `go/parser` and `go/ast` only — never introduce `go/types` resolution.

2. **Trace the parsing and validation pipeline**
   - **AST discovery (`generator/generator.go`):** `inspect` walks the AST, calls `copyGenDeclCommentsToSpecs` (copying `GenDecl.Doc` to `TypeSpec`/`ValueSpec` when `s.Doc == nil`), and detects enum types via `isTypeSpecEnum`.
   - **Comment extraction:** `getEnumDeclFromComments` splits `//` and `/* ... */` blocks with `breakCommentIntoLines`, tracks balanced parentheses outside inline `//` comments (without quote-aware scanning, so a `)` inside a quoted value such as `ENUM(A=")", B)` terminates the declaration early), and delegates each line to `parseLinePart` (which URL-escapes inline comments as `"//" + url.QueryEscape(...)` and trims trailing commas via `trimAllTheThings`).
   - **Value parsing and identifier derivation (`parseEnum`):**
     - Unescapes inline comments via `unescapeComment`.
     - Parses explicit `=` values (quoted strings vs SQL `int64` on `string` enums; `ParseUint`/`ParseInt` on numeric enums).
     - Builds `PrefixedName` in order: `cases.Title` on `rawName` -> prepend `enum.Prefix` -> `sanitizeValue` (applies `ReplacementNames`/`--alias` and leading `'X'` if the identifier starts with a non-letter) -> `snakeToCamelCase` (unless `--nocamel`) -> `applyInitialisms`.
     - Tracks auto-increment overflow with `maxEnumValue` and `increment`; `errEnumValueOverflow` aborts `Generate` fatally instead of skipping the enum.
   - **Validation (`generator/validate.go`):**
     - `validateEnum` and `validateUniqueValues` run only for built-in templates (guarded by `g.usesBuiltinTemplate`), rejecting duplicate serialized names, case-folded collisions under `LowercaseLookup`, and duplicate numeric, rounded-float (`floatEnumKey`), or string SQL-int values.
     - When `--initialism` is enabled, `validateConstantIdentifiers` (pre-render, using `collectFileDeclNames`) and `validateRenderedHelperCollisions` (post-render, using `collectUnboundSelectorQualifiers`) reject same-file identifier collisions.

3. **Preserve edge cases and public contracts**
   - Check mixed `//` and `/* ... */` comments, inline comments containing commas or parentheses, `_` skip placeholders, quoted vs unquoted `=` values on `string` enums, and exported `Enum`/`EnumValue` fields (`REVIEW.md`).
   - Keep CLI parsers (`ParseAliases`, `ParseInitialisms`) and programmatic normalization (`buildInitialismReplacements`) aligned with `README.md` (`## Command options`, `### Initialism notes`) and `doc.go`.

4. **Write targeted tests without snapshot churn**
   - Prefer inline table-driven AST tests in `generator/generator_test.go` or `generator/validate_test.go` (plus `t.TempDir()` temporary-module tests with `GOWORK=off` on `cmd.Env` when compile-checking generated output).
   - Avoid editing `generator/example_test.go` unless churn across `generator/.snapshots/*` is explicitly intended.

5. **Verify**
   - Iterate quickly with `go test -race ./generator`.
   - Sync `README.md`, `doc.go`, and `llms.txt` if user-facing syntax or validation rules changed.
   - Run `make test && make vet && golangci-lint run`, then run `make verify` on a clean/committed tree.
