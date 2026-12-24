package generator

import (
	"go/parser"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateEnumDuplicateEmittedNames(t *testing.T) {
	t.Run("rejects colliding and duplicate serialized names", func(t *testing.T) {
		cases := []struct {
			name        string
			src         string
			opts        []Option
			errContains []string
		}{
			{
				name:        "numeric unicode forcelower collision",
				src:         "package p\n// ENUM(Ⱥ, B, İ, I)\ntype Uni int\n",
				opts:        []Option{WithForceLower()},
				errContains: []string{`enum "Uni"`, `duplicate serialized name "i"`, "Uniİ", "UniI"},
			},
			{
				name:        "numeric forcelower ASCII collision",
				src:         "package p\n// ENUM(Foo, foo)\ntype Dup int\n",
				opts:        []Option{WithForceLower()},
				errContains: []string{`enum "Dup"`, `duplicate serialized name "foo"`, "DupFoo", "DupFoo"},
			},
			{
				name:        "numeric forceupper collision",
				src:         "package p\n// ENUM(a, A)\ntype Up int\n",
				opts:        []Option{WithForceUpper()},
				errContains: []string{`enum "Up"`, `duplicate serialized name "A"`},
			},
			{
				name:        "numeric nocase collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype NC int\n",
				opts:        []Option{WithCaseInsensitiveParse()},
				errContains: []string{`enum "NC"`, `colliding case-insensitive name "foo"`, "NCFoo", "NCFOO"},
			},
			{
				name:        "numeric lowercase variant collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype LC int\n",
				opts:        []Option{WithLowercaseVariant()},
				errContains: []string{`enum "LC"`, `colliding case-insensitive name "foo"`, "LCFoo", "LCFOO"},
			},
			{
				name:        "numeric exact duplicate without case flags",
				src:         "package p\n// ENUM(dup, dup)\ntype Exact int\n",
				errContains: []string{`enum "Exact"`, `duplicate serialized name "dup"`},
			},
			{
				name:        "string exact duplicate value",
				src:         "package p\n// ENUM(A=\"same\", B=\"same\")\ntype StrDup string\n",
				errContains: []string{`enum "StrDup"`, `duplicate serialized name "same"`, "StrDupA", "StrDupB"},
			},
			{
				name:        "string nocase collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype StrNC string\n",
				opts:        []Option{WithCaseInsensitiveParse()},
				errContains: []string{`enum "StrNC"`, `colliding case-insensitive name "foo"`},
			},
			{
				name:        "string lowercase variant collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype StrLC string\n",
				opts:        []Option{WithLowercaseVariant()},
				errContains: []string{`enum "StrLC"`, `colliding case-insensitive name "foo"`},
			},
			{
				name:        "string noparse nocase still rejects collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype StrNP string\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse()},
				errContains: []string{`enum "StrNP"`, `colliding case-insensitive name "foo"`},
			},
			{
				name:        "numeric forcelower noparse still rejects exact duplicate",
				src:         "package p\n// ENUM(İ, I)\ntype NumNP int\n",
				opts:        []Option{WithForceLower(), WithNoParse()},
				errContains: []string{`enum "NumNP"`, `duplicate serialized name "i"`},
			},
			{
				name:        "numeric noparse nocase mustparse collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithMustParse()},
				errContains: []string{`enum "Num"`, `colliding case-insensitive name "foo"`, "NumFoo", "NumFOO"},
			},
			{
				name:        "numeric noparse nocase marshal collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithMarshal()},
				errContains: []string{`enum "Num"`, `colliding case-insensitive name "foo"`, "NumFoo", "NumFOO"},
			},
			{
				name:        "numeric noparse nocase sql collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithSQLDriver()},
				errContains: []string{`enum "Num"`, `colliding case-insensitive name "foo"`, "NumFoo", "NumFOO"},
			},
			{
				name:        "string noparse nocase sqlint collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Str string\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithSQLInt()},
				errContains: []string{`enum "Str"`, `colliding case-insensitive name "foo"`, "StrFoo", "StrFOO"},
			},
			{
				name:        "mixed noparse nocase sqlint rejects colliding string enum while allowing numeric",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n// ENUM(Bar, BAR)\ntype Str string\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithSQLInt()},
				errContains: []string{`enum "Str"`, `colliding case-insensitive name "bar"`, "StrBar", "StrBAR"},
			},
			{
				name:        "numeric noparse nocase sqlnullstr collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithSQLNullStr()},
				errContains: []string{`enum "Num"`, `colliding case-insensitive name "foo"`, "NumFoo", "NumFOO"},
			},
			{
				name:        "numeric noparse nocase sqlnullint collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithSQLNullInt()},
				errContains: []string{`enum "Num"`, `colliding case-insensitive name "foo"`, "NumFoo", "NumFOO"},
			},
			{
				name:        "numeric noparse nocase flag collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithFlag()},
				errContains: []string{`enum "Num"`, `colliding case-insensitive name "foo"`, "NumFoo", "NumFOO"},
			},
			{
				name:        "numeric noparse lowercase variant marshal collision",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n",
				opts:        []Option{WithNoParse(), WithLowercaseVariant(), WithMarshal()},
				errContains: []string{`enum "Num"`, `colliding case-insensitive name "foo"`, "NumFoo", "NumFOO"},
			},
			{
				name:        "mixed noparse nocase rejects colliding string enum while allowing numeric",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n// ENUM(Bar, BAR)\ntype Str string\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse()},
				errContains: []string{`enum "Str"`, `colliding case-insensitive name "bar"`, "StrBar", "StrBAR"},
			},
			{
				name:        "mixed noparse nocase marshal rejects colliding numeric enum",
				src:         "package p\n// ENUM(Foo, FOO)\ntype Num int\n// ENUM(Bar, Baz)\ntype Str string\n",
				opts:        []Option{WithNoParse(), WithCaseInsensitiveParse(), WithMarshal()},
				errContains: []string{`enum "Num"`, `colliding case-insensitive name "foo"`, "NumFoo", "NumFOO"},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				f, err := parser.ParseFile(g.fileSet, "test.go", tc.src, parser.ParseComments)
				require.NoError(t, err)
				out, err := g.Generate(f)
				require.Error(t, err)
				assert.Nil(t, out)
				for _, want := range tc.errContains {
					assert.Contains(t, err.Error(), want)
				}
			})
		}
	})

	t.Run("allows non-colliding declarations", func(t *testing.T) {
		cases := []struct {
			name string
			src  string
			opts []Option
		}{
			{
				name: "numeric distinct case without case flags",
				src:  "package p\n// ENUM(Foo, FOO)\ntype Dist int\n",
			},
			{
				name: "numeric distinct case with noparse and nocase",
				src:  "package p\n// ENUM(Foo, FOO)\ntype DistNP int\n",
				opts: []Option{WithNoParse(), WithCaseInsensitiveParse()},
			},
			{
				name: "numeric distinct case with noparse nocase and sqlint",
				src:  "package p\n// ENUM(Foo, FOO)\ntype DistNPSQLInt int\n",
				opts: []Option{WithNoParse(), WithCaseInsensitiveParse(), WithSQLInt()},
			},
			{
				name: "numeric multiple skip placeholders",
				src:  "package p\n// ENUM(A, _, B, _)\ntype Skips int\n",
			},
			{
				name: "string distinct case without case flags",
				src:  "package p\n// ENUM(A=\"foo\", B=\"FOO\")\ntype StrDist string\n",
			},
			{
				name: "non-colliding with forcelower and nocase",
				src:  "package p\n// ENUM(Alpha, Beta, Gamma)\ntype Clean int\n",
				opts: []Option{WithForceLower(), WithCaseInsensitiveParse()},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				f, err := parser.ParseFile(g.fileSet, "test.go", tc.src, parser.ParseComments)
				require.NoError(t, err)
				out, err := g.Generate(f)
				require.NoError(t, err)
				assert.NotEmpty(t, out)
			})
		}
	})

	t.Run("GenerateFromFile fails cleanly without emitting broken code", func(t *testing.T) {
		dir := t.TempDir()
		srcFile := filepath.Join(dir, "uni.go")
		require.NoError(t, os.WriteFile(srcFile, []byte("package p\n// ENUM(Ⱥ, B, İ, I)\ntype Uni int\n"), 0o600))

		g := NewGenerator(WithForceLower())
		out, err := g.GenerateFromFile(srcFile)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), `duplicate serialized name "i"`)
	})

	t.Run("emittedEnumName falls back to Name when RawName is empty", func(t *testing.T) {
		ev := EnumValue{Name: "Alpha", RawName: ""}
		assert.Equal(t, "alpha", emittedEnumName("int", ev, true, false))
		assert.Equal(t, "ALPHA", emittedEnumName("int", ev, false, true))
		assert.Equal(t, "Alpha", emittedEnumName("int", ev, false, false))
	})

	t.Run("mixed noparse nocase allows numeric collision with distinct string enum", func(t *testing.T) {
		src := "package p\n// ENUM(Foo, FOO)\ntype Num int\n// ENUM(Bar, Baz)\ntype Str string\n"
		g := NewGenerator(WithNoParse(), WithCaseInsensitiveParse())
		f, err := parser.ParseFile(g.fileSet, "mixed.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		require.NotEmpty(t, out)
		generated := string(out)
		assert.NotContains(t, generated, "_NumValue")
		assert.Contains(t, generated, "_StrValue")
	})

	t.Run("mixed noparse nocase sqlint allows numeric collision with distinct string enum", func(t *testing.T) {
		src := "package p\n// ENUM(Foo, FOO)\ntype Num int\n// ENUM(Bar, Baz)\ntype Str string\n"
		g := NewGenerator(WithNoParse(), WithCaseInsensitiveParse(), WithSQLInt())
		f, err := parser.ParseFile(g.fileSet, "mixed.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		require.NotEmpty(t, out)
		generated := string(out)
		assert.NotContains(t, generated, "_NumValue")
		assert.NotContains(t, generated, "parseNum(")
		assert.Contains(t, generated, "_StrValue")
		assert.Contains(t, generated, "parseStr(")
	})

	t.Run("exported template helpers preserve signatures and default offset behavior", func(t *testing.T) {
		e := Enum{
			Name: "Sample",
			Type: "int",
			Values: []EnumValue{
				{RawName: "ⱥb", Name: "Ⱥb", PrefixedName: "SampleȺb"},
				{RawName: "B", Name: "B", PrefixedName: "SampleB"},
			},
		}
		var (
			mapFn   func(Enum) (string, error)
			unmapFn func(Enum, bool) (string, error)
			nameFn  func(Enum) (string, error)
		)
		mapFn, unmapFn, nameFn = Mapify, Unmapify, Namify

		mapped, err := mapFn(e)
		require.NoError(t, err)
		assert.Contains(t, mapped, "SampleȺb: _SampleName[0:4]")
		assert.Contains(t, mapped, "SampleB: _SampleName[4:5]")

		unmapped, err := unmapFn(e, false)
		require.NoError(t, err)
		assert.Contains(t, unmapped, "_SampleName[0:4]: SampleȺb")
		assert.Contains(t, unmapped, "_SampleName[4:5]: SampleB")

		names, err := nameFn(e)
		require.NoError(t, err)
		assert.Contains(t, names, "_SampleName[0:4]")
		assert.Contains(t, names, "_SampleName[4:5]")
	})
}

func TestUnicodeForceCaseOffsets(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		opts  []Option
		tests string
	}{
		{
			name: "forcelower expanding UTF-8 byte length",
			src: `package uni

// ENUM(Ⱥb, B, C)
type UniLower int
`,
			opts: []Option{WithForceLower(), WithNames(), WithCaseInsensitiveParse()},
			tests: `package uni

import (
	"slices"
	"testing"
)

func TestUniLower(t *testing.T) {
	if got := UniLowerȺb.String(); got != "ⱥb" {
		t.Errorf("UniLowerȺb.String() = %q, want %q", got, "ⱥb")
	}
	if got := UniLowerB.String(); got != "b" {
		t.Errorf("UniLowerB.String() = %q, want %q", got, "b")
	}
	if got := UniLowerC.String(); got != "c" {
		t.Errorf("UniLowerC.String() = %q, want %q", got, "c")
	}
	wantNames := []string{"ⱥb", "b", "c"}
	if got := UniLowerNames(); !slices.Equal(got, wantNames) {
		t.Errorf("UniLowerNames() = %q, want %q", got, wantNames)
	}
	for input, want := range map[string]UniLower{
		"ⱥb": UniLowerȺb,
		"Ⱥb": UniLowerȺb,
		"b":  UniLowerB,
		"B":  UniLowerB,
		"c":  UniLowerC,
		"C":  UniLowerC,
	} {
		got, err := ParseUniLower(input)
		if err != nil || got != want {
			t.Errorf("ParseUniLower(%q) = %v, %v, want %v, nil", input, got, err, want)
		}
	}
}
`,
		},
		{
			name: "forceupper shrinking UTF-8 byte length",
			src: `package uni

// ENUM(ⱥb, B, C)
type UniUpper int
`,
			opts: []Option{WithForceUpper(), WithNames(), WithCaseInsensitiveParse()},
			tests: `package uni

import (
	"slices"
	"testing"
)

func TestUniUpper(t *testing.T) {
	if got := UniUpperȺb.String(); got != "ȺB" {
		t.Errorf("UniUpperȺb.String() = %q, want %q", got, "ȺB")
	}
	if got := UniUpperB.String(); got != "B" {
		t.Errorf("UniUpperB.String() = %q, want %q", got, "B")
	}
	if got := UniUpperC.String(); got != "C" {
		t.Errorf("UniUpperC.String() = %q, want %q", got, "C")
	}
	wantNames := []string{"ȺB", "B", "C"}
	if got := UniUpperNames(); !slices.Equal(got, wantNames) {
		t.Errorf("UniUpperNames() = %q, want %q", got, wantNames)
	}
	for input, want := range map[string]UniUpper{
		"ȺB": UniUpperȺb,
		"Ⱥb": UniUpperȺb,
		"ⱥb": UniUpperȺb,
		"ⱥB": UniUpperȺb,
		"B":  UniUpperB,
		"b":  UniUpperB,
		"C":  UniUpperC,
		"c":  UniUpperC,
	} {
		got, err := ParseUniUpper(input)
		if err != nil || got != want {
			t.Errorf("ParseUniUpper(%q) = %v, %v, want %v, nil", input, got, err, want)
		}
	}
}
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGenerator(tc.opts...)
			f, err := parser.ParseFile(g.fileSet, "uni.go", tc.src, parser.ParseComments)
			require.NoError(t, err)
			out, err := g.Generate(f)
			require.NoError(t, err)

			dir := t.TempDir()
			for name, contents := range map[string]string{
				"go.mod":      "module uni\n\ngo 1.26.0\n",
				"uni.go":      tc.src,
				"uni_enum.go": string(out),
				"uni_test.go": tc.tests,
			} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600))
			}

			cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
			cmd.Dir = dir
			cmd.Env = append(cmd.Environ(), "GOWORK=off")
			result, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", result)
		})
	}
}

func TestCustomTemplateLegacyHelpersFollowForceCase(t *testing.T) {
	tmplPath := filepath.Join(t.TempDir(), "custom.tmpl")
	const tmplContent = `var _Custom{{.enum.Name}}Map = {{ mapify .enum }}
var _Custom{{.enum.Name}}Value = {{ unmapify .enum .lowercase }}
var _Custom{{.enum.Name}}Names = {{ namify .enum }}
`
	require.NoError(t, os.WriteFile(tmplPath, []byte(tmplContent), 0o600))

	cases := []struct {
		name       string
		enumName   string
		src        string
		opts       []Option
		wantConst  string
		wantSlices []string
		banSlices  []string
	}{
		{
			name:       "forceupper aligns legacy helpers",
			enumName:   "Upper",
			src:        "package p\n// ENUM(ⱥb, ȿ)\ntype Upper int\n",
			opts:       []Option{WithForceUpper(), WithTemplates(tmplPath)},
			wantConst:  `const _UpperName = "ȺBⱾ"`,
			wantSlices: []string{"_UpperName[0:3]", "_UpperName[3:6]"},
			banSlices:  []string{"_UpperName[0:4]", "_UpperName[4:6]"},
		},
		{
			name:       "forcelower aligns legacy helpers",
			enumName:   "Lower",
			src:        "package p\n// ENUM(Ⱥb, B, C)\ntype Lower int\n",
			opts:       []Option{WithForceLower(), WithTemplates(tmplPath)},
			wantConst:  `const _LowerName = "ⱥbbc"`,
			wantSlices: []string{"_LowerName[0:4]", "_LowerName[4:5]", "_LowerName[5:6]"},
			banSlices:  []string{"_LowerName[0:3]", "_LowerName[3:4]"},
		},
		{
			name:       "default case keeps raw name offsets",
			enumName:   "Raw",
			src:        "package p\n// ENUM(ⱥb, ȿ)\ntype Raw int\n",
			opts:       []Option{WithTemplates(tmplPath)},
			wantConst:  `const _RawName = "ⱥbȿ"`,
			wantSlices: []string{"_RawName[0:4]", "_RawName[4:6]"},
			banSlices:  []string{"_RawName[0:3]", "_RawName[3:6]"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGenerator(tc.opts...)
			f, err := parser.ParseFile(g.fileSet, "custom.go", tc.src, parser.ParseComments)
			require.NoError(t, err)
			out, err := g.Generate(f)
			require.NoError(t, err)

			generated := string(out)
			assert.Contains(t, generated, tc.wantConst)

			for _, varDecl := range []string{
				"var _Custom" + tc.enumName + "Map =",
				"var _Custom" + tc.enumName + "Value =",
				"var _Custom" + tc.enumName + "Names =",
			} {
				_, rest, ok := strings.Cut(generated, varDecl)
				require.True(t, ok, "missing %s in generated output", varDecl)
				block, _, ok := strings.Cut(rest, "}")
				require.True(t, ok, "unterminated block for %s", varDecl)
				for _, want := range tc.wantSlices {
					assert.Contains(t, block, want, "block %s missing slice %s", varDecl, want)
				}
				for _, ban := range tc.banSlices {
					assert.NotContains(t, block, ban, "block %s unexpectedly contains slice %s", varDecl, ban)
				}
			}
		})
	}
}

