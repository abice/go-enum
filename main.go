package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/abice/go-enum/generator"
	"github.com/labstack/gommon/color"
	"github.com/urfave/cli/v2"
)

const appHelpExamples = `
EXAMPLES:
   (Inside //go:generate, omit -f; go generate sets $GOFILE automatically.)

   # JSON + nullable SQL text:
   go-enum -f order.go --marshal --sql --sqlnullstr --names

   # String-backed enum with listing and pointer helpers:
   go-enum -f state.go --marshal --names --values --ptr

   # Case-insensitive parsing with CLI flag support:
   go-enum -f level.go --marshal --nocase --flag --names --values

   # Verify generated files are up to date without overwriting:
   go-enum -f order.go --marshal --sql --sqlnullstr --names --check
`

var (
	versionOnce sync.Once
	version     string
	commit      string
	date        string
	builtBy     string
)

type rootT struct {
	FileNames         cli.StringSlice
	NoPrefix          bool
	NoIota            bool
	Lowercase         bool
	NoCase            bool
	Marshal           bool
	SQL               bool
	SQLInt            bool
	Flag              bool
	JsonPkg           string
	Prefix            string
	Names             bool
	Values            bool
	Len               bool
	LeaveSnakeCase    bool
	SQLNullStr        bool
	SQLNullInt        bool
	Ptr               bool
	TemplateFileNames cli.StringSlice
	Aliases           cli.StringSlice
	Initialisms       cli.StringSlice
	BuildTags         cli.StringSlice
	MustParse         bool
	ForceLower        bool
	ForceUpper        bool
	NoComments        bool
	NoParse           bool
	NoIter            bool
	OutputSuffix      string
	Check             bool
}

func initializeVersion() {
	versionOnce.Do(func() {
		if version != "" {
			return
		}
		buildInfo, ok := debug.ReadBuildInfo()
		if !ok {
			return
		}
		builtBy = "go install"
		version = buildInfo.Main.Version
		for _, setting := range buildInfo.Settings {
			switch setting.Key {
			case "vcs.revision":
				commit = setting.Value
			case "vcs.time":
				date = setting.Value
			case "vcs.modified":
				if setting.Value == "true" {
					commit += "-modified"
				}
			}
		}
	})
}

func main() {
	var argv rootT

	initializeVersion()

	clr := color.New()
	out := func(format string, args ...any) {
		_, _ = fmt.Fprintf(clr.Output(), format, args...)
	}

	app := newApp(&argv, out)

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

// newApp builds and configures the go-enum CLI application.
func newApp(argv *rootT, out func(string, ...any)) *cli.App {
	initializeVersion()

	if argv == nil {
		argv = &rootT{}
	}
	if out == nil {
		out = func(string, ...any) {}
	}

	return &cli.App{
		Name:                  "go-enum",
		Usage:                 "An enum generator for go",
		HideHelpCommand:       true,
		Version:               version,
		Suggest:               true,
		CustomAppHelpTemplate: cli.AppHelpTemplate + appHelpExamples,
		Flags: []cli.Flag{
			&cli.StringSliceFlag{
				Name:        "file",
				Aliases:     []string{"f"},
				EnvVars:     []string{"GOFILE"},
				Usage:       "The file(s) to generate enums.  Use more than one flag for more files.",
				Required:    true,
				Destination: &argv.FileNames,
			},
			&cli.BoolFlag{
				Name:        "noprefix",
				Usage:       "Prevents the constants generated from having the Enum as a prefix.",
				Destination: &argv.NoPrefix,
			},
			&cli.BoolFlag{
				Name:        "lower",
				Usage:       "Adds lowercase variants of the enum strings for lookup.",
				Destination: &argv.Lowercase,
			},
			&cli.BoolFlag{
				Name:        "nocase",
				Usage:       "Adds case insensitive parsing to the enumeration (forces lower flag).",
				Destination: &argv.NoCase,
			},
			&cli.BoolFlag{
				Name:        "marshal",
				Usage:       "Adds text (and inherently json) marshalling functions.",
				Destination: &argv.Marshal,
			},
			&cli.BoolFlag{
				Name:        "sql",
				Usage:       "Adds SQL database scan and value functions.",
				Destination: &argv.SQL,
			},
			&cli.BoolFlag{
				Name:        "sqlint",
				Usage:       "Tells the generator that a string typed enum should be stored in sql as an integer value.",
				Destination: &argv.SQLInt,
			},
			&cli.BoolFlag{
				Name:        "flag",
				Usage:       "Adds golang flag functions.",
				Destination: &argv.Flag,
			},
			&cli.StringFlag{
				Name:        "jsonpkg",
				Usage:       "Custom json package for imports instead encoding/json.",
				Destination: &argv.JsonPkg,
			},
			&cli.StringFlag{
				Name:        "prefix",
				Usage:       "Adds a prefix with a user one. If you would like to replace the prefix, then combine this option with --noprefix.",
				Destination: &argv.Prefix,
			},
			&cli.BoolFlag{
				Name:        "names",
				Usage:       "Generates a 'Names() []string' function, and adds the possible enum values in the error response during parsing",
				Destination: &argv.Names,
			},
			&cli.BoolFlag{
				Name:        "values",
				Usage:       "Generates a 'Values() []{{ENUM}}' function.",
				Destination: &argv.Values,
			},
			&cli.BoolFlag{
				Name:        "len",
				Usage:       "Generates a '{{ENUM}}Len() int' function returning the number of valid enum values.",
				Destination: &argv.Len,
			},
			&cli.BoolFlag{
				Name:        "nocamel",
				Usage:       "Removes the snake_case to CamelCase name changing",
				Destination: &argv.LeaveSnakeCase,
			},
			&cli.BoolFlag{
				Name:        "ptr",
				Usage:       "Adds a pointer method to get a pointer from const values",
				Destination: &argv.Ptr,
			},
			&cli.BoolFlag{
				Name:        "sqlnullint",
				Usage:       "Adds a Null{{ENUM}} type for marshalling a nullable int value to sql",
				Destination: &argv.SQLNullInt,
			},
			&cli.BoolFlag{
				Name:        "sqlnullstr",
				Usage:       "Adds a Null{{ENUM}} type for marshalling a nullable string value to sql.  If sqlnullint is specified too, it will be Null{{ENUM}}Str",
				Destination: &argv.SQLNullStr,
			},
			&cli.StringSliceFlag{
				Name:        "template",
				Aliases:     []string{"t"},
				Usage:       "Additional template file(s) to generate enums.  Use more than one flag for more files. Templates will be executed in alphabetical order.",
				Destination: &argv.TemplateFileNames,
			},
			&cli.StringSliceFlag{
				Name:        "alias",
				Aliases:     []string{"a"},
				Usage:       "Adds or replaces aliases for a non alphanumeric value that needs to be accounted for. [Format should be \"key:value,key2:value2\", or specify multiple entries, or both!]",
				Destination: &argv.Aliases,
			},
			&cli.StringSliceFlag{
				Name:        "initialism",
				Usage:       "Initialism(s) to keep fully uppercased in generated const names (e.g., HTTP,URL,ID). Repeatable.",
				Destination: &argv.Initialisms,
			},
			&cli.BoolFlag{
				Name:        "mustparse",
				Usage:       "Adds a Must version of the Parse that will panic on failure.",
				Destination: &argv.MustParse,
			},
			&cli.BoolFlag{
				Name:        "forcelower",
				Usage:       "Forces a camel cased comment to generate lowercased names (incompatible with --forceupper).",
				Destination: &argv.ForceLower,
			},
			&cli.BoolFlag{
				Name:        "forceupper",
				Usage:       "Forces a camel cased comment to generate uppercased names (incompatible with --forcelower).",
				Destination: &argv.ForceUpper,
			},
			&cli.BoolFlag{
				Name:        "nocomments",
				Usage:       "Removes auto generated comments.  If you add your own comments, these will still be created.",
				Destination: &argv.NoComments,
			},
			&cli.BoolFlag{
				Name:        "noparse",
				Usage:       "Prevents generating the Parse method, or generates it as unexported if other methods depend on it.",
				Destination: &argv.NoParse,
			},
			&cli.BoolFlag{
				Name:        "noiter",
				Usage:       "Prevents generating the '{{ENUM}}Iter() iter.Seq[{{ENUM}}]' function.",
				Destination: &argv.NoIter,
			},
			&cli.StringSliceFlag{
				Name:        "buildtag",
				Aliases:     []string{"b"},
				Usage:       "Adds build tags to a generated enum file.",
				Destination: &argv.BuildTags,
			},
			&cli.StringFlag{
				Name:        "output-suffix",
				Usage:       "Changes the default filename suffix of _enum to something else.  `.go` will be appended to the end of the string no matter what, so that `_test.go` cases can be accommodated ",
				Destination: &argv.OutputSuffix,
			},
			&cli.BoolFlag{
				Name:        "no-iota",
				Usage:       "Disables the use of iota in generated enums.",
				Destination: &argv.NoIota,
			},
			&cli.BoolFlag{
				Name:        "check",
				Usage:       "Verify generated files are up to date without overwriting; exits non-zero if any generated file is missing or stale.",
				Destination: &argv.Check,
			},
		},
		Action: func(ctx *cli.Context) error {
			if err := validateFlags(argv); err != nil {
				return err
			}

			aliases, err := generator.ParseAliases(argv.Aliases.Value())
			if err != nil {
				return err
			}
			initialisms, err := generator.ParseInitialisms(argv.Initialisms.Value())
			if err != nil {
				return err
			}
			templateFileNames, err := resolveTemplates(argv.TemplateFileNames.Value(), argv.Check)
			if err != nil {
				return err
			}

			var checkFailures []string
			var hasCheckError bool
			for _, fileOption := range argv.FileNames.Value() {

				// Build configuration structure
				jsonPkg := argv.JsonPkg
				if jsonPkg == "" {
					jsonPkg = "encoding/json"
				}

				config := generator.GeneratorConfig{
					NoPrefix:          argv.NoPrefix,
					NoIota:            argv.NoIota,
					LowercaseLookup:   argv.Lowercase || argv.NoCase,
					CaseInsensitive:   argv.NoCase,
					Marshal:           argv.Marshal,
					SQL:               argv.SQL,
					SQLInt:            argv.SQLInt,
					Flag:              argv.Flag,
					Names:             argv.Names,
					Values:            argv.Values,
					Len:               argv.Len,
					LeaveSnakeCase:    argv.LeaveSnakeCase,
					JSONPkg:           jsonPkg,
					Prefix:            argv.Prefix,
					SQLNullInt:        argv.SQLNullInt,
					SQLNullStr:        argv.SQLNullStr,
					Ptr:               argv.Ptr,
					MustParse:         argv.MustParse,
					ForceLower:        argv.ForceLower,
					ForceUpper:        argv.ForceUpper,
					NoComments:        argv.NoComments,
					NoParse:           argv.NoParse,
					NoIter:            argv.NoIter,
					Initialisms:       initialisms,
					BuildTags:         argv.BuildTags.Value(),
					ReplacementNames:  aliases,
					TemplateFileNames: templateFileNames,
				}

				// Create generator with configuration
				g := generator.NewGeneratorWithConfig(config)
				g.Version = version
				g.Revision = commit
				g.BuildDate = date
				g.BuiltBy = builtBy

				var filenames []string
				if fn, err := globFilenames(fileOption); err != nil {
					return err
				} else {
					filenames = fn
				}

				if argv.Check && len(filenames) == 0 {
					out("go-enum check failed (no match). pattern: %s\n", color.Cyan(fileOption))
					checkFailures = append(checkFailures, fmt.Sprintf("%s: no files matched pattern; check the path or glob passed to --file/-f", fileOption))
					hasCheckError = true
					continue
				}

				outputSuffix := `_enum`
				if argv.OutputSuffix != "" {
					outputSuffix = argv.OutputSuffix
				}

				for _, fileName := range filenames {
					originalName := fileName

					out("go-enum started. file: %s\n", color.Cyan(originalName))
					fileName, _ = filepath.Abs(fileName)
					outFilePath := outputFilePath(fileName, outputSuffix)

					// Parse the file given in arguments
					g.OutputFileName = outFilePath
					raw, err := g.GenerateFromFile(fileName)
					if err != nil {
						if argv.Check {
							out("go-enum check failed (error). file: %s\n", color.Cyan(originalName))
							checkFailures = append(checkFailures, fmt.Sprintf("%s: failed generating enums: %v", originalName, err))
							hasCheckError = true
							continue
						}
						return fmt.Errorf("failed generating enums\nInputFile=%s\nError=%s", color.Cyan(fileName), color.RedBg(err))
					}

					// Nothing was generated, ignore the output and don't create a file.
					if len(raw) < 1 {
						if argv.Check && outFilePath != fileName {
							failure, isErr := checkObsoleteGeneratedFile(outFilePath, originalName, out)
							if failure != "" {
								checkFailures = append(checkFailures, failure)
								if isErr {
									hasCheckError = true
								}
							}
							continue
						}
						out(color.Yellow("go-enum ignored. file: %s\n"), color.Cyan(originalName))
						continue
					}

					if argv.Check {
						failure, isErr := checkGeneratedFile(outFilePath, originalName, raw, out)
						if failure != "" {
							checkFailures = append(checkFailures, failure)
							if isErr {
								hasCheckError = true
							}
						}
						continue
					}

					mode := int(0o644)
					err = os.WriteFile(outFilePath, raw, os.FileMode(mode))
					if err != nil {
						return fmt.Errorf("failed writing to file %s: %s", color.Cyan(outFilePath), color.Red(err))
					}
					out("go-enum finished. file: %s\n", color.Cyan(originalName))
				}
			}

			if len(checkFailures) > 0 {
				if hasCheckError {
					return fmt.Errorf("go-enum --check failed:\n  - %s\nFix the errors or obsolete files above, then re-run go-enum without --check (or run `go generate ./...`) to update", strings.Join(checkFailures, "\n  - "))
				}
				return fmt.Errorf("generated enum files are out of date:\n  - %s\nRe-run go-enum without --check (or run `go generate ./...`) to update", strings.Join(checkFailures, "\n  - "))
			}

			return nil
		},
	}
}

func validateFlags(argv *rootT) error {
	if argv.NoParse && argv.MustParse {
		return fmt.Errorf("--noparse and --mustparse are incompatible: MustParse requires the Parse method to exist; remove --noparse to generate Parse/MustParse, or remove --mustparse to omit parsing")
	}
	if argv.ForceLower && argv.ForceUpper {
		return fmt.Errorf("--forcelower and --forceupper are incompatible: choose either --forcelower or --forceupper, not both")
	}
	return nil
}

func resolveTemplates(patterns []string, check bool) ([]string, error) {
	var templateFileNames []string
	for _, t := range patterns {
		fn, err := globFilenames(t)
		if err != nil {
			return nil, err
		}
		if check && len(fn) == 0 {
			return nil, fmt.Errorf("template pattern %q matched no files; check the pattern passed to --template/-t", t)
		}
		for _, f := range fn {
			info, err := os.Stat(f)
			if err != nil {
				return nil, fmt.Errorf("template file %q cannot be read; check the path passed to --template/-t: %w", f, err)
			}
			if info.IsDir() {
				return nil, fmt.Errorf("template path %q is a directory; pass a template file (or a glob matching template files) to --template/-t", f)
			}
		}
		templateFileNames = append(templateFileNames, fn...)
	}
	return templateFileNames, nil
}

func outputFilePath(fileName, outputSuffix string) string {
	outFilePath := fmt.Sprintf("%s%s.go", strings.TrimSuffix(fileName, filepath.Ext(fileName)), outputSuffix)
	if strings.HasSuffix(fileName, "_test.go") {
		outFilePath = strings.Replace(outFilePath, "_test"+outputSuffix+".go", outputSuffix+"_test.go", 1)
	}
	return outFilePath
}

const (
	generatedHeaderPrefix = "// Code generated by go-enum DO NOT EDIT."
	generatedHeaderMarker = generatedHeaderPrefix + "\n"
)

func hasGeneratedHeaderMarker(src []byte) bool {
	if !bytes.HasPrefix(src, []byte(generatedHeaderPrefix)) {
		return false
	}
	rest := src[len(generatedHeaderPrefix):]
	return len(rest) == 0 || rest[0] == '\n' || bytes.HasPrefix(rest, []byte("\r\n"))
}

// buildMetadataSlot returns the ordered enum.tmpl slot index (0..3) for a
// build-metadata comment line in the generated header, or -1 if line is not one.
func buildMetadataSlot(line []byte) int {
	switch {
	case bytes.HasPrefix(line, []byte("// Version:")):
		return 0
	case bytes.HasPrefix(line, []byte("// Revision:")):
		return 1
	case bytes.HasPrefix(line, []byte("// Build Date:")):
		return 2
	case bytes.HasPrefix(line, []byte("// Built By:")):
		return 3
	default:
		return -1
	}
}

// normalizeGeneratedHeader strips optional build-metadata comment lines
// (Version, Revision, Build Date, Built By) from the leading generated header
// block so --check compares generated code independent of build provenance.
func normalizeGeneratedHeader(src []byte) []byte {
	marker := []byte(generatedHeaderMarker)
	if !bytes.HasPrefix(src, marker) {
		return src
	}

	rest := src[len(marker):]
	lastSlot := -1
	var pendingBlanks []byte
	for len(rest) > 0 {
		lineEnd := bytes.IndexByte(rest, '\n')
		var line []byte
		if lineEnd >= 0 {
			line = rest[:lineEnd+1]
		} else {
			line = rest
		}

		trimmed := bytes.TrimSuffix(line, []byte("\n"))
		if len(trimmed) == 0 {
			pendingBlanks = append(pendingBlanks, line...)
			rest = rest[len(line):]
			continue
		}
		if slot := buildMetadataSlot(trimmed); slot > lastSlot {
			// In enum.tmpl, omitted metadata slots leave empty lines that
			// goimports collapses to a single blank line between non-adjacent
			// slots (and zero blank lines between adjacent slots). Only drop
			// blanks that match that exact placeholder layout.
			expectedBlanks := 0
			if slot > lastSlot+1 {
				expectedBlanks = 1
			}
			if len(pendingBlanks) != expectedBlanks {
				break
			}
			pendingBlanks = pendingBlanks[:0]
			lastSlot = slot
			rest = rest[len(line):]
			continue
		}
		break
	}

	out := make([]byte, 0, len(marker)+len(pendingBlanks)+len(rest))
	out = append(out, marker...)
	out = append(out, pendingBlanks...)
	out = append(out, rest...)
	return out
}

func checkObsoleteGeneratedFile(outFilePath, originalName string, out func(string, ...any)) (string, bool) {
	existing, err := os.ReadFile(outFilePath) //nolint:gosec // G304: outFilePath is derived from the user-specified --file input path
	if errors.Is(err, os.ErrNotExist) {
		out(color.Yellow("go-enum ignored. file: %s\n"), color.Cyan(originalName))
		return "", false
	}
	if err != nil {
		out("go-enum check failed (error). file: %s\n", color.Cyan(outFilePath))
		return fmt.Sprintf("%s: failed reading existing file: %v", outFilePath, err), true
	}
	if hasGeneratedHeaderMarker(existing) {
		out("go-enum check failed (obsolete). file: %s\n", color.Cyan(outFilePath))
		return fmt.Sprintf("%s: obsolete generated file (%s defines no enums; remove it)", outFilePath, originalName), true
	}
	out(color.Yellow("go-enum ignored. file: %s\n"), color.Cyan(originalName))
	return "", false
}

func checkGeneratedFile(outFilePath, originalName string, expected []byte, out func(string, ...any)) (string, bool) {
	existing, err := os.ReadFile(outFilePath) //nolint:gosec // G304: outFilePath is derived from the user-specified --file input path
	if errors.Is(err, os.ErrNotExist) {
		out("go-enum check failed (missing). file: %s\n", color.Cyan(outFilePath))
		return fmt.Sprintf("%s: missing (generated from %s)", outFilePath, originalName), false
	}
	if err != nil {
		out("go-enum check failed (error). file: %s\n", color.Cyan(outFilePath))
		return fmt.Sprintf("%s: failed reading file: %v", outFilePath, err), true
	}
	if !bytes.Equal(normalizeGeneratedHeader(existing), normalizeGeneratedHeader(expected)) {
		out("go-enum check failed (stale). file: %s\n", color.Cyan(outFilePath))
		return fmt.Sprintf("%s: out of date (generated from %s)", outFilePath, originalName), false
	}
	out("go-enum check passed. file: %s\n", color.Cyan(originalName))
	return "", false
}

// globFilenames gets a list of filenames matching the provided filename.
// In order to maintain existing capabilities, only glob when a * is in the path.
// Leave execution on par with old method in case there are bad patterns in use that somehow
// work without the Glob method.
func globFilenames(filename string) ([]string, error) {
	if strings.Contains(filename, "*") {
		matches, err := filepath.Glob(filename)
		if err != nil {
			return []string{}, fmt.Errorf("failed parsing glob filepath\nInputFile=%s\nError=%s", color.Cyan(filename), color.RedBg(err))
		}
		return matches, nil
	} else {
		return []string{filename}, nil
	}
}
