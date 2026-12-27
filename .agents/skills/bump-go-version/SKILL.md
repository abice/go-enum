---
name: bump-go-version
description: >-
  Exhaustive checklist for bumping the minimum supported or CI-tested Go
  versions in abice/go-enum. Use when upgrading go.mod, GitHub Actions Go
  versions, Makefile Docker targets, docs, and test go.mod fixtures.
---

# Bump Go Version

Follow every step below so Go versions stay consistent across modules, workflows, tooling, tests, and docs.

Distinguish **minimum-version bumps** (raising the module's minimum supported Go version) from **CI-only updates** (adding or updating the latest CI-tested Go version while preserving the current minimum).

## Steps

1. **Locate every current Go version reference**
   - Search including hidden `.github/` files while excluding `.git/`, `go.sum`, and `generator/.snapshots/`:

     ```bash
     rg -n --hidden --glob '!.git/**' --glob '!go.sum' --glob '!generator/.snapshots/**' 'go 1\.|1\.2[0-9]' .
     ```

   - Adjust the regex if bumping to Go `1.30+`.

2. **Update `go.mod` (minimum-version bump only)**
   - Bump the `go <X.Y.Z>` directive only when intentionally raising the minimum supported Go version; preserve `go.mod` unchanged for CI-only updates.

3. **Update GitHub Actions workflows**
   - `.github/workflows/build_and_test.yml`: update `build` job `matrix.go` and `lint` job `go-version` for CI/latest updates as well as minimum-version bumps (verify the pinned `golangci-lint-action` `version` supports the new Go release).
   - `.github/workflows/benchmark.yml`: update `go-version` for CI/latest updates as well as minimum-version bumps.
   - `.github/workflows/release.yml` (minimum-version bump only): update `go-version: ">=<X.Y.Z>"`.
   - `.github/workflows/release_check.yml` (minimum-version bump only): update `go-version: ">=<X.Y.Z>"`.

4. **Update `Makefile`**
   - Update `snapshots` (`snapshots_<latest>`) and the latest entries in `ci` (`docker_<latest>`) and `pullimages` (`pullimage_<latest>`) for CI-only updates as well as minimum-version bumps.
   - Update the minimum entries in `ci` (`docker_<min>`) and `pullimages` (`pullimage_<min>`) only on a minimum-version bump.

5. **Update documentation**
   - Minimum-version bump only: update `README.md` (`## Requirements`, `## Quick Start`, `## Installation`, and `## Adding it to your project`; preserve historical facts such as `` `go get -tool` was introduced in Go 1.24 ``), `doc.go` (`# Installation`), `llms.txt` (top Go requirement banner), and minimum-version notes in `AGENTS.md` and `CONTRIBUTING.md`.
   - CI-only updates: update only the CI matrix references in `AGENTS.md` and `CONTRIBUTING.md` (leave minimum-version notes unchanged).
   - Leave historical benchmark rationale comments (such as the Go 1.26 SwissTable note in `generator/lookup.go`) untouched unless re-benchmarked.

6. **Update synthetic `go.mod` strings in tests (minimum-version bump only)**
   - Preserve the current minimum in test fixtures for CI-only updates. On a minimum-version bump, find embedded `"go.mod"` fixtures:

     ```bash
     rg -n 'go 1\.' generator/*_test.go
     ```

   - Update the matching fixtures (currently in `generator/generator_test.go`, `generator/lookup_test.go`, `generator/sql_integer_test.go`, `generator/sql_modes_test.go`, and `generator/validate_test.go`).

7. **Tidy and verify**
   - Run `go mod tidy` if `go.mod` changed.
   - Re-run the step-1 `rg` command to verify no stale Go version pins remain for the intended update scope.
   - Run `make test && make vet && golangci-lint run`. If the new Go toolchain changes `gofmt`/`goimports` formatting of generated code, run `make build && make generate` and `make update-snapshots`, then inspect diffs carefully.
   - Commit the changes and run `make verify` on the clean tree to confirm `test`, `vet`, and `assert-no-changes` pass.
