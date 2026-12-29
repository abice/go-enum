package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/abice/go-enum/generator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

func newTestApp(argv *rootT, out func(string, ...any)) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := newApp(argv, out)
	app.Writer = &stdout
	app.ErrWriter = &stderr
	app.ExitErrHandler = func(*cli.Context, error) {}
	return app, &stdout, &stderr
}

func unsetEnvForTest(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	require.NoError(t, os.Unsetenv(key))
}

func TestGlobFilenames(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected []string
		setup    func() (string, func()) // setup function returns temp dir and cleanup
		wantErr  bool
	}{
		{
			name:     "simple filename without glob",
			filename: "test.go",
			expected: []string{"test.go"},
			wantErr:  false,
		},
		{
			name: "filename with glob pattern - single match",
			setup: func() (string, func()) {
				tmpDir, err := os.MkdirTemp("", "go-enum-test")
				if err != nil {
					t.Fatal(err)
				}

				// Create test files
				testFile := filepath.Join(tmpDir, "test.go")
				err = os.WriteFile(testFile, []byte("package main"), 0o644)
				if err != nil {
					t.Fatal(err)
				}

				oldDir, _ := os.Getwd()
				os.Chdir(tmpDir)

				return tmpDir, func() {
					os.Chdir(oldDir)
					os.RemoveAll(tmpDir)
				}
			},
			filename: "*.go",
			expected: []string{"test.go"},
			wantErr:  false,
		},
		{
			name: "filename with glob pattern - multiple matches",
			setup: func() (string, func()) {
				tmpDir, err := os.MkdirTemp("", "go-enum-test")
				if err != nil {
					t.Fatal(err)
				}

				// Create test files
				files := []string{"test1.go", "test2.go", "other.go"}
				for _, file := range files {
					testFile := filepath.Join(tmpDir, file)
					err = os.WriteFile(testFile, []byte("package main"), 0o644)
					if err != nil {
						t.Fatal(err)
					}
				}

				oldDir, _ := os.Getwd()
				os.Chdir(tmpDir)

				return tmpDir, func() {
					os.Chdir(oldDir)
					os.RemoveAll(tmpDir)
				}
			},
			filename: "test*.go",
			expected: []string{"test1.go", "test2.go"},
			wantErr:  false,
		},
		{
			name: "filename with glob pattern - no matches",
			setup: func() (string, func()) {
				tmpDir, err := os.MkdirTemp("", "go-enum-test")
				if err != nil {
					t.Fatal(err)
				}

				oldDir, _ := os.Getwd()
				os.Chdir(tmpDir)

				return tmpDir, func() {
					os.Chdir(oldDir)
					os.RemoveAll(tmpDir)
				}
			},
			filename: "nonexistent*.go",
			expected: []string{},
			wantErr:  false,
		},
		{
			name: "pattern that might not match",
			setup: func() (string, func()) {
				tmpDir, err := os.MkdirTemp("", "go-enum-test")
				if err != nil {
					t.Fatal(err)
				}

				oldDir, _ := os.Getwd()
				os.Chdir(tmpDir)

				return tmpDir, func() {
					os.Chdir(oldDir)
					os.RemoveAll(tmpDir)
				}
			},
			filename: "[",           // Test behavior with square bracket
			expected: []string{"["}, // If not treated as glob, returns as-is
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cleanup func()
			if tt.setup != nil {
				_, cleanup = tt.setup()
				defer cleanup()
			}

			result, err := globFilenames(tt.filename)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.ElementsMatch(t, tt.expected, result)
		})
	}
}

func TestRootTStruct(t *testing.T) {
	// Test that rootT struct has all expected fields
	var argv rootT

	// Test default values
	assert.Empty(t, argv.FileNames.Value())
	assert.False(t, argv.NoPrefix)
	assert.False(t, argv.NoIota)
	assert.False(t, argv.Lowercase)
	assert.False(t, argv.NoCase)
	assert.False(t, argv.Marshal)
	assert.False(t, argv.SQL)
	assert.False(t, argv.SQLInt)
	assert.False(t, argv.Flag)
	assert.Empty(t, argv.JsonPkg)
	assert.Empty(t, argv.Prefix)
	assert.False(t, argv.Names)
	assert.False(t, argv.Values)
	assert.False(t, argv.Len)
	assert.False(t, argv.LeaveSnakeCase)
	assert.False(t, argv.SQLNullStr)
	assert.False(t, argv.SQLNullInt)
	assert.False(t, argv.Ptr)
	assert.Empty(t, argv.TemplateFileNames.Value())
	assert.Empty(t, argv.Aliases.Value())
	assert.Empty(t, argv.Initialisms.Value())
	assert.Empty(t, argv.BuildTags.Value())
	assert.False(t, argv.MustParse)
	assert.False(t, argv.ForceLower)
	assert.False(t, argv.ForceUpper)
	assert.False(t, argv.NoComments)
	assert.False(t, argv.NoParse)
	assert.False(t, argv.NoIter)
	assert.Empty(t, argv.OutputSuffix)
	assert.False(t, argv.Check)
}

func TestCliApp(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantErr     bool
		errContains string
		outContains []string
	}{
		{
			name:        "missing required file flag",
			args:        []string{"go-enum"},
			wantErr:     true,
			errContains: `Required flag "file" not set`,
			outContains: []string{"go-enum"},
		},
		{
			name:    "help flag",
			args:    []string{"go-enum", "--help"},
			wantErr: false,
			outContains: []string{
				"go-enum",
				"--len",
				"--noparse",
				"--noiter",
				"--no-iota",
				"--initialism",
				"--check",
				"EXAMPLES:",
				"--marshal --sql --sqlnullstr --names",
				"--nocase",
				"$GOFILE",
			},
		},
		{
			name:        "version flag",
			args:        []string{"go-enum", "--version"},
			wantErr:     false,
			outContains: []string{"go-enum version"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetEnvForTest(t, "GOFILE")

			var argv rootT
			app, stdout, _ := newTestApp(&argv, nil)

			err := app.Run(tt.args)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				require.NoError(t, err)
			}

			for _, substr := range tt.outContains {
				assert.Contains(t, stdout.String(), substr)
			}
		})
	}
}

func TestCliFlagsConfiguration(t *testing.T) {
	enumSource := `package main
// Color is an enum for colors
// ENUM(Red, Blue)
type Color int
`

	t.Run("all compatible boolean flags set", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte(enumSource), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		args := []string{
			"go-enum",
			"--file", "test.go",
			"--noprefix",
			"--no-iota",
			"--lower",
			"--nocase",
			"--marshal",
			"--sql",
			"--sqlint",
			"--flag",
			"--names",
			"--values",
			"--nocamel",
			"--ptr",
			"--sqlnullint",
			"--sqlnullstr",
			"--mustparse",
			"--forcelower",
			"--nocomments",
		}

		require.NoError(t, app.Run(args))

		assert.Equal(t, []string{"test.go"}, argv.FileNames.Value())
		assert.True(t, argv.NoPrefix)
		assert.True(t, argv.NoIota)
		assert.True(t, argv.Lowercase)
		assert.True(t, argv.NoCase)
		assert.True(t, argv.Marshal)
		assert.True(t, argv.SQL)
		assert.True(t, argv.SQLInt)
		assert.True(t, argv.Flag)
		assert.True(t, argv.Names)
		assert.True(t, argv.Values)
		assert.True(t, argv.LeaveSnakeCase)
		assert.True(t, argv.Ptr)
		assert.True(t, argv.SQLNullInt)
		assert.True(t, argv.SQLNullStr)
		assert.True(t, argv.MustParse)
		assert.True(t, argv.ForceLower)
		assert.False(t, argv.ForceUpper)
		assert.True(t, argv.NoComments)
		assert.False(t, argv.NoParse)

		generated, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
		require.NoError(t, err)
		generatedStr := string(generated)
		assert.NotContains(t, generatedStr, "iota")
		assert.Regexp(t, `Red\s+Color = 0`, generatedStr)
		assert.Contains(t, generatedStr, "Blue Color = 1")
		assert.Contains(t, generatedStr, "MustParseColor")
	})

	t.Run("forceupper flag set", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte(enumSource), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		args := []string{
			"go-enum",
			"--file", "test.go",
			"--forceupper",
		}

		require.NoError(t, app.Run(args))

		assert.True(t, argv.ForceUpper)
		assert.False(t, argv.ForceLower)

		generated, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
		require.NoError(t, err)
		generatedStr := string(generated)
		assert.Contains(t, generatedStr, `"REDBLUE"`)
	})

	t.Run("noparse and no-iota flags set", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte(enumSource), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		args := []string{
			"go-enum",
			"--file", "test.go",
			"--noparse",
			"--no-iota",
		}

		require.NoError(t, app.Run(args))

		assert.True(t, argv.NoParse)
		assert.True(t, argv.NoIota)
		assert.False(t, argv.MustParse)

		generated, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
		require.NoError(t, err)
		generatedStr := string(generated)
		assert.NotContains(t, generatedStr, "iota")
		assert.Contains(t, generatedStr, "ColorRed Color = 0")
		assert.Contains(t, generatedStr, "ColorBlue Color = 1")
		assert.NotContains(t, generatedStr, "ParseColor")
		assert.NotContains(t, generatedStr, "parseColor")
	})

	t.Run("string and slice flags set", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte(enumSource), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "template1.tmpl"), []byte("// template 1\n"), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "template2.tmpl"), []byte("// template 2\n"), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		args := []string{
			"go-enum",
			"--file", "test.go",
			"--jsonpkg", "github.com/custom/json",
			"--prefix", "MyPrefix",
			"--output-suffix", "_custom",
			"--template", "template1.tmpl",
			"--template", "template2.tmpl",
			"--alias", "key1:value1",
			"--alias", "key2:value2",
			"--initialism", "HTTP,URL",
			"--initialism", "ID",
			"--buildtag", "tag1",
			"--buildtag", "tag2",
		}

		require.NoError(t, app.Run(args))

		assert.Equal(t, []string{"test.go"}, argv.FileNames.Value())
		assert.Equal(t, "github.com/custom/json", argv.JsonPkg)
		assert.Equal(t, "MyPrefix", argv.Prefix)
		assert.Equal(t, "_custom", argv.OutputSuffix)
		assert.Equal(t, []string{"template1.tmpl", "template2.tmpl"}, argv.TemplateFileNames.Value())
		assert.Equal(t, []string{"key1:value1", "key2:value2"}, argv.Aliases.Value())
		assert.Equal(t, []string{"HTTP", "URL", "ID"}, argv.Initialisms.Value())
		assert.Equal(t, []string{"tag1", "tag2"}, argv.BuildTags.Value())

		generated, err := os.ReadFile(filepath.Join(tmpDir, "test_custom.go"))
		require.NoError(t, err)
		generatedStr := string(generated)
		assert.Contains(t, generatedStr, "//go:build tag1")
		assert.Contains(t, generatedStr, "//go:build tag2")
		assert.Contains(t, generatedStr, "MyPrefixColorRed")
		assert.Contains(t, generatedStr, "// template 1")
		assert.Contains(t, generatedStr, "// template 2")
	})
}

func TestGlobFilenamesErrorHandling(t *testing.T) {
	// Test that the function handles various patterns correctly
	// On some systems, certain patterns don't cause errors, so we'll test behavior
	result, err := globFilenames("[")

	// The pattern might not error on all systems, so just verify we get a valid result
	if err != nil {
		assert.Contains(t, err.Error(), "failed parsing glob filepath")
		assert.Contains(t, err.Error(), "InputFile=")
		assert.Contains(t, err.Error(), "Error=")
		assert.Nil(t, result)
	} else {
		// If no error, we should get a result
		assert.NotNil(t, result)
	}
}

func TestOutputFilenameGeneration(t *testing.T) {
	tests := []struct {
		name         string
		inputFile    string
		outputSuffix string
		expected     string
	}{
		{
			name:         "regular go file with default suffix",
			inputFile:    "/path/to/file.go",
			outputSuffix: "_enum",
			expected:     "/path/to/file_enum.go",
		},
		{
			name:         "test go file with default suffix",
			inputFile:    "/path/to/file_test.go",
			outputSuffix: "_enum",
			expected:     "/path/to/file_enum_test.go",
		},
		{
			name:         "regular go file with custom suffix",
			inputFile:    "/path/to/file.go",
			outputSuffix: "_custom",
			expected:     "/path/to/file_custom.go",
		},
		{
			name:         "test go file with custom suffix",
			inputFile:    "/path/to/file_test.go",
			outputSuffix: "_custom",
			expected:     "/path/to/file_custom_test.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the filename generation logic from main
			fileName := tt.inputFile
			outputSuffix := tt.outputSuffix

			outFilePath := fmt.Sprintf("%s%s.go", strings.TrimSuffix(fileName, filepath.Ext(fileName)), outputSuffix)
			if strings.HasSuffix(fileName, "_test.go") {
				outFilePath = strings.Replace(outFilePath, "_test"+outputSuffix+".go", outputSuffix+"_test.go", 1)
			}

			assert.Equal(t, tt.expected, outFilePath)
		})
	}
}

func TestCliFlagAliases(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		check func(t *testing.T, argv *rootT)
	}{
		{
			name: "file flag with alias -f",
			args: []string{"go-enum", "-f", "test.go"},
			check: func(t *testing.T, argv *rootT) {
				assert.Equal(t, []string{"test.go"}, argv.FileNames.Value())
			},
		},
		{
			name: "template flag with alias -t",
			args: []string{"go-enum", "--file", "test.go", "-t", "template.tmpl"},
			check: func(t *testing.T, argv *rootT) {
				assert.Equal(t, []string{"test.go"}, argv.FileNames.Value())
				assert.Equal(t, []string{"template.tmpl"}, argv.TemplateFileNames.Value())
			},
		},
		{
			name: "alias flag with alias -a",
			args: []string{"go-enum", "--file", "test.go", "-a", "key:value"},
			check: func(t *testing.T, argv *rootT) {
				assert.Equal(t, []string{"test.go"}, argv.FileNames.Value())
				assert.Equal(t, []string{"key:value"}, argv.Aliases.Value())
			},
		},
		{
			name: "buildtag flag with alias -b",
			args: []string{"go-enum", "--file", "test.go", "-b", "tag1"},
			check: func(t *testing.T, argv *rootT) {
				assert.Equal(t, []string{"test.go"}, argv.FileNames.Value())
				assert.Equal(t, []string{"tag1"}, argv.BuildTags.Value())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetEnvForTest(t, "GOFILE")
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)

			require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte(`package main
// Color is an enum for colors
// ENUM(Red, Blue)
type Color int
`), 0o644))
			require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "template.tmpl"), []byte("// template\n"), 0o644))

			var argv rootT
			app, _, _ := newTestApp(&argv, nil)

			err := app.Run(tt.args)
			require.NoError(t, err)
			tt.check(t, &argv)
		})
	}
}

func TestGlobalVariables(t *testing.T) {
	initializeVersion()
	// Test that global variables are properly declared
	assert.Equal(t, "(devel)", version)    // Default is "(devel)" unless set during build
	assert.Equal(t, "", commit)            // Should be empty by default (set during build)
	assert.Equal(t, "", date)              // Should be empty by default (set during build)
	assert.Equal(t, "go install", builtBy) // Default is "go install" unless set during build
}

func TestGlobFilenamesEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected []string
		wantErr  bool
	}{
		{
			name:     "empty filename",
			filename: "",
			expected: []string{""},
			wantErr:  false,
		},
		{
			name:     "filename with spaces",
			filename: "file with spaces.go",
			expected: []string{"file with spaces.go"},
			wantErr:  false,
		},
		{
			name:     "filename with special characters but no glob",
			filename: "file-name_test.go",
			expected: []string{"file-name_test.go"},
			wantErr:  false,
		},
		{
			name:     "complex glob pattern",
			filename: "**/*.go",
			expected: []string{}, // Will be empty in test environment
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := globFilenames(tt.filename)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)

			// For glob patterns, we just check that we get a slice (content depends on filesystem)
			if strings.Contains(tt.filename, "*") {
				assert.IsType(t, []string{}, result)
			} else {
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestCliAppConfiguration(t *testing.T) {
	var argv rootT
	app := newApp(&argv, nil)

	// Test app configuration
	assert.Equal(t, "go-enum", app.Name)
	assert.Equal(t, "An enum generator for go", app.Usage)
	assert.True(t, app.HideHelpCommand)
	assert.Equal(t, version, app.Version)
	assert.NotNil(t, app.Action)

	// Test that all expected flags are present
	expectedFlags := []string{
		"file", "f",
		"noprefix",
		"lower",
		"nocase",
		"marshal",
		"sql",
		"sqlint",
		"flag",
		"jsonpkg",
		"prefix",
		"names",
		"values",
		"len",
		"nocamel",
		"ptr",
		"sqlnullint",
		"sqlnullstr",
		"template", "t",
		"alias", "a",
		"initialism",
		"mustparse",
		"forcelower",
		"forceupper",
		"nocomments",
		"noparse",
		"noiter",
		"buildtag", "b",
		"output-suffix",
		"no-iota",
		"check",
	}

	var foundFlags []string
	boolFlags := map[string]*cli.BoolFlag{}
	for _, flag := range app.Flags {
		switch f := flag.(type) {
		case *cli.StringSliceFlag:
			foundFlags = append(foundFlags, f.Name)
			foundFlags = append(foundFlags, f.Aliases...)
		case *cli.BoolFlag:
			foundFlags = append(foundFlags, f.Name)
			boolFlags[f.Name] = f
		case *cli.StringFlag:
			foundFlags = append(foundFlags, f.Name)
		}
	}

	assert.ElementsMatch(t, expectedFlags, foundFlags)
	require.Contains(t, boolFlags, "len")
	require.Contains(t, boolFlags, "noparse")
	require.Contains(t, boolFlags, "noiter")
	require.Contains(t, boolFlags, "no-iota")
	require.Contains(t, boolFlags, "check")
}

func TestMultipleFileProcessing(t *testing.T) {
	// Test scenario with multiple files
	tmpDir, err := os.MkdirTemp("", "go-enum-test-multi")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Create multiple test files
	files := []string{"enum1.go", "enum2.go", "enum3.go"}
	for _, file := range files {
		testFile := filepath.Join(tmpDir, file)
		err = os.WriteFile(testFile, []byte(`package main
// Color is an enum for colors
type Color int

const (
	Red Color = iota
	Blue
)
`), 0o644)
		require.NoError(t, err)
	}

	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	// Test globbing multiple files
	result, err := globFilenames("enum*.go")
	require.NoError(t, err)
	assert.Len(t, result, 3)
	assert.ElementsMatch(t, files, result)
}

func TestEnvironmentVariableSupport(t *testing.T) {
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)
	t.Setenv("GOFILE", "test.go")

	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte(`package main
// Color is an enum for colors
// ENUM(Red, Blue)
type Color int
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)

	// Find the file flag
	var fileFlag *cli.StringSliceFlag
	for _, flag := range app.Flags {
		if f, ok := flag.(*cli.StringSliceFlag); ok && f.Name == "file" {
			fileFlag = f
			break
		}
	}

	require.NotNil(t, fileFlag)
	assert.Contains(t, fileFlag.EnvVars, "GOFILE")

	require.NoError(t, app.Run([]string{"go-enum"}))
	assert.Equal(t, []string{"test.go"}, argv.FileNames.Value())
	assert.FileExists(t, filepath.Join(tmpDir, "test_enum.go"))
}

func TestValidateRequiredFlags(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)

	// Find the file flag and verify it's required
	var fileFlag *cli.StringSliceFlag
	for _, flag := range app.Flags {
		if f, ok := flag.(*cli.StringSliceFlag); ok && f.Name == "file" {
			fileFlag = f
			break
		}
	}

	require.NotNil(t, fileFlag)
	assert.True(t, fileFlag.Required)

	err := app.Run([]string{"go-enum"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `Required flag "file" not set`)
}

func TestRootTStructFieldTypes(t *testing.T) {
	// Test that rootT struct fields have correct types
	var argv rootT

	// Test StringSlice fields
	assert.IsType(t, cli.StringSlice{}, argv.FileNames)
	assert.IsType(t, cli.StringSlice{}, argv.TemplateFileNames)
	assert.IsType(t, cli.StringSlice{}, argv.Aliases)
	assert.IsType(t, cli.StringSlice{}, argv.Initialisms)
	assert.IsType(t, cli.StringSlice{}, argv.BuildTags)

	// Test bool fields
	assert.IsType(t, false, argv.NoPrefix)
	assert.IsType(t, false, argv.NoIota)
	assert.IsType(t, false, argv.Lowercase)
	assert.IsType(t, false, argv.NoCase)
	assert.IsType(t, false, argv.Marshal)
	assert.IsType(t, false, argv.SQL)
	assert.IsType(t, false, argv.SQLInt)
	assert.IsType(t, false, argv.Flag)
	assert.IsType(t, false, argv.Names)
	assert.IsType(t, false, argv.Values)
	assert.IsType(t, false, argv.LeaveSnakeCase)
	assert.IsType(t, false, argv.SQLNullStr)
	assert.IsType(t, false, argv.SQLNullInt)
	assert.IsType(t, false, argv.Ptr)
	assert.IsType(t, false, argv.MustParse)
	assert.IsType(t, false, argv.ForceLower)
	assert.IsType(t, false, argv.ForceUpper)
	assert.IsType(t, false, argv.NoComments)
	assert.IsType(t, false, argv.NoParse)
	assert.IsType(t, false, argv.Check)

	// Test string fields
	assert.IsType(t, "", argv.JsonPkg)
	assert.IsType(t, "", argv.Prefix)
	assert.IsType(t, "", argv.OutputSuffix)
}

func TestActualEnumGeneration(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	testFile := filepath.Join(tmpDir, "test_enum.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package main
// Color is an enumeration of colors
// ENUM(Red, Blue, Green)
type Color int
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)

	err := app.Run([]string{"go-enum", "--file", "test_enum.go"})
	require.NoError(t, err)

	outputPath := filepath.Join(tmpDir, "test_enum_enum.go")
	assert.FileExists(t, outputPath)
	content, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	assert.Contains(t, string(content), "ColorRed")
	assert.Contains(t, string(content), "ParseColor")
}

func TestDuplicateEnumValuesRejected(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	testFile := filepath.Join(tmpDir, "test_enum.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package main
// Color is an enumeration of colors
// ENUM(Red=1, Blue=1)
type Color int
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)

	err := app.Run([]string{"go-enum", "--file", "test_enum.go"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate enum value")
	assert.Contains(t, err.Error(), "enumerators ColorRed and ColorBlue share value 1")
	assert.NoFileExists(t, filepath.Join(tmpDir, "test_enum_enum.go"))
}

func TestImplicitEnumValueOverflowRejected(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	testFile := filepath.Join(tmpDir, "test_enum.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package main
// Color is an enumeration of colors
// ENUM(Red=9223372036854775807, Blue)
type Color int64
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)

	err := app.Run([]string{"go-enum", "--file", "test_enum.go"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "enum value overflow")
	assert.Contains(t, err.Error(), "enumerator ColorBlue has no explicit value and cannot follow 9223372036854775807")
	assert.NoFileExists(t, filepath.Join(tmpDir, "test_enum_enum.go"))
}

func TestErrorHandlingInMainLogic(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		errorText string
	}{
		{
			name:      "invalid alias format",
			args:      []string{"go-enum", "--file", "test.go", "--alias", "invalid_format"},
			errorText: "invalid formatted alias entry",
		},
		{
			name:      "noparse and mustparse incompatible",
			args:      []string{"go-enum", "--file", "test.go", "--noparse", "--mustparse"},
			errorText: "--noparse and --mustparse are incompatible",
		},
		{
			name:      "missing input file",
			args:      []string{"go-enum", "--file", "does_not_exist.go"},
			errorText: "failed generating enums",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetEnvForTest(t, "GOFILE")
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)

			require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte(`package main
// Color ENUM(Red, Blue)
type Color int
`), 0o644))

			var argv rootT
			app, _, _ := newTestApp(&argv, nil)
			err := app.Run(tt.args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errorText)
		})
	}
}

func TestGlobFilenamesWithTemplate(t *testing.T) {
	// Test that template processing works correctly
	tmpDir, err := os.MkdirTemp("", "go-enum-test-template")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Create test template files
	template1 := filepath.Join(tmpDir, "template1.tmpl")
	template2 := filepath.Join(tmpDir, "template2.tmpl")

	err = os.WriteFile(template1, []byte("template content 1"), 0o644)
	require.NoError(t, err)
	err = os.WriteFile(template2, []byte("template content 2"), 0o644)
	require.NoError(t, err)

	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	// Test glob with template files
	result, err := globFilenames("template*.tmpl")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.ElementsMatch(t, []string{"template1.tmpl", "template2.tmpl"}, result)
}

func TestAdvancedEnumGeneration(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		flags       []string
		checkOutput func(t *testing.T, content string)
	}{
		{
			name: "enum with all flags",
			source: `package main
// Environment types
// ENUM(Dev, Staging, Prod)
type Environment string
`,
			flags: []string{
				"--marshal", "--sql", "--names", "--values", "--ptr", "--mustparse",
				"--nocase", "--flag", "--lower", "--nocomments",
			},
			checkOutput: func(t *testing.T, content string) {
				assert.Contains(t, content, "MarshalText()")
				assert.Contains(t, content, "Scan(value any)")
				assert.Contains(t, content, "EnvironmentNames()")
				assert.Contains(t, content, "EnvironmentValues()")
				assert.Contains(t, content, "Ptr() *Environment")
				assert.Contains(t, content, "MustParseEnvironment(")
				assert.Contains(t, content, "strings.ToLower(")
				assert.Contains(t, content, "Set(val string)")
				assert.NotContains(t, content, "EnvironmentDev is a Environment of type")
			},
		},
		{
			name: "enum with custom prefix",
			source: `package main
// Environment types
// ENUM(Dev, Staging, Prod)
type Environment string
`,
			flags: []string{"--noprefix", "--prefix", "CUSTOM_"},
			checkOutput: func(t *testing.T, content string) {
				assert.Contains(t, content, "CUSTOMDev")
				assert.Contains(t, content, "CUSTOMStaging")
				assert.Contains(t, content, "CUSTOMProd")
			},
		},
		{
			name: "enum with build tags",
			source: `package main
// Environment types
// ENUM(Dev, Staging, Prod)
type Environment string
`,
			flags: []string{"--buildtag", "integration", "--buildtag", "!unit"},
			checkOutput: func(t *testing.T, content string) {
				assert.Contains(t, content, "//go:build integration")
				assert.Contains(t, content, "//go:build !unit")
				assert.NotContains(t, content, "// +build")
			},
		},
		{
			name: "enum with noparse and no-iota",
			source: `package main
// Status types
// ENUM(Open, Closed)
type Status int
`,
			flags: []string{"--noparse", "--no-iota"},
			checkOutput: func(t *testing.T, content string) {
				assert.NotContains(t, content, "iota")
				assert.Contains(t, content, "StatusOpen Status = 0")
				assert.Contains(t, content, "StatusClosed Status = 1")
				assert.NotContains(t, content, "ParseStatus")
				assert.NotContains(t, content, "parseStatus")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetEnvForTest(t, "GOFILE")
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)

			sourceFile := "test_advanced.go"
			require.NoError(t, os.WriteFile(filepath.Join(tmpDir, sourceFile), []byte(tt.source), 0o644))

			args := append([]string{"go-enum", "--file", sourceFile}, tt.flags...)

			var argv rootT
			app, _, _ := newTestApp(&argv, nil)
			require.NoError(t, app.Run(args))

			outBytes, err := os.ReadFile(filepath.Join(tmpDir, "test_advanced_enum.go"))
			require.NoError(t, err)
			tt.checkOutput(t, string(outBytes))
		})
	}
}

func TestGeneratorConfigCreation(t *testing.T) {
	// Test the configuration mapping from CLI args to generator config
	argv := rootT{
		NoPrefix:       true,
		NoIota:         true,
		Lowercase:      true,
		NoCase:         true,
		Marshal:        true,
		SQL:            true,
		SQLInt:         true,
		Flag:           true,
		Names:          true,
		Values:         true,
		Len:            true,
		LeaveSnakeCase: true,
		SQLNullStr:     true,
		SQLNullInt:     true,
		Ptr:            true,
		MustParse:      true,
		ForceLower:     true,
		ForceUpper:     true,
		NoComments:     true,
		NoParse:        true,
		NoIter:         true,
		Prefix:         "TEST_",
		JsonPkg:        "custom/json",
		OutputSuffix:   "_custom",
	}

	argv.BuildTags = cli.StringSlice{}
	require.NoError(t, argv.BuildTags.Set("tag1"))
	require.NoError(t, argv.BuildTags.Set("tag2"))

	// Simulate the config creation logic from main
	jsonPkg := argv.JsonPkg
	if jsonPkg == "" {
		jsonPkg = "encoding/json"
	}

	expectedConfig := map[string]any{
		"NoPrefix":        argv.NoPrefix,
		"NoIota":          argv.NoIota,
		"LowercaseLookup": argv.Lowercase || argv.NoCase,
		"CaseInsensitive": argv.NoCase,
		"Marshal":         argv.Marshal,
		"SQL":             argv.SQL,
		"SQLInt":          argv.SQLInt,
		"Flag":            argv.Flag,
		"Names":           argv.Names,
		"Values":          argv.Values,
		"Len":             argv.Len,
		"LeaveSnakeCase":  argv.LeaveSnakeCase,
		"JSONPkg":         jsonPkg,
		"Prefix":          argv.Prefix,
		"SQLNullInt":      argv.SQLNullInt,
		"SQLNullStr":      argv.SQLNullStr,
		"Ptr":             argv.Ptr,
		"MustParse":       argv.MustParse,
		"ForceLower":      argv.ForceLower,
		"ForceUpper":      argv.ForceUpper,
		"NoComments":      argv.NoComments,
		"NoParse":         argv.NoParse,
		"NoIter":          argv.NoIter,
		"BuildTags":       argv.BuildTags.Value(),
	}

	// Test each configuration value
	assert.True(t, expectedConfig["NoPrefix"].(bool))
	assert.True(t, expectedConfig["NoIota"].(bool))
	assert.True(t, expectedConfig["LowercaseLookup"].(bool)) // Should be true because NoCase is true
	assert.True(t, expectedConfig["CaseInsensitive"].(bool))
	assert.True(t, expectedConfig["Marshal"].(bool))
	assert.True(t, expectedConfig["SQL"].(bool))
	assert.True(t, expectedConfig["SQLInt"].(bool))
	assert.True(t, expectedConfig["Flag"].(bool))
	assert.True(t, expectedConfig["Names"].(bool))
	assert.True(t, expectedConfig["Values"].(bool))
	assert.True(t, expectedConfig["Len"].(bool))
	assert.True(t, expectedConfig["LeaveSnakeCase"].(bool))
	assert.Equal(t, "custom/json", expectedConfig["JSONPkg"])
	assert.Equal(t, "TEST_", expectedConfig["Prefix"])
	assert.True(t, expectedConfig["SQLNullInt"].(bool))
	assert.True(t, expectedConfig["SQLNullStr"].(bool))
	assert.True(t, expectedConfig["Ptr"].(bool))
	assert.True(t, expectedConfig["MustParse"].(bool))
	assert.True(t, expectedConfig["ForceLower"].(bool))
	assert.True(t, expectedConfig["ForceUpper"].(bool))
	assert.True(t, expectedConfig["NoComments"].(bool))
	assert.True(t, expectedConfig["NoParse"].(bool))
	assert.True(t, expectedConfig["NoIter"].(bool))
	assert.Contains(t, expectedConfig["BuildTags"], "tag1")
	assert.Contains(t, expectedConfig["BuildTags"], "tag2")
}

func TestMultipleFilesWithGlob(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	// Create multiple source files
	files := []string{"enum1.go", "enum2.go", "enum3.go"}
	for i, file := range files {
		content := fmt.Sprintf(`package main
// TestEnum%d represents test values
// ENUM(Value%dA, Value%dB)
type TestEnum%d int
`, i, i, i, i)

		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)
	require.NoError(t, app.Run([]string{"go-enum", "--file", "enum*.go"}))

	assert.FileExists(t, filepath.Join(tmpDir, "enum1_enum.go"))
	assert.FileExists(t, filepath.Join(tmpDir, "enum2_enum.go"))
	assert.FileExists(t, filepath.Join(tmpDir, "enum3_enum.go"))
}

func TestMainFunctionLogic(t *testing.T) {
	tests := []struct {
		name           string
		extraFlags     []string
		sourceContent  string
		fileName       string
		templateFiles  []string
		expectedOutput bool
		expectedOutMsg string
		checkGenerated func(t *testing.T, content string)
	}{
		{
			name:       "successful enum generation",
			extraFlags: []string{"--marshal", "--sql"},
			sourceContent: `package main
// Color represents color values
// ENUM(Red, Blue, Green)
type Color int
`,
			fileName:       "color.go",
			expectedOutput: true,
			expectedOutMsg: "go-enum finished",
			checkGenerated: func(t *testing.T, content string) {
				assert.Contains(t, content, "// Code generated")
				assert.Contains(t, content, "package main")
				assert.Contains(t, content, "MarshalText()")
				assert.Contains(t, content, "Scan(")
			},
		},
		{
			name: "no enum found",
			sourceContent: `package main
type NotAnEnum struct {
	Field string
}
`,
			fileName:       "regular.go",
			expectedOutput: false,
			expectedOutMsg: "go-enum ignored",
		},
		{
			name:       "enum with templates",
			extraFlags: []string{"--marshal", "--template", "custom.tmpl"},
			sourceContent: `package main
// Status values
// ENUM(Active, Inactive)
type Status string
`,
			fileName:       "status.go",
			templateFiles:  []string{"custom.tmpl"},
			expectedOutput: true,
			expectedOutMsg: "go-enum finished",
			checkGenerated: func(t *testing.T, content string) {
				assert.Contains(t, content, "// Custom: Active")
				assert.Contains(t, content, "// Custom: Inactive")
			},
		},
		{
			name:       "enum with noparse and no-iota",
			extraFlags: []string{"--noparse", "--no-iota"},
			sourceContent: `package main
// Number values
// ENUM(One, Two)
type Number int
`,
			fileName:       "number.go",
			expectedOutput: true,
			expectedOutMsg: "go-enum finished",
			checkGenerated: func(t *testing.T, content string) {
				assert.NotContains(t, content, "iota")
				assert.Contains(t, content, "NumberOne Number = 0")
				assert.NotContains(t, content, "ParseNumber")
				assert.NotContains(t, content, "parseNumber")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetEnvForTest(t, "GOFILE")
			tmpDir := t.TempDir()
			t.Chdir(tmpDir)

			require.NoError(t, os.WriteFile(tt.fileName, []byte(tt.sourceContent), 0o644))

			for _, tmplFile := range tt.templateFiles {
				tmplContent := `// Custom template content
{{- range .enum.Values }}
// Custom: {{ .Name }}
{{- end }}
`
				require.NoError(t, os.WriteFile(tmplFile, []byte(tmplContent), 0o644))
			}

			var outBuf bytes.Buffer
			out := func(format string, args ...any) {
				_, _ = fmt.Fprintf(&outBuf, format, args...)
			}

			var argv rootT
			app, _, _ := newTestApp(&argv, out)
			args := append([]string{"go-enum", "--file", tt.fileName}, tt.extraFlags...)
			require.NoError(t, app.Run(args))

			if tt.expectedOutMsg != "" {
				assert.Contains(t, outBuf.String(), tt.expectedOutMsg)
			}

			outFilePath := strings.TrimSuffix(tt.fileName, filepath.Ext(tt.fileName)) + "_enum.go"
			if tt.expectedOutput {
				assert.FileExists(t, outFilePath)
				content, readErr := os.ReadFile(outFilePath)
				require.NoError(t, readErr)
				if tt.checkGenerated != nil {
					tt.checkGenerated(t, string(content))
				}
			} else {
				assert.NoFileExists(t, outFilePath)
			}
		})
	}
}

func TestVersionCommitDateBuiltBy(t *testing.T) {
	// Test that version variables can be set (they're normally set during build)
	originalVersion := version
	originalCommit := commit
	originalDate := date
	originalBuiltBy := builtBy

	// Temporarily set test values
	version = "test-version"
	commit = "test-commit"
	date = "test-date"
	builtBy = "test-builder"

	defer func() {
		// Restore original values
		version = originalVersion
		commit = originalCommit
		date = originalDate
		builtBy = originalBuiltBy
	}()

	// Test that values are accessible
	assert.Equal(t, "test-version", version)
	assert.Equal(t, "test-commit", commit)
	assert.Equal(t, "test-date", date)
	assert.Equal(t, "test-builder", builtBy)
}

func TestCliVersionFlagCorrect(t *testing.T) {
	var argv rootT
	app, stdout, _ := newTestApp(&argv, nil)

	err := app.Run([]string{"go-enum", "--version"})
	require.NoError(t, err)
	assert.Contains(t, stdout.String(), "go-enum version")
}

func TestTemplateGlobbing(t *testing.T) {
	// Test the template file globbing logic separately
	tmpDir, err := os.MkdirTemp("", "go-enum-template-test")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	// Create multiple template files
	templates := []string{"template1.tmpl", "template2.tmpl", "custom.tmpl"}
	for _, tmpl := range templates {
		err = os.WriteFile(tmpl, []byte("template content"), 0o644)
		require.NoError(t, err)
	}

	// Test globbing template files
	result, err := globFilenames("template*.tmpl")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.ElementsMatch(t, []string{"template1.tmpl", "template2.tmpl"}, result)

	// Test globbing all templates
	result, err = globFilenames("*.tmpl")
	require.NoError(t, err)
	assert.Len(t, result, 3)
	assert.ElementsMatch(t, templates, result)
}

func TestOutputSuffixLogic(t *testing.T) {
	// Test the output filename generation logic from main
	tests := []struct {
		name         string
		inputFile    string
		outputSuffix string
		expected     string
	}{
		{
			name:         "regular go file with default suffix",
			inputFile:    "/path/to/file.go",
			outputSuffix: "_enum",
			expected:     "/path/to/file_enum.go",
		},
		{
			name:         "test go file with default suffix",
			inputFile:    "/path/to/file_test.go",
			outputSuffix: "_enum",
			expected:     "/path/to/file_enum_test.go",
		},
		{
			name:         "regular go file with custom suffix",
			inputFile:    "/path/to/file.go",
			outputSuffix: "_custom",
			expected:     "/path/to/file_custom.go",
		},
		{
			name:         "test go file with custom suffix",
			inputFile:    "/path/to/file_test.go",
			outputSuffix: "_custom",
			expected:     "/path/to/file_custom_test.go",
		},
		{
			name:         "empty output suffix",
			inputFile:    "/path/to/file.go",
			outputSuffix: "",
			expected:     "/path/to/file.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the filename generation logic from main
			fileName := tt.inputFile
			outputSuffix := tt.outputSuffix

			outFilePath := fmt.Sprintf("%s%s.go", strings.TrimSuffix(fileName, filepath.Ext(fileName)), outputSuffix)
			if strings.HasSuffix(fileName, "_test.go") {
				outFilePath = strings.Replace(outFilePath, "_test"+outputSuffix+".go", outputSuffix+"_test.go", 1)
			}

			assert.Equal(t, tt.expected, outFilePath)
		})
	}
}

func TestIntegrationWithEnumGeneration(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	enumFile := "status.go"
	enumContent := `package main

// Status represents different states
// ENUM(
//   Active
//   Inactive
//   Pending
// )
type Status int
`
	require.NoError(t, os.WriteFile(enumFile, []byte(enumContent), 0o644))
	outFile := filepath.Join(tmpDir, "status_enum.go")

	// Execute with basic args
	var argv1 rootT
	app1, _, _ := newTestApp(&argv1, nil)
	require.NoError(t, app1.Run([]string{"go-enum", "--file", enumFile}))
	assert.FileExists(t, outFile)

	// Test with marshal flag
	var argv2 rootT
	app2, _, _ := newTestApp(&argv2, nil)
	require.NoError(t, app2.Run([]string{"go-enum", "--file", enumFile, "--marshal"}))
	content, err := os.ReadFile(outFile)
	require.NoError(t, err)
	assert.Contains(t, string(content), "MarshalText()")

	// Test with multiple flags
	var argv3 rootT
	app3, _, _ := newTestApp(&argv3, nil)
	require.NoError(t, app3.Run([]string{"go-enum", "--file", enumFile, "--marshal", "--sql", "--names", "--values"}))
	content, err = os.ReadFile(outFile)
	require.NoError(t, err)
	assert.Contains(t, string(content), "MarshalText()")
	assert.Contains(t, string(content), "Scan(")
	assert.Contains(t, string(content), "StatusNames()")
	assert.Contains(t, string(content), "StatusValues()")
}

func TestMainLogicComponentsIsolation(t *testing.T) {
	// Test individual components of the main logic in isolation
	t.Run("generator config creation", func(t *testing.T) {
		argv := rootT{
			NoPrefix:     true,
			Lowercase:    true,
			NoCase:       true,
			Marshal:      true,
			SQL:          true,
			Names:        true,
			Values:       true,
			Ptr:          true,
			JsonPkg:      "custom/json",
			Prefix:       "TEST_",
			OutputSuffix: "_custom",
		}

		// Test the configuration mapping logic
		jsonPkg := argv.JsonPkg
		if jsonPkg == "" {
			jsonPkg = "encoding/json"
		}

		config := generator.GeneratorConfig{
			NoPrefix:        argv.NoPrefix,
			LowercaseLookup: argv.Lowercase || argv.NoCase,
			CaseInsensitive: argv.NoCase,
			Marshal:         argv.Marshal,
			SQL:             argv.SQL,
			SQLInt:          argv.SQLInt,
			Flag:            argv.Flag,
			Names:           argv.Names,
			Values:          argv.Values,
			LeaveSnakeCase:  argv.LeaveSnakeCase,
			JSONPkg:         jsonPkg,
			Prefix:          argv.Prefix,
			SQLNullInt:      argv.SQLNullInt,
			SQLNullStr:      argv.SQLNullStr,
			Ptr:             argv.Ptr,
			MustParse:       argv.MustParse,
			ForceLower:      argv.ForceLower,
			ForceUpper:      argv.ForceUpper,
			NoComments:      argv.NoComments,
			BuildTags:       argv.BuildTags.Value(),
		}

		// Verify configuration is correctly mapped
		assert.True(t, config.NoPrefix)
		assert.True(t, config.LowercaseLookup) // Should be true because both Lowercase and NoCase are true
		assert.True(t, config.CaseInsensitive)
		assert.True(t, config.Marshal)
		assert.True(t, config.SQL)
		assert.True(t, config.Names)
		assert.True(t, config.Values)
		assert.True(t, config.Ptr)
		assert.Equal(t, "custom/json", config.JSONPkg)
		assert.Equal(t, "TEST_", config.Prefix)

		// Test generator creation
		g := generator.NewGeneratorWithConfig(config)
		assert.NotNil(t, g)
	})

	t.Run("default json package handling", func(t *testing.T) {
		argv := rootT{
			JsonPkg: "", // Empty, should default to encoding/json
		}

		jsonPkg := argv.JsonPkg
		if jsonPkg == "" {
			jsonPkg = "encoding/json"
		}

		assert.Equal(t, "encoding/json", jsonPkg)
	})

	t.Run("custom json package handling", func(t *testing.T) {
		argv := rootT{
			JsonPkg: "github.com/json-iterator/go",
		}

		jsonPkg := argv.JsonPkg
		if jsonPkg == "" {
			jsonPkg = "encoding/json"
		}

		assert.Equal(t, "github.com/json-iterator/go", jsonPkg)
	})

	t.Run("output suffix handling", func(t *testing.T) {
		tests := []struct {
			name         string
			outputSuffix string
			expected     string
		}{
			{
				name:         "default suffix",
				outputSuffix: "",
				expected:     "_enum",
			},
			{
				name:         "custom suffix",
				outputSuffix: "_generated",
				expected:     "_generated",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				argv := rootT{
					OutputSuffix: tt.outputSuffix,
				}

				outputSuffix := `_enum`
				if argv.OutputSuffix != "" {
					outputSuffix = argv.OutputSuffix
				}

				assert.Equal(t, tt.expected, outputSuffix)
			})
		}
	})
}

func TestMainFunctionExecution(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()

	enumFile := filepath.Join(tmpDir, "color.go")
	enumContent := `package main

// Color represents a color
// ENUM(
//   Red
//   Green
//   Blue
// )
type Color int
`
	require.NoError(t, os.WriteFile(enumFile, []byte(enumContent), 0o644))

	var outBuf bytes.Buffer
	out := func(format string, args ...any) {
		_, _ = fmt.Fprintf(&outBuf, format, args...)
	}

	var argv rootT
	app, _, _ := newTestApp(&argv, out)
	require.NoError(t, app.Run([]string{"go-enum", "--file", enumFile}))

	expectedOutput := filepath.Join(tmpDir, "color_enum.go")
	assert.FileExists(t, expectedOutput)

	generated, err := os.ReadFile(expectedOutput)
	require.NoError(t, err)
	generatedStr := string(generated)
	assert.Contains(t, generatedStr, "// Code generated")
	assert.Contains(t, generatedStr, "ColorRed")
	assert.Contains(t, generatedStr, "ColorGreen")
	assert.Contains(t, generatedStr, "ColorBlue")
	assert.Contains(t, generatedStr, "ParseColor")

	assert.Contains(t, outBuf.String(), "go-enum started.")
	assert.Contains(t, outBuf.String(), "go-enum finished.")
}

// TestNoParseAndMustParseIncompatible tests that using both --noparse and --mustparse returns an error
func TestNoParseAndMustParseIncompatible(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	err := os.WriteFile(testFile, []byte(`package test

// ENUM(one, two, three)
type Number int
`), 0o644)
	require.NoError(t, err)

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)

	err = app.Run([]string{"go-enum", "--file", testFile, "--noparse", "--mustparse"})
	require.Error(t, err, "Expected error when using both --noparse and --mustparse")
	assert.Contains(t, err.Error(), "incompatible")
	assert.Contains(t, err.Error(), "MustParse requires the Parse method to exist")
	assert.True(t, argv.NoParse)
	assert.True(t, argv.MustParse)
	assert.NoFileExists(t, filepath.Join(tmpDir, "test_enum.go"))
}

// TestNoParseFlagOnly tests that using only --noparse works correctly
func TestNoParseFlagOnly(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package test

// ENUM(one, two, three)
type Number int
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)
	require.NoError(t, app.Run([]string{"go-enum", "--file", testFile, "--noparse"}))
	assert.True(t, argv.NoParse)

	output, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
	require.NoError(t, err)
	outputStr := string(output)

	// Verify that Parse method is NOT present (neither public nor private)
	assert.NotContains(t, outputStr, "func ParseNumber")
	assert.NotContains(t, outputStr, "func parseNumber")

	// Verify that other methods are still present
	assert.Contains(t, outputStr, "func (x Number) String()")
	assert.Contains(t, outputStr, "func (x Number) IsValid()")
}

// TestNoParseWithMarshal tests that using --noparse with --marshal creates unexported parse
func TestNoParseWithMarshal(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package test

// ENUM(one, two, three)
type Number int
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)
	require.NoError(t, app.Run([]string{"go-enum", "--file", testFile, "--noparse", "--marshal"}))
	assert.True(t, argv.NoParse)
	assert.True(t, argv.Marshal)

	output, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
	require.NoError(t, err)
	outputStr := string(output)

	// Verify that public Parse method is NOT present
	assert.NotContains(t, outputStr, "func ParseNumber(")

	// Verify that unexported parse method IS present
	assert.Contains(t, outputStr, "func parseNumber(")

	// Verify that UnmarshalText uses the unexported parse
	assert.Contains(t, outputStr, "func (x *Number) UnmarshalText(")
	assert.Contains(t, outputStr, "parseNumber(name)")
}

// TestNoParseWithSQL tests that using --noparse with --sql creates unexported parse
func TestNoParseWithSQL(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package test

// ENUM(one, two, three)
type Number int
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)
	require.NoError(t, app.Run([]string{"go-enum", "--file", testFile, "--noparse", "--sql"}))
	assert.True(t, argv.NoParse)
	assert.True(t, argv.SQL)

	output, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
	require.NoError(t, err)
	outputStr := string(output)

	// Verify that public Parse method is NOT present
	assert.NotContains(t, outputStr, "func ParseNumber(")

	// Verify that unexported parse method IS present
	assert.Contains(t, outputStr, "func parseNumber(")

	// Verify that Scan uses the unexported parse
	assert.Contains(t, outputStr, "func (x *Number) Scan(")
	assert.Contains(t, outputStr, "parseNumber(")
}

// TestNoParseWithFlag tests that using --noparse with --flag creates unexported parse
func TestNoParseWithFlag(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package test

// ENUM(one, two, three)
type Number int
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)
	require.NoError(t, app.Run([]string{"go-enum", "--file", testFile, "--noparse", "--flag"}))
	assert.True(t, argv.NoParse)
	assert.True(t, argv.Flag)

	output, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
	require.NoError(t, err)
	outputStr := string(output)

	// Verify that public Parse method is NOT present
	assert.NotContains(t, outputStr, "func ParseNumber(")

	// Verify that unexported parse method IS present
	assert.Contains(t, outputStr, "func parseNumber(")

	// Verify that Set uses the unexported parse
	assert.Contains(t, outputStr, "func (x *Number) Set(")
	assert.Contains(t, outputStr, "parseNumber(")
}

// TestNoParseWithStringEnum tests that --noparse works with string enums
func TestNoParseWithStringEnum(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package test

// ENUM(alpha, beta, gamma)
type Greek string
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)
	require.NoError(t, app.Run([]string{"go-enum", "--file", testFile, "--noparse"}))
	assert.True(t, argv.NoParse)

	output, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
	require.NoError(t, err)
	outputStr := string(output)

	// Verify that Parse method is NOT present
	assert.NotContains(t, outputStr, "func ParseGreek")
	assert.NotContains(t, outputStr, "func parseGreek")

	// Verify that IsValid doesn't use Parse (should use map lookup directly)
	assert.Contains(t, outputStr, "func (x Greek) IsValid()")
	assert.NotContains(t, outputStr, "IsValid() bool {\n\t_, err := parseGreek")
}

// TestNoIotaFlag tests that --no-iota generates explicit enum values instead of iota through the real CLI app
func TestNoIotaFlag(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(testFile, []byte(`package test

// ENUM(one = 1, two = 2, five = 5)
type Number int
`), 0o644))

	var argv rootT
	app, _, _ := newTestApp(&argv, nil)
	require.NoError(t, app.Run([]string{"go-enum", "--file", testFile, "--no-iota"}))
	assert.True(t, argv.NoIota)

	output, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
	require.NoError(t, err)
	outputStr := string(output)

	assert.NotContains(t, outputStr, "iota")
	assert.Contains(t, outputStr, "NumberOne Number = 1")
	assert.Contains(t, outputStr, "NumberTwo Number = 2")
	assert.Contains(t, outputStr, "NumberFive Number = 5")
	assert.Contains(t, outputStr, "func ParseNumber(")
}

// TestInitialismFlag verifies repeatable and comma-separated --initialism values and invalid input rejection through the real CLI app.
func TestInitialismFlag(t *testing.T) {
	source := `package test

// ENUM(get_http_url, fetch_id)
type Method int

// ENUM(http_url, user_id)
type Endpoint string
`

	t.Run("valid repeatable and comma-separated values", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test.go")
		require.NoError(t, os.WriteFile(testFile, []byte(source), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		require.NoError(t, app.Run([]string{
			"go-enum",
			"--file", testFile,
			"--initialism", "HTTP,URL",
			"--initialism", "ID",
		}))
		assert.Equal(t, []string{"HTTP", "URL", "ID"}, argv.Initialisms.Value())

		output, err := os.ReadFile(filepath.Join(tmpDir, "test_enum.go"))
		require.NoError(t, err)
		outputStr := string(output)

		assert.Contains(t, outputStr, "MethodGetHTTPURL")
		assert.Contains(t, outputStr, "MethodFetchID")
		assert.Contains(t, outputStr, `"get_http_urlfetch_id"`)
		assert.Contains(t, outputStr, "EndpointHTTPURL")
		assert.Contains(t, outputStr, "EndpointUserID")
		assert.Contains(t, outputStr, `"http_url"`)
		assert.Contains(t, outputStr, `"user_id"`)
	})

	for name, badValue := range map[string]string{
		"mixed case": "Http",
		"digit":      "H2",
	} {
		t.Run("invalid "+name, func(t *testing.T) {
			unsetEnvForTest(t, "GOFILE")
			tmpDir := t.TempDir()
			testFile := filepath.Join(tmpDir, "test.go")
			require.NoError(t, os.WriteFile(testFile, []byte(source), 0o644))

			var argv rootT
			app, _, _ := newTestApp(&argv, nil)
			err := app.Run([]string{
				"go-enum",
				"--file", testFile,
				"--initialism", badValue,
			})
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid initialism")
			_, statErr := os.Stat(filepath.Join(tmpDir, "test_enum.go"))
			assert.True(t, os.IsNotExist(statErr), "output file should not be created for invalid initialism")
		})
	}

	t.Run("identifier collision does not overwrite existing output", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test.go")
		outFile := filepath.Join(tmpDir, "test_enum.go")
		sentinel := "// existing generated output\n"
		collisionSource := "package test\n\n// ENUM(http, HTTP)\ntype Method int\n"
		require.NoError(t, os.WriteFile(testFile, []byte(collisionSource), 0o644))
		require.NoError(t, os.WriteFile(outFile, []byte(sentinel), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		err := app.Run([]string{
			"go-enum",
			"--file", testFile,
			"--initialism", "HTTP",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate enum identifier")

		got, readErr := os.ReadFile(outFile)
		require.NoError(t, readErr)
		assert.Equal(t, sentinel, string(got))
	})
}

func TestLenAndIterFlags(t *testing.T) {
	const source = `package test

// ENUM(_, low, high)
type Priority int

// ENUM(_, open, closed)
type State string
`
	tests := []struct {
		name       string
		args       []string
		wantLen    bool
		wantNoIter bool
		wantIter   bool
		wantParse  bool
	}{
		{
			name:       "defaults enable iter and disable len",
			args:       nil,
			wantLen:    false,
			wantNoIter: false,
			wantIter:   true,
			wantParse:  true,
		},
		{
			name:       "len only keeps default iter",
			args:       []string{"--len"},
			wantLen:    true,
			wantNoIter: false,
			wantIter:   true,
			wantParse:  true,
		},
		{
			name:       "noiter disables iter",
			args:       []string{"--noiter"},
			wantLen:    false,
			wantNoIter: true,
			wantIter:   false,
			wantParse:  true,
		},
		{
			name:       "len with noiter and noparse",
			args:       []string{"--len", "--noiter", "--noparse"},
			wantLen:    true,
			wantNoIter: true,
			wantIter:   false,
			wantParse:  false,
		},
		{
			name:       "len and default iter with noparse",
			args:       []string{"--len", "--noparse"},
			wantLen:    true,
			wantNoIter: false,
			wantIter:   true,
			wantParse:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unsetEnvForTest(t, "GOFILE")
			tmpDir := t.TempDir()
			inFile := filepath.Join(tmpDir, "test.go")
			outFile := filepath.Join(tmpDir, "test_enum.go")
			require.NoError(t, os.WriteFile(inFile, []byte(source), 0o644))

			var argv rootT
			app, _, _ := newTestApp(&argv, nil)
			cliArgs := append([]string{"go-enum", "--file", inFile}, tc.args...)
			require.NoError(t, app.Run(cliArgs))

			assert.Equal(t, tc.wantLen, argv.Len)
			assert.Equal(t, tc.wantNoIter, argv.NoIter)

			contentBytes, err := os.ReadFile(outFile)
			require.NoError(t, err)
			content := string(contentBytes)

			for _, enumName := range []string{"Priority", "State"} {
				if tc.wantLen {
					assert.Contains(t, content, "func "+enumName+"Len() int")
				} else {
					assert.NotContains(t, content, "func "+enumName+"Len() int")
				}
				if tc.wantIter {
					assert.Contains(t, content, "func "+enumName+"Iter() iter.Seq["+enumName+"]")
					assert.Contains(t, content, "var _"+enumName+"IterValues")
				} else {
					assert.NotContains(t, content, "func "+enumName+"Iter() iter.Seq["+enumName+"]")
					assert.NotContains(t, content, "var _"+enumName+"IterValues")
				}
				if tc.wantParse {
					assert.Contains(t, content, "func Parse"+enumName+"(")
				} else {
					assert.NotContains(t, content, "func Parse"+enumName+"(")
				}
			}

			if !tc.wantIter {
				assert.NotContains(t, content, `"iter"`)
				assert.NotContains(t, content, `"slices"`)
			}
		})
	}
}

func TestTestFileIterNameCollision(t *testing.T) {
	const source = `package test

// ENUM(one, two)
type TestFoo int
`
	t.Run("foo_test.go fails without noiter and succeeds with noiter", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		inFile := filepath.Join(tmpDir, "foo_test.go")
		outFile := filepath.Join(tmpDir, "foo_enum_test.go")
		require.NoError(t, os.WriteFile(inFile, []byte(source), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		err := app.Run([]string{"go-enum", "--file", inFile})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "TestFooIter")
		assert.Contains(t, err.Error(), "--noiter")
		assert.NoFileExists(t, outFile)

		var argv2 rootT
		app2, _, _ := newTestApp(&argv2, nil)
		require.NoError(t, app2.Run([]string{"go-enum", "--file", inFile, "--noiter"}))
		assert.FileExists(t, outFile)
	})

	t.Run("output-suffix _enum_test fails without noiter and succeeds with noiter", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		inFile := filepath.Join(tmpDir, "foo.go")
		outFile := filepath.Join(tmpDir, "foo_enum_test.go")
		require.NoError(t, os.WriteFile(inFile, []byte(source), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		err := app.Run([]string{"go-enum", "--file", inFile, "--output-suffix=_enum_test"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "TestFooIter")
		assert.Contains(t, err.Error(), "--noiter")
		assert.NoFileExists(t, outFile)

		var argv2 rootT
		app2, _, _ := newTestApp(&argv2, nil)
		require.NoError(t, app2.Run([]string{"go-enum", "--file", inFile, "--output-suffix=_enum_test", "--noiter"}))
		assert.FileExists(t, outFile)
	})

	t.Run("non-test foo.go succeeds with default suffix", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		inFile := filepath.Join(tmpDir, "foo.go")
		outFile := filepath.Join(tmpDir, "foo_enum.go")
		require.NoError(t, os.WriteFile(inFile, []byte(source), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		require.NoError(t, app.Run([]string{"go-enum", "--file", inFile}))

		content, err := os.ReadFile(outFile)
		require.NoError(t, err)
		assert.Contains(t, string(content), "func TestFooIter() iter.Seq[TestFoo]")
	})
}

func TestCliErgonomicsErrors(t *testing.T) {
	enumSource := `package test

// ENUM(Red, Blue)
type Color int
`

	t.Run("forcelower and forceupper incompatible", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "color.go")
		require.NoError(t, os.WriteFile(testFile, []byte(enumSource), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		err := app.Run([]string{"go-enum", "--file", testFile, "--forcelower", "--forceupper"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "--forcelower and --forceupper are incompatible")
		assert.Contains(t, err.Error(), "choose either --forcelower or --forceupper")
		assert.NoFileExists(t, filepath.Join(tmpDir, "color_enum.go"))
	})

	t.Run("noparse and mustparse include remediation guidance", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "color.go")
		require.NoError(t, os.WriteFile(testFile, []byte(enumSource), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		err := app.Run([]string{"go-enum", "--file", testFile, "--noparse", "--mustparse"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "remove --noparse")
		assert.Contains(t, err.Error(), "remove --mustparse")
		assert.NoFileExists(t, filepath.Join(tmpDir, "color_enum.go"))
	})

	t.Run("typoed flag suggests closest match", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "color.go")
		require.NoError(t, os.WriteFile(testFile, []byte(enumSource), 0o644))

		var argv rootT
		app, stdout, _ := newTestApp(&argv, nil)
		err := app.Run([]string{"go-enum", "--file", testFile, "--marshl"})
		require.Error(t, err)
		assert.Contains(t, stdout.String(), `Did you mean "--marshal"?`)
	})

	t.Run("missing template file returns actionable error", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "color.go")
		require.NoError(t, os.WriteFile(testFile, []byte(enumSource), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		err := app.Run([]string{"go-enum", "--file", testFile, "--template", filepath.Join(tmpDir, "missing.tmpl")})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be read")
		assert.Contains(t, err.Error(), "--template/-t")
	})

	t.Run("unmatched template glob succeeds without error", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)
		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "color.go"), []byte(enumSource), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		require.NoError(t, app.Run([]string{"go-enum", "--file", "color.go", "--template", "*.tmpl"}))
		assert.FileExists(t, filepath.Join(tmpDir, "color_enum.go"))
	})

	t.Run("directory template path returns actionable error", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)
		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "color.go"), []byte(enumSource), 0o644))
		tmplDir := filepath.Join(tmpDir, "tpldir")
		require.NoError(t, os.Mkdir(tmplDir, 0o755))

		for _, tc := range []struct {
			name string
			args []string
		}{
			{name: "explicit dir normal mode", args: []string{"go-enum", "--file", "color.go", "--template", tmplDir}},
			{name: "explicit dir check mode", args: []string{"go-enum", "--file", "color.go", "--template", tmplDir, "--check"}},
			{name: "glob matching dir normal mode", args: []string{"go-enum", "--file", "color.go", "--template", "tpl*"}},
			{name: "glob matching dir check mode", args: []string{"go-enum", "--file", "color.go", "--template", "tpl*", "--check"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var argv rootT
				app, _, _ := newTestApp(&argv, nil)
				err := app.Run(tc.args)
				require.Error(t, err)
				assert.Contains(t, err.Error(), "is a directory")
				assert.Contains(t, err.Error(), "--template/-t")
				assert.NoFileExists(t, filepath.Join(tmpDir, "color_enum.go"))
			})
		}
	})

	t.Run("malformed ENUM fails without overwriting output", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "bad.go")
		outFile := filepath.Join(tmpDir, "bad_enum.go")
		sentinel := "// keep me\n"
		require.NoError(t, os.WriteFile(testFile, []byte("package test\n// ENUM(a, b\ntype Bad int\n"), 0o644))
		require.NoError(t, os.WriteFile(outFile, []byte(sentinel), 0o644))

		var argv rootT
		app, _, _ := newTestApp(&argv, nil)
		err := app.Run([]string{"go-enum", "--file", testFile})
		require.Error(t, err)
		assert.Contains(t, err.Error(), `enum "Bad"`)
		assert.Contains(t, err.Error(), "unclosed ENUM(...) comment")

		got, readErr := os.ReadFile(outFile)
		require.NoError(t, readErr)
		assert.Equal(t, sentinel, string(got))
	})
}

func TestCheckMode(t *testing.T) {
	colorSrc := "package test\n\n// ENUM(Red, Blue)\ntype Color int\n"
	statusSrc := "package test\n\n// ENUM(Open, Closed)\ntype Status int\n"
	shapeSrc := "package test\n\n// ENUM(Circle, Square)\ntype Shape int\n"
	regularSrc := "package test\n\ntype Plain struct{}\n"
	oldTime := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)

	t.Run("up-to-date file passes without modifying content or mtime", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		srcFile := filepath.Join(tmpDir, "color.go")
		outFile := filepath.Join(tmpDir, "color_enum.go")
		require.NoError(t, os.WriteFile(srcFile, []byte(colorSrc), 0o644))

		var genArgv rootT
		genApp, _, _ := newTestApp(&genArgv, nil)
		require.NoError(t, genApp.Run([]string{"go-enum", "--file", srcFile}))

		expected, err := os.ReadFile(outFile)
		require.NoError(t, err)
		require.NoError(t, os.Chtimes(outFile, oldTime, oldTime))

		var outBuf bytes.Buffer
		out := func(format string, args ...any) { _, _ = fmt.Fprintf(&outBuf, format, args...) }
		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, out)
		require.NoError(t, checkApp.Run([]string{"go-enum", "--file", srcFile, "--check"}))
		assert.Contains(t, outBuf.String(), "go-enum check passed.")

		got, err := os.ReadFile(outFile)
		require.NoError(t, err)
		assert.Equal(t, expected, got)
		info, err := os.Stat(outFile)
		require.NoError(t, err)
		assert.True(t, info.ModTime().Equal(oldTime), "expected mtime %v, got %v", oldTime, info.ModTime())
	})

	t.Run("missing output file fails without creating it", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		srcFile := filepath.Join(tmpDir, "color.go")
		outFile := filepath.Join(tmpDir, "color_enum.go")
		require.NoError(t, os.WriteFile(srcFile, []byte(colorSrc), 0o644))

		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, nil)
		err := checkApp.Run([]string{"go-enum", "--file", srcFile, "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "missing")
		assert.Contains(t, err.Error(), outFile)
		assert.Contains(t, err.Error(), "without --check")
		assert.NoFileExists(t, outFile)
	})

	t.Run("stale output file fails without overwriting content or mtime", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		srcFile := filepath.Join(tmpDir, "color.go")
		outFile := filepath.Join(tmpDir, "color_enum.go")
		stale := "// stale content\n"
		require.NoError(t, os.WriteFile(srcFile, []byte(colorSrc), 0o644))
		require.NoError(t, os.WriteFile(outFile, []byte(stale), 0o644))
		require.NoError(t, os.Chtimes(outFile, oldTime, oldTime))

		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, nil)
		err := checkApp.Run([]string{"go-enum", "--file", srcFile, "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "out of date")
		assert.Contains(t, err.Error(), outFile)
		assert.Contains(t, err.Error(), "without --check")

		got, readErr := os.ReadFile(outFile)
		require.NoError(t, readErr)
		assert.Equal(t, stale, string(got))
		info, statErr := os.Stat(outFile)
		require.NoError(t, statErr)
		assert.True(t, info.ModTime().Equal(oldTime), "expected mtime %v, got %v", oldTime, info.ModTime())
	})

	t.Run("file with no enums is ignored and passes", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		srcFile := filepath.Join(tmpDir, "regular.go")
		require.NoError(t, os.WriteFile(srcFile, []byte(regularSrc), 0o644))

		var outBuf bytes.Buffer
		out := func(format string, args ...any) { _, _ = fmt.Fprintf(&outBuf, format, args...) }
		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, out)
		require.NoError(t, checkApp.Run([]string{"go-enum", "--file", srcFile, "--check"}))
		assert.Contains(t, outBuf.String(), "go-enum ignored.")
		assert.NoFileExists(t, filepath.Join(tmpDir, "regular_enum.go"))
	})

	t.Run("glob reports both missing and stale files in one error", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		require.NoError(t, os.WriteFile("color.go", []byte(colorSrc), 0o644))
		require.NoError(t, os.WriteFile("status.go", []byte(statusSrc), 0o644))
		require.NoError(t, os.WriteFile("shape.go", []byte(shapeSrc), 0o644))
		require.NoError(t, os.WriteFile("regular.go", []byte(regularSrc), 0o644))

		// Generate only color_enum.go so it is up to date.
		var genArgv rootT
		genApp, _, _ := newTestApp(&genArgv, nil)
		require.NoError(t, genApp.Run([]string{"go-enum", "--file", "color.go"}))

		// Write stale status_enum.go; leave shape_enum.go missing.
		stale := "package test\n\n// stale status\n"
		require.NoError(t, os.WriteFile("status_enum.go", []byte(stale), 0o644))

		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, nil)
		err := checkApp.Run([]string{"go-enum", "--file", "*.go", "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "status_enum.go: out of date")
		assert.Contains(t, err.Error(), "shape_enum.go: missing")
		assert.NotContains(t, err.Error(), "color_enum.go")
		assert.NotContains(t, err.Error(), "regular_enum.go")

		// Verify no files were created or overwritten.
		assert.NoFileExists(t, filepath.Join(tmpDir, "shape_enum.go"))
		gotStatus, readErr := os.ReadFile("status_enum.go")
		require.NoError(t, readErr)
		assert.Equal(t, stale, string(gotStatus))
	})

	t.Run("works with output-suffix, test files, and GOFILE", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)
		t.Setenv("GOFILE", "sample_test.go")

		require.NoError(t, os.WriteFile("sample_test.go", []byte(colorSrc), 0o644))

		var genArgv rootT
		genApp, _, _ := newTestApp(&genArgv, nil)
		require.NoError(t, genApp.Run([]string{"go-enum", "--output-suffix", "_custom"}))

		outFile := filepath.Join(tmpDir, "sample_custom_test.go")
		assert.FileExists(t, outFile)

		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, nil)
		require.NoError(t, checkApp.Run([]string{"go-enum", "--output-suffix", "_custom", "--check"}))

		require.NoError(t, os.Remove(outFile))
		err := checkApp.Run([]string{"go-enum", "--output-suffix", "_custom", "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "sample_custom_test.go: missing")
		assert.NoFileExists(t, outFile)
	})

	t.Run("ignores leading build metadata differences but detects code, tag, and blank-line changes", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		srcFile := filepath.Join(tmpDir, "color.go")
		outFile := filepath.Join(tmpDir, "color_enum.go")
		require.NoError(t, os.WriteFile(srcFile, []byte(colorSrc), 0o644))

		var genArgv rootT
		genApp, _, _ := newTestApp(&genArgv, nil)
		require.NoError(t, genApp.Run([]string{"go-enum", "--file", srcFile, "--buildtag", "custom"}))

		base, err := os.ReadFile(outFile)
		require.NoError(t, err)
		_, afterMarker, ok := strings.Cut(string(base), generatedHeaderMarker)
		require.True(t, ok)
		_, afterBuildTag, ok := strings.Cut(afterMarker, "\n\n//go:build custom\n")
		require.True(t, ok)
		bodyPart := "\n\n//go:build custom\n" + afterBuildTag

		runCheck := func(args ...string) error {
			var argv rootT
			app, _, _ := newTestApp(&argv, nil)
			return app.Run(args)
		}

		// 4 metadata lines -> passes.
		fourLine := generatedHeaderMarker + "// Version: v9.9.9\n// Revision: deadbeef\n// Build Date: 2026-01-01\n// Built By: ci" + bodyPart
		require.NoError(t, os.WriteFile(outFile, []byte(fourLine), 0o644))
		require.NoError(t, runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check"))

		// 2 metadata lines with blank line between -> passes.
		twoLine := generatedHeaderMarker + "// Version: (devel)\n\n// Built By: go install" + bodyPart
		require.NoError(t, os.WriteFile(outFile, []byte(twoLine), 0o644))
		require.NoError(t, runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check"))

		// Empty metadata lines -> passes.
		emptyMeta := generatedHeaderMarker + strings.TrimPrefix(bodyPart, "\n")
		require.NoError(t, os.WriteFile(outFile, []byte(emptyMeta), 0o644))
		require.NoError(t, runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check"))

		// Single blank between Revision and Built By (omitted Build Date) -> passes.
		revBuiltBy := generatedHeaderMarker + "// Version: v1.0.0\n// Revision: deadbeef\n\n// Built By: ci" + bodyPart
		require.NoError(t, os.WriteFile(outFile, []byte(revBuiltBy), 0o644))
		require.NoError(t, runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check"))

		// Extra blank between adjacent populated metadata lines -> fails.
		blankBetweenAdjacent := generatedHeaderMarker + "// Version: v1.0.0\n\n// Revision: deadbeef\n// Build Date: 2026-01-01\n// Built By: ci" + bodyPart
		require.NoError(t, os.WriteFile(outFile, []byte(blankBetweenAdjacent), 0o644))
		err = runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "out of date")

		// Extra second blank between non-adjacent populated metadata lines -> fails.
		extraBlankBetweenNonAdjacent := generatedHeaderMarker + "// Version: v1.0.0\n// Revision: deadbeef\n\n\n// Built By: ci" + bodyPart
		require.NoError(t, os.WriteFile(outFile, []byte(extraBlankBetweenNonAdjacent), 0o644))
		err = runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "out of date")

		// Extra blank between generated marker and Version -> fails.
		blankBeforeVersion := generatedHeaderMarker + "\n// Version: v1.0.0\n// Revision: deadbeef\n// Build Date: 2026-01-01\n// Built By: ci" + bodyPart
		require.NoError(t, os.WriteFile(outFile, []byte(blankBeforeVersion), 0o644))
		err = runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "out of date")

		// Extra blank line after metadata -> fails.
		extraBlank := generatedHeaderMarker + "// Version: v1.0.0\n" + bodyPart
		require.NoError(t, os.WriteFile(outFile, []byte(extraBlank), 0o644))
		err = runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "out of date")

		// Different build tag -> fails.
		diffTag := generatedHeaderMarker + strings.Replace(strings.TrimPrefix(bodyPart, "\n"), "//go:build custom", "//go:build other", 1)
		require.NoError(t, os.WriteFile(outFile, []byte(diffTag), 0o644))
		err = runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "out of date")

		// Added // Version: comment inside body -> fails.
		bodyComment := string(base) + "// Version: user-comment\n"
		require.NoError(t, os.WriteFile(outFile, []byte(bodyComment), 0o644))
		err = runCheck("go-enum", "--file", srcFile, "--buildtag", "custom", "--check")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "out of date")
	})

	t.Run("aggregates missing, malformed, and stale failures in one error", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		require.NoError(t, os.WriteFile("a.go", []byte(colorSrc), 0o644))
		require.NoError(t, os.WriteFile("b.go", []byte("package test\n\n// ENUM(open, closed\ntype Broken int\n"), 0o644))
		require.NoError(t, os.WriteFile("c.go", []byte(statusSrc), 0o644))
		require.NoError(t, os.WriteFile("c_enum.go", []byte("package test\n\n// stale status\n"), 0o644))

		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, nil)
		err := checkApp.Run([]string{"go-enum", "--file", "*.go", "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "go-enum --check failed:")
		assert.Contains(t, err.Error(), "a_enum.go: missing")
		assert.Contains(t, err.Error(), "b.go: failed generating enums:")
		assert.Contains(t, err.Error(), "c_enum.go: out of date")
		assert.NoFileExists(t, filepath.Join(tmpDir, "a_enum.go"))
	})

	t.Run("detects obsolete generated file without deleting it and ignores handwritten sibling", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		require.NoError(t, os.WriteFile("obsolete.go", []byte(regularSrc), 0o644))
		obsoleteOut := generatedHeaderMarker + "\npackage test\n\nconst Old = 1\n"
		require.NoError(t, os.WriteFile("obsolete_enum.go", []byte(obsoleteOut), 0o644))

		require.NoError(t, os.WriteFile("handwritten.go", []byte(regularSrc), 0o644))
		handwrittenOut := "package test\n\n// Handwritten helper\nconst Keep = 2\n"
		require.NoError(t, os.WriteFile("handwritten_enum.go", []byte(handwrittenOut), 0o644))

		var obsArgv rootT
		obsApp, _, _ := newTestApp(&obsArgv, nil)
		err := obsApp.Run([]string{"go-enum", "--file", "obsolete.go", "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "obsolete_enum.go: obsolete generated file")
		assert.FileExists(t, filepath.Join(tmpDir, "obsolete_enum.go"))

		var handArgv rootT
		handApp, _, _ := newTestApp(&handArgv, nil)
		require.NoError(t, handApp.Run([]string{"go-enum", "--file", "handwritten.go", "--check"}))
		got, readErr := os.ReadFile("handwritten_enum.go")
		require.NoError(t, readErr)
		assert.Equal(t, handwrittenOut, string(got))

		require.NoError(t, os.WriteFile("obsolete_crlf.go", []byte(regularSrc), 0o644))
		obsoleteCRLF := generatedHeaderPrefix + "\r\n\r\npackage test\r\nconst Old = 1\r\n"
		require.NoError(t, os.WriteFile("obsolete_crlf_enum.go", []byte(obsoleteCRLF), 0o644))

		var crlfArgv rootT
		crlfApp, _, _ := newTestApp(&crlfArgv, nil)
		err = crlfApp.Run([]string{"go-enum", "--file", "obsolete_crlf.go", "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "obsolete_crlf_enum.go: obsolete generated file")
		assert.FileExists(t, filepath.Join(tmpDir, "obsolete_crlf_enum.go"))
	})

	t.Run("unmatched file glob fails in check mode but succeeds in normal mode", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)

		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, nil)
		err := checkApp.Run([]string{"go-enum", "--file", "missing*.go", "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "no files matched pattern")
		assert.Contains(t, err.Error(), "--file/-f")

		var genArgv rootT
		genApp, _, _ := newTestApp(&genArgv, nil)
		require.NoError(t, genApp.Run([]string{"go-enum", "--file", "missing*.go"}))
	})

	t.Run("unmatched template glob fails in check mode even when output matches builtins", func(t *testing.T) {
		unsetEnvForTest(t, "GOFILE")
		tmpDir := t.TempDir()
		t.Chdir(tmpDir)
		require.NoError(t, os.WriteFile("color.go", []byte(colorSrc), 0o644))

		var genArgv rootT
		genApp, _, _ := newTestApp(&genArgv, nil)
		require.NoError(t, genApp.Run([]string{"go-enum", "--file", "color.go"}))

		var checkArgv rootT
		checkApp, _, _ := newTestApp(&checkArgv, nil)
		err := checkApp.Run([]string{"go-enum", "--file", "color.go", "--template", "missing*.tmpl", "--check"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "matched no files")
		assert.Contains(t, err.Error(), "--template/-t")
	})
}

func TestCheckModeSubprocessExitCode(t *testing.T) {
	unsetEnvForTest(t, "GOFILE")
	repoDir, err := os.Getwd()
	require.NoError(t, err)

	tmpDir := t.TempDir()
	binName := "go-enum"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(tmpDir, binName)
	buildCmd := exec.CommandContext(t.Context(), "go", "build", "-o", binPath, ".")
	buildCmd.Dir = repoDir
	buildCmd.Env = append(os.Environ(), "GOWORK=off")
	buildOut, err := buildCmd.CombinedOutput()
	require.NoError(t, err, "build failed: %s", buildOut)

	srcFile := filepath.Join(tmpDir, "color.go")
	outFile := filepath.Join(tmpDir, "color_enum.go")
	require.NoError(t, os.WriteFile(srcFile, []byte("package test\n\n// ENUM(Red, Blue)\ntype Color int\n"), 0o644))

	// Missing -> non-zero exit code without creating output.
	checkMissing := exec.CommandContext(t.Context(), binPath, "--file", srcFile, "--check")
	missingOut, err := checkMissing.CombinedOutput()
	require.Error(t, err, "expected non-zero exit for missing file, output: %s", missingOut)
	assert.Contains(t, string(missingOut), "missing")
	assert.NoFileExists(t, outFile)

	// Generate -> exit code 0.
	genCmd := exec.CommandContext(t.Context(), binPath, "--file", srcFile)
	genOut, err := genCmd.CombinedOutput()
	require.NoError(t, err, "generate failed: %s", genOut)
	assert.FileExists(t, outFile)

	// Up to date -> exit code 0.
	checkOK := exec.CommandContext(t.Context(), binPath, "--file", srcFile, "--check")
	okOut, err := checkOK.CombinedOutput()
	require.NoError(t, err, "expected zero exit for up-to-date file, output: %s", okOut)

	// Stale -> non-zero exit code without overwriting.
	stale := "// stale\n"
	require.NoError(t, os.WriteFile(outFile, []byte(stale), 0o644))
	checkStale := exec.CommandContext(t.Context(), binPath, "--file", srcFile, "--check")
	staleOut, err := checkStale.CombinedOutput()
	require.Error(t, err, "expected non-zero exit for stale file, output: %s", staleOut)
	assert.Contains(t, string(staleOut), "out of date")

	got, readErr := os.ReadFile(outFile)
	require.NoError(t, readErr)
	assert.Equal(t, stale, string(got))
}
