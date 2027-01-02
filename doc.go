// Copyright (c) 2017 Alex Bice

// go-enum is a utility for generating a more functional version of
// enumerations in go.
//
// The generator looks for the exact string `ENUM(` and will continue
// to store comma separated values until it finds a `)`.  Those values
// can be on one line, or separate lines; they can include `_` in order
// to skip a value in the enum that won't be an allowed value.
//
// # Installation
//
// Install go-enum as a project tool in go.mod (recommended; requires Go 1.26.0+):
//
//	go get -tool github.com/abice/go-enum@latest
//
// Or install the binary globally (requires Go 1.26.0+):
//
//	go install github.com/abice/go-enum@latest
//
// # Usage
//
// Sample File (using go tool):
//
//	//go:generate go tool go-enum -f=myenum.go --marshal
//
//	package mypackage
//
//	// MyEnum docs here
//	// ENUM(Value1, Value2
//	// Value3,_,
//	// Value4)
//	type MyEnum int
//
// Or with a globally installed binary:
//
//	//go:generate go-enum -f=myenum.go --marshal
//
// Command to generate your enum
//
//	go generate ./...
//
// # Initialisms
//
// Use the --initialism flag to configure initialism(s) to keep fully uppercased
// in generated const names (e.g., HTTP,URL,ID). Repeatable. Both repeated flags
// and comma-separated values are supported (for example,
// `--initialism HTTP,URL --initialism ID`); CLI entries must be all uppercase
// ASCII letters, and duplicates and empty entries are ignored. Enum string
// values are unchanged.
//
// Programmatically, configure generator.GeneratorConfig.Initialisms or pass
// generator.WithInitialisms. Programmatic entries are evaluated during
// generation: whitespace is trimmed, empty entries are ignored, ASCII letters
// are normalized to uppercase, and non-ASCII-letter entries fail generation.
// When initialisms are enabled, built-in templates reject constant identifier
// collisions within the same input file (including collisions across enums,
// with input-file package-level declarations, or with generated package-level
// declarations); cross-file collisions within the same package are not checked.
//
// # Validation
//
// When default <Enum>Iter() generation (unless --noiter is set) or --len is
// active on a built-in template, go-enum also rejects:
//   - enum constants that collide with generated package-level declarations
//     (such as <Enum>Iter or <Enum>Len),
//   - emitted <Enum>Iter, _<Enum>IterValues, or <Enum>Len declarations that
//     collide with top-level declarations (including explicit import aliases)
//     in the same input file, and
//   - emitted <Enum>Iter or <Enum>Len functions in *_test.go output files
//     whose names match Go's Test/Benchmark/Fuzz/Example discovery rules.
//
// # Check Mode
//
// Pass --check with the same generation flags to verify generated files are
// present and up to date without writing or overwriting any file. The
// comparison ignores the four optional build-metadata lines (Version, Revision,
// Build Date, Built By) in the leading generated header block so checks do not
// depend on the checker binary's build provenance. When a source file defines
// no enums but its sibling output file carries the go-enum generated header,
// --check reports it as obsolete without deleting it. go-enum exits non-zero
// and aggregates all unmatched --file globs, missing, out-of-date, obsolete,
// and generation/read errors, and fails on unmatched --template globs.
//
// Note that --forcelower and --forceupper are mutually exclusive and return an
// error if combined, as do --noparse and --mustparse.
package main
