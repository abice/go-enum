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
// # Configuration File
//
// An optional .go-enum.yaml (or .go-enum.yml) config file is auto-discovered by
// walking upward from each input file up to the first go.mod or .git boundary.
// Use --config <path> to specify an explicit file or --no-config to disable
// discovery. Options are resolved with strict layered precedence:
// CLI flag > per-enum override (enums) > per-path override (paths) > config defaults > built-in defaults.
package main
