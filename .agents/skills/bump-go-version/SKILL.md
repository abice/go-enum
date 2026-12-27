---
name: bump-go-version
description: >-
  Exhaustive checklist for bumping the minimum supported or CI-tested Go
  versions in abice/go-enum. Use when upgrading go.mod, GitHub Actions Go
  versions, Makefile Docker targets, docs, and test go.mod fixtures.
---

# Bump Go Version

Follow every step below so minimum and CI-tested Go versions stay consistent across modules, workflows, tooling, tests, and docs.

## Steps

1. **Locate every current Go version reference**
   - Search including hidden `.github/` files while excluding `.git/`, `go.sum`, and `generator/.snapshots/`:
     ```bash
     rg -n --hidden --glob '!.git/**' --glob '!go.sum' --glob '!generator/.snapshots/**' 'go 1\.|1\.2[0-9]' .
     ```
   - Adjust the regex if bumping to Go `1.30+`.

2. **Update `go.mod`**
   - Bump the `go <X.Y.Z>` directive.

3. **Update GitHub Actions workflows**
   - `.github/workflows/build_and_test.yml`: update `build` job `matrix.go` and `lint` job `go-version` (verify the pinned `golangci-lint-action` `version` supports the new Go release).
   - `.github/workflows/release.yml`: update `go-version: ">=<X.Y.Z>"`.
   - `.github/workflows/release_check.yml`: update `go-version: ">=<X.Y.Z>"`.
   - `.github/workflows/benchmark.yml`: update `go-version`.

4. **Update `Makefile`**
   - Update `snapshots` (`snapshots_<latest>`), `ci` (`docker_<min>`, `docker_<latest>`), and `pullimages` (`pullimage_<min>`, `pullimage_<latest>`).

5. **Update documentation**
   - `README.md`: update version notes in `## Requirements`, `## Quick Start`, `## Installation`, and `## Adding it to your project` (preserve historical facts such as `` `go get -tool` was introduced in Go 1.24 ``).
   - `doc.go`: update `# Installation`.
   - `llms.txt`: update the Go requirement banner at the top of the file.
   - `AGENTS.md` and `CONTRIBUTING.md` (if present): update minimum Go and CI matrix references.
   - Leave historical benchmark rationale comments (such as the Go 1.26 SwissTable note in `generator/lookup.go`) untouched unless re-benchmarked.

6. **Update synthetic `go.mod` strings in tests**
   - Find embedded `"go.mod"` fixtures:
     ```bash
     rg -n 'go 1\.' generator/*_test.go
     ```
   - Update the matching fixtures (currently in `generator/generator_test.go`, `generator/lookup_test.go`, `generator/sql_integer_test.go`, `generator/sql_modes_test.go`, and `generator/validate_test.go`).

7. **Tidy and verify**
   - Run `go mod tidy`.
   - Re-run the step-1 `rg` command to verify no stale Go version pins remain.
   - Run `make test && make vet && golangci-lint run`. If the new Go toolchain changes `gofmt`/`goimports` formatting of generated code, run `make build && make generate` and `make update-snapshots`, then inspect diffs carefully.
   - Commit the changes and run `make verify` on the clean tree to confirm `test`, `vet`, and `assert-no-changes` pass.
