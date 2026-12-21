package generator

import (
	"go/parser"
	"os"
	"path/filepath"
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
}
