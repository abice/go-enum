# go-enum

[![Actions Status](https://github.com/abice/go-enum/actions/workflows/build_and_test.yml/badge.svg)](https://github.com/abice/go-enum/actions/workflows/build_and_test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/abice/go-enum)](https://goreportcard.com/report/github.com/abice/go-enum)
[![Coverage Status](https://coveralls.io/repos/github/abice/go-enum/badge.svg)](https://coveralls.io/github/abice/go-enum)
[![GoDoc](https://godoc.org/github.com/abice/go-enum?status.svg)](https://godoc.org/github.com/abice/go-enum)
[![Mentioned in Awesome Go](https://awesome.re/mentioned-badge.svg)](https://github.com/avelino/awesome-go)

An enum generator for Go that creates type-safe enumerations with useful methods from simple type declarations.

## Key Features

- 🎯 **Type-safe enums** - Generate const declarations with proper typing
- 🔄 **String conversion** - Automatic `String()` and `Parse()` methods
- 📦 **JSON marshaling** - Built-in JSON marshal/unmarshal support
- 🗄️ **SQL integration** - Database scan and value functions
- 🧪 **Custom templates** - Extend with your own code generation
- ✅ **Multiple types** - Support for `int`, `string`, and other base types
- 🏷️ **Flexible syntax** - Simple comment-based enum declarations

## Table of Contents

- [Key Features](#key-features)
- [Requirements](#requirements)
- [Quick Start](#quick-start)
- [How it works](#how-it-works)
- [String typed enums](#now-with-string-typed-enums)
- [Recent Features](#recent-features)
- [Goal](#goal)
- [Docker image](#docker-image)
- [Installation](#installation)
- [Adding it to your project](#adding-it-to-your-project)
- [Using with coding agents](#using-with-coding-agents)
- [Command options](#command-options)
- [Syntax](#syntax)
- [Examples](#example)
- [Works out of the box](#works-out-of-the-box)
- [Custom templates](#custom-templates)

## Requirements

- Go 1.26.0 or later

## Quick Start

1. Install `go-enum` as a project tool in `go.mod` (recommended; requires Go 1.26.0+):

   ```shell
   go get -tool github.com/abice/go-enum@latest
   ```

   Or install the binary globally (requires Go 1.26.0+):

   ```shell
   go install github.com/abice/go-enum@latest
   ```

2. Create a Go file with a `//go:generate` directive and an enum declaration:

   ```go
   //go:generate go tool go-enum --marshal

   package main

   // ENUM(red, green, blue)
   type Color int
   ```

   (`go generate` sets `$GOFILE` automatically, so `-f` is optional; use `//go:generate go-enum --marshal` if using a globally installed binary.)

3. Generate the enum:

   ```shell
   go generate ./...
   ```

   Or invoke the tool directly without `//go:generate`:

   ```shell
   go tool go-enum -f your_file.go --marshal
   ```

4. Use your generated enum:

   ```go
   color := ColorRed
   fmt.Println(color.String()) // prints "red"

   parsed, err := ParseColor("green")
   if err == nil {
       fmt.Println(parsed) // prints "green"
   }
   ```

## How it works

go-enum will take a commented type declaration like this:

```go
// ENUM(jpeg, jpg, png, tiff, gif)
type ImageType int
```

and generate a file with the iota definition along various optional niceties that you may need:

```go
const (
 // ImageTypeJpeg is a ImageType of type Jpeg.
 ImageTypeJpeg ImageType = iota
 // ImageTypeJpg is a ImageType of type Jpg.
 ImageTypeJpg
 // ImageTypePng is a ImageType of type Png.
 ImageTypePng
 // ImageTypeTiff is a ImageType of type Tiff.
 ImageTypeTiff
 // ImageTypeGif is a ImageType of type Gif.
 ImageTypeGif
)

// String implements the Stringer interface.
func (x ImageType) String() string

// ParseImageType attempts to convert a string to a ImageType.
func ParseImageType(name string) (ImageType, error)

// MarshalText implements the text marshaller method.
func (x ImageType) MarshalText() ([]byte, error)

// UnmarshalText implements the text unmarshaller method.
func (x *ImageType) UnmarshalText(text []byte) error
```

**Fear not the fact that the `MarshalText` and `UnmarshalText` are generated rather than JSON methods... they will still be utilized by the default JSON encoding methods.**

If you find that the options given are not adequate for your use case, there is an option to add a custom template (`-t` flag) to the processing engine so that your custom code can be created!

Enums whose enumerators share a value (including SQL integer mappings under `--sqlint`/`--sqlnullint`) or emit colliding serialized names are rejected, because the generated lookups require unique keys. If your template redefines the built-in `enum` or `enum_string` template, those lookup uniqueness checks are skipped for the enum types your template renders, since your template decides which lookups are generated.

An enumerator without an explicit value is rejected as well when the value that follows the previous one is larger than the largest value the enum's type can hold, instead of emitting a constant that overflows the type or wrapping around to the smallest value. That largest value is the one of the declared type for `int8`, `uint8`, `int16`, `uint16`, `int32`, `uint32`, `rune`, and `byte`. Every other type keeps the `int64`/`uint64` limit of the parsed values, which includes `int`, `uint`, and `uintptr`, whose width depends on the platform. A skipped enumerator (`_`) of a string enum is exempt, because it is left out of the SQL integer maps and needs no integer value; the values stay exhausted until an explicit integer resets them.

## Now with string typed enums

```go
// ENUM(pending, running, completed, failed)
type StrState string
```

```go
const (
 // StrStatePending is a StrState of type pending.
 StrStatePending StrState = "pending"
 // StrStateRunning is a StrState of type running.
 StrStateRunning StrState = "running"
 // StrStateCompleted is a StrState of type completed.
 StrStateCompleted StrState = "completed"
 // StrStateFailed is a StrState of type failed.
 StrStateFailed StrState = "failed"
)
```

If you would like to get integer values in sql, but strings elsewhere, you can assign an int value in the declaration
like always, and specify the `--sqlint` flag.  Those values will be then used to convey the int value to sql, while allowing you to use only strings elsewhere.
This might be helpful for things like swagger docs where you want the same type being used on the api layer, as you do in the
sql layer, and not have swagger assume that your enumerations are integers, but are in fact strings!

For a string enum, `--sqlint` or `--sqlnullint` selects integer storage even when
combined with `--sql` or `--sqlnullstr`. The `--sqlnullstr` wrapper still writes
text (use `Null<Enum>Str` when both nullable flags are set). `--sqlint` alone
does not add SQL methods to numeric enums.

For string enums stored as integers, `Scan` tries the enum name first for strings and byte slices, then a decimal integer.
It rejects non-finite values and numbers outside the `int64` range. It also rejects fractional floats so that
truncation cannot silently select a different name. For example, after regenerating a string enum with `--sqlint`,
scanning `1.5` returns `strconv.ErrRange` even if `1` is a valid ID.

Integer-backed numeric enums keep their existing behavior for compatibility. They truncate floats toward zero
before checking the range, so `-0.75` can still scan as `0`.
Both string and numeric enums return an error for unsupported input types, so nullable enums stay invalid.

```go
// swagger:enum StrState
// ENUM(pending, running, completed, failed)
type StrState string
```

## Recent Features

### Custom JSON Package Support (v0.7.0+)

You can now specify a custom JSON package for imports instead of the standard `encoding/json`:

```shell
go-enum --marshal --jsonpkg="github.com/goccy/go-json" -f your_file.go
```

### Disable iota (v0.9.0+)

For cases where you don't want to use `iota` in your generated enums:

```shell
go-enum --no-iota -f your_file.go
```

### Custom Output Suffix

Change the default `_enum.go` suffix to something else:

```shell
go-enum --output-suffix="_generated" -f your_file.go  # Creates your_file_generated.go
```

## Goal

The goal of go-enum is to create an easy to use enum generator that will take a decorated type declaration like `type EnumName int` and create the associated constant values and funcs that will make life a little easier for adding new values.
It's not perfect, but I think it's useful.

I took the output of the [Stringer](https://godoc.org/golang.org/x/tools/cmd/stringer) command as the `String()` method, and added a way to parse a string value.

## Docker image

You can use the Docker image directly for running the command if you do not wish to install anything locally:

```shell
docker run -w /app -v $(pwd):/app abice/go-enum:latest
```

## Installation

Building or installing `go-enum` from source requires Go 1.26.0 or later.

### Using `go get -tool` (recommended)

Install go-enum as a project tool with dependency tracking in `go.mod` (`go get -tool` was introduced in Go 1.24; this module requires Go 1.26.0 or later):

```shell
go get -tool github.com/abice/go-enum@latest
```

This will add a tool dependency to your `go.mod` file:

```mod
tool github.com/abice/go-enum
```

You can then run it via `//go:generate` (recommended) or directly:

```go
//go:generate go tool go-enum --marshal
```

```shell
go generate ./...

# Or invoke directly:
go tool go-enum -f your_file.go [options]
```

### Using `go install`

Install the latest version globally from source (requires Go 1.26.0 or later):

```shell
go install github.com/abice/go-enum@latest
```

### Using GitHub releases

You can download a pre-built binary from GitHub releases. (Thanks to [GoReleaser](https://github.com/goreleaser/goreleaser-action))

```shell
# Download the latest release for your platform
curl -fsSL "https://github.com/abice/go-enum/releases/download/v0.9.0/go-enum_$(uname -s)_$(uname -m)" -o go-enum
chmod +x go-enum

# Or use a specific version by replacing v0.9.0 with your desired version
# Example: curl -fsSL "https://github.com/abice/go-enum/releases/download/v0.8.0/go-enum_$(uname -s)_$(uname -m)" -o go-enum
```

### Using Docker

You can use the Docker image directly without installing anything locally:

```shell
# Use the latest version
docker run -w /app -v $(pwd):/app abice/go-enum:latest

# Or use a specific version
docker run -w /app -v $(pwd):/app abice/go-enum:v0.9.0
```

### Using Nixpkgs

You can get `go-enum` from `nixpkgs` (currently only available in the `nixos-unstable` branch).

```shell
# nix2 nix-shell
nix-shell -p go-enum

# nix3 nix shell
nix shell nixpkgs#go-enum

```

```nix
# NixOS config
environment.systemPackages = [ pkgs.go-enum ];
```

## Adding it to your project

### Using go generate

With a `go.mod` tool dependency (recommended; requires Go 1.26.0+):

1. Install the tool dependency: `go get -tool github.com/abice/go-enum@latest`
1. Add a go:generate line to your file: `//go:generate go tool go-enum --marshal`
1. Run go generate: `go generate ./...`
1. Enjoy your newly created Enumeration!

With a standalone `go-enum` binary:

1. Add a go:generate line to your file: `//go:generate go-enum --marshal`
1. Run go generate: `go generate ./...`
1. Enjoy your newly created Enumeration!

### Using Makefile

If you prefer makefile stuff, you can always do something like this:

With a `go.mod` tool dependency (recommended; requires Go 1.26.0+):

```Makefile
STANDARD_ENUMS = ./example/animal_enum.go \
 ./example/color_enum.go

NULLABLE_ENUMS = ./example/sql_enum.go

$(STANDARD_ENUMS): GO_ENUM_FLAGS=--nocase --marshal --names --ptr
$(NULLABLE_ENUMS): GO_ENUM_FLAGS=--nocase --marshal --names --sqlnullint --ptr

enums: $(STANDARD_ENUMS) $(NULLABLE_ENUMS)

# The generator statement for go enum files using go tool
%_enum.go: %.go Makefile
 go tool go-enum -f $*.go $(GO_ENUM_FLAGS)
```

With a standalone `go-enum` binary:

```Makefile
# The generator statement for go enum files using go-enum binary
%_enum.go: %.go $(GOENUM) Makefile
 $(GOENUM) -f $*.go $(GO_ENUM_FLAGS)
```

## Using with coding agents

Paste this snippet into your project's `AGENTS.md` or `CLAUDE.md` (see [`llms.txt`](./llms.txt) for a compact reference of flags, recipes, and generated method signatures):

```markdown
- Use `go-enum` for Go enums: add `//go:generate go tool go-enum ...` and an `// ENUM(...)` comment above a named integer or `string` type.
- If `go-enum` is not yet a tool dependency in `go.mod`, add it with `go get -tool github.com/abice/go-enum@latest`.
- Run `go generate ./...` after adding or modifying any `ENUM(...)` declaration or `//go:generate` flags.
- Never hand-edit generated `*_enum.go` files; update the source declaration and re-run `go generate ./...`.
- Use the generated API (`String()`, `IsValid()`, plus `Parse<Enum>`/`ErrInvalid<Enum>` unless `--noparse` and other flag-enabled helpers) rather than writing manual switches or guessing names like `<Enum>FromString`.
```

## Command options

``` shell
go-enum --help

NAME:
   go-enum - An enum generator for go

USAGE:
   go-enum [global options]

VERSION:
   example

GLOBAL OPTIONS:
   --file value, -f value [ --file value, -f value ]          The file(s) to generate enums.  Use more than one flag for more files. [$GOFILE]
   --noprefix                                                 Prevents the constants generated from having the Enum as a prefix. (default: false)
   --lower                                                    Adds lowercase variants of the enum strings for lookup. (default: false)
   --nocase                                                   Adds case insensitive parsing to the enumeration (forces lower flag). (default: false)
   --marshal                                                  Adds text (and inherently json) marshalling functions. (default: false)
   --sql                                                      Adds SQL database scan and value functions. (default: false)
   --sqlint                                                   Tells the generator that a string typed enum should be stored in sql as an integer value. (default: false)
   --flag                                                     Adds flag.Value, flag.Getter, and spf13/pflag.Value functions. (default: false)
   --jsonpkg value                                            Custom json package for imports instead encoding/json.
   --prefix value                                             Adds a prefix with a user one. If you would like to replace the prefix, then combine this option with --noprefix.
   --names                                                    Generates a 'Names() []string' function, and adds the possible enum values in the error response during parsing (default: false)
   --values                                                   Generates a 'Values() []{{ENUM}}' function. (default: false)
   --nocamel                                                  Removes the snake_case to CamelCase name changing (default: false)
   --ptr                                                      Adds a pointer method to get a pointer from const values (default: false)
   --sqlnullint                                               Adds a Null{{ENUM}} type for marshalling a nullable int value to sql (default: false)
   --sqlnullstr                                               Adds a Null{{ENUM}} type for marshalling a nullable string value to sql.  If sqlnullint is specified too, it will be Null{{ENUM}}Str (default: false)
   --template value, -t value [ --template value, -t value ]  Additional template file(s) to generate enums.  Use more than one flag for more files. Templates will be executed in alphabetical order.
   --alias value, -a value [ --alias value, -a value ]        Adds or replaces aliases for a non alphanumeric value that needs to be accounted for. [Format should be "key:value,key2:value2", or specify multiple entries, or both!]
   --initialism value [ --initialism value ]                  Initialism(s) to keep fully uppercased in generated const names (e.g., HTTP,URL,ID). Repeatable.
   --mustparse                                                Adds a Must version of the Parse that will panic on failure. (default: false)
   --forcelower                                               Forces a camel cased comment to generate lowercased names. (default: false)
   --forceupper                                               Forces a camel cased comment to generate uppercased names. (default: false)
   --nocomments                                               Removes auto generated comments.  If you add your own comments, these will still be created. (default: false)
   --noparse                                                  Prevents generating the Parse method, or generates it as unexported if other methods depend on it. (default: false)
   --buildtag value, -b value [ --buildtag value, -b value ]  Adds build tags to a generated enum file.
   --output-suffix .go                                        Changes the default filename suffix of _enum to something else.  .go will be appended to the end of the string no matter what, so that `_test.go` cases can be accommodated
   --no-iota                                                  Disables the use of iota in generated enums. (default: false)
   --help, -h                                                 show help
   --version, -v                                              print the version
```

### Initialism notes

- `--initialism` affects generated const identifiers only. It does not modify enum string values.
- CLI entries must be all uppercase ASCII letters; comma-separated entries and repeated flags are supported, and duplicates and empty entries are ignored.
- Programmatic callers (`WithInitialisms` or `GeneratorConfig.Initialisms`) are evaluated during generation: whitespace is trimmed, empty entries are ignored, ASCII-letter entries are normalized to uppercase, and entries containing non-ASCII-letter characters fail generation.
- When initialisms are enabled, built-in templates reject constant identifier collisions within the same input file before writing output (including duplicate constants within or across enums, collisions with package-level declarations in that input file, and collisions with generated package-level declarations such as `Parse<Enum>`). Collisions across separate input files in the same package are not checked.
- `--forcelower` and `--forceupper` control enum string values; they are separate from `--initialism`.
- Initialism rewriting runs after `--alias` replacements and after `snake_case` to `CamelCase` conversion.
- With `--nocamel`, `snake_case` to `CamelCase` conversion is skipped, so lowercase underscore-separated segments after the first remain lowercase and are not rewritten (title-cased segments, such as the first segment of an enum value or already title-cased segments, are still matched).
- Rewriting runs on the full identifier (including prefix/type-derived segments), not only on the enum value segment.

Example:

```go
// ENUM(created)
type UserId int
```

With `--initialism ID`, the const becomes `UserIDCreated` (the `Id` in the type-derived prefix is rewritten too).

### Syntax

The parser looks for comments on your type defs and parse the enum declarations from it.
The parser will look for `ENUM(` and continue to look for comma separated values until it finds a `)`.  You can put values on the same line, or on multiple lines.\
If you need to have a specific value jump in the enum, you can now specify that by adding `=numericValue` to the enum declaration.  Keep in mind, this resets the data for all following values.  So if you specify `50` in the middle of an enum, each value after that will be `51, 52, 53...`

[Examples can be found in the example folder](./example/)

#### Comments

You can use comments inside enum that start with `//`\
The comment must be at the end of the same line as the comment value, only then it will be added as a comment to the generated constant.

```go
// Commented is an enumeration of commented values
/*
ENUM(
value1 // Commented value 1
value2
value3 // Commented value 3
)
*/
type Commented int
```

The generated comments in code will look something like:

```go
...
const (
    // CommentedValue1 is a Commented of type Value1
    // Commented value 1
    CommentedValue1 Commented = iota
    // CommentedValue2 is a Commented of type Value2
    CommentedValue2
    // CommentedValue3 is a Commented of type Value3
    // Commented value 3
    CommentedValue3
)
...
```

#### Example

There are a few examples in the `example` [directory](./example/).
I've included one here for easy access, but can't guarantee it's up to date.

``` go
// Color is an enumeration of colors that are allowed.
/* ENUM(
Black, White, Red
Green = 33 // Green starts with 33
*/
// Blue
// grey=
// yellow
// blue-green
// red-orange
// yellow_green
// red-orange-blue
// )
type Color int32
```

The generated code will look something like:

``` go
// Code generated by go-enum DO NOT EDIT.
// Version: example
// Revision: example
// Build Date: example
// Built By: example

package example

import (
 "fmt"
 "strings"
)

const (
 // ColorBlack is a Color of type Black.
 ColorBlack Color = iota
 // ColorWhite is a Color of type White.
 ColorWhite
 // ColorRed is a Color of type Red.
 ColorRed
 // ColorGreen is a Color of type Green.
 // Green starts with 33
 ColorGreen Color = iota + 30
 // ColorBlue is a Color of type Blue.
 ColorBlue
 // ColorGrey is a Color of type Grey.
 ColorGrey
 // ColorYellow is a Color of type Yellow.
 ColorYellow
 // ColorBlueGreen is a Color of type Blue-Green.
 ColorBlueGreen
 // ColorRedOrange is a Color of type Red-Orange.
 ColorRedOrange
 // ColorYellowGreen is a Color of type Yellow_green.
 ColorYellowGreen
 // ColorRedOrangeBlue is a Color of type Red-Orange-Blue.
 ColorRedOrangeBlue
)

const _ColorName = "BlackWhiteRedGreenBluegreyyellowblue-greenred-orangeyellow_greenred-orange-blue"

var _ColorMap = map[Color]string{
 ColorBlack:         _ColorName[0:5],
 ColorWhite:         _ColorName[5:10],
 ColorRed:           _ColorName[10:13],
 ColorGreen:         _ColorName[13:18],
 ColorBlue:          _ColorName[18:22],
 ColorGrey:          _ColorName[22:26],
 ColorYellow:        _ColorName[26:32],
 ColorBlueGreen:     _ColorName[32:42],
 ColorRedOrange:     _ColorName[42:52],
 ColorYellowGreen:   _ColorName[52:64],
 ColorRedOrangeBlue: _ColorName[64:79],
}

// String implements the Stringer interface.
func (x Color) String() string {
 if str, ok := _ColorMap[x]; ok {
  return str
 }
 return fmt.Sprintf("Color(%d)", x)
}

var _ColorValue = map[string]Color{
 _ColorName[0:5]:                    ColorBlack,
 strings.ToLower(_ColorName[0:5]):   ColorBlack,
 _ColorName[5:10]:                   ColorWhite,
 strings.ToLower(_ColorName[5:10]):  ColorWhite,
 _ColorName[10:13]:                  ColorRed,
 strings.ToLower(_ColorName[10:13]): ColorRed,
 _ColorName[13:18]:                  ColorGreen,
 strings.ToLower(_ColorName[13:18]): ColorGreen,
 _ColorName[18:22]:                  ColorBlue,
 strings.ToLower(_ColorName[18:22]): ColorBlue,
 _ColorName[22:26]:                  ColorGrey,
 strings.ToLower(_ColorName[22:26]): ColorGrey,
 _ColorName[26:32]:                  ColorYellow,
 strings.ToLower(_ColorName[26:32]): ColorYellow,
 _ColorName[32:42]:                  ColorBlueGreen,
 strings.ToLower(_ColorName[32:42]): ColorBlueGreen,
 _ColorName[42:52]:                  ColorRedOrange,
 strings.ToLower(_ColorName[42:52]): ColorRedOrange,
 _ColorName[52:64]:                  ColorYellowGreen,
 strings.ToLower(_ColorName[52:64]): ColorYellowGreen,
 _ColorName[64:79]:                  ColorRedOrangeBlue,
 strings.ToLower(_ColorName[64:79]): ColorRedOrangeBlue,
}

// ParseColor attempts to convert a string to a Color
func ParseColor(name string) (Color, error) {
 if x, ok := _ColorValue[name]; ok {
  return x, nil
 }
 return Color(0), fmt.Errorf("%s is not a valid Color", name)
}

func (x Color) Ptr() *Color {
 return &x
}

// MarshalText implements the text marshaller method
func (x Color) MarshalText() ([]byte, error) {
 return []byte(x.String()), nil
}

// UnmarshalText implements the text unmarshaller method
func (x *Color) UnmarshalText(text []byte) error {
 name := string(text)
 tmp, err := ParseColor(name)
 if err != nil {
  return err
 }
 *x = tmp
 return nil
}
```

## Works out of the box

Generated enums implement Go standard-library interfaces so most serialization, database, CLI, and validation libraries work without third-party imports in generated code:

| Ecosystem / Library | Flag(s) | Generated interface / method |
| --- | --- | --- |
| `encoding/json`, `yaml.v3`, `BurntSushi/toml` | `--marshal` | `encoding.TextMarshaler`, `encoding.TextUnmarshaler`, `encoding.TextAppender` |
| `database/sql`, `sqlx`, `pgx`, `gorm`, `ent` | `--sql` (or `--sqlint`, `--sqlnullstr`, `--sqlnullint`) | `sql.Scanner`, `driver.Valuer` (`pgx` also supports `--marshal`; `ent` string enums also work directly with `GoType`) |
| `flag`, `spf13/pflag`, `spf13/cobra` | `--flag` | `flag.Value`, `flag.Getter`, and `pflag.Value` (`Set`, `Get`, `String`, `Type() string`) with zero extra imports |
| `alecthomas/kong` | `--marshal` | `encoding.TextUnmarshaler` |
| `urfave/cli` | `--flag` (v2) / `--marshal` (v3) | `flag.Value` via `cli.GenericFlag` (v2), or `encoding.TextUnmarshaler` (v3) |
| `go-playground/validator` | *(none)* | Always-generated `IsValid() bool` (register a one-line custom validator checking `interface{ IsValid() bool }`) |

For libraries that require package-specific interfaces or schema structs (such as MongoDB BSON or OpenAPI schema providers), see the copy-paste [`--template` recipes](#custom-templates) below.

## Custom templates

Pass one or more template files with `--template` / `-t` (see [`example/user_template.tmpl`](./example/user_template.tmpl)). Templates use Go's `text/template` syntax with the [Sprig text functions](https://masterminds.github.io/sprig/), plus `go-enum`'s built-in helpers—notably `quote`, which overrides Sprig's variadic `quote` with `strconv.Quote` for single strings. Use `quote` or `printf "%q"` when emitting Go string literals so quotes, backticks, and newlines are safely escaped.

Additional custom templates are executed once per enum in alphabetical order of template name (after the built-in enum template). If a custom template overrides the built-in `header` template, it executes once per file instead and receives only the header context keys: `package`, `version`, `revision`, `buildDate`, `builtBy`, `buildTags`, and `jsonpkg`. `go-enum` formats output with `goimports`, which automatically adds needed standard-library imports and removes unused imports; to reference a third-party package in a custom template, declare its import in a `header` override.

Each per-enum execution receives the following context keys:

#### Enum metadata

- `enum` (`*generator.Enum`): Discovered enum metadata with exported fields `Name`, `Prefix`, `Type`, `Values` (`[]generator.EnumValue` with `RawName`, `Name`, `PrefixedName`, `ValueStr`, `ValueInt`, `Comment`), and `Comment`.
  - On `EnumValue`, `PrefixedName` is the generated constant identifier; for `string` enums, `ValueStr` is the string constant value; for numeric enums, `RawName` is the enumerator name before `--forcelower`/`--forceupper` (while `ValueStr` holds any explicit `=N` value text).
- `name` (`string`): Enum type name.

#### Generator option booleans

These reflect the configured `GeneratorConfig` options (and corresponding CLI flags):

- `lowercase` (reflects `GeneratorConfig.LowercaseLookup`, which the CLI enables when either `--lower` or `--nocase` is passed; templates should not treat it as the raw `--lower` flag alone)
- `nocase`
- `nocomments`
- `noIota`
- `marshal`
- `sql`
- `sqlint`
- `sqlnullint`
- `sqlnullstr`
- `flag`
- `names`
- `ptr`
- `values`
- `mustparse`
- `forcelower`
- `forceupper`
- `noparse`

#### Per-enum computed values

- `anySQLEnabled` (`bool`): `true` when SQL methods are generated **for the current enum** (equivalent to `sqlEnabled`). For numeric enums, this is `true` only when `--sql`, `--sqlnullstr`, or `--sqlnullint` is enabled; `--sqlint` applies only to `string` enums (so `anySQLEnabled` is `false` for numeric enums when only `--sqlint` is set, while the raw `sqlint` key still reflects the CLI flag).
- `sqlEnabled` (`bool`): `true` when `Scan` and `Value` methods are generated for the current enum (same value as `anySQLEnabled`: `--sql`, `--sqlnullstr`, or `--sqlnullint` for any enum, plus `--sqlint` for `string` enums).
- `sqlScanInt` (`bool`): `true` when `Scan` accepts integer values parsed from strings/IDs for the current enum (`--sqlnullint` for any enum, or `--sqlint` for `string` enums).
- `sqlValueAsInt` (`bool`): `true` when `Value()` writes an integer rather than a string for the current enum. For `string` enums, this is `true` whenever `sqlScanInt` is `true` (`--sqlint` or `--sqlnullint` takes precedence over `--sql`/`--sqlnullstr`). For numeric enums, this is `true` only when `--sqlnullint` is enabled without `--sql` or `--sqlnullstr`.
- `sqlNullEnabled` (`bool`): `true` when `Null<Enum>` is generated (`--sqlnullint` or `--sqlnullstr`).
- `sqlNullValueAsInt` (`bool`): `true` when `Null<Enum>.Value()` writes an integer (`--sqlnullint`).
- `sqlNullStrEnabled` (`bool`): `true` when the secondary text-writing wrapper `Null<Enum>Str` is generated (`--sqlnullint` and `--sqlnullstr` both enabled).
- `generateParse` (`bool`): `true` when a parse function is generated for the current enum (omitted when `--noparse` is set and none of `--mustparse`, `--marshal`, `--flag`, or an applicable SQL option via `anySQLEnabled` requires it).
- `parseIsPublic` (`bool`): `true` when the parse function is exported (`!noparse`).
- `parseName` (`string`): `"Parse"` when exported, or `"parse"` when unexported (`--noparse` combined with a parse-dependent feature).
- `generateError` (`bool`): `true` when `ErrInvalid<Enum>` is generated for the current enum (matches `generateParse`).

### Example: a Huma schema for string enums

The following template implements [Huma](https://github.com/danielgtaylor/huma)'s `SchemaProvider` interface (`Schema(_ huma.Registry) *huma.Schema`) for string enums. It overrides `header` to declare the external import while preserving the generated-file header, `--buildtag`, and `--jsonpkg` support (omitting only the optional build-version comments, which can be copied from [`generator/enum.tmpl`](./generator/enum.tmpl) if desired), and requires `--values` to obtain the allowed values. `goimports` strips unused imports (such as `json` when nullable JSON marshaling isn't enabled, or `huma` on files with no string enums).

Save this as `huma.tmpl`:

```gotemplate
{{- define "header"}}
// Code generated by go-enum DO NOT EDIT.
{{- if .buildTags}}

//go:build ({{join ") && (" .buildTags}})
{{- end}}

package {{.package}}

import (
	json "{{.jsonpkg}}"

	"github.com/danielgtaylor/huma/v2"
)
{{end -}}

{{if eq .enum.Type "string"}}
// Schema returns the Huma schema for {{.enum.Name}}.
func (s {{.enum.Name}}) Schema(_ huma.Registry) *huma.Schema {
	values := {{.enum.Name}}Values()
	enumValues := make([]any, len(values))
	for i, value := range values {
		enumValues[i] = string(value)
	}
	return &huma.Schema{
		Type: "string",
		Enum: enumValues,
		{{- if .enum.Comment}}
		Description: {{printf "%q" .enum.Comment}},
		{{- else}}
		Description: {{printf "%q" .enum.Name}},
		{{- end}}
	}
}
{{end}}
```

For example, given `status.go`:

```go
package enums

// Status describes the state of a request.
// ENUM(pending, completed, failed)
type Status string
```

Install Huma in your module and generate the enum with the template:

```shell
go get github.com/danielgtaylor/huma/v2
go tool go-enum -f status.go --values --template huma.tmpl
```

`StatusPending.Schema(...)` then returns a string schema listing the three enum values and uses the enum doc comment as `Description` (falling back to the type name when no comment is present). To support numeric enums as well, pass `--names` and iterate `{{.enum.Name}}Names()` instead of gating on `eq .enum.Type "string"`.

### Example: MongoDB BSON (`mongo-driver` v2)

The following template implements [`go.mongodb.org/mongo-driver/v2/bson`](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2/bson)'s `ValueMarshaler` and `ValueUnmarshaler` interfaces so both numeric and string enums serialize as BSON strings and validate on decode:

Save this as `bson.tmpl`:

```gotemplate
{{- define "header"}}
// Code generated by go-enum DO NOT EDIT.
{{- if .buildTags}}

//go:build ({{join ") && (" .buildTags}})
{{- end}}

package {{.package}}

import (
	json "{{.jsonpkg}}"

	"go.mongodb.org/mongo-driver/v2/bson"
)
{{end -}}

// MarshalBSONValue implements bson.ValueMarshaler.
func (x {{.enum.Name}}) MarshalBSONValue() (byte, []byte, error) {
	t, data, err := bson.MarshalValue(x.String())
	return byte(t), data, err
}
{{if .generateParse}}
// UnmarshalBSONValue implements bson.ValueUnmarshaler.
func (x *{{.enum.Name}}) UnmarshalBSONValue(typ byte, data []byte) error {
	var s string
	if err := bson.UnmarshalValue(bson.Type(typ), data, &s); err != nil {
		return err
	}
	v, err := {{.parseName}}{{.enum.Name}}(s)
	if err != nil {
		return err
	}
	*x = v
	return nil
}
{{end}}
```

Generate with:

```shell
go tool go-enum -f status.go --template bson.tmpl
```

### Example: OpenAPI schema (`kin-openapi`)

The following template builds an [`openapi3.Schema`](https://pkg.go.dev/github.com/getkin/kin-openapi/openapi3) listing all allowed string values for both numeric and string enums (requires `--names`):

Save this as `kin_openapi.tmpl`:

```gotemplate
{{- define "header"}}
// Code generated by go-enum DO NOT EDIT.
{{- if .buildTags}}

//go:build ({{join ") && (" .buildTags}})
{{- end}}

package {{.package}}

import (
	json "{{.jsonpkg}}"

	"github.com/getkin/kin-openapi/openapi3"
)
{{end -}}

// OpenAPISchema returns the OpenAPI 3 schema for {{.enum.Name}}.
func ({{.enum.Name}}) OpenAPISchema() *openapi3.Schema {
	names := {{.enum.Name}}Names()
	enumValues := make([]any, len(names))
	for i, name := range names {
		enumValues[i] = name
	}
	schema := openapi3.NewStringSchema().WithEnum(enumValues...)
	{{- if .enum.Comment}}
	schema.Description = {{printf "%q" .enum.Comment}}
	{{- else}}
	schema.Description = {{printf "%q" .enum.Name}}
	{{- end}}
	return schema
}
```

Generate with:

```shell
go tool go-enum -f status.go --names --template kin_openapi.tmpl
```
