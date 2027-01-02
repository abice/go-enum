package generator

import (
	"go/parser"
	"go/token"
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

// TestCollectUnboundSelectorQualifiers verifies lexical-scope tracking across
// Go declarations, signatures, control flow, and selectors so only unbound
// exported package qualifiers are returned.
func TestCollectUnboundSelectorQualifiers(t *testing.T) {
	cases := map[string]struct {
		src  string
		want map[string]bool
	}{
		"method receiver shadows body only": {
			src:  "package p\nfunc (HTTP worker) probe() { _ = HTTP.Field }\n",
			want: map[string]bool{},
		},
		"method receiver does not shadow param or result": {
			src:  "package p\nfunc (HTTP worker) probe(x HTTP.Request) HTTP.Cookie { _ = HTTP.Field }\n",
			want: map[string]bool{"HTTP": true},
		},
		"method receiver does not shadow param type": {
			src:  "package p\nfunc (HTTP worker) probe(x HTTP.Request) { _ = HTTP.Field }\n",
			want: map[string]bool{"HTTP": true},
		},
		"func lit shadows body but not signature": {
			src:  "package p\nvar _ = func(x HTTP.Cookie) (HTTP int) { _ = HTTP.Field; return 0 }\n",
			want: map[string]bool{"HTTP": true},
		},
		"func lit shadows body only": {
			src:  "package p\nvar _ = func(HTTP struct{ Field int }) { _ = HTTP.Field }\n",
			want: map[string]bool{},
		},
		"generic func type params": {
			src:  "package p\nfunc f[T HTTP.Handler](x T) {}\n",
			want: map[string]bool{"HTTP": true},
		},
		"generic type spec": {
			src:  "package p\ntype Box[HTTP any] struct{ X HTTP }\n",
			want: map[string]bool{},
		},
		"local var RHS before binding": {
			src:  "package p\nfunc f() { var HTTP = HTTP.DefaultClient; _ = HTTP.Field }\n",
			want: map[string]bool{"HTTP": true},
		},
		"local var shadows subsequent use": {
			src:  "package p\nfunc f() { var HTTP struct{ Field int }; _ = HTTP.Field }\n",
			want: map[string]bool{},
		},
		"local const shadows subsequent use": {
			src:  "package p\nfunc f() { const HTTP = 1; _ = HTTP.Field }\n",
			want: map[string]bool{},
		},
		"local type shadows subsequent use": {
			src:  "package p\nfunc f() { type HTTP struct{ Field int }; _ = HTTP.Field }\n",
			want: map[string]bool{},
		},
		"assign RHS before define": {
			src:  "package p\nfunc f() { HTTP := HTTP.MethodGet; _ = HTTP.Field }\n",
			want: map[string]bool{"HTTP": true},
		},
		"assign non-define LHS selector": {
			src:  "package p\nfunc f() { HTTP.DefaultClient = nil }\n",
			want: map[string]bool{"HTTP": true},
		},
		"if init shadows cond body and else": {
			src:  "package p\nfunc f() { if HTTP := s(); HTTP.A { _ = HTTP.B } else { _ = HTTP.C } }\n",
			want: map[string]bool{},
		},
		"for init shadows cond post and body": {
			src:  "package p\nfunc f() { for HTTP := s(); HTTP.A; HTTP.B() { _ = HTTP.C } }\n",
			want: map[string]bool{},
		},
		"range RHS before define": {
			src:  "package p\nfunc f() { for HTTP := range HTTP.Items { _ = HTTP.A } }\n",
			want: map[string]bool{"HTTP": true},
		},
		"range non-define LHS selector": {
			src:  "package p\nfunc f(items []int) { for HTTP.A = range items {} }\n",
			want: map[string]bool{"HTTP": true},
		},
		"range shadows value in body": {
			src:  "package p\nfunc f(items []s) { for _, HTTP := range items { _ = HTTP.A } }\n",
			want: map[string]bool{},
		},
		"switch init shadows tag and case": {
			src:  "package p\nfunc f() { switch HTTP := s(); HTTP.A { case HTTP.B: _ = HTTP.C } }\n",
			want: map[string]bool{},
		},
		"case-local binding does not leak to next case": {
			src:  "package p\nfunc f(x int) { switch x { case 1: HTTP := s(); _ = HTTP.A; case 2: _ = HTTP.B } }\n",
			want: map[string]bool{"HTTP": true},
		},
		"type switch guard unbound in case list": {
			src:  "package p\nfunc f(x any) { switch HTTP := x.(type) { case HTTP.Handler: _ = HTTP.MethodGet } }\n",
			want: map[string]bool{"HTTP": true},
		},
		"type switch guard shadows body only": {
			src:  "package p\nfunc f(x any) { switch HTTP := x.(type) { case s: _ = HTTP.A } }\n",
			want: map[string]bool{},
		},
		"type switch without assign": {
			src:  "package p\nfunc f(x any) { switch x.(type) { case HTTP.Handler: } }\n",
			want: map[string]bool{"HTTP": true},
		},
		"select comm shadows body only": {
			src:  "package p\nfunc f(ch chan s) { select { case HTTP := <-ch: _ = HTTP.A } }\n",
			want: map[string]bool{},
		},
		"select comm RHS before bind": {
			src:  "package p\nfunc f() { select { case HTTP := <-HTTP.Ch: _ = HTTP.A } }\n",
			want: map[string]bool{"HTTP": true},
		},
		"chained selector uses root qualifier": {
			src:  "package p\nvar _ = a.HTTP.MethodGet\n",
			want: map[string]bool{"a": true},
		},
		"unexported selector ignored": {
			src:  "package p\nvar _ = HTTP.lower\n",
			want: map[string]bool{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "test.go", tc.src, 0)
			require.NoError(t, err)
			assert.Equal(t, tc.want, collectUnboundSelectorQualifiers(f))
		})
	}
}

func TestValidationRemediationHints(t *testing.T) {
	cases := []struct {
		name           string
		src            string
		opts           []Option
		errContains    []string
		errNotContains []string
	}{
		{
			name:        "duplicate serialized name plain",
			src:         "package p\n// ENUM(dup, dup)\ntype Plain int\n",
			errContains: []string{`duplicate serialized name "dup"`, "make each enum value unique in ENUM(...)"},
		},
		{
			name:        "duplicate serialized name forcelower",
			src:         "package p\n// ENUM(Foo, FOO)\ntype Lower int\n",
			opts:        []Option{WithForceLower()},
			errContains: []string{`duplicate serialized name "foo"`, "remove --forcelower"},
		},
		{
			name:        "duplicate serialized name forcelower and lower",
			src:         "package p\n// ENUM(Foo, FOO)\ntype Lower int\n",
			opts:        []Option{WithForceLower(), WithLowercaseVariant()},
			errContains: []string{`duplicate serialized name "foo"`, "remove --forcelower and --lower"},
		},
		{
			name:        "duplicate serialized name forcelower and nocase",
			src:         "package p\n// ENUM(Foo, FOO)\ntype Lower int\n",
			opts:        []Option{WithForceLower(), WithCaseInsensitiveParse()},
			errContains: []string{`duplicate serialized name "foo"`, "remove --forcelower and --nocase (and --lower if set)"},
		},
		{
			name:           "duplicate serialized name forcelower nocase noparse",
			src:            "package p\n// ENUM(Foo, FOO)\ntype Lower int\n",
			opts:           []Option{WithForceLower(), WithCaseInsensitiveParse(), WithNoParse()},
			errContains:    []string{`duplicate serialized name "foo"`, "remove --forcelower"},
			errNotContains: []string{"--nocase"},
		},
		{
			name:           "duplicate serialized name forcelower with colliding identifiers",
			src:            "package p\n// ENUM(Foo, foo)\ntype Lower int\n",
			opts:           []Option{WithForceLower()},
			errContains:    []string{`duplicate serialized name "foo"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:        "duplicate serialized name forceupper",
			src:         "package p\n// ENUM(Foo, FOO)\ntype Upper int\n",
			opts:        []Option{WithForceUpper()},
			errContains: []string{`duplicate serialized name "FOO"`, "remove --forceupper"},
		},
		{
			name:        "duplicate serialized name forceupper and lower",
			src:         "package p\n// ENUM(Foo, FOO)\ntype Upper int\n",
			opts:        []Option{WithForceUpper(), WithLowercaseVariant()},
			errContains: []string{`duplicate serialized name "FOO"`, "remove --forceupper and --lower"},
		},
		{
			name:        "duplicate serialized name forceupper and nocase",
			src:         "package p\n// ENUM(Foo, FOO)\ntype Upper int\n",
			opts:        []Option{WithForceUpper(), WithCaseInsensitiveParse()},
			errContains: []string{`duplicate serialized name "FOO"`, "remove --forceupper and --nocase (and --lower if set)"},
		},
		{
			name:           "duplicate serialized name forceupper with colliding identifiers",
			src:            "package p\n// ENUM(a, A)\ntype Upper int\n",
			opts:           []Option{WithForceUpper()},
			errContains:    []string{`duplicate serialized name "A"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forceupper"},
		},
		{
			name:           "duplicate string enum with forcelower",
			src:            "package p\n// ENUM(A=\"same\", B=\"same\")\ntype Str string\n",
			opts:           []Option{WithForceLower()},
			errContains:    []string{`duplicate serialized name "same"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:        "case-insensitive collision nocase",
			src:         "package p\n// ENUM(Foo, FOO)\ntype NC int\n",
			opts:        []Option{WithCaseInsensitiveParse()},
			errContains: []string{`colliding case-insensitive name "foo"`, "remove --nocase (and --lower if set)"},
		},
		{
			name:           "case-insensitive collision with colliding identifiers",
			src:            "package p\n// ENUM(Foo, foo)\ntype NC int\n",
			opts:           []Option{WithCaseInsensitiveParse()},
			errContains:    []string{`colliding case-insensitive name "foo"`, "rename one value in ENUM(...)"},
			errNotContains: []string{"remove --nocase"},
		},
		{
			name:        "case-insensitive collision lower",
			src:         "package p\n// ENUM(Foo, FOO)\ntype LC int\n",
			opts:        []Option{WithLowercaseVariant()},
			errContains: []string{`colliding case-insensitive name "foo"`, "remove --lower"},
		},
		{
			name:        "duplicate value",
			src:         "package p\n// ENUM(A=1, B=1)\ntype DupVal int\n",
			errContains: []string{"duplicate enum value", "assign distinct values in ENUM(...)"},
		},
		{
			name:        "implicit overflow",
			src:         "package p\n// ENUM(A=127, B)\ntype Tiny int8\n",
			errContains: []string{"enum value overflow", "assign an explicit value (e.g., name=0) or use a wider integer type"},
		},
		{
			name:           "implicit overflow uint64 omits wider integer type hint",
			src:            "package p\n// ENUM(A=18446744073709551615, B)\ntype Big uint64\n",
			errContains:    []string{"enum value overflow", "assign an explicit value (e.g., name=0)"},
			errNotContains: []string{"wider integer type"},
		},
		{
			name:           "implicit overflow string sqlint omits wider integer type hint",
			src:            "package p\n// ENUM(A=9223372036854775807, B)\ntype Str string\n",
			opts:           []Option{WithSQLInt()},
			errContains:    []string{"enum value overflow", "assign an explicit value (e.g., name=0)"},
			errNotContains: []string{"wider integer type"},
		},
		{
			name:           "forcelower omits removal when another pair collides on identifier",
			src:            "package p\n// ENUM(Foo, FOO, foo)\ntype Lower int\n",
			opts:           []Option{WithForceLower()},
			errContains:    []string{`duplicate serialized name "foo"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:           "nocase omits removal when another pair collides on identifier",
			src:            "package p\n// ENUM(Foo, FOO, foo)\ntype NC int\n",
			opts:           []Option{WithCaseInsensitiveParse()},
			errContains:    []string{`colliding case-insensitive name "foo"`, "rename one value in ENUM(...)"},
			errNotContains: []string{"remove --nocase"},
		},
		{
			name:           "forcelower omits removal when another pair shares unforced serialized name",
			src:            "package p\n// ENUM(Foo, FOO, Bar, Bar)\ntype Lower int\n",
			opts:           []Option{WithForceLower()},
			errContains:    []string{`duplicate serialized name "foo"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:           "forcelower omits removal when values collide",
			src:            "package p\n// ENUM(Foo=1, FOO=1)\ntype Lower int\n",
			opts:           []Option{WithForceLower()},
			errContains:    []string{`duplicate serialized name "foo"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:           "forcelower omits removal on same-file declaration collision",
			src:            "package p\n// ENUM(Foo, FOO)\ntype Foo int\n",
			opts:           []Option{WithNoPrefix(), WithForceLower()},
			errContains:    []string{`duplicate serialized name "foo"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:        "programmatic forcelower and forceupper both named in hint",
			src:         "package p\n// ENUM(Foo, FOO)\ntype Both int\n",
			opts:        []Option{WithForceLower(), WithForceUpper()},
			errContains: []string{`duplicate serialized name "FOO"`, "remove --forcelower and --forceupper"},
		},
		{
			name:        "programmatic forcelower forceupper and lower all named in hint",
			src:         "package p\n// ENUM(Foo, FOO)\ntype Both int\n",
			opts:        []Option{WithForceLower(), WithForceUpper(), WithLowercaseVariant()},
			errContains: []string{`duplicate serialized name "FOO"`, "remove --forcelower, --forceupper, and --lower"},
		},
		{
			name:           "string nocase omits removal when another pair shares exact value",
			src:            `package p` + "\n// ENUM(A=\"foo\", B=\"FOO\", C=\"bar\", D=\"bar\")\ntype Str string\n",
			opts:           []Option{WithCaseInsensitiveParse()},
			errContains:    []string{`colliding case-insensitive name "foo"`, "rename one value in ENUM(...)"},
			errNotContains: []string{"remove --nocase"},
		},
		{
			name:        "same-enum initialism collision suggests removing initialism",
			src:         "package p\n// ENUM(http, HTTP)\ntype Method int\n",
			opts:        []Option{WithInitialisms("HTTP")},
			errContains: []string{"duplicate constant identifier", "rename one value in ENUM(...)", "remove the conflicting --initialism"},
		},
		{
			name:           "same-enum non-initialism collision omits initialism hint",
			src:            "package p\n// ENUM(Foo, foo)\ntype Method int\n",
			opts:           []Option{WithInitialisms("HTTP")},
			errContains:    []string{"duplicate constant identifier", "rename one value in ENUM(...)"},
			errNotContains: []string{"--initialism"},
		},
		{
			name:           "cross-enum noprefix collision suggests removing noprefix not prefix",
			src:            "package p\n// ENUM(http)\ntype First int\n// ENUM(HTTP)\ntype Second int\n",
			opts:           []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains:    []string{"both produce constant identifier", "rename one value", "remove --noprefix"},
			errNotContains: []string{"--prefix"},
		},
		{
			name:           "cross-enum noprefix collision omits remove noprefix when restored prefixes collide",
			src:            "package p\n// ENUM(C, BC)\ntype A int\n// ENUM(C)\ntype AB int\n",
			opts:           []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains:    []string{"both produce constant identifier", "rename one value"},
			errNotContains: []string{"remove --noprefix"},
		},
		{
			name:           "cross-enum noprefix collision omits remove noprefix when restored prefix hits helper",
			src:            "package p\n// ENUM(iter)\ntype Kind int\n// ENUM(iter)\ntype Other int\n",
			opts:           []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains:    []string{"both produce constant identifier", "rename one value"},
			errNotContains: []string{"remove --noprefix"},
		},
		{
			name:           "same-enum initialism collision omits initialism hint when base hits helper",
			src:            "package p\n// ENUM(iter, ITER)\ntype Kind int\n",
			opts:           []Option{WithInitialisms("ITER")},
			errContains:    []string{"duplicate constant identifier", "rename one value in ENUM(...)"},
			errNotContains: []string{"--initialism"},
		},
		{
			name:        "constant colliding with KindIter suggests noiter",
			src:         "package p\n// ENUM(iter)\ntype Kind int\n",
			errContains: []string{`collides with generated helper "KindIter"`, "pass --noiter"},
		},
		{
			name:        "constant colliding with KindLen suggests omitting len",
			src:         "package p\n// ENUM(len)\ntype Kind int\n",
			opts:        []Option{WithLen()},
			errContains: []string{`collides with generated helper "KindLen"`, "omit --len"},
		},
		{
			name:        "constant colliding with KindNames suggests omitting names",
			src:         "package p\n// ENUM(names)\ntype Kind int\n",
			opts:        []Option{WithNames(), WithInitialisms("HTTP")},
			errContains: []string{`collides with generated helper "KindNames"`, "omit --names"},
		},
		{
			name:        "constant colliding with ParseKind suggests noparse when mustparse unset",
			src:         "package p\n// ENUM(ParseKind)\ntype Kind int\n",
			opts:        []Option{WithNoPrefix()},
			errContains: []string{`collides with generated helper "ParseKind"`, "pass --noparse"},
		},
		{
			name:           "constant colliding with ParseKind omits noparse when mustparse set",
			src:            "package p\n// ENUM(ParseKind)\ntype Kind int\n",
			opts:           []Option{WithNoPrefix(), WithMustParse()},
			errContains:    []string{`collides with generated helper "ParseKind"`, "adjust --prefix/--noprefix"},
			errNotContains: []string{"--noparse"},
		},
		{
			name:        "same-file type KindLen collides with generated length helper",
			src:         "package p\n\ntype KindLen int\n\n// ENUM(one, two)\ntype Kind int\n",
			opts:        []Option{WithLen(), WithNoIter()},
			errContains: []string{`generated length identifier "KindLen"`, "rename the conflicting type declaration or omit --len"},
		},
		{
			name:        "same-file func KindIter collides with generated iterator helper",
			src:         "package p\n\nfunc KindIter() {}\n\n// ENUM(one, two)\ntype Kind int\n",
			errContains: []string{`generated iterator identifier "KindIter"`, "rename the conflicting func declaration or pass --noiter"},
		},
		{
			name:           "forcelower omits removal when constant collides with errNilPtr helper",
			src:            "package p\n// ENUM(KindNilPtr, KINDNILPTR)\ntype Kind int\n",
			opts:           []Option{WithSQLDriver(), WithoutSnakeToCamel(), WithPrefix("err"), WithNoPrefix(), WithForceLower()},
			errContains:    []string{`duplicate serialized name "kindnilptr"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:           "string nocase omits removal when constant collides with sqlInt helper",
			src:            `package p` + "\n// ENUM(KindMap=\"foo\", KINDMAP=\"FOO\")\ntype Kind string\n",
			opts:           []Option{WithSQLInt(), WithoutSnakeToCamel(), WithPrefix("sqlInt"), WithNoPrefix(), WithCaseInsensitiveParse()},
			errContains:    []string{`colliding case-insensitive name "foo"`, "rename one value in ENUM(...)"},
			errNotContains: []string{"remove --nocase"},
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
			for _, unwant := range tc.errNotContains {
				assert.NotContains(t, err.Error(), unwant)
			}
		})
	}
}

func TestValidationRemediationHintsWithOverriddenSubTemplates(t *testing.T) {
	writeTemplate := func(t *testing.T, name, content string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		return path
	}

	t.Run("overriding _go_enum_iter allows initialism removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "iter.tmpl", `{{define "_go_enum_iter"}}// custom iter{{end}}`)
		src := "package p\n// ENUM(Iter, ITER)\ntype Color int\n"

		g := NewGenerator(WithInitialisms("ITER"), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "duplicate constant identifier")
		assert.Contains(t, err.Error(), "rename one value in ENUM(...)")
		assert.Contains(t, err.Error(), "remove the conflicting --initialism")

		gRetry := NewGenerator(WithTemplates(tmplPath))
		fRetry, err := parser.ParseFile(gRetry.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		outRetry, err := gRetry.Generate(fRetry)
		require.NoError(t, err)
		assert.NotEmpty(t, outRetry)
	})

	t.Run("overriding stringer allows initialism removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "stringer.tmpl", `{{define "stringer"}}const _ColorName = "IterITER"{{end}}`)
		src := "package p\n// ENUM(Iter, ITER)\ntype Color int\n"

		g := NewGenerator(WithInitialisms("ITER"), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "remove the conflicting --initialism")

		gRetry := NewGenerator(WithTemplates(tmplPath))
		fRetry, err := parser.ParseFile(gRetry.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		outRetry, err := gRetry.Generate(fRetry)
		require.NoError(t, err)
		assert.NotEmpty(t, outRetry)
	})

	t.Run("overriding _go_enum_errNilPtr allows forcelower removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "nilptr.tmpl", `{{define "_go_enum_errNilPtr"}}// custom nil ptr{{end}}`)
		src := "package p\n// ENUM(KindNilPtr, KINDNILPTR)\ntype Kind int\n"

		g := NewGenerator(WithSQLDriver(), WithoutSnakeToCamel(), WithPrefix("err"), WithNoPrefix(), WithForceLower(), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), `duplicate serialized name "kindnilptr"`)
		assert.Contains(t, err.Error(), "remove --forcelower")
	})

	t.Run("overriding _go_enum_iter omits noiter hint on helper collision", func(t *testing.T) {
		tmplPath := writeTemplate(t, "iter_func.tmpl", `{{define "_go_enum_iter"}}func ColorIter() {}{{end}}`)
		src := "package p\n// ENUM(Iter)\ntype Color int\n"

		g := NewGenerator(WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), `collides with generated helper "ColorIter"`)
		assert.NotContains(t, err.Error(), "pass --noiter")
	})

	t.Run("overriding _go_enum_iter that still emits ColorIter omits initialism removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "iter_still_emits.tmpl", `{{define "_go_enum_iter"}}func ColorIter() {}{{end}}`)
		src := "package p\n// ENUM(Iter, ITER)\ntype Color int\n"

		g := NewGenerator(WithInitialisms("ITER"), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "duplicate constant identifier")
		assert.Contains(t, err.Error(), "rename one value in ENUM(...)")
		assert.NotContains(t, err.Error(), "--initialism")
	})

	t.Run("overriding _go_enum_iter with invalid Go syntax omits initialism removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "iter_invalid.tmpl", `{{define "_go_enum_iter"}}func ColorIter( {}{{end}}`)
		src := "package p\n// ENUM(Iter, ITER)\ntype Color int\n"

		g := NewGenerator(WithInitialisms("ITER"), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "duplicate constant identifier")
		assert.NotContains(t, err.Error(), "--initialism")
	})

	t.Run("overriding _go_enum_errNilPtr that still emits errKindNilPtr omits forcelower removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "nilptr_still_emits.tmpl", `{{define "_go_enum_errNilPtr"}}var errKindNilPtr = errors.New("custom"){{end}}`)
		src := "package p\n// ENUM(KindNilPtr, KINDNILPTR)\ntype Kind int\n"

		g := NewGenerator(WithSQLDriver(), WithoutSnakeToCamel(), WithPrefix("err"), WithNoPrefix(), WithForceLower(), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), `duplicate serialized name "kindnilptr"`)
		assert.Contains(t, err.Error(), "make each enum value unique in ENUM(...)")
		assert.NotContains(t, err.Error(), "remove --forcelower")
	})

	t.Run("custom user template emitting ColorIter omits initialism removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "custom_iter.tmpl", `{{define "_go_enum_iter"}}// custom iter{{end}}func ColorIter() {}`)
		src := "package p\n// ENUM(Iter, ITER)\ntype Color int\n"

		g := NewGenerator(WithInitialisms("ITER"), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "duplicate constant identifier")
		assert.NotContains(t, err.Error(), "--initialism")
	})

	t.Run("overriding _go_enum_iter with same-file func KindIter omits noiter hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "iter_same_file.tmpl", `{{define "_go_enum_iter"}}func KindIter() {}{{end}}`)
		src := "package p\n\nfunc KindIter() {}\n\n// ENUM(one, two)\ntype Kind int\n"

		g := NewGenerator(WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), `generated iterator identifier "KindIter"`)
		assert.Contains(t, err.Error(), "rename the conflicting func declaration")
		assert.NotContains(t, err.Error(), "pass --noiter")
	})

	t.Run("overriding _go_enum_len with same-file func KindLen omits len hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "len_same_file.tmpl", `{{define "_go_enum_len"}}func KindLen() int { return 1 }{{end}}`)
		src := "package p\n\nfunc KindLen() {}\n\n// ENUM(one, two)\ntype Kind int\n"

		g := NewGenerator(WithLen(), WithNoIter(), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), `generated length identifier "KindLen"`)
		assert.Contains(t, err.Error(), "rename the conflicting func declaration")
		assert.NotContains(t, err.Error(), "omit --len")
	})

	t.Run("overriding _go_enum_iter emitting TestKindIter in test file omits noiter hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "test_iter_override.tmpl", `{{define "_go_enum_iter"}}func TestKindIter() {}{{end}}`)
		src := "package p\n\n// ENUM(one, two)\ntype TestKind int\n"

		g := NewGenerator(WithTemplates(tmplPath))
		g.OutputFileName = "foo_enum_test.go"
		f, err := parser.ParseFile(g.fileSet, "foo_test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.ErrorIs(t, err, errTestFunctionNameCollision)
		assert.Contains(t, err.Error(), "rename the enum type")
		assert.NotContains(t, err.Error(), "pass --noiter")
	})

	t.Run("overriding enum_string depending on forcelower omits forcelower removal hint", func(t *testing.T) {
		src := "package p\n\n// ENUM(Foo, FOO)\ntype Num int\n\n// ENUM(A)\ntype Str string\n"

		tmplCond := writeTemplate(t, "str_forcelower_cond.tmpl", `{{define "enum_string"}}{{if not .forcelower}}func NumFoo() {}{{end}}{{end}}`)
		g := NewGenerator(WithForceLower(), WithTemplates(tmplCond))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), `duplicate serialized name "foo"`)
		assert.Contains(t, err.Error(), "make each enum value unique in ENUM(...)")
		assert.NotContains(t, err.Error(), "remove --forcelower")

		tmplEmpty := writeTemplate(t, "str_empty.tmpl", `{{define "enum_string"}}{{end}}`)
		gAllow := NewGenerator(WithForceLower(), WithTemplates(tmplEmpty))
		fAllow, err := parser.ParseFile(gAllow.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		outAllow, err := gAllow.Generate(fAllow)
		require.Error(t, err)
		assert.Nil(t, outAllow)
		assert.Contains(t, err.Error(), "remove --forcelower")

		gRetry := NewGenerator(WithTemplates(tmplEmpty))
		fRetry, err := parser.ParseFile(gRetry.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		outRetry, err := gRetry.Generate(fRetry)
		require.NoError(t, err)
		assert.NotEmpty(t, outRetry)
	})

	t.Run("overriding enum_string depending on restored prefix omits noprefix removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "str_prefix_cond.tmpl", `{{define "enum_string"}}{{if .enum.Prefix}}func NumA() {}{{end}}{{end}}`)
		src := "package p\n\n// ENUM(A)\ntype Num int\n\n// ENUM(A)\ntype Other int\n\n// ENUM(A)\ntype Str string\n"

		g := NewGenerator(WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "both produce constant identifier")
		assert.Contains(t, err.Error(), "rename one value")
		assert.NotContains(t, err.Error(), "remove --noprefix")
	})

	t.Run("overriding enum_string depending on stripped initialism omits initialism removal hint", func(t *testing.T) {
		tmplPath := writeTemplate(t, "str_initialism_cond.tmpl", `{{define "enum_string"}}{{range .enum.Values}}{{if eq .PrefixedName "StrHttp"}}func NumHttp() {}{{end}}{{end}}{{end}}`)
		src := "package p\n\n// ENUM(http, HTTP)\ntype Num int\n\n// ENUM(http)\ntype Str string\n"

		g := NewGenerator(WithInitialisms("HTTP"), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "duplicate constant identifier")
		assert.Contains(t, err.Error(), "rename one value in ENUM(...)")
		assert.NotContains(t, err.Error(), "--initialism")
	})

	t.Run("overriding _go_enum_iter using namify reflects candidate forcelower flag without mutating generator", func(t *testing.T) {
		src := "package p\n\n// ENUM(Ⱥ, B, İ, I)\ntype Uni int\n"
		validSrc := "package p\n\n// ENUM(Ⱥ, B)\ntype Safe int\n"

		tmplCond := writeTemplate(t, "uni_namify_cond.tmpl", `{{define "_go_enum_iter"}}{{if contains "[0:2]" (namify .enum)}}func {{.enum.Name}}I() {}{{else}}var _{{.enum.Name}}Namify = {{namify .enum}}{{end}}{{end}}`)
		g := NewGenerator(WithForceLower(), WithTemplates(tmplCond))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "duplicate serialized name")
		assert.Contains(t, err.Error(), "make each enum value unique in ENUM(...)")
		assert.NotContains(t, err.Error(), "remove --forcelower")
		assert.True(t, g.ForceLower)

		// Verify the original generator's namify closure still uses ForceLower=true.
		fValid, err := parser.ParseFile(g.fileSet, "valid.go", validSrc, parser.ParseComments)
		require.NoError(t, err)
		outValid, err := g.Generate(fValid)
		require.NoError(t, err)
		assert.Contains(t, string(outValid), "var _SafeNamify = []string{")
		assert.Contains(t, string(outValid), "_SafeName[0:3]")
		assert.NotContains(t, string(outValid), "_SafeName[0:2]")
		assert.NotContains(t, string(outValid), "func SafeI()")

		tmplEmpty := writeTemplate(t, "uni_empty.tmpl", `{{define "_go_enum_iter"}}{{end}}`)
		gAllow := NewGenerator(WithForceLower(), WithTemplates(tmplEmpty))
		fAllow, err := parser.ParseFile(gAllow.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		outAllow, err := gAllow.Generate(fAllow)
		require.Error(t, err)
		assert.Nil(t, outAllow)
		assert.Contains(t, err.Error(), "remove --forcelower")

		gRetry := NewGenerator(WithTemplates(tmplEmpty))
		fRetry, err := parser.ParseFile(gRetry.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		outRetry, err := gRetry.Generate(fRetry)
		require.NoError(t, err)
		assert.NotEmpty(t, outRetry)
	})

	t.Run("overriding _go_enum_iter using mapify reflects candidate forcelower flag", func(t *testing.T) {
		src := "package p\n\n// ENUM(Ⱥ, B, İ, I)\ntype Uni int\n"
		validSrc := "package p\n\n// ENUM(Ⱥ, B)\ntype Safe int\n"
		tmplCond := writeTemplate(t, "uni_mapify_cond.tmpl", `{{define "_go_enum_iter"}}{{if contains "[0:2]" (mapify .enum)}}func {{.enum.Name}}I() {}{{else}}var _{{.enum.Name}}Mapify = {{mapify .enum}}{{end}}{{end}}`)
		g := NewGenerator(WithForceLower(), WithTemplates(tmplCond))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "duplicate serialized name")
		assert.Contains(t, err.Error(), "make each enum value unique in ENUM(...)")
		assert.NotContains(t, err.Error(), "remove --forcelower")
		assert.True(t, g.ForceLower)

		fValid, err := parser.ParseFile(g.fileSet, "valid.go", validSrc, parser.ParseComments)
		require.NoError(t, err)
		outValid, err := g.Generate(fValid)
		require.NoError(t, err)
		assert.Contains(t, string(outValid), "var _SafeMapify = map[Safe]string{")
		assert.Contains(t, string(outValid), "_SafeName[0:3]")
		assert.NotContains(t, string(outValid), "_SafeName[0:2]")
		assert.NotContains(t, string(outValid), "func SafeI()")
	})

	t.Run("overriding _go_enum_iter using unmapify reflects candidate forcelower flag", func(t *testing.T) {
		src := "package p\n\n// ENUM(Ⱥ, B, İ, I)\ntype Uni int\n"
		validSrc := "package p\n\n// ENUM(Ⱥ, B)\ntype Safe int\n"
		tmplCond := writeTemplate(t, "uni_unmapify_cond.tmpl", `{{define "_go_enum_iter"}}{{if contains "[0:2]" (unmapify .enum false)}}func {{.enum.Name}}I() {}{{else}}var _{{.enum.Name}}Unmapify = {{unmapify .enum false}}{{end}}{{end}}`)
		g := NewGenerator(WithForceLower(), WithTemplates(tmplCond))
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.Error(t, err)
		assert.Nil(t, out)
		assert.Contains(t, err.Error(), "duplicate serialized name")
		assert.Contains(t, err.Error(), "make each enum value unique in ENUM(...)")
		assert.NotContains(t, err.Error(), "remove --forcelower")
		assert.True(t, g.ForceLower)

		fValid, err := parser.ParseFile(g.fileSet, "valid.go", validSrc, parser.ParseComments)
		require.NoError(t, err)
		outValid, err := g.Generate(fValid)
		require.NoError(t, err)
		assert.Contains(t, string(outValid), "var _SafeUnmapify = map[string]Safe{")
		assert.Contains(t, string(outValid), "_SafeName[0:3]")
		assert.NotContains(t, string(outValid), "_SafeName[0:2]")
		assert.NotContains(t, string(outValid), "func SafeI()")
	})
}

func TestValidationRemediationHintsTestFilesAndMultiEnum(t *testing.T) {
	cases := []struct {
		name           string
		fileName       string
		outFile        string
		src            string
		opts           []Option
		errContains    []string
		errNotContains []string
	}{
		{
			name:           "test file initialism collision omits initialism removal hint",
			fileName:       "foo_test.go",
			outFile:        "foo_enum_test.go",
			src:            "package p\n// ENUM(http, HTTP)\ntype TestKind int\n",
			opts:           []Option{WithInitialisms("HTTP")},
			errContains:    []string{"duplicate constant identifier", "rename one value in ENUM(...)"},
			errNotContains: []string{"--initialism"},
		},
		{
			name:           "test file forcelower collision omits forcelower removal hint",
			fileName:       "foo_test.go",
			outFile:        "foo_enum_test.go",
			src:            "package p\n// ENUM(Foo, FOO)\ntype TestKind int\n",
			opts:           []Option{WithForceLower()},
			errContains:    []string{`duplicate serialized name "foo"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:           "test file noprefix collision omits noprefix removal hint",
			fileName:       "foo_test.go",
			outFile:        "foo_enum_test.go",
			src:            "package p\n// ENUM(A)\ntype TestKind int\n\n// ENUM(A)\ntype Other int\n",
			opts:           []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains:    []string{"both produce constant identifier", "rename one value"},
			errNotContains: []string{"remove --noprefix"},
		},
		{
			name:        "test file iter collision with len suggests noiter and omit len",
			fileName:    "foo_test.go",
			outFile:     "foo_enum_test.go",
			src:         "package p\n// ENUM(one, two)\ntype TestKind int\n",
			opts:        []Option{WithLen()},
			errContains: []string{"TestKindIter", "pass --noiter and omit --len"},
		},
		{
			name:           "multi-enum forcelower omits removal when colliding with second enum helper",
			fileName:       "test.go",
			src:            "package p\n// ENUM(SecondIter, SECONDITER)\ntype First int\n\n// ENUM(One)\ntype Second int\n",
			opts:           []Option{WithNoPrefix(), WithForceLower()},
			errContains:    []string{`duplicate serialized name "seconditer"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:           "multi-enum mixed file forcelower omits removal when second string enum collides",
			fileName:       "test.go",
			src:            "package p\n// ENUM(Foo, FOO)\ntype First int\n\n// ENUM(A=\"bar\", B=\"BAR\")\ntype Second string\n",
			opts:           []Option{WithForceLower(), WithCaseInsensitiveParse(), WithNoParse()},
			errContains:    []string{`duplicate serialized name "foo"`, "make each enum value unique in ENUM(...)"},
			errNotContains: []string{"remove --forcelower"},
		},
		{
			name:           "constant colliding with parseKind under marshal omits noparse hint",
			fileName:       "test.go",
			src:            "package p\n// ENUM(ParseKind, ZarseKind)\ntype Kind int\n",
			opts:           []Option{WithNoPrefix(), WithMarshal(), WithoutSnakeToCamel(), WithAliases(map[string]string{"Z": "p"})},
			errContains:    []string{`collides with generated helper "ParseKind"`, "adjust --prefix/--noprefix"},
			errNotContains: []string{"--noparse"},
		},
		{
			name:        "constant colliding with ParseKind under marshal without parseKind suggests noparse",
			fileName:    "test.go",
			src:         "package p\n// ENUM(ParseKind)\ntype Kind int\n",
			opts:        []Option{WithNoPrefix(), WithMarshal(), WithoutSnakeToCamel()},
			errContains: []string{`collides with generated helper "ParseKind"`, "pass --noparse"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGenerator(tc.opts...)
			g.OutputFileName = tc.outFile
			f, err := parser.ParseFile(g.fileSet, tc.fileName, tc.src, parser.ParseComments)
			require.NoError(t, err)
			out, err := g.Generate(f)
			require.Error(t, err)
			assert.Nil(t, out)
			for _, want := range tc.errContains {
				assert.Contains(t, err.Error(), want)
			}
			for _, unwant := range tc.errNotContains {
				assert.NotContains(t, err.Error(), unwant)
			}
		})
	}

	t.Run("test file retry with WithNoIter and without WithLen succeeds", func(t *testing.T) {
		g := NewGenerator(WithNoIter())
		g.OutputFileName = "foo_enum_test.go"
		f, err := parser.ParseFile(g.fileSet, "foo_test.go", "package p\n// ENUM(one, two)\ntype TestKind int\n", parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		assert.NotEmpty(t, out)
	})
}
