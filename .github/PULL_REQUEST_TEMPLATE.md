## Summary

<!-- Briefly describe what changed and why. -->

## Checklist

- [ ] `make verify` passes (`make test`, `make vet`, and `make assert-no-changes` with no uncommitted diffs)
- [ ] `golangci-lint run` passes (including generated outputs under `example/`)
- [ ] Numeric (`generator/enum.tmpl`), string (`generator/enum_string.tmpl`), and shared (`generator/go_enum_shared.tmpl`) templates are kept in parity (if templates changed)
- [ ] Flag interactions, isolated single-enum output, and mixed numeric/string cases are covered by tests (if generator/CLI logic changed)
- [ ] `README.md`, `doc.go`, `generator/options.go`, and `llms.txt` are updated in sync (if CLI flags, generated API, or custom template context changed)
- [ ] Regenerated artifacts (`example/**/*_enum.go`, `generator/.snapshots/*`) were produced via `make generate` / `make update-snapshots` rather than hand-edited (if applicable)
- [ ] Commits and PR title follow Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`, `perf:`, `refactor:`, `test:`)

See [REVIEW.md](https://github.com/abice/go-enum/blob/master/REVIEW.md) and [CONTRIBUTING.md](https://github.com/abice/go-enum/blob/master/CONTRIBUTING.md) for details.
