package generator_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/abice/go-enum/generator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func boolPtr(v bool) *bool    { return &v }
func strPtr(v string) *string { return &v }
func slicePtr(v ...string) *[]string {
	s := append([]string(nil), v...)
	return &s
}

func TestDiscoverConfigFile(t *testing.T) {
	t.Run("discovers config in parent directory up to repo boundary", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o600))
		cfgPath := filepath.Join(root, ".go-enum.yaml")
		require.NoError(t, os.WriteFile(cfgPath, []byte("defaults:\n  marshal: true\n"), 0o600))

		nested := filepath.Join(root, "internal", "api", "models")
		require.NoError(t, os.MkdirAll(nested, 0o755))
		srcFile := filepath.Join(nested, "status.go")
		require.NoError(t, os.WriteFile(srcFile, []byte("package models\n"), 0o600))

		found, err := generator.DiscoverConfigFile(srcFile)
		require.NoError(t, err)
		assert.Equal(t, cfgPath, found)
	})

	t.Run("stops at go.mod boundary and does not escape parent repo", func(t *testing.T) {
		outer := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(outer, ".go-enum.yaml"), []byte("defaults:\n  marshal: true\n"), 0o600))

		inner := filepath.Join(outer, "subrepo")
		nested := filepath.Join(inner, "pkg")
		require.NoError(t, os.MkdirAll(nested, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(inner, "go.mod"), []byte("module example.com/sub\n"), 0o600))

		found, err := generator.DiscoverConfigFile(nested)
		require.NoError(t, err)
		assert.Empty(t, found)
	})

	t.Run("supports .go-enum.yml alternate name", func(t *testing.T) {
		root := t.TempDir()
		cfgPath := filepath.Join(root, ".go-enum.yml")
		require.NoError(t, os.WriteFile(cfgPath, []byte("defaults:\n  names: true\n"), 0o600))

		found, err := generator.DiscoverConfigFile(root)
		require.NoError(t, err)
		assert.Equal(t, cfgPath, found)
	})

	t.Run("rejects ambiguous .go-enum.yaml and .go-enum.yml in same directory", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, ".go-enum.yaml"), []byte(""), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, ".go-enum.yml"), []byte(""), 0o600))

		_, err := generator.DiscoverConfigFile(root)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ambiguous config")
	})
}

func TestParseFileConfigValidation(t *testing.T) {
	t.Run("empty or comment-only file succeeds", func(t *testing.T) {
		fc, err := generator.ParseFileConfig([]byte("# comment only\n"), "/repo")
		require.NoError(t, err)
		require.NotNil(t, fc)
	})

	invalidCases := []struct {
		name        string
		yaml        string
		errContains string
	}{
		{
			name:        "unknown top-level key",
			yaml:        "unknown_key: true\n",
			errContains: "not found",
		},
		{
			name:        "unknown key in defaults",
			yaml:        "defaults:\n  marshl: true\n",
			errContains: "not found",
		},
		{
			name:        "file-scoped key rejected in enums override",
			yaml:        "enums:\n  Status:\n    output_suffix: _custom\n",
			errContains: "not found",
		},
		{
			name:        "templates rejected in enums override",
			yaml:        "enums:\n  Status:\n    templates: [a.tmpl]\n",
			errContains: "not found",
		},
		{
			name:        "empty match in paths",
			yaml:        "paths:\n  - match: \"\"\n    marshal: true\n",
			errContains: "match pattern must not be empty",
		},
		{
			name:        "invalid glob segment in paths",
			yaml:        "paths:\n  - match: \"internal/[bad/*.go\"\n    marshal: true\n",
			errContains: "invalid glob segment",
		},
		{
			name:        "invalid initialism in defaults",
			yaml:        "defaults:\n  initialisms: [http]\n",
			errContains: "invalid initialism",
		},
		{
			name:        "multiple YAML documents rejected",
			yaml:        "defaults:\n  marshal: true\n---\ndefaults:\n  sql: true\n",
			errContains: "multiple YAML documents",
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := generator.ParseFileConfig([]byte(tc.yaml), "/repo")
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.errContains)
		})
	}
}

func TestFileConfigLayeredPrecedence(t *testing.T) {
	repoDir := t.TempDir()
	raw := `
defaults:
  marshal: true
  names: true
  nocase: true
  output_suffix: _gen
  initialisms: [ID, URL]
  templates: [templates/base.tmpl]

paths:
  - match: "internal/api/**"
    sql: true
    names: false
    output_suffix: _api_enum
  - match: "internal/api/v2/*.go"
    sqlnullstr: true
    templates: [templates/v2.tmpl]

enums:
  OrderStatus:
    sql: false
    values: true
    nocase: false
    initialisms: [HTTP]
`
	fc, err := generator.ParseFileConfig([]byte(raw), repoDir)
	require.NoError(t, err)

	targetFile := filepath.Join(repoDir, "internal", "api", "v2", "order.go")
	cliOverrides := generator.OptionSet{
		EnumOptionSet: generator.EnumOptionSet{
			Marshal: boolPtr(false), // CLI explicitly disables marshal, beating defaults
			Values:  boolPtr(false), // CLI explicitly disables values, beating enums.OrderStatus
		},
		OutputSuffix: strPtr("_cli"), // CLI beats path override and defaults
	}

	resolved, err := fc.Resolve(targetFile, cliOverrides)
	require.NoError(t, err)

	// File-level: built-in < defaults < paths[0] < paths[1] < CLI.
	assert.False(t, resolved.Config.Marshal, "CLI --marshal=false must beat defaults.marshal=true")
	assert.False(t, resolved.Config.Names, "paths[0].names=false must beat defaults.names=true")
	assert.True(t, resolved.Config.SQL, "paths[0].sql=true must apply")
	assert.True(t, resolved.Config.SQLNullStr, "paths[1].sqlnullstr=true must apply")
	assert.True(t, resolved.Config.CaseInsensitive, "defaults.nocase=true inherited")
	assert.True(t, resolved.Config.LowercaseLookup, "defaults.nocase=true enables LowercaseLookup")
	assert.Equal(t, []string{"ID", "URL"}, resolved.Config.Initialisms)
	assert.Equal(t, []string{filepath.Join(repoDir, "templates", "v2.tmpl")}, resolved.Config.TemplateFileNames)
	assert.Equal(t, "_cli", resolved.OutputSuffix)

	// Per-enum: built-in < defaults < paths[0] < paths[1] < enums.OrderStatus < CLI.
	orderCfg, ok := resolved.Config.EnumOverrides["OrderStatus"]
	require.True(t, ok)
	assert.False(t, orderCfg.Marshal, "CLI --marshal=false must beat defaults")
	assert.False(t, orderCfg.Values, "CLI --values=false must beat enums.OrderStatus.values=true")
	assert.False(t, orderCfg.SQL, "enums.OrderStatus.sql=false must beat paths[0].sql=true")
	assert.True(t, orderCfg.SQLNullStr, "paths[1].sqlnullstr=true inherited by enum")
	assert.False(t, orderCfg.CaseInsensitive, "enums.OrderStatus.nocase=false must beat defaults.nocase=true")
	assert.False(t, orderCfg.LowercaseLookup, "disabling nocase must not leak LowercaseLookup=true")
	assert.Equal(t, []string{"HTTP"}, orderCfg.Initialisms, "enums.OrderStatus.initialisms must beat defaults")

	// Unmatched file should not receive path overrides.
	otherFile := filepath.Join(repoDir, "pkg", "misc", "color.go")
	otherResolved, err := fc.Resolve(otherFile, generator.OptionSet{})
	require.NoError(t, err)
	assert.True(t, otherResolved.Config.Marshal)
	assert.True(t, otherResolved.Config.Names)
	assert.False(t, otherResolved.Config.SQL)
	assert.False(t, otherResolved.Config.SQLNullStr)
	assert.Equal(t, "_gen", otherResolved.OutputSuffix)
	assert.Equal(t, []string{filepath.Join(repoDir, "templates", "base.tmpl")}, otherResolved.Config.TemplateFileNames)

	// CLI template paths remain as provided (not rewritten relative to configDir).
	cliTmplResolved, err := fc.Resolve(otherFile, generator.OptionSet{
		Templates: slicePtr("local.tmpl"),
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"local.tmpl"}, cliTmplResolved.Config.TemplateFileNames)
}

func TestGenerateWithPerEnumOverrides(t *testing.T) {
	const src = `package mixed

// ENUM(pending, user_id_check)
type Status string

// ENUM(Low, High)
type Priority int
`
	repoDir := t.TempDir()
	raw := `
defaults:
  marshal: true
enums:
  Status:
    names: true
    initialisms: [ID]
  Priority:
    marshal: false
    noprefix: true
    forcelower: true
    flag: true
`
	fc, err := generator.ParseFileConfig([]byte(raw), repoDir)
	require.NoError(t, err)

	resolved, err := fc.Resolve(filepath.Join(repoDir, "mixed.go"), generator.OptionSet{})
	require.NoError(t, err)

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "mixed.go", src, parser.ParseComments)
	require.NoError(t, err)

	g := generator.NewGeneratorWithConfig(resolved.Config)
	out, err := g.Generate(file)
	require.NoError(t, err)
	require.NotEmpty(t, out)

	// Verify output is valid formatted Go with clean imports.
	genFset := token.NewFileSet()
	_, err = parser.ParseFile(genFset, "mixed_enum.go", out, parser.ParseComments)
	require.NoError(t, err)

	outStr := string(out)
	// Status got marshal + names + initialisms=[ID].
	assert.Contains(t, outStr, "StatusUserIDCheck Status = \"user_id_check\"")
	assert.Contains(t, outStr, "func StatusNames() []string")
	assert.Contains(t, outStr, "func (x Status) MarshalText() ([]byte, error)")
	assert.NotContains(t, outStr, "func (x *Status) Type() string")

	// Priority got marshal=false + noprefix + forcelower + flag.
	assert.Contains(t, outStr, "Low Priority = iota")
	assert.Contains(t, outStr, `const _PriorityName = "lowhigh"`)
	assert.Contains(t, outStr, "func (x *Priority) Type() string")
	assert.NotContains(t, outStr, "func (x Priority) MarshalText()")
	assert.NotContains(t, outStr, "func PriorityNames()")
}

func TestPerEnumIncompatibleFlagsError(t *testing.T) {
	const src = `package bad

// ENUM(a, b)
type BadEnum int
`
	repoDir := t.TempDir()
	fc, err := generator.ParseFileConfig([]byte(`
defaults:
  noparse: true
enums:
  BadEnum:
    mustparse: true
`), repoDir)
	require.NoError(t, err)

	resolved, err := fc.Resolve(filepath.Join(repoDir, "bad.go"), generator.OptionSet{})
	require.NoError(t, err)

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "bad.go", src, parser.ParseComments)
	require.NoError(t, err)

	g := generator.NewGeneratorWithConfig(resolved.Config)
	_, err = g.Generate(file)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--noparse and --mustparse are incompatible")
}
