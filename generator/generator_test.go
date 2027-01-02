package generator

import (
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/bradleyjkemp/cupaloy/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testExample         = `example_test.go`
	testExampleNoIota   = `example_no_iota_test.go`
	testExampleGenerics = `example_generics_test.go`
)

// TestNoStructInputFile
func TestNoStructFile(t *testing.T) {
	input := `package test
	// Behavior
	type SomeInterface interface{

	}
	`
	g := NewGenerator(WithoutSnakeToCamel())
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	if false { // Debugging statement
		fmt.Println(string(output))
	}
}

// TestNoFile
func TestNoFile(t *testing.T) {
	g := NewGenerator(WithoutSnakeToCamel())
	// Parse the file given in arguments
	_, err := g.GenerateFromFile("")
	assert.NotNil(t, err, "Error generating formatted code")
}

// TestExampleFile
func TestExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithSQLDriver(),
		WithCaseInsensitiveParse(),
		WithNames(),
		WithoutSnakeToCamel(),
	)
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

// TestExampleFileEmptyHeaders tests the generator with empty header values
func TestExampleFileEmptyHeaders(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithSQLDriver(),
		WithCaseInsensitiveParse(),
		WithNames(),
		WithoutSnakeToCamel(),
	)
	g.Version = ""
	g.Revision = ""
	g.BuildDate = ""
	g.BuiltBy = ""
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	const maxLinesToCheck = 10
	// Check that the first 10 lines do not contain version information
	// or build information
	for idx := range min(maxLinesToCheck, len(outputLines)) {
		assert.NotContains(t, outputLines[idx], "Version:")
		assert.NotContains(t, outputLines[idx], "Revision:")
		assert.NotContains(t, outputLines[idx], "BuildDate:")
		assert.NotContains(t, outputLines[idx], "BuiltBy:")
	}

	if false {
		fmt.Println(string(imported))
	}
}

// TestExampleFileMoreOptions
func TestExampleFileMoreOptions(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithSQLDriver(),
		WithCaseInsensitiveParse(),
		WithNames(),
		WithoutSnakeToCamel(),
		WithMustParse(),
		WithForceLower(),
		WithTemplates(`../example/user_template.tmpl`),
	)
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

// TestExampleFileMoreOptionsWithForceUpper — test with force upper option
func TestExampleFileMoreOptionsWithForceUpper(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithSQLDriver(),
		WithNames(),
		WithoutSnakeToCamel(),
		WithMustParse(),
		WithForceUpper(),
		WithTemplates(`../example/user_template.tmpl`),
	)
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

// TestExampleFile
func TestNoPrefixExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoPrefix(),
		WithFlag(),
		WithoutSnakeToCamel(),
	)
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

func TestNoIotaExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoIota(),
		WithFlag(),
		WithoutSnakeToCamel(),
	)
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

func TestNoIotaOnlyExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoIota(),
		WithFlag(),
		WithoutSnakeToCamel(),
	)
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExampleNoIota)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

// TestExampleFile
func TestReplacePrefixExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoPrefix(),
		WithPrefix("MyPrefix_"),
		WithFlag(),
		WithoutSnakeToCamel(),
	)
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

// TestExampleFile
func TestNoPrefixExampleFileWithSnakeToCamel(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoPrefix(),
		WithFlag(),
	)

	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

// TestCustomPrefixExampleFile
func TestCustomPrefixExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoPrefix(),
		WithFlag(),
		WithoutSnakeToCamel(),
		WithPtr(),
		WithSQLNullInt(),
		WithSQLNullStr(),
		WithPrefix("Custom_prefix_"),
	)
	// Parse the file given in arguments
	imported, err := g.GenerateFromFile(testExample)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)

	if false {
		fmt.Println(string(imported))
	}
}

func TestGenericsExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithSQLDriver(),
		WithCaseInsensitiveParse(),
		WithNames(),
		WithoutSnakeToCamel(),
	)
	imported, err := g.GenerateFromFile(testExampleGenerics)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)
}

func TestGenericsExampleFileMoreOptions(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithSQLDriver(),
		WithCaseInsensitiveParse(),
		WithNames(),
		WithoutSnakeToCamel(),
		WithMustParse(),
		WithForceLower(),
		WithTemplates(`../example/user_template.tmpl`),
	)
	imported, err := g.GenerateFromFile(testExampleGenerics)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)
}

func TestGenericsNoPrefixExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoPrefix(),
		WithFlag(),
		WithoutSnakeToCamel(),
	)
	imported, err := g.GenerateFromFile(testExampleGenerics)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)
}

func TestGenericsNoPrefixExampleFileWithSnakeToCamel(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoPrefix(),
		WithFlag(),
	)
	imported, err := g.GenerateFromFile(testExampleGenerics)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)
}

func TestGenericsCustomPrefixExampleFile(t *testing.T) {
	g := NewGenerator(
		WithMarshal(),
		WithLowercaseVariant(),
		WithNoPrefix(),
		WithFlag(),
		WithoutSnakeToCamel(),
		WithPtr(),
		WithSQLNullInt(),
		WithSQLNullStr(),
		WithPrefix("Custom_prefix_"),
	)
	imported, err := g.GenerateFromFile(testExampleGenerics)
	require.Nil(t, err, "Error generating formatted code")

	outputLines := strings.Split(string(imported), "\n")
	cupaloy.SnapshotT(t, outputLines)
}

func TestAliasParsing(t *testing.T) {
	tests := map[string]struct {
		input        []string
		resultingMap map[string]string
		err          error
	}{
		"no aliases": {
			resultingMap: map[string]string{},
		},
		"bad input": {
			input: []string{"a:b,c"},
			err:   errors.New(`invalid formatted alias entry "c", must be in the format "key:value" (e.g., --alias "+:Plus,#:Sharp")`),
		},
		"empty key": {
			input: []string{":Plus"},
			err:   errors.New(`invalid formatted alias entry ":Plus", key before ":" cannot be empty; use "key:value" (e.g., --alias "+:Plus")`),
		},
		"multiple arrays": {
			input: []string{
				`!:Bang,a:a`,
				`@:AT`,
				`&:AND,|:OR`,
			},
			resultingMap: map[string]string{
				"a": "a",
				"!": "Bang",
				"@": "AT",
				"&": "AND",
				"|": "OR",
			},
		},
		"more types": {
			input: []string{
				`*:star,+:PLUS`,
				`-:less`,
				`#:HASH,!:Bang`,
			},
			resultingMap: map[string]string{
				"*": "star",
				"+": "PLUS",
				"-": "less",
				"#": "HASH",
				"!": "Bang",
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			replacementNames, err := ParseAliases(tc.input)
			if tc.err != nil {
				require.Error(t, err)
				require.EqualError(t, err, tc.err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.resultingMap, replacementNames)
			}
		})
	}
}

// TestEnumParseFailure
func TestEnumParseFailure(t *testing.T) {
	input := `package test
	// Behavior
	type SomeInterface interface{

	}

	// ENUM(
	//	a,
	//}
	type Animal int
	`
	g := NewGenerator(WithoutSnakeToCamel())
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	require.NoError(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `enum "Animal"`)
	assert.Contains(t, err.Error(), "unclosed ENUM(...) comment")
	assert.Contains(t, err.Error(), "close the declaration with ')'")
	assert.Empty(t, string(output))
}

// TestUintInvalidParsing
func TestUintInvalidParsing(t *testing.T) {
	input := `package test
	// ENUM(
	//	a=-1,
	//)
	type Animal uint
	`
	g := NewGenerator(WithoutSnakeToCamel())
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	require.NoError(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `enum "Animal" (type uint)`)
	assert.Contains(t, err.Error(), "unsigned enums require a non-negative integer")
	assert.Contains(t, err.Error(), "signed integer such as int")
	assert.Empty(t, string(output))
}

// TestIntInvalidParsing
func TestIntInvalidParsing(t *testing.T) {
	input := `package test
	// ENUM(
	//	a=c,
	//)
	type Animal int
	`
	g := NewGenerator(WithoutSnakeToCamel())
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	require.NoError(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `enum "Animal" (type int)`)
	assert.Contains(t, err.Error(), "numeric enums require an integer")
	assert.Contains(t, err.Error(), "type Animal string")
	assert.Empty(t, string(output))
}

// typeCheckGenerated type-checks the input together with the generated output.
// This is what reports the duplicate constant keys in the generated map literals.
func typeCheckGenerated(t *testing.T, input string, output []byte) error {
	t.Helper()

	_, err := checkGenerated(input, output, nil)
	return err
}

// generatedConstants type-checks the input together with the generated output
// and returns the value of every constant the generated code declares, by name.
func generatedConstants(t *testing.T, input string, output []byte) map[string]constant.Value {
	t.Helper()

	info := &types.Info{Defs: make(map[*ast.Ident]types.Object)}
	gen, err := checkGenerated(input, output, info)
	require.NoError(t, err)

	constants := make(map[string]constant.Value)
	for _, decl := range gen.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			for _, name := range spec.(*ast.ValueSpec).Names {
				if c, ok := info.Defs[name].(*types.Const); ok {
					constants[name.Name] = c.Val()
				}
			}
		}
	}
	return constants
}

// generatedSQLIntValues type-checks the input together with the generated
// output and returns the entries of sqlInt<Enum>Value, the map from every
// non-skipped enumerator to its SQL integer value, by enumerator name.
func generatedSQLIntValues(t *testing.T, input string, output []byte, enum string) map[string]int64 {
	t.Helper()

	info := &types.Info{Types: make(map[ast.Expr]types.TypeAndValue)}
	gen, err := checkGenerated(input, output, info)
	require.NoError(t, err)

	values := make(map[string]int64)
	for _, decl := range gen.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "sqlInt"+enum+"Value" {
				continue
			}
			require.Len(t, vs.Values, 1)
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			require.True(t, ok, "sqlInt%sValue is not a map literal", enum)
			for _, elt := range lit.Elts {
				entry, ok := elt.(*ast.KeyValueExpr)
				require.True(t, ok, "sqlInt%sValue has an entry without a key", enum)
				name, ok := entry.Key.(*ast.Ident)
				require.True(t, ok, "sqlInt%sValue is not keyed by enumerator", enum)
				tv, ok := info.Types[entry.Value]
				require.True(t, ok && tv.Value != nil, "SQL integer value of %s is not a constant", name.Name)
				v, exact := constant.Int64Val(tv.Value)
				require.True(t, exact, "SQL integer value of %s does not fit in an int64", name.Name)
				values[name.Name] = v
			}
		}
	}
	return values
}

type lockedImporter struct {
	mu       sync.Mutex
	importer types.Importer
}

func (l *lockedImporter) Import(path string) (*types.Package, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.importer.Import(path)
}

var sharedSourceImporter = &lockedImporter{
	importer: importer.ForCompiler(token.NewFileSet(), "source", nil),
}

// checkGenerated type-checks the input together with the generated output and
// returns the parsed generated file.
func checkGenerated(input string, output []byte, info *types.Info) (*ast.File, error) {
	fset := token.NewFileSet()
	src, err := parser.ParseFile(fset, "input.go", input, 0)
	if err != nil {
		return nil, err
	}
	gen, err := parser.ParseFile(fset, "generated.go", output, 0)
	if err != nil {
		return nil, err
	}

	conf := types.Config{Importer: sharedSourceImporter}
	_, err = conf.Check("test", fset, []*ast.File{src, gen}, info)
	return gen, err
}

// TestDuplicateEnumValues verifies that enums whose non-skipped enumerators
// share a value or collide on serialized names are rejected. Their lookups
// would otherwise fail to compile or silently shadow entries.
func TestDuplicateEnumValues(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		options    []Option
		err        string
		isDupValue bool
	}{
		{
			name:       "numeric explicit duplicates",
			input:      `package test` + "\n// ENUM(A=1, B=1)\ntype Animal int\n",
			err:        `enum Animal: enumerators AnimalA and AnimalB share value 1`,
			isDupValue: true,
		},
		{
			name:       "numeric implicit collides with explicit",
			input:      `package test` + "\n// ENUM(A=1, B, C=2)\ntype Animal int\n",
			err:        `enum Animal: enumerators AnimalB and AnimalC share value 2`,
			isDupValue: true,
		},
		{
			name:       "numeric same value spelled differently",
			input:      `package test` + "\n// ENUM(A=1, B=0x1)\ntype Animal int\n",
			err:        `enum Animal: enumerators AnimalA and AnimalB share value 1`,
			isDupValue: true,
		},
		{
			name:       "numeric negative duplicates",
			input:      `package test` + "\n// ENUM(A=-1, B=-1)\ntype Animal int\n",
			err:        `enum Animal: enumerators AnimalA and AnimalB share value -1`,
			isDupValue: true,
		},
		{
			name:       "unsigned duplicates",
			input:      `package test` + "\n// ENUM(A=5, B=5)\ntype Animal uint8\n",
			err:        `enum Animal: enumerators AnimalA and AnimalB share value 5`,
			isDupValue: true,
		},
		{
			name:       "float32 values round to the same key",
			input:      `package test` + "\n// ENUM(A=16777216, B=16777217)\ntype Level float32\n",
			err:        `enum Level: enumerators LevelA and LevelB share float32 value 1.6777216e+07`,
			isDupValue: true,
		},
		{
			name:       "float64 values round to the same key",
			input:      `package test` + "\n// ENUM(A=9007199254740992, B=9007199254740993)\ntype Level float64\n",
			err:        `enum Level: enumerators LevelA and LevelB share float64 value 9.007199254740992e+15`,
			isDupValue: true,
		},
		{
			name:       "float32 values round to the same key at the int64 boundary",
			input:      `package test` + "\n// ENUM(A=9223372036854775806, B=9223372036854775807)\ntype Level float32\n",
			err:        `enum Level: enumerators LevelA and LevelB share float32 value 9.223372e+18`,
			isDupValue: true,
		},
		{
			name:       "float64 values round to the same key at the int64 boundary",
			input:      `package test` + "\n// ENUM(A=9223372036854775806, B=9223372036854775807)\ntype Level float64\n",
			err:        `enum Level: enumerators LevelA and LevelB share float64 value 9.223372036854776e+18`,
			isDupValue: true,
		},
		{
			name:       "numeric duplicates without iota",
			input:      `package test` + "\n// ENUM(A=1, B=1)\ntype Animal int\n",
			options:    []Option{WithNoIota()},
			err:        `enum Animal: enumerators AnimalA and AnimalB share value 1`,
			isDupValue: true,
		},
		{
			name:       "numeric duplicates with noparse",
			input:      `package test` + "\n// ENUM(A=1, B=1)\ntype Animal int\n",
			options:    []Option{WithNoParse()},
			err:        `enum Animal: enumerators AnimalA and AnimalB share value 1`,
			isDupValue: true,
		},
		{
			name:  "string duplicates",
			input: `package test` + "\n// ENUM(A=\"active\", B=\"active\")\ntype Status string\n",
			err:   `enum "Status" has duplicate serialized name "active" for values StatusA and StatusB`,
		},
		{
			name:  "string quoted and unquoted duplicates",
			input: `package test` + "\n// ENUM(A=\"active\", B=active)\ntype Status string\n",
			err:   `enum "Status" has duplicate serialized name "active" for values StatusA and StatusB`,
		},
		{
			name:  "string single and double quoted duplicates",
			input: `package test` + "\n// ENUM(A='active', B=\"active\")\ntype Status string\n",
			err:   `enum "Status" has duplicate serialized name "active" for values StatusA and StatusB`,
		},
		{
			name:  "string empty duplicates",
			input: `package test` + "\n// ENUM(A=\"\", B=\"\")\ntype Status string\n",
			err:   `enum "Status" has duplicate serialized name "" for values StatusA and StatusB`,
		},
		{
			name:    "string value collides with lowercase variant",
			input:   `package test` + "\n// ENUM(ACTIVE, active)\ntype Status string\n",
			options: []Option{WithLowercaseVariant()},
			err:     `enum "Status" has colliding case-insensitive name "active" for values StatusACTIVE and StatusActive`,
		},
		{
			name:    "string value collides with later lowercase variant",
			input:   `package test` + "\n// ENUM(active, ACTIVE)\ntype Status string\n",
			options: []Option{WithLowercaseVariant()},
			err:     `enum "Status" has colliding case-insensitive name "active" for values StatusActive and StatusACTIVE`,
		},
		{
			name:    "string values with the same lowercase form",
			input:   `package test` + "\n// ENUM(Active, ACTIVE)\ntype Status string\n",
			options: []Option{WithCaseInsensitiveParse()},
			err:     `enum "Status" has colliding case-insensitive name "active" for values StatusActive and StatusACTIVE`,
		},
		{
			name:       "string sqlint implicit collides with explicit",
			input:      `package test` + "\n// ENUM(A=1, B, C=2)\ntype Status string\n",
			options:    []Option{WithSQLInt()},
			err:        `enum Status: enumerators StatusB and StatusC share SQL integer value 2`,
			isDupValue: true,
		},
		{
			name:       "string sqlint duplicates with noparse",
			input:      `package test` + "\n// ENUM(A=1, B, C=2)\ntype Status string\n",
			options:    []Option{WithNoParse(), WithSQLInt()},
			err:        `enum Status: enumerators StatusB and StatusC share SQL integer value 2`,
			isDupValue: true,
		},
		{
			name:       "string sqlnullint explicit duplicates",
			input:      `package test` + "\n// ENUM(A=3, B=3)\ntype Status string\n",
			options:    []Option{WithSQLNullInt()},
			err:        `enum Status: enumerators StatusA and StatusB share SQL integer value 3`,
			isDupValue: true,
		},
		{
			name:       "string sqlnullint duplicates with noparse",
			input:      `package test` + "\n// ENUM(A=3, B=3)\ntype Status string\n",
			options:    []Option{WithNoParse(), WithSQLNullInt()},
			err:        `enum Status: enumerators StatusA and StatusB share SQL integer value 3`,
			isDupValue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGenerator(tt.options...)
			f, err := parser.ParseFile(g.fileSet, "TestDuplicateEnumValues", tt.input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.Error(t, err)
			if tt.isDupValue {
				require.ErrorIs(t, err, errDuplicateEnumValue)
			}
			require.ErrorContains(t, err, tt.err)
			assert.Nil(t, output, "no source should be generated for an enum with duplicate values")
		})
	}
}

// TestUniqueEnumValues verifies that the duplicate check does not reject enums
// whose generated lookup maps have unique keys.
func TestUniqueEnumValues(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		options []Option
	}{
		{
			name:  "numeric explicit values",
			input: `package test` + "\n// ENUM(A=1, B=2)\ntype Animal int\n",
		},
		{
			name:  "numeric implicit values",
			input: `package test` + "\n// ENUM(A=1, B, C=3)\ntype Animal int\n",
		},
		{
			name:  "numeric duplicate with skipped enumerator",
			input: `package test` + "\n// ENUM(A=1, _=1, B)\ntype Animal int\n",
		},
		{
			name:  "numeric duplicate of skipped enumerator",
			input: `package test` + "\n// ENUM(_, A=0)\ntype Animal int\n",
		},
		{
			name:  "float32 values that stay distinct",
			input: `package test` + "\n// ENUM(A=16777216, B=16777218)\ntype Level float32\n",
		},
		{
			name:  "float64 values that stay distinct",
			input: `package test` + "\n// ENUM(A=9007199254740992, B=9007199254740994)\ntype Level float64\n",
		},
		{
			// 2^24+1 is halfway between 2^24 and 2^24+2, and rounds to the
			// even neighbor 2^24, not to 2^24+2.
			name:  "float32 values that a tie rounds apart",
			input: `package test` + "\n// ENUM(A=16777217, B=16777218)\ntype Level float32\n",
		},
		{
			// 2^53+1 is halfway between 2^53 and 2^53+2, and rounds to the
			// even neighbor 2^53, not to 2^53+2.
			name:  "float64 values that a tie rounds apart",
			input: `package test` + "\n// ENUM(A=9007199254740993, B=9007199254740994)\ntype Level float64\n",
		},
		{
			name:  "string values",
			input: `package test` + "\n// ENUM(A=\"active\", B=\"inactive\")\ntype Status string\n",
		},
		{
			name:  "string values differing only in case",
			input: `package test` + "\n// ENUM(ACTIVE, active)\ntype Status string\n",
		},
		{
			name:    "string values with distinct lowercase forms",
			input:   `package test` + "\n// ENUM(ACTIVE, Inactive)\ntype Status string\n",
			options: []Option{WithLowercaseVariant()},
		},
		{
			name:    "string lowercase values with lowercase lookups",
			input:   `package test` + "\n// ENUM(active, inactive)\ntype Status string\n",
			options: []Option{WithLowercaseVariant()},
		},
		{
			name:    "string sqlint unique integers",
			input:   `package test` + "\n// ENUM(A=1, B, C=3)\ntype Status string\n",
			options: []Option{WithSQLInt(), WithSQLNullInt()},
		},
		{
			name:  "string duplicate integers without sqlint",
			input: `package test` + "\n// ENUM(A=1, B, C=2)\ntype Status string\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGenerator(tt.options...)
			f, err := parser.ParseFile(g.fileSet, "TestUniqueEnumValues", tt.input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.NoError(t, err)
			require.NotEmpty(t, output)
			require.NoError(t, typeCheckGenerated(t, tt.input, output))
		})
	}
}

// TestBoundaryEnumConstants verifies that the constants emitted at the
// boundaries of the range of the parsed values are the parsed values, and
// that they are accepted as unique. Subtracting the enumerator index used to
// wrap around there, which silently gave float enums the wrong value and made
// the constants of integer enums overflow.
func TestBoundaryEnumConstants(t *testing.T) {
	tests := []struct {
		name     string
		enumType string
		decl     string
		want     map[string]any // int64 for an integer enum, float64 for a float enum
	}{
		{
			name:     "signed integer at the int64 boundaries",
			enumType: "int64",
			decl:     `ENUM(A=0, B=-9223372036854775808, C=9223372036854775807)`,
			want: map[string]any{
				"LevelA": int64(0),
				"LevelB": int64(math.MinInt64),
				"LevelC": int64(math.MaxInt64),
			},
		},
		{
			name:     "float32 at the int64 boundaries",
			enumType: "float32",
			decl:     `ENUM(A=0, B=-9223372036854775808, C=9223372036854775807)`,
			want: map[string]any{
				"LevelA": float64(0),
				"LevelB": -0x1p63,
				"LevelC": 0x1p63, // 2^63-1 rounds up to 2^63
			},
		},
		{
			name:     "float64 at the int64 boundaries",
			enumType: "float64",
			decl:     `ENUM(A=0, B=-9223372036854775808, C=9223372036854775807)`,
			want: map[string]any{
				"LevelA": float64(0),
				"LevelB": -0x1p63,
				"LevelC": 0x1p63, // 2^63-1 rounds up to 2^63
			},
		},
		{
			name:     "unsigned value below its index",
			enumType: "uint8",
			decl:     `ENUM(A, _=0, B=1)`,
			want: map[string]any{
				"LevelA": int64(0),
				"LevelB": int64(1),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := "package test\n// " + tt.decl + "\ntype Level " + tt.enumType + "\n"
			g := NewGenerator()
			f, err := parser.ParseFile(g.fileSet, "TestBoundaryEnumConstants", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.NoError(t, err)

			constants := generatedConstants(t, input, output)
			for name, want := range tt.want {
				assertEnumConstant(t, constants, name, want)
			}
		})
	}
}

// assertEnumConstant asserts that the generated constant has the wanted
// value: an int64 or uint64 for an integer enum, a float64 for a float enum.
func assertEnumConstant(t *testing.T, constants map[string]constant.Value, name string, want any) {
	t.Helper()

	got, ok := constants[name]
	require.True(t, ok, "constant %s is not declared", name)
	switch want := want.(type) {
	case int64:
		require.Equal(t, constant.Int, got.Kind(), "%s = %s is not an integer constant", name, got)
		v, exact := constant.Int64Val(got)
		require.True(t, exact, "%s = %s does not fit in an int64", name, got)
		assert.Equal(t, want, v)
	case uint64:
		require.Equal(t, constant.Int, got.Kind(), "%s = %s is not an integer constant", name, got)
		v, exact := constant.Uint64Val(got)
		require.True(t, exact, "%s = %s does not fit in a uint64", name, got)
		assert.Equal(t, want, v)
	case float64:
		require.Equal(t, constant.Float, got.Kind(), "%s = %s is not a float constant", name, got)
		v, _ := constant.Float64Val(got)
		assert.Equal(t, want, v)
	}
}

// TestOffset verifies the offset that is added to iota, which has to stay
// exact when it does not fit in the type of the parsed value.
func TestOffset(t *testing.T) {
	tests := []struct {
		name     string
		index    int
		enumType string
		value    any
		want     string
	}{
		{name: "signed", index: 1, enumType: "int64", value: int64(5), want: "4"},
		{name: "signed negative", index: 2, enumType: "int", value: int64(-5), want: "-7"},
		{name: "signed below the int64 range", index: 1, enumType: "float64", value: int64(math.MinInt64), want: "-9223372036854775809"},
		{name: "unsigned", index: 2, enumType: "uint8", value: uint64(5), want: "3"},
		{name: "unsigned below zero", index: 2, enumType: "uint8", value: uint64(1), want: "-1"},
		{name: "unsigned above the int64 range", index: 1, enumType: "uint64", value: uint64(math.MaxUint64), want: "18446744073709551614"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Offset(tt.index, tt.enumType, EnumValue{ValueInt: tt.value}))
		})
	}
}

// TestImplicitEnumValueOverflow verifies that an enumerator without an
// explicit value is rejected when the value that follows the previous
// enumerator ran past the largest value an enumerator of the enum type can
// hold: the declared width of a predeclared integer type, or the int64 or
// uint64 the parsed values are stored in for any other type. The parser used
// to wrap around there or to emit a constant that overflows the enum type,
// which does not compile.
func TestImplicitEnumValueOverflow(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		options []Option
		err     string
	}{
		{
			name:  "signed implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=9223372036854775807, B)\ntype Level int64\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			name:  "unsigned implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=18446744073709551615, B)\ntype Level uint64\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 18446744073709551615, the largest value of uint64`,
		},
		{
			name:  "int8 implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=127, B)\ntype Level int8\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 127, the largest value of int8`,
		},
		{
			name:  "uint8 implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=255, B)\ntype Level uint8\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 255, the largest value of uint8`,
		},
		{
			name:  "byte implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=255, B)\ntype Level byte\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 255, the largest value of byte`,
		},
		{
			name:  "int16 implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=32767, B)\ntype Level int16\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 32767, the largest value of int16`,
		},
		{
			name:  "uint16 implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=65535, B)\ntype Level uint16\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 65535, the largest value of uint16`,
		},
		{
			name:  "int32 implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=2147483647, B)\ntype Level int32\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 2147483647, the largest value of int32`,
		},
		{
			name:  "rune implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=2147483647, B)\ntype Level rune\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 2147483647, the largest value of rune`,
		},
		{
			name:  "uint32 implicit value after the largest value",
			input: `package test` + "\n// ENUM(A=4294967295, B)\ntype Level uint32\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 4294967295, the largest value of uint32`,
		},
		{
			name:  "int8 implicit value after an explicit value past the largest value",
			input: `package test` + "\n// ENUM(A=200, B)\ntype Level int8\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 127, the largest value of int8`,
		},
		{
			name:  "int8 first of several implicit values",
			input: `package test` + "\n// ENUM(A=127, B, C)\ntype Level int8\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 127, the largest value of int8`,
		},
		{
			name:  "int8 implicit skip after the largest value",
			input: `package test` + "\n// ENUM(A=127, _)\ntype Level int8\n",
			err:   `enum Level: enumerator _ has no explicit value and cannot follow 127, the largest value of int8`,
		},
		{
			// The skipped enumerator of a numeric enum emits a constant of
			// the enum type, which would overflow it.
			name:  "int8 implicit skip before an explicit value",
			input: `package test` + "\n// ENUM(A=127, _, B=5)\ntype Level int8\n",
			err:   `enum Level: enumerator _ has no explicit value and cannot follow 127, the largest value of int8`,
		},
		{
			name:    "int8 without iota",
			input:   `package test` + "\n// ENUM(A=127, B)\ntype Level int8\n",
			options: []Option{WithNoIota()},
			err:     `enum Level: enumerator LevelB has no explicit value and cannot follow 127, the largest value of int8`,
		},
		{
			name:  "unsigned platform sized type",
			input: `package test` + "\n// ENUM(A=18446744073709551615, B)\ntype Level uint\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 18446744073709551615, the largest value of uint64`,
		},
		{
			name:  "float enum",
			input: `package test` + "\n// ENUM(A=9223372036854775807, B)\ntype Level float64\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			name:    "without iota",
			input:   `package test` + "\n// ENUM(A=9223372036854775807, B)\ntype Level int64\n",
			options: []Option{WithNoIota()},
			err:     `enum Level: enumerator LevelB has no explicit value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			name:  "first of several implicit values",
			input: `package test` + "\n// ENUM(A=9223372036854775807, B, C)\ntype Level int64\n",
			err:   `enum Level: enumerator LevelB has no explicit value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			name:  "implicit skip after the largest value",
			input: `package test` + "\n// ENUM(A=9223372036854775807, _)\ntype Level int64\n",
			err:   `enum Level: enumerator _ has no explicit value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			// The skipped enumerator of a numeric enum emits a constant of
			// the enum type, which would take the wrapped value.
			name:  "implicit skip before an explicit value",
			input: `package test` + "\n// ENUM(A=9223372036854775807, _, B=5)\ntype Level int64\n",
			err:   `enum Level: enumerator _ has no explicit value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			name:    "string enum with sqlint",
			input:   `package test` + "\n// ENUM(A=9223372036854775807, B)\ntype Status string\n",
			options: []Option{WithSQLInt()},
			err:     `enum Status: enumerator StatusB has no explicit SQL integer value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			name:    "string enum with sqlnullint and an explicit string value",
			input:   `package test` + "\n// ENUM(A=9223372036854775807, B=\"b\")\ntype Status string\n",
			options: []Option{WithSQLNullInt()},
			err:     `enum Status: enumerator StatusB has no explicit SQL integer value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			// The skipped enumerator leaves the SQL integer values exhausted.
			name:    "string enum with sqlint implicit value after a skipped enumerator",
			input:   `package test` + "\n// ENUM(A=9223372036854775807, _, B)\ntype Status string\n",
			options: []Option{WithSQLInt()},
			err:     `enum Status: enumerator StatusB has no explicit SQL integer value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			name:    "string enum with sqlnullint implicit value after several skipped enumerators",
			input:   `package test` + "\n// ENUM(A=9223372036854775807, _, _, B)\ntype Status string\n",
			options: []Option{WithSQLNullInt()},
			err:     `enum Status: enumerator StatusB has no explicit SQL integer value and cannot follow 9223372036854775807, the largest value of int64`,
		},
		{
			name:    "string enum with sqlint explicit string value after a skipped enumerator with an explicit string value",
			input:   `package test` + "\n// ENUM(A=9223372036854775807, _=\"x\", B=\"b\")\ntype Status string\n",
			options: []Option{WithSQLInt()},
			err:     `enum Status: enumerator StatusB has no explicit SQL integer value and cannot follow 9223372036854775807, the largest value of int64`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGenerator(tt.options...)
			f, err := parser.ParseFile(g.fileSet, "TestImplicitEnumValueOverflow", tt.input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.ErrorIs(t, err, errEnumValueOverflow)
			// The wrapped value is unique, so this is not a duplicate.
			require.NotErrorIs(t, err, errDuplicateEnumValue)
			require.ErrorContains(t, err, tt.err)
			assert.Nil(t, output, "no source should be generated for an enum with an overflowing implicit value")
		})
	}
}

// TestImplicitEnumValueAtLimit verifies that the overflow check does not
// reject enums whose enumerators all have a value.
func TestImplicitEnumValueAtLimit(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		options  []Option
		constant string
		want     any // int64 or uint64, when constant is set
	}{
		{
			name:     "largest signed value is the last enumerator",
			input:    `package test` + "\n// ENUM(A=0, B=9223372036854775807)\ntype Level int64\n",
			constant: "LevelB",
			want:     int64(math.MaxInt64),
		},
		{
			name:     "implicit signed value reaches the largest value",
			input:    `package test` + "\n// ENUM(A=9223372036854775806, B)\ntype Level int64\n",
			constant: "LevelB",
			want:     int64(math.MaxInt64),
		},
		{
			name:     "implicit unsigned value reaches the largest value",
			input:    `package test` + "\n// ENUM(A=18446744073709551614, B)\ntype Level uint64\n",
			constant: "LevelB",
			want:     uint64(math.MaxUint64),
		},
		{
			name:     "implicit value reaches the largest int8 value",
			input:    `package test` + "\n// ENUM(A=126, B)\ntype Level int8\n",
			constant: "LevelB",
			want:     int64(math.MaxInt8),
		},
		{
			name:     "implicit value reaches the largest uint8 value",
			input:    `package test` + "\n// ENUM(A=254, B)\ntype Level uint8\n",
			constant: "LevelB",
			want:     uint64(math.MaxUint8),
		},
		{
			name:     "implicit value reaches the largest byte value",
			input:    `package test` + "\n// ENUM(A=254, B)\ntype Level byte\n",
			constant: "LevelB",
			want:     int64(math.MaxUint8),
		},
		{
			name:     "implicit value reaches the largest int16 value",
			input:    `package test` + "\n// ENUM(A=32766, B)\ntype Level int16\n",
			constant: "LevelB",
			want:     int64(math.MaxInt16),
		},
		{
			name:     "implicit value reaches the largest uint16 value",
			input:    `package test` + "\n// ENUM(A=65534, B)\ntype Level uint16\n",
			constant: "LevelB",
			want:     uint64(math.MaxUint16),
		},
		{
			name:     "implicit value reaches the largest int32 value",
			input:    `package test` + "\n// ENUM(A=2147483646, B)\ntype Level int32\n",
			constant: "LevelB",
			want:     int64(math.MaxInt32),
		},
		{
			name:     "implicit value reaches the largest rune value",
			input:    `package test` + "\n// ENUM(A=2147483646, B)\ntype Level rune\n",
			constant: "LevelB",
			want:     int64(math.MaxInt32),
		},
		{
			name:     "implicit value reaches the largest uint32 value",
			input:    `package test` + "\n// ENUM(A=4294967294, B)\ntype Level uint32\n",
			constant: "LevelB",
			want:     uint64(math.MaxUint32),
		},
		{
			name:     "largest int8 value is the last enumerator",
			input:    `package test` + "\n// ENUM(A=0, B=127)\ntype Level int8\n",
			constant: "LevelB",
			want:     int64(math.MaxInt8),
		},
		{
			name:     "explicit value after the largest int8 value",
			input:    `package test` + "\n// ENUM(A=127, B=5)\ntype Level int8\n",
			constant: "LevelB",
			want:     int64(5),
		},
		{
			name:     "explicit skip after the largest int8 value",
			input:    `package test` + "\n// ENUM(A=127, _=5, B)\ntype Level int8\n",
			constant: "LevelB",
			want:     int64(6),
		},
		{
			name:     "implicit value reaches the largest uint8 value without iota",
			input:    `package test` + "\n// ENUM(A=254, B)\ntype Level uint8\n",
			options:  []Option{WithNoIota()},
			constant: "LevelB",
			want:     uint64(math.MaxUint8),
		},
		{
			name:     "explicit value after the largest value",
			input:    `package test` + "\n// ENUM(A=9223372036854775807, B=5)\ntype Level int64\n",
			constant: "LevelB",
			want:     int64(5),
		},
		{
			name:     "explicit skip after the largest value",
			input:    `package test` + "\n// ENUM(A=9223372036854775807, _=5, B)\ntype Level int64\n",
			constant: "LevelB",
			want:     int64(6),
		},
		{
			name:    "string enum without an SQL integer mapping",
			input:   `package test` + "\n// ENUM(A=9223372036854775807, B)\ntype Status string\n",
			options: []Option{WithSQLDriver()},
		},
		{
			name:    "string enum with an explicit SQL integer after the largest value",
			input:   `package test` + "\n// ENUM(A=9223372036854775807, B=5)\ntype Status string\n",
			options: []Option{WithSQLInt()},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGenerator(tt.options...)
			f, err := parser.ParseFile(g.fileSet, "TestImplicitEnumValueAtLimit", tt.input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.NoError(t, err)
			require.NotEmpty(t, output)
			require.NoError(t, typeCheckGenerated(t, tt.input, output))

			if tt.constant != "" {
				assertEnumConstant(t, generatedConstants(t, tt.input, output), tt.constant, tt.want)
			}
		})
	}
}

// TestSkippedStringEnumValueAtLimit verifies that a skipped enumerator of a
// string enum is accepted when the SQL integer values ran out. It emits only
// a string constant and is left out of the SQL integer maps, so it needs no
// integer value of its own. It consumes none either: the SQL integer values
// stay exhausted until an explicit integer resets them.
func TestSkippedStringEnumValueAtLimit(t *testing.T) {
	tests := []struct {
		name    string
		decl    string
		options []Option
		ints    map[string]int64 // entries of sqlIntStatusValue
	}{
		{
			name:    "skipped enumerator before an explicit integer",
			decl:    `ENUM(A=9223372036854775807, _, B=5)`,
			options: []Option{WithSQLInt()},
			ints:    map[string]int64{"StatusA": math.MaxInt64, "StatusB": 5},
		},
		{
			name:    "skipped enumerator before an explicit integer with sqlnullint",
			decl:    `ENUM(A=9223372036854775807, _, B=5)`,
			options: []Option{WithSQLNullInt()},
			ints:    map[string]int64{"StatusA": math.MaxInt64, "StatusB": 5},
		},
		{
			name:    "trailing skipped enumerator",
			decl:    `ENUM(A=9223372036854775807, _)`,
			options: []Option{WithSQLInt()},
			ints:    map[string]int64{"StatusA": math.MaxInt64},
		},
		{
			name:    "several skipped enumerators",
			decl:    `ENUM(A=9223372036854775807, _, _, B=5)`,
			options: []Option{WithSQLInt()},
			ints:    map[string]int64{"StatusA": math.MaxInt64, "StatusB": 5},
		},
		{
			name:    "skipped enumerator with an explicit string value",
			decl:    `ENUM(A=9223372036854775807, _="x", B=5)`,
			options: []Option{WithSQLInt()},
			ints:    map[string]int64{"StatusA": math.MaxInt64, "StatusB": 5},
		},
		{
			name:    "skipped enumerator with an explicit integer resets the sequence",
			decl:    `ENUM(A=9223372036854775807, _=5, B)`,
			options: []Option{WithSQLInt()},
			ints:    map[string]int64{"StatusA": math.MaxInt64, "StatusB": 6},
		},
		{
			name:    "skipped enumerator takes the largest value",
			decl:    `ENUM(A=9223372036854775806, _, B=5)`,
			options: []Option{WithSQLInt()},
			ints:    map[string]int64{"StatusA": math.MaxInt64 - 1, "StatusB": 5},
		},
		{
			// A skipped enumerator keeps consuming values while there are
			// some left.
			name:    "skipped enumerator before an implicit integer",
			decl:    `ENUM(A=1, _, B)`,
			options: []Option{WithSQLInt()},
			ints:    map[string]int64{"StatusA": 1, "StatusB": 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := "package test\n// " + tt.decl + "\ntype Status string\n"
			g := NewGenerator(tt.options...)
			f, err := parser.ParseFile(g.fileSet, "TestSkippedStringEnumValueAtLimit", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.NoError(t, err)
			require.NotEmpty(t, output)
			require.NoError(t, typeCheckGenerated(t, input, output))

			assert.Equal(t, tt.ints, generatedSQLIntValues(t, input, output, "Status"))
		})
	}
}

// TestImplicitEnumValueOverflowFailsGeneration verifies that an overflowing
// implicit value in one enum fails the whole file rather than silently
// dropping that enum.
func TestImplicitEnumValueOverflowFailsGeneration(t *testing.T) {
	input := `package test

// ENUM(A, B)
type Color int

// ENUM(A=9223372036854775807, B)
type Level int64
`
	g := NewGenerator()
	f, err := parser.ParseFile(g.fileSet, "TestImplicitEnumValueOverflowFailsGeneration", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.ErrorIs(t, err, errEnumValueOverflow)
	require.ErrorContains(t, err, `enum Level: enumerator LevelB has no explicit value and cannot follow 9223372036854775807, the largest value of int64`)
	assert.Nil(t, output)
}

// TestImplicitEnumValueOverflowWithCustomTemplate verifies that the overflow
// check does not depend on the built-in templates: an enumerator that has no
// value left to take is rejected whatever template renders the enum.
func TestImplicitEnumValueOverflowWithCustomTemplate(t *testing.T) {
	enumPath := filepath.Join(t.TempDir(), "enum.tmpl")
	require.NoError(t, os.WriteFile(enumPath, []byte(`{{define "enum"}}const (
{{- range .enum.Values}}
	{{.PrefixedName}} {{$.enum.Name}} = {{directVal $.enum.Type .}}
{{- end}}
)
{{end}}`), 0o600))

	input := `package test` + "\n// ENUM(A=18446744073709551615, B)\ntype Level uint64\n"
	g := NewGenerator(WithTemplates(enumPath))
	f, err := parser.ParseFile(g.fileSet, "TestImplicitEnumValueOverflowWithCustomTemplate", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.ErrorIs(t, err, errEnumValueOverflow)
	require.ErrorContains(t, err, `enum Level: enumerator LevelB has no explicit value and cannot follow 18446744073709551615, the largest value of uint64`)
	assert.Nil(t, output)
}

// TestDuplicateEnumValuesFailsGeneration verifies that a duplicate value in one
// enum fails the whole file rather than silently dropping that enum.
func TestDuplicateEnumValuesFailsGeneration(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		options    []Option
		err        string
		isDupValue bool
	}{
		{
			name: "valid numeric with duplicate string value",
			input: `package test

// ENUM(A, B)
type Color int

// ENUM(A="active", B="active")
type Status string
`,
			err: `enum "Status" has duplicate serialized name "active" for values StatusA and StatusB`,
		},
		{
			name: "mixed sqlint valid numeric with duplicate string SQL integer",
			input: `package test

// ENUM(A=1, B=2)
type Color int

// ENUM(A=1, B, C=2)
type Status string
`,
			options:    []Option{WithSQLInt()},
			err:        `enum Status: enumerators StatusB and StatusC share SQL integer value 2`,
			isDupValue: true,
		},
		{
			name: "mixed sqlint duplicate numeric with valid string",
			input: `package test

// ENUM(A=1, B=1)
type Color int

// ENUM(A=1, B=2)
type Status string
`,
			options:    []Option{WithSQLInt()},
			err:        `enum Color: enumerators ColorA and ColorB share value 1`,
			isDupValue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGenerator(tt.options...)
			f, err := parser.ParseFile(g.fileSet, "TestDuplicateEnumValuesFailsGeneration", tt.input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.Error(t, err)
			if tt.isDupValue {
				require.ErrorIs(t, err, errDuplicateEnumValue)
			}
			require.ErrorContains(t, err, tt.err)
			assert.Nil(t, output)
		})
	}
}

// TestDuplicateEnumValuesWithCustomTemplate verifies that the uniqueness
// requirement of the built-in lookup maps is only enforced while the built-in
// templates are the ones rendering the enums. A user template that redefines
// "enum" or "enum_string" decides for itself which keys it emits.
func TestDuplicateEnumValuesWithCustomTemplate(t *testing.T) {
	dir := t.TempDir()
	consts := `const (
{{- range .enum.Values}}
	{{.PrefixedName}} {{$.enum.Name}} = {{directVal $.enum.Type .}}
{{- end}}
)
`
	enumPath := filepath.Join(dir, "enum.tmpl")
	require.NoError(t, os.WriteFile(enumPath, []byte(`{{define "enum"}}`+consts+`{{end}}`), 0o600))
	enumStringPath := filepath.Join(dir, "enum_string.tmpl")
	require.NoError(t, os.WriteFile(enumStringPath, []byte(`{{define "enum_string"}}`+consts+`{{end}}`), 0o600))
	additionalPath := filepath.Join(dir, "additional.tmpl")
	require.NoError(t, os.WriteFile(additionalPath, []byte("// {{.enum.Name}}\n"), 0o600))

	tests := []struct {
		name       string
		input      string
		options    []Option
		contains   []string
		err        string
		isDupValue bool
	}{
		{
			name:     "redefined numeric template",
			input:    `package test` + "\n// ENUM(A=1, B=1)\ntype Animal int\n",
			options:  []Option{WithTemplates(enumPath)},
			contains: []string{"AnimalA Animal = 1", "AnimalB Animal = 1"},
		},
		{
			name:     "redefined numeric template with forcelower duplicate names",
			input:    `package test` + "\n// ENUM(İ, I)\ntype Animal int\n",
			options:  []Option{WithTemplates(enumPath), WithForceLower()},
			contains: []string{"Animalİ Animal = 0", "AnimalI Animal = 1"},
		},
		{
			name:     "redefined string template",
			input:    `package test` + "\n// ENUM(A=\"active\", B=\"active\")\ntype Status string\n",
			options:  []Option{WithTemplates(enumStringPath)},
			contains: []string{`StatusA Status = "active"`, `StatusB Status = "active"`},
		},
		{
			name:     "redefined string template with sqlint duplicate integers",
			input:    `package test` + "\n// ENUM(A=1, B=1)\ntype Status string\n",
			options:  []Option{WithTemplates(enumStringPath), WithSQLInt()},
			contains: []string{`StatusA Status = "A"`, `StatusB Status = "B"`},
		},
		{
			name:    "redefined numeric template keeps string validation",
			input:   `package test` + "\n// ENUM(A=\"active\", B=\"active\")\ntype Status string\n",
			options: []Option{WithTemplates(enumPath)},
			err:     `enum "Status" has duplicate serialized name "active" for values StatusA and StatusB`,
		},
		{
			name:    "redefined numeric template keeps string lowercase validation",
			input:   `package test` + "\n// ENUM(ACTIVE, active)\ntype Status string\n",
			options: []Option{WithTemplates(enumPath), WithLowercaseVariant()},
			err:     `enum "Status" has colliding case-insensitive name "active" for values StatusACTIVE and StatusActive`,
		},
		{
			name:       "additional template keeps validation",
			input:      `package test` + "\n// ENUM(A=1, B=1)\ntype Animal int\n",
			options:    []Option{WithTemplates(additionalPath)},
			err:        `enum Animal: enumerators AnimalA and AnimalB share value 1`,
			isDupValue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGenerator(tt.options...)
			f, err := parser.ParseFile(g.fileSet, "TestDuplicateEnumValuesWithCustomTemplate", tt.input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			if tt.err != "" {
				require.Error(t, err)
				if tt.isDupValue {
					require.ErrorIs(t, err, errDuplicateEnumValue)
				}
				require.ErrorContains(t, err, tt.err)
				assert.Nil(t, output, "no source should be generated for an enum with duplicate values")
				return
			}

			require.NoError(t, err)
			for _, want := range tt.contains {
				assert.Contains(t, string(output), want)
			}
			require.NoError(t, typeCheckGenerated(t, tt.input, output))
		})
	}
}

// TestAliasing
func TestAliasing(t *testing.T) {
	input := `package test
	// ENUM(a,b,CDEF) with some extra text
	type Animal int
	`
	aliases, err := ParseAliases([]string{"CDEF:C"})
	require.NoError(t, err)
	g := NewGenerator(
		WithoutSnakeToCamel(),
		WithAliases(aliases),
	)
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Contains(t, string(output), "// AnimalC is a Animal of type CDEF.")
	if false { // Debugging statement
		fmt.Println(string(output))
	}
}

// TestParanthesesParsing
func TestParenthesesParsing(t *testing.T) {
	input := `package test
	// This is a pre-enum comment that needs (to be handled properly)
	// ENUM(
	//	abc (x),
	//). This is an extra string comment (With parentheses of it's own)
	// And (another line) with Parentheses
	type Animal string
	`
	g := NewGenerator()
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Contains(t, string(output), "// AnimalAbcX is a Animal of type abc (x).")
	assert.NotContains(t, string(output), "// AnimalAnd")
	if false { // Debugging statement
		fmt.Println(string(output))
	}
}

// TestQuotedStrings
func TestQuotedStrings(t *testing.T) {
	input := `package test
	// This is a pre-enum comment that needs (to be handled properly)
	// ENUM(
	//	abc (x),
	//  ghi = "20",
	//). This is an extra string comment (With parentheses of it's own)
	// And (another line) with Parentheses
	type Animal string
	`
	g := NewGenerator()
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Contains(t, string(output), "// AnimalAbcX is a Animal of type abc (x).")
	assert.Contains(t, string(output), "AnimalGhi Animal = \"20\"")
	assert.NotContains(t, string(output), "// AnimalAnd")
	if false { // Debugging statement
		fmt.Println(string(output))
	}
}

// TestValueComments tests that we can override the comment of a value
// AND that anything after a value comment (// in //) is ignored, even if that
// would close the enum declaration.
func TestValueComments(t *testing.T) {
	input := `package test
	// This is a pre-enum comment that needs (to be handled properly)
	//ENUM(
	//  dog, // woof :)
	//  cat, // meow :3
	//)
	type Animal string
	`
	g := NewGenerator(WithNoComments())

	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	fmt.Println(string(output))
	assert.Contains(t, string(output), "\t// woof :)\n\tAnimalDog Animal = \"dog\"\n\t// meow :3\n\tAnimalCat Animal = \"cat\"")
}

func TestStringWithSingleDoubleQuoteValue(t *testing.T) {
	input := `package test
	// ENUM(DoubleQuote='"')
	type Char string
	`
	g := NewGenerator()
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Contains(t, string(output), "CharDoubleQuote Char = \"\\\"\"")
	if false { // Debugging statement
		fmt.Println(string(output))
	}
}

func TestStringWithSingleSingleQuoteValue(t *testing.T) {
	input := `package test
	// ENUM(SingleQuote="'")
	type Char string
	`
	g := NewGenerator()
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Contains(t, string(output), "CharSingleQuote Char = \"'\"")
	if false { // Debugging statement
		fmt.Println(string(output))
	}
}

func TestStringWithSingleBacktickValue(t *testing.T) {
	input := `package test
	// ENUM(SingleQuote="` + "`" + `")
	type Char string
	`
	g := NewGenerator()
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Contains(t, string(output), "CharSingleQuote Char = \"`\"")
	if false { // Debugging statement
		fmt.Println(string(output))
	}
}

// TestNewGeneratorWithConfig tests the NewGeneratorWithConfig constructor
func TestNewGeneratorWithConfig(t *testing.T) {
	config := GeneratorConfig{
		NoPrefix:        true,
		LowercaseLookup: true,
		Marshal:         true,
		SQL:             true,
		SQLInt:          true,
		JSONPkg:         "custom/json",
		Prefix:          "TestPrefix",
		BuildTags:       []string{"tag1", "tag2"},
		Initialisms:     []string{"HTTP", "URL"},
		NoComments:      true,
		Values:          true,
		Len:             true,
		NoIter:          true,
	}

	g := NewGeneratorWithConfig(config)

	assert.NotNil(t, g)
	assert.Equal(t, config.NoPrefix, g.NoPrefix)
	assert.Equal(t, config.LowercaseLookup, g.LowercaseLookup)
	assert.Equal(t, config.Marshal, g.Marshal)
	assert.Equal(t, config.SQL, g.SQL)
	assert.Equal(t, config.SQLInt, g.SQLInt)
	assert.Equal(t, config.JSONPkg, g.JSONPkg)
	assert.Equal(t, config.Prefix, g.Prefix)
	assert.Equal(t, config.BuildTags, g.BuildTags)
	assert.Equal(t, config.Initialisms, g.Initialisms)
	assert.Equal(t, config.NoComments, g.NoComments)
	assert.Equal(t, config.Values, g.Values)
	assert.Equal(t, config.Len, g.Len)
	assert.Equal(t, config.NoIter, g.NoIter)

	// Test default values
	assert.Equal(t, "-", g.Version)
	assert.Equal(t, "-", g.Revision)
	assert.Equal(t, "-", g.BuildDate)
	assert.Equal(t, "-", g.BuiltBy)
	assert.NotNil(t, g.knownTemplates)
	assert.NotNil(t, g.t)
	assert.NotNil(t, g.fileSet)
	assert.NotNil(t, g.userTemplateNames)
}

// TestNewGeneratorConfig tests the NewGeneratorConfig constructor
func TestNewGeneratorConfig(t *testing.T) {
	config := NewGeneratorConfig()

	assert.NotNil(t, config)
	assert.False(t, config.NoPrefix)
	assert.False(t, config.Len)
	assert.False(t, config.NoIter)
	assert.NotNil(t, config.ReplacementNames)
	assert.Equal(t, "encoding/json", config.JSONPkg)
	assert.Empty(t, config.ReplacementNames)
}

// TestWithSQLInt tests the WithSQLInt option
func TestWithSQLInt(t *testing.T) {
	config := &GeneratorConfig{}
	option := WithSQLInt()

	assert.False(t, config.SQLInt)
	option(config)
	assert.True(t, config.SQLInt)
}

// TestWithValues tests the WithValues option
func TestWithValues(t *testing.T) {
	config := &GeneratorConfig{}
	option := WithValues()

	assert.False(t, config.Values)
	option(config)
	assert.True(t, config.Values)
}

// TestWithJsonPkg tests the WithJsonPkg option
func TestWithJsonPkg(t *testing.T) {
	config := &GeneratorConfig{}
	testPkg := "custom/json/package"
	option := WithJsonPkg(testPkg)

	assert.Empty(t, config.JSONPkg)
	option(config)
	assert.Equal(t, testPkg, config.JSONPkg)
}

// TestWithNoComments tests the WithNoComments option
func TestWithNoComments(t *testing.T) {
	config := &GeneratorConfig{}
	option := WithNoComments()

	assert.False(t, config.NoComments)
	option(config)
	assert.True(t, config.NoComments)
}

// TestWithBuildTags tests the WithBuildTags option
func TestWithBuildTags(t *testing.T) {
	config := &GeneratorConfig{}
	testTags := []string{"tag1", "tag2", "tag3"}
	option := WithBuildTags(testTags...)

	assert.Empty(t, config.BuildTags)
	option(config)
	assert.Equal(t, testTags, config.BuildTags)

	// Test appending more tags
	moreTags := []string{"tag4", "tag5"}
	option2 := WithBuildTags(moreTags...)
	option2(config)
	expectedTags := append(testTags, moreTags...)
	assert.Equal(t, expectedTags, config.BuildTags)
}

// TestAllOptionsIntegration tests using multiple options together
func TestAllOptionsIntegration(t *testing.T) {
	g := NewGenerator(
		WithSQLInt(),
		WithValues(),
		WithLen(),
		WithNoIter(),
		WithJsonPkg("custom/json"),
		WithNoComments(),
		WithBuildTags("integration", "test"),
		WithInitialisms("HTTP", "URL"),
	)

	assert.True(t, g.SQLInt)
	assert.True(t, g.Values)
	assert.True(t, g.Len)
	assert.True(t, g.NoIter)
	assert.Equal(t, "custom/json", g.JSONPkg)
	assert.True(t, g.NoComments)
	assert.Equal(t, []string{"integration", "test"}, g.BuildTags)
	assert.Equal(t, []string{"HTTP", "URL"}, g.Initialisms)
}

// TestGeneratorConfigWithTemplates tests NewGeneratorWithConfig with templates
func TestGeneratorConfigWithTemplates(t *testing.T) {
	config := GeneratorConfig{
		// Use empty template file names to avoid file not found errors
		TemplateFileNames: []string{},
	}

	g := NewGeneratorWithConfig(config)
	assert.NotNil(t, g)
	assert.Equal(t, config.TemplateFileNames, g.TemplateFileNames)

	// Test with non-empty but valid scenario - no actual templates needed for coverage
	config2 := GeneratorConfig{
		NoPrefix: true,
		Values:   true,
	}
	g2 := NewGeneratorWithConfig(config2)
	assert.NotNil(t, g2)
	assert.True(t, g2.NoPrefix)
	assert.True(t, g2.Values)
}

// TestNoParseOption tests the WithNoParse option
func TestNoParseOption(t *testing.T) {
	g := NewGenerator(WithNoParse())
	assert.True(t, g.NoParse, "NoParse should be true when WithNoParse is used")
}

// TestNoParseWithIntEnum tests that NoParse flag removes Parse method from int enums
func TestNoParseWithIntEnum(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(WithNoParse())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should not contain Parse method
	assert.NotContains(t, outputStr, "func ParseNumber")
	assert.NotContains(t, outputStr, "func parseNumber")
	assert.NotContains(t, outputStr, "var _NumberValue")

	// Should still contain other methods
	assert.Contains(t, outputStr, "func (x Number) String()")
	assert.Contains(t, outputStr, "func (x Number) IsValid()")
}

// TestNoParseWithStringEnum tests that NoParse flag removes Parse method from string enums
func TestNoParseWithStringEnum(t *testing.T) {
	input := `package test

// ENUM(alpha, beta, gamma)
type Greek string
`
	g := NewGenerator(WithNoParse())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should not contain Parse method
	assert.NotContains(t, outputStr, "func ParseGreek")
	assert.NotContains(t, outputStr, "func parseGreek")
	// String enum IsValid still needs its lookup table.
	assert.Contains(t, outputStr, "var _GreekValue")

	// Should still contain other methods
	assert.Contains(t, outputStr, "func (x Greek) String()")
	assert.Contains(t, outputStr, "func (x Greek) IsValid()")
}

// TestNoParseWithMarshalCreatesUnexported tests that NoParse with Marshal creates unexported parse
func TestNoParseWithMarshalCreatesUnexported(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(WithNoParse(), WithMarshal())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should not contain public Parse method
	assert.NotContains(t, outputStr, "func ParseNumber(")

	// Should contain unexported parse method
	assert.Contains(t, outputStr, "func parseNumber(")
	assert.Contains(t, outputStr, "var _NumberValue")

	// Should contain marshal methods that use the unexported parse
	assert.Contains(t, outputStr, "func (x *Number) UnmarshalText(")
	assert.Contains(t, outputStr, "parseNumber(name)")
}

// TestNoParseWithSQLCreatesUnexported tests that NoParse with SQL creates unexported parse
func TestNoParseWithSQLCreatesUnexported(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(WithNoParse(), WithSQLDriver())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should not contain public Parse method
	assert.NotContains(t, outputStr, "func ParseNumber(")

	// Should contain unexported parse method
	assert.Contains(t, outputStr, "func parseNumber(")

	// Should contain Scan method that uses the unexported parse
	assert.Contains(t, outputStr, "func (x *Number) Scan(")
	// The Scan method should reference parseNumber somewhere
	assert.Regexp(t, `parseNumber\([^)]+\)`, outputStr)
}

// TestNoParseWithSQLIntOmitsNumericParse tests that --sqlint, which only adds SQL
// methods to string enums, does not keep the parse code of numeric enums.
func TestNoParseWithSQLIntOmitsNumericParse(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int

// ENUM(alpha, beta, gamma)
type Greek string
`
	g := NewGenerator(WithNoParse(), WithSQLInt())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// The numeric enum has no SQL methods, so nothing needs its parser.
	assert.NotContains(t, outputStr, "func ParseNumber(")
	assert.NotContains(t, outputStr, "func parseNumber(")
	assert.NotContains(t, outputStr, "var _NumberValue")
	assert.NotContains(t, outputStr, "ErrInvalidNumber")
	assert.NotContains(t, outputStr, "errNumberNilPtr")
	assert.NotContains(t, outputStr, "func (x *Number) Scan(")
	assert.NotContains(t, outputStr, "func (x Number) Value(")
	assert.Contains(t, outputStr, "func (x Number) String()")
	assert.Contains(t, outputStr, "func (x Number) IsValid()")

	// The string enum keeps its SQL integer methods and the unexported parser they use.
	assert.NotContains(t, outputStr, "func ParseGreek(")
	assert.Contains(t, outputStr, "func parseGreek(")
	assert.Contains(t, outputStr, "var _GreekValue")
	assert.Contains(t, outputStr, "var errGreekNilPtr")
	assert.Contains(t, outputStr, "func (x *Greek) Scan(")
	assert.Contains(t, outputStr, "func (x Greek) Value(")
	assert.Contains(t, outputStr, "ErrInvalidGreek")
}

// TestNoParseWithSQLIntNumericOnly verifies an isolated numeric enum file with
// --noparse --sqlint emits clean imports and omits all parse and SQL artifacts.
func TestNoParseWithSQLIntNumericOnly(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(WithNoParse(), WithSQLInt())
	f, err := parser.ParseFile(g.fileSet, "number.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)
	assert.NotContains(t, outputStr, "func ParseNumber(")
	assert.NotContains(t, outputStr, "func parseNumber(")
	assert.NotContains(t, outputStr, "var _NumberValue")
	assert.NotContains(t, outputStr, "ErrInvalidNumber")
	assert.NotContains(t, outputStr, "errNumberNilPtr")
	assert.NotContains(t, outputStr, "func (x *Number) Scan(")
	assert.NotContains(t, outputStr, "func (x Number) Value(")
	assert.Contains(t, outputStr, "func (x Number) String()")
	assert.Contains(t, outputStr, "func (x Number) IsValid()")

	parsed, err := parser.ParseFile(token.NewFileSet(), "number_enum.go", output, 0)
	require.NoError(t, err)
	var importsList []string
	for _, imp := range parsed.Imports {
		importsList = append(importsList, imp.Path.Value)
	}
	assert.Equal(t, []string{`"fmt"`, `"iter"`, `"slices"`}, importsList)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/test\n\ngo 1.26\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "number.go"), []byte(input), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "number_enum.go"), output, 0o600))

	cmd := exec.CommandContext(t.Context(), "go", "vet", "./...")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	res, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", res)
}

// TestNoParseWithSQLAndOtherFlagsNumeric tests interacting flag combinations on a numeric enum.
func TestNoParseWithSQLAndOtherFlagsNumeric(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	cases := []struct {
		name        string
		opts        []Option
		contains    []string
		notContains []string
	}{
		{
			name: "noparse and sqlnullint",
			opts: []Option{WithNoParse(), WithSQLNullInt()},
			contains: []string{
				"func parseNumber(",
				"var _NumberValue",
				"ErrInvalidNumber",
				"func (x *Number) Scan(",
				"func (x Number) Value(",
				"type NullNumber struct",
			},
			notContains: []string{"func ParseNumber("},
		},
		{
			name: "noparse and sqlnullstr",
			opts: []Option{WithNoParse(), WithSQLNullStr()},
			contains: []string{
				"func parseNumber(",
				"var _NumberValue",
				"ErrInvalidNumber",
				"func (x *Number) Scan(",
				"func (x Number) Value(",
				"type NullNumber struct",
			},
			notContains: []string{"func ParseNumber("},
		},
		{
			name: "noparse sqlint and sql",
			opts: []Option{WithNoParse(), WithSQLInt(), WithSQLDriver()},
			contains: []string{
				"func parseNumber(",
				"var _NumberValue",
				"ErrInvalidNumber",
				"func (x *Number) Scan(",
				"func (x Number) Value(",
			},
			notContains: []string{"func ParseNumber("},
		},
		{
			name: "noparse sqlint and marshal",
			opts: []Option{WithNoParse(), WithSQLInt(), WithMarshal()},
			contains: []string{
				"func parseNumber(",
				"var _NumberValue",
				"ErrInvalidNumber",
				"func (x *Number) UnmarshalText(",
			},
			notContains: []string{
				"func ParseNumber(",
				"func (x *Number) Scan(",
				"func (x Number) Value(",
				"errNumberNilPtr",
			},
		},
		{
			name: "noparse sqlint and flag",
			opts: []Option{WithNoParse(), WithSQLInt(), WithFlag()},
			contains: []string{
				"func parseNumber(",
				"var _NumberValue",
				"ErrInvalidNumber",
				"func (x *Number) Set(",
			},
			notContains: []string{
				"func ParseNumber(",
				"func (x *Number) Scan(",
				"func (x Number) Value(",
				"errNumberNilPtr",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGenerator(tc.opts...)
			f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.NoError(t, err)
			require.NotNil(t, output)

			outputStr := string(output)
			for _, want := range tc.contains {
				assert.Contains(t, outputStr, want)
			}
			for _, forbid := range tc.notContains {
				assert.NotContains(t, outputStr, forbid)
			}
		})
	}
}

// TestAnySQLEnabledPerEnumTemplateData verifies custom templates see per-enum anySQLEnabled values.
func TestAnySQLEnabledPerEnumTemplateData(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "sql_flag.tmpl")
	require.NoError(t, os.WriteFile(tmplPath, []byte("const {{.enum.Name}}HasSQL = {{.anySQLEnabled}}\n"), 0o600))

	input := `package test

// ENUM(one, two, three)
type Number int

// ENUM(alpha, beta, gamma)
type Greek string
`
	cases := []struct {
		name     string
		opts     []Option
		numSQL   string
		greekSQL string
	}{
		{
			name:     "sqlint only",
			opts:     []Option{WithSQLInt()},
			numSQL:   "false",
			greekSQL: "true",
		},
		{
			name:     "noparse and sqlint",
			opts:     []Option{WithNoParse(), WithSQLInt()},
			numSQL:   "false",
			greekSQL: "true",
		},
		{
			name:     "sql driver",
			opts:     []Option{WithSQLDriver()},
			numSQL:   "true",
			greekSQL: "true",
		},
		{
			name:     "sqlnullint",
			opts:     []Option{WithSQLNullInt()},
			numSQL:   "true",
			greekSQL: "true",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := append([]Option{WithTemplates(tmplPath)}, tc.opts...)
			g := NewGenerator(opts...)
			f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.NoError(t, err)
			outputStr := string(output)

			assert.Contains(t, outputStr, "const NumberHasSQL = "+tc.numSQL)
			assert.Contains(t, outputStr, "const GreekHasSQL = "+tc.greekSQL)
		})
	}
}

// TestNoParseWithFlagCreatesUnexported tests that NoParse with Flag creates unexported parse
func TestNoParseWithFlagCreatesUnexported(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(WithNoParse(), WithFlag())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should not contain public Parse method
	assert.NotContains(t, outputStr, "func ParseNumber(")

	// Should contain unexported parse method
	assert.Contains(t, outputStr, "func parseNumber(")

	// Should contain Set method that uses the unexported parse
	assert.Contains(t, outputStr, "func (x *Number) Set(")
	assert.Contains(t, outputStr, "parseNumber(val)")
}

// TestNoParseWithMultipleFeaturesCreatesUnexported tests NoParse with multiple features
func TestNoParseWithMultipleFeaturesCreatesUnexported(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(WithNoParse(), WithMarshal(), WithSQLDriver(), WithFlag())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should not contain public Parse method
	assert.NotContains(t, outputStr, "func ParseNumber(")

	// Should contain exactly one unexported parse method
	assert.Contains(t, outputStr, "func parseNumber(")

	// Should contain all the feature methods
	assert.Contains(t, outputStr, "func (x *Number) UnmarshalText(")
	assert.Contains(t, outputStr, "func (x *Number) Scan(")
	assert.Contains(t, outputStr, "func (x *Number) Set(")
}

// TestNoParseDoesNotAffectOtherMethods tests that NoParse doesn't break other functionality
func TestNoParseDoesNotAffectOtherMethods(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(
		WithNoParse(),
		WithNames(),
		WithValues(),
		WithPtr(),
	)
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should not contain Parse method
	assert.NotContains(t, outputStr, "func ParseNumber")
	assert.NotContains(t, outputStr, "func parseNumber")

	// Should contain other methods
	assert.Contains(t, outputStr, "func NumberNames()")
	assert.Contains(t, outputStr, "func NumberValues()")
	assert.Contains(t, outputStr, "func (x Number) Ptr()")
	assert.Contains(t, outputStr, "func (x Number) String()")
	assert.Contains(t, outputStr, "func (x Number) IsValid()")
}

// TestNoParseWithStringEnumAndMarshal tests NoParse with string enum and marshal
func TestNoParseWithStringEnumAndMarshal(t *testing.T) {
	input := `package test

// ENUM(alpha, beta, gamma)
type Greek string
`
	g := NewGenerator(WithNoParse(), WithMarshal())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should not contain public Parse method
	assert.NotContains(t, outputStr, "func ParseGreek(")

	// Should contain unexported parse method
	assert.Contains(t, outputStr, "func parseGreek(")

	// Should contain marshal methods
	assert.Contains(t, outputStr, "func (x *Greek) UnmarshalText(")
	assert.Contains(t, outputStr, "parseGreek(string(text))")
}

// TestNoParseOmitsErrorVariable tests that NoParse without dependent features omits ErrInvalidXXX
func TestNoParseOmitsErrorVariable(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(WithNoParse())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should NOT contain error variable since Parse is not generated
	assert.NotContains(t, outputStr, "var ErrInvalidNumber")
	assert.NotContains(t, outputStr, "ErrInvalidNumber")
}

// TestNoParseWithMarshalIncludesErrorVariable tests that error is generated when needed
func TestNoParseWithMarshalIncludesErrorVariable(t *testing.T) {
	input := `package test

// ENUM(one, two, three)
type Number int
`
	g := NewGenerator(WithNoParse(), WithMarshal())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should contain error variable since parseNumber uses it
	assert.Contains(t, outputStr, "var ErrInvalidNumber")
}

// TestNoParseWithStringEnumOmitsErrorVariable tests error omission with string enums
func TestNoParseWithStringEnumOmitsErrorVariable(t *testing.T) {
	input := `package test

// ENUM(alpha, beta, gamma)
type Greek string
`
	g := NewGenerator(WithNoParse())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should NOT contain error variable
	assert.NotContains(t, outputStr, "var ErrInvalidGreek")
	assert.NotContains(t, outputStr, "ErrInvalidGreek")
}

// TestStringEnumWithSQLIntIncludesErrorVariable tests that sqlint generates error even with noparse
func TestStringEnumWithSQLIntIncludesErrorVariable(t *testing.T) {
	input := `package test

// ENUM(alpha, beta, gamma)
type Greek string
`
	g := NewGenerator(WithNoParse(), WithSQLInt())
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	require.NotNil(t, output)

	outputStr := string(output)

	// Should contain error variable because lookupSqlInt and Value use it
	assert.Contains(t, outputStr, "var ErrInvalidGreek")
	assert.Contains(t, outputStr, "lookupSqlIntGreek")
}

// TestInitialismParsing verifies CLI initialism parsing, trimming, deduplication, and validation.
func TestInitialismParsing(t *testing.T) {
	tests := map[string]struct {
		input  []string
		result []string
		err    string
	}{
		"no initialisms": {
			result: nil,
		},
		"single entry": {
			input:  []string{"HTTP"},
			result: []string{"HTTP"},
		},
		"comma separated": {
			input:  []string{"HTTP,URL,ID"},
			result: []string{"HTTP", "URL", "ID"},
		},
		"multiple flags": {
			input:  []string{"HTTP", "URL,ID", "API"},
			result: []string{"HTTP", "URL", "ID", "API"},
		},
		"deduplication": {
			input:  []string{"HTTP,HTTP,URL"},
			result: []string{"HTTP", "URL"},
		},
		"whitespace trimmed": {
			input:  []string{" HTTP , URL "},
			result: []string{"HTTP", "URL"},
		},
		"all empty entries": {
			input:  []string{"", " , "},
			result: nil,
		},
		"invalid lowercase": {
			input: []string{"Http"},
			err:   `invalid initialism "Http": must be all uppercase ASCII letters; use "HTTP" (e.g., --initialism HTTP)`,
		},
		"invalid number": {
			input: []string{"H2"},
			err:   `invalid initialism "H2": must be all uppercase ASCII letters (e.g., --initialism HTTP,URL,ID)`,
		},
		"invalid underscore": {
			input: []string{"HTTP_URL"},
			err:   `invalid initialism "HTTP_URL": must be all uppercase ASCII letters (e.g., --initialism HTTP,URL,ID)`,
		},
		"invalid non-ascii uppercase": {
			input: []string{"Ü"},
			err:   `invalid initialism "Ü": must be all uppercase ASCII letters (e.g., --initialism HTTP,URL,ID)`,
		},
		"invalid entry after valid entries": {
			input: []string{"HTTP", "URL, H2 ,ID"},
			err:   `invalid initialism "H2": must be all uppercase ASCII letters (e.g., --initialism HTTP,URL,ID)`,
		},
		"empty entries ignored": {
			input:  []string{"HTTP,,URL"},
			result: []string{"HTTP", "URL"},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			result, err := ParseInitialisms(tc.input)
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.result, result)
			}
		})
	}
}

// TestWithInitialisms verifies that WithInitialisms sets and appends entries on GeneratorConfig.
func TestWithInitialisms(t *testing.T) {
	config := &GeneratorConfig{}
	option := WithInitialisms("HTTP", "URL")
	option(config)
	assert.Equal(t, []string{"HTTP", "URL"}, config.Initialisms)

	// Test appending
	option2 := WithInitialisms("API")
	option2(config)
	assert.Equal(t, []string{"HTTP", "URL", "API"}, config.Initialisms)
}

// TestInitialismsProgrammaticValidation verifies programmatic initialism normalization and validation
// across both WithInitialisms and GeneratorConfig construction, including files with no enums.
func TestInitialismsProgrammaticValidation(t *testing.T) {
	enumInput := `package test

// ENUM(http)
type Method int
`
	emptyInput := `package test

type Plain int
`
	constructors := map[string]func([]string) *Generator{
		"options": func(initialisms []string) *Generator {
			return NewGenerator(WithInitialisms(initialisms...))
		},
		"config": func(initialisms []string) *Generator {
			return NewGeneratorWithConfig(GeneratorConfig{
				Initialisms: initialisms,
			})
		},
	}

	invalidCases := map[string]struct {
		initialisms []string
		err         string
	}{
		"digit": {
			initialisms: []string{"H2"},
			err:         `invalid initialism "H2": must be ASCII letters`,
		},
		"comma": {
			initialisms: []string{"HTTP,URL"},
			err:         `invalid initialism "HTTP,URL": must be ASCII letters`,
		},
		"underscore": {
			initialisms: []string{"HTTP_URL"},
			err:         `invalid initialism "HTTP_URL": must be ASCII letters`,
		},
		"punctuation": {
			initialisms: []string{"HTTP!"},
			err:         `invalid initialism "HTTP!": must be ASCII letters`,
		},
		"non-ascii": {
			initialisms: []string{"ß"},
			err:         `invalid initialism "ß": must be ASCII letters`,
		},
	}

	for constructorName, constructor := range constructors {
		t.Run(constructorName, func(t *testing.T) {
			t.Run("valid trimmed and empty entries", func(t *testing.T) {
				initialisms := []string{"  http  ", "", "   ", "HTTP"}
				g := constructor(initialisms)
				f, err := parser.ParseFile(g.fileSet, "test.go", enumInput, parser.ParseComments)
				require.NoError(t, err)

				output, err := g.Generate(f)
				require.NoError(t, err)
				assert.Contains(t, string(output), "MethodHTTP")
				assert.Equal(t, []string{"  http  ", "", "   ", "HTTP"}, initialisms)
				assert.Equal(t, []string{"  http  ", "", "   ", "HTTP"}, g.Initialisms)
				_, err = checkGenerated(enumInput, output, nil)
				require.NoError(t, err)
			})

			for name, tc := range invalidCases {
				t.Run("invalid "+name+" with enum", func(t *testing.T) {
					g := constructor(tc.initialisms)
					f, err := parser.ParseFile(g.fileSet, "test.go", enumInput, parser.ParseComments)
					require.NoError(t, err)

					output, err := g.Generate(f)
					require.EqualError(t, err, tc.err)
					assert.Nil(t, output)
				})

				t.Run("invalid "+name+" without enum", func(t *testing.T) {
					g := constructor(tc.initialisms)
					f, err := parser.ParseFile(g.fileSet, "test.go", emptyInput, parser.ParseComments)
					require.NoError(t, err)

					output, err := g.Generate(f)
					require.EqualError(t, err, tc.err)
					assert.Nil(t, output)
				})
			}
		})
	}

	t.Run("post-construction mutation", func(t *testing.T) {
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", enumInput, parser.ParseComments)
		require.NoError(t, err)

		g.Initialisms = []string{"HTTP"}
		output, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(output), "MethodHTTP")
		_, err = checkGenerated(enumInput, output, nil)
		require.NoError(t, err)

		g.Initialisms = []string{"H1"}
		output, err = g.Generate(f)
		require.EqualError(t, err, `invalid initialism "H1": must be ASCII letters`)
		assert.Nil(t, output)

		g.Initialisms = []string{"HTTP"}
		output, err = g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(output), "MethodHTTP")
		_, err = checkGenerated(enumInput, output, nil)
		require.NoError(t, err)
	})
}

// TestInitialismsIdentifierCollisions verifies that intra-enum and cross-enum constant
// identifier collisions introduced by initialism rewriting are rejected during generation,
// while custom template overrides and non-colliding declarations continue to succeed.
func TestInitialismsIdentifierCollisions(t *testing.T) {
	collisionCases := map[string]struct {
		input       string
		options     []Option
		errContains []string
	}{
		"intra-enum numeric": {
			input:       "package test\n\n// ENUM(http, HTTP)\ntype Method int\n",
			options:     []Option{WithInitialisms("HTTP")},
			errContains: []string{"Method", "MethodHTTP", `"http"`, `"HTTP"`},
		},
		"intra-enum string": {
			input:       "package test\n\n// ENUM(Http, HTTP)\ntype Protocol string\n",
			options:     []Option{WithInitialisms("HTTP")},
			errContains: []string{"Protocol", "ProtocolHTTP", `"Http"`, `"HTTP"`},
		},
		"intra-enum noprefix": {
			input:       "package test\n\n// ENUM(http, HTTP)\ntype Method int\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{"Method", `"HTTP"`, `"http"`},
		},
		"intra-enum noparse": {
			input:       "package test\n\n// ENUM(http, HTTP)\ntype Method int\n",
			options:     []Option{WithNoParse(), WithInitialisms("HTTP")},
			errContains: []string{"Method", "MethodHTTP", `"http"`, `"HTTP"`},
		},
		"cross-enum rewritten type prefix": {
			input:       "package test\n\n// ENUM(created)\ntype UserId int\n\n// ENUM(created)\ntype UserID int\n",
			options:     []Option{WithInitialisms("ID")},
			errContains: []string{"UserID", "UserId", "UserIDCreated"},
		},
		"cross-enum mixed numeric and string rewritten prefix": {
			input:       "package test\n\n// ENUM(created)\ntype UserId int\n\n// ENUM(created)\ntype UserID string\n",
			options:     []Option{WithInitialisms("ID")},
			errContains: []string{"UserID", "UserId", "UserIDCreated"},
		},
		"cross-enum noprefix": {
			input:       "package test\n\n// ENUM(http)\ntype A int\n\n// ENUM(HTTP)\ntype B string\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{`"A"`, `"B"`, `"HTTP"`},
		},
		"numeric collides with enum type": {
			input:       "package test\n\n// ENUM(http)\ntype HTTP int\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{"type declaration", `"HTTP"`},
		},
		"string collides with enum type": {
			input:       "package test\n\n// ENUM(http)\ntype HTTP string\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{"type declaration", `"HTTP"`},
		},
		"numeric collides with generated Parse helper": {
			input:       "package test\n\n// ENUM(parse_http)\ntype HTTP int\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{"generated helper", `"ParseHTTP"`},
		},
		"string collides with generated Parse helper": {
			input:       "package test\n\n// ENUM(parse_http)\ntype HTTP string\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{"generated helper", `"ParseHTTP"`},
		},
		"numeric collides with generated MustParse helper": {
			input:       "package test\n\n// ENUM(must_parse_http)\ntype HTTP int\n",
			options:     []Option{WithNoPrefix(), WithMustParse(), WithInitialisms("HTTP")},
			errContains: []string{"generated helper", `"MustParseHTTP"`},
		},
		"numeric collides with generated ErrInvalid helper": {
			input:       "package test\n\n// ENUM(err_invalid_http)\ntype HTTP int\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{"generated helper", `"ErrInvalidHTTP"`},
		},
		"numeric collides with generated Names helper even with prefix": {
			input:       "package test\n\n// ENUM(names)\ntype HTTP int\n",
			options:     []Option{WithNames(), WithInitialisms("HTTP")},
			errContains: []string{"generated helper", `"HTTPNames"`},
		},
		"numeric collides with generated Null helper": {
			input:       "package test\n\n// ENUM(null_http)\ntype HTTP int\n",
			options:     []Option{WithNoPrefix(), WithSQLNullStr(), WithInitialisms("HTTP")},
			errContains: []string{"generated helper", `"NullHTTP"`},
		},
		"numeric collides with unexported parse helper": {
			input:       "package test\n\n// ENUM(http)\ntype HTTP int\n",
			options:     []Option{WithNoPrefix(), WithPrefix("parse"), WithoutSnakeToCamel(), WithNoParse(), WithMarshal(), WithInitialisms("HTTP")},
			errContains: []string{"generated helper", `"parseHTTP"`},
		},
		"cross-enum constant collides with another enum's generated helper": {
			input:       "package test\n\n// ENUM(parse_http)\ntype Alpha int\n\n// ENUM(get)\ntype HTTP int\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{"generated helper", `"ParseHTTP"`, `"HTTP"`},
		},
		"string collides with handwritten package-level const in input file": {
			input:       "package test\n\nconst ProtocolHTTP = \"x\"\n\n// ENUM(http)\ntype Protocol string\n",
			options:     []Option{WithInitialisms("HTTP")},
			errContains: []string{"const declaration", `"ProtocolHTTP"`},
		},
		"numeric collides with handwritten package-level func in input file": {
			input:       "package test\n\nfunc MethodHTTP() {}\n\n// ENUM(http)\ntype Method int\n",
			options:     []Option{WithInitialisms("HTTP")},
			errContains: []string{"func declaration", `"MethodHTTP"`},
		},
		"rewritten constant collides with second name in grouped var declaration": {
			input:       "package test\n\nvar (\n\tother, MethodHTTP int\n)\n\n// ENUM(http)\ntype Method int\n",
			options:     []Option{WithInitialisms("HTTP")},
			errContains: []string{"var declaration", `"MethodHTTP"`, `"http"`},
		},
		"rewritten constant collides with explicit import alias in input file": {
			input:       "package test\n\nimport HTTP \"net/http\"\n\n// ENUM(http)\ntype Method int\n",
			options:     []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			errContains: []string{"import declaration", `"HTTP"`},
		},
	}

	for name, tc := range collisionCases {
		t.Run("rejects "+name, func(t *testing.T) {
			g := NewGenerator(tc.options...)
			f, err := parser.ParseFile(g.fileSet, "test.go", tc.input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.ErrorIs(t, err, errDuplicateEnumIdentifier)
			assert.Nil(t, output)
			for _, want := range tc.errContains {
				assert.Contains(t, err.Error(), want)
			}
		})
	}

	t.Run("custom enum template skips built-in identifier collision check", func(t *testing.T) {
		tmplPath := filepath.Join(t.TempDir(), "custom.tmpl")
		require.NoError(t, os.WriteFile(tmplPath, []byte(`{{define "enum"}}// custom {{.enum.Name}}`+"\n{{end}}"), 0o600))

		input := "package test\n\n// ENUM(http, HTTP)\ntype Method int\n"
		g := NewGenerator(WithInitialisms("HTTP"), WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
		require.NoError(t, err)

		output, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(output), "// custom Method")

		helperInput := "package test\n\n// ENUM(http, parse_http)\ntype HTTP int\n"
		g2 := NewGenerator(WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(tmplPath))
		f2, err := parser.ParseFile(g2.fileSet, "test.go", helperInput, parser.ParseComments)
		require.NoError(t, err)

		output2, err := g2.Generate(f2)
		require.NoError(t, err)
		assert.Contains(t, string(output2), "// custom HTTP")
	})

	nonCollidingCases := map[string]struct {
		input   string
		options []Option
		wants   []string
	}{
		"numeric distinct case without initialisms": {
			input: "package test\n\n// ENUM(http, HTTP)\ntype Method int\n",
			wants: []string{"MethodHttp", "MethodHTTP"},
		},
		"string distinct case without initialisms": {
			input: "package test\n\n// ENUM(Http, HTTP)\ntype Protocol string\n",
			wants: []string{"ProtocolHttp", "ProtocolHTTP"},
		},
		"multiple skip placeholders with initialisms": {
			input:   "package test\n\n// ENUM(http, _, url, _)\ntype Method int\n",
			options: []Option{WithInitialisms("HTTP", "URL")},
			wants:   []string{"MethodHTTP", "MethodURL"},
		},
		"rewritten prefix with distinct values": {
			input:   "package test\n\n// ENUM(created)\ntype UserId int\n\n// ENUM(deleted)\ntype UserID int\n",
			options: []Option{WithInitialisms("ID")},
			wants:   []string{"UserIDCreated", "UserIDDeleted"},
		},
		"numeric parse_http allowed when noparse disables Parse helper": {
			input:   "package test\n\n// ENUM(parse_http)\ntype HTTP int\n",
			options: []Option{WithNoPrefix(), WithNoParse(), WithInitialisms("HTTP")},
			wants:   []string{"ParseHTTP"},
		},
		"numeric http and parse_http without initialisms": {
			input:   "package test\n\n// ENUM(http, parse_http)\ntype HTTP int\n",
			options: []Option{WithNoPrefix()},
			wants:   []string{"Http", "ParseHttp"},
		},
		"string http and parse_http without initialisms": {
			input:   "package test\n\n// ENUM(http, parse_http)\ntype HTTP string\n",
			options: []Option{WithNoPrefix()},
			wants:   []string{"Http", "ParseHttp"},
		},
		"method declaration does not collide with constant": {
			input:   "package test\n\n// ENUM(get)\ntype HTTP int\n\nfunc (HTTP) Get() {}\n",
			options: []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			wants:   []string{"Get"},
		},
		"function local does not collide with rewritten constant": {
			input:   "package test\n\n// ENUM(http)\ntype Method int\n\nfunc f() int { const MethodHTTP = 1; return MethodHTTP }\n",
			options: []Option{WithInitialisms("HTTP")},
			wants:   []string{"MethodHTTP"},
		},
		"blank initialisms leave a case-distinct package variable alone": {
			input:   "package test\n\nvar MethodHTTP int\n\n// ENUM(http)\ntype Method int\n",
			options: []Option{WithInitialisms("", " \t")},
			wants:   []string{"MethodHttp"},
		},
		"blank import does not collide with rewritten constant": {
			input:   "package test\n\nimport _ \"net/http\"\n\n// ENUM(http)\ntype Method int\n",
			options: []Option{WithNoPrefix(), WithInitialisms("HTTP")},
			wants:   []string{"HTTP"},
		},
	}

	for name, tc := range nonCollidingCases {
		t.Run("allows "+name, func(t *testing.T) {
			g := NewGenerator(tc.options...)
			f, err := parser.ParseFile(g.fileSet, "test.go", tc.input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.NoError(t, err)
			for _, want := range tc.wants {
				assert.Contains(t, string(output), want)
			}
			_, err = checkGenerated(tc.input, output, nil)
			require.NoError(t, err)
		})
	}

	t.Run("shared helper template overrides skip suppressed helper reservation", func(t *testing.T) {
		tmpDir := t.TempDir()
		namesTmpl := filepath.Join(tmpDir, "no_names.tmpl")
		require.NoError(t, os.WriteFile(namesTmpl, []byte(`{{define "_go_enum_names"}}// names disabled`+"\n{{end}}"), 0o600))

		stringerTmpl := filepath.Join(tmpDir, "custom_stringer.tmpl")
		require.NoError(t, os.WriteFile(stringerTmpl, []byte(`{{define "stringer"}}const _HTTPName = "names"`+"\n{{end}}"), 0o600))

		mustParseTmpl := filepath.Join(tmpDir, "no_mustparse.tmpl")
		require.NoError(t, os.WriteFile(mustParseTmpl, []byte(`{{define "_go_enum_mustparse"}}// mustparse disabled`+"\n{{end}}"), 0o600))

		allowedCases := map[string]struct {
			input    string
			options  []Option
			contains []string
		}{
			"numeric _go_enum_names override": {
				input:    "package test\n\n// ENUM(names)\ntype HTTP int\n",
				options:  []Option{WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(namesTmpl)},
				contains: []string{"HTTPNames", "// names disabled"},
			},
			"string _go_enum_names override": {
				input:    "package test\n\n// ENUM(names)\ntype HTTP string\n",
				options:  []Option{WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(namesTmpl)},
				contains: []string{"HTTPNames", "// names disabled"},
			},
			"numeric stringer override skips _go_enum_names": {
				input:    "package test\n\n// ENUM(names)\ntype HTTP int\n",
				options:  []Option{WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(stringerTmpl)},
				contains: []string{"HTTPNames"},
			},
			"numeric _go_enum_mustparse override": {
				input:    "package test\n\n// ENUM(must_parse_http)\ntype HTTP int\n",
				options:  []Option{WithNoPrefix(), WithMustParse(), WithInitialisms("HTTP"), WithTemplates(mustParseTmpl)},
				contains: []string{"MustParseHTTP", "// mustparse disabled"},
			},
		}

		for name, tc := range allowedCases {
			t.Run(name, func(t *testing.T) {
				g := NewGenerator(tc.options...)
				f, err := parser.ParseFile(g.fileSet, "test.go", tc.input, parser.ParseComments)
				require.NoError(t, err)

				output, err := g.Generate(f)
				require.NoError(t, err)
				outputStr := string(output)
				for _, want := range tc.contains {
					assert.Contains(t, outputStr, want)
				}
				_, err = checkGenerated(tc.input, output, nil)
				require.NoError(t, err)
			})
		}

		t.Run("unmodified Parse helper still rejected when _go_enum_names is overridden", func(t *testing.T) {
			input := "package test\n\n// ENUM(parse_http)\ntype HTTP int\n"
			g := NewGenerator(WithNoPrefix(), WithNames(), WithInitialisms("HTTP"), WithTemplates(namesTmpl))
			f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.ErrorIs(t, err, errDuplicateEnumIdentifier)
			assert.Nil(t, output)
			assert.Contains(t, err.Error(), `"ParseHTTP"`)
		})

		retainNamesTmpl := filepath.Join(tmpDir, "stringer_retain_names.tmpl")
		require.NoError(t, os.WriteFile(retainNamesTmpl, []byte("{{define \"stringer\"}}const _HTTPName = \"names\"\n{{template \"_go_enum_names\" .}}\n{{end}}"), 0o600))

		retainValuesTmpl := filepath.Join(tmpDir, "stringer_retain_values.tmpl")
		require.NoError(t, os.WriteFile(retainValuesTmpl, []byte("{{define \"stringer\"}}const _HTTPName = \"values\"\n{{template \"_go_enum_values\" .}}\n{{end}}"), 0o600))

		t.Run("custom stringer retaining _go_enum_names still rejects HTTPNames", func(t *testing.T) {
			input := "package test\n\n// ENUM(names)\ntype HTTP int\n"
			g := NewGenerator(WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(retainNamesTmpl))
			f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.ErrorIs(t, err, errDuplicateEnumIdentifier)
			assert.Nil(t, output)
			assert.Contains(t, err.Error(), `"HTTPNames"`)
		})

		t.Run("custom stringer retaining _go_enum_values still rejects HTTPValues", func(t *testing.T) {
			input := "package test\n\n// ENUM(values)\ntype HTTP int\n"
			g := NewGenerator(WithValues(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(retainValuesTmpl))
			f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.ErrorIs(t, err, errDuplicateEnumIdentifier)
			assert.Nil(t, output)
			assert.Contains(t, err.Error(), `"HTTPValues"`)
		})

		t.Run("custom stringer retaining overridden _go_enum_names allows HTTPNames", func(t *testing.T) {
			input := "package test\n\n// ENUM(names)\ntype HTTP int\n"
			g := NewGenerator(WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(retainNamesTmpl, namesTmpl))
			f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			require.NoError(t, err)
			assert.Contains(t, string(output), "HTTPNames")
			assert.Contains(t, string(output), "// names disabled")
			_, err = checkGenerated(input, output, nil)
			require.NoError(t, err)
		})

		conditionalNamesTmpl := filepath.Join(tmpDir, "stringer_if_names.tmpl")
		require.NoError(t, os.WriteFile(conditionalNamesTmpl, []byte("{{define \"stringer\"}}const _HTTPName = \"names\"\n{{if not .noparse}}{{template \"_go_enum_names\" .}}{{end}}\n{{end}}"), 0o600))

		conditionalValuesTmpl := filepath.Join(tmpDir, "stringer_if_values.tmpl")
		require.NoError(t, os.WriteFile(conditionalValuesTmpl, []byte("{{define \"stringer\"}}const _HTTPName = \"values\"\n{{if not .noparse}}{{template \"_go_enum_values\" .}}{{end}}\n{{end}}"), 0o600))

		rangeInactiveValuesTmpl := filepath.Join(tmpDir, "stringer_range_inactive_values.tmpl")
		require.NoError(t, os.WriteFile(rangeInactiveValuesTmpl, []byte("{{define \"stringer\"}}const _HTTPName = \"values\"\n{{range (list)}}{{template \"_go_enum_values\" .}}{{end}}\n{{end}}"), 0o600))

		rangeActiveValuesTmpl := filepath.Join(tmpDir, "stringer_range_active_values.tmpl")
		require.NoError(t, os.WriteFile(rangeActiveValuesTmpl, []byte("{{define \"stringer\"}}const _HTTPName = \"values\"\n{{range (list .)}}{{template \"_go_enum_values\" .}}{{end}}\n{{end}}"), 0o600))

		withInactiveNamesTmpl := filepath.Join(tmpDir, "stringer_with_inactive_names.tmpl")
		require.NoError(t, os.WriteFile(withInactiveNamesTmpl, []byte("{{define \"stringer\"}}const _HTTPName = \"names\"\n{{with false}}{{template \"_go_enum_names\" .}}{{end}}\n{{end}}"), 0o600))

		withActiveNamesTmpl := filepath.Join(tmpDir, "stringer_with_active_names.tmpl")
		require.NoError(t, os.WriteFile(withActiveNamesTmpl, []byte("{{define \"stringer\"}}const _HTTPName = \"names\"\n{{with .}}{{template \"_go_enum_names\" .}}{{end}}\n{{end}}"), 0o600))

		redeclareNamesTmpl := filepath.Join(tmpDir, "redeclare_names.tmpl")
		require.NoError(t, os.WriteFile(redeclareNamesTmpl, []byte("{{define \"_go_enum_names\"}}func {{.enum.Name}}Names() []string { return nil }\n{{end}}"), 0o600))

		customHeaderTmpl := filepath.Join(tmpDir, "custom_header.tmpl")
		require.NoError(t, os.WriteFile(customHeaderTmpl, []byte("{{define \"header\"}}package {{.package}}\nconst HTTP = 1\n{{end}}"), 0o600))

		usedHeaderImportTmpl := filepath.Join(tmpDir, "used_header_import.tmpl")
		require.NoError(t, os.WriteFile(usedHeaderImportTmpl, []byte("{{define \"header\"}}package {{.package}}\nimport HTTP \"net/http\"\nvar _ = HTTP.MethodGet\n{{end}}"), 0o600))

		unusedHeaderImportTmpl := filepath.Join(tmpDir, "unused_header_import.tmpl")
		require.NoError(t, os.WriteFile(unusedHeaderImportTmpl, []byte("{{define \"header\"}}package {{.package}}\nimport HTTP \"net/http\"\n{{end}}"), 0o600))

		shadowLocalVarImportTmpl := filepath.Join(tmpDir, "shadow_local_var_import.tmpl")
		require.NoError(t, os.WriteFile(shadowLocalVarImportTmpl, []byte("{{define \"header\"}}package {{.package}}\nimport HTTP \"net/http\"\nfunc probe() {\n\tHTTP := struct{ MethodGet string }{}\n\t_ = HTTP.MethodGet\n}\n{{end}}"), 0o600))

		shadowParamRangeTypeSwitchTmpl := filepath.Join(tmpDir, "shadow_param_range_typeswitch.tmpl")
		require.NoError(t, os.WriteFile(shadowParamRangeTypeSwitchTmpl, []byte("{{define \"header\"}}package {{.package}}\nimport HTTP \"net/http\"\nfunc probe(HTTP struct{ MethodGet string }) {\n\t_ = HTTP.MethodGet\n}\nfunc probeRange(items []struct{ MethodGet string }) {\n\tfor _, HTTP := range items {\n\t\t_ = HTTP.MethodGet\n\t}\n}\nfunc probeTypeSwitch(x any) {\n\tswitch HTTP := x.(type) {\n\tcase struct{ MethodGet string }:\n\t\t_ = HTTP.MethodGet\n\t}\n}\n{{end}}"), 0o600))

		rhsImportBeforeBindTmpl := filepath.Join(tmpDir, "rhs_import_before_bind.tmpl")
		require.NoError(t, os.WriteFile(rhsImportBeforeBindTmpl, []byte("{{define \"header\"}}package {{.package}}\nimport HTTP \"net/http\"\nfunc probe() {\n\tHTTP := HTTP.MethodGet\n\t_ = HTTP\n}\n{{end}}"), 0o600))

		outerBlockImportRefTmpl := filepath.Join(tmpDir, "outer_block_import_ref.tmpl")
		require.NoError(t, os.WriteFile(outerBlockImportRefTmpl, []byte("{{define \"header\"}}package {{.package}}\nimport HTTP \"net/http\"\nfunc probe() {\n\t{\n\t\tHTTP := struct{ MethodGet string }{}\n\t\t_ = HTTP.MethodGet\n\t}\n\t_ = HTTP.MethodGet\n}\n{{end}}"), 0o600))

		receiverShadowSigTmpl := filepath.Join(tmpDir, "receiver_shadow_sig.tmpl")
		require.NoError(t, os.WriteFile(receiverShadowSigTmpl, []byte("{{define \"header\"}}package {{.package}}\nimport HTTP \"net/http\"\ntype worker struct{}\nfunc (HTTP worker) probe() HTTP.Cookie { panic(\"unused\") }\n{{end}}"), 0o600))

		receiverShadowBodyTmpl := filepath.Join(tmpDir, "receiver_shadow_body.tmpl")
		require.NoError(t, os.WriteFile(receiverShadowBodyTmpl, []byte("{{define \"header\"}}package {{.package}}\nimport HTTP \"net/http\"\ntype worker struct{ MethodGet string }\nfunc (HTTP worker) probe() { _ = HTTP.MethodGet }\n{{end}}"), 0o600))

		conditionalAllowedCases := map[string]struct {
			input            string
			options          []Option
			wantConstPattern string
			forbidFunc       string
		}{
			"inactive if branch omits _go_enum_names": {
				input:            "package test\n\n// ENUM(names)\ntype HTTP int\n",
				options:          []Option{WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(conditionalNamesTmpl)},
				wantConstPattern: `(?m)^\s*HTTPNames\s+HTTP\b`,
				forbidFunc:       "func HTTPNames(",
			},
			"inactive if branch omits _go_enum_values": {
				input:            "package test\n\n// ENUM(values)\ntype HTTP int\n",
				options:          []Option{WithValues(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(conditionalValuesTmpl)},
				wantConstPattern: `(?m)^\s*HTTPValues\s+HTTP\b`,
				forbidFunc:       "func HTTPValues(",
			},
			"inactive range branch omits _go_enum_values": {
				input:            "package test\n\n// ENUM(values)\ntype HTTP int\n",
				options:          []Option{WithValues(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(rangeInactiveValuesTmpl)},
				wantConstPattern: `(?m)^\s*HTTPValues\s+HTTP\b`,
				forbidFunc:       "func HTTPValues(",
			},
			"inactive with branch omits _go_enum_names": {
				input:            "package test\n\n// ENUM(names)\ntype HTTP int\n",
				options:          []Option{WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(withInactiveNamesTmpl)},
				wantConstPattern: `(?m)^\s*HTTPNames\s+HTTP\b`,
				forbidFunc:       "func HTTPNames(",
			},
			"unused custom header import alias removed by goimports": {
				input:            "package test\n\n// ENUM(http)\ntype Method int\n",
				options:          []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(unusedHeaderImportTmpl)},
				wantConstPattern: `(?m)^\s*HTTP\s+Method\b`,
				forbidFunc:       "import HTTP",
			},
			"unused custom header import shadowed by local variable": {
				input:            "package test\n\n// ENUM(http)\ntype Method int\n",
				options:          []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(shadowLocalVarImportTmpl)},
				wantConstPattern: `(?m)^\s*HTTP\s+Method\b`,
				forbidFunc:       "import HTTP",
			},
			"unused custom header import shadowed by param range and type switch": {
				input:            "package test\n\n// ENUM(http)\ntype Method int\n",
				options:          []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(shadowParamRangeTypeSwitchTmpl)},
				wantConstPattern: `(?m)^\s*HTTP\s+Method\b`,
				forbidFunc:       "import HTTP",
			},
			"unused custom header import shadowed by receiver in body only": {
				input:            "package test\n\n// ENUM(http)\ntype Method int\n",
				options:          []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(receiverShadowBodyTmpl)},
				wantConstPattern: `(?m)^\s*HTTP\s+Method\b`,
				forbidFunc:       "import HTTP",
			},
		}

		for name, tc := range conditionalAllowedCases {
			t.Run(name, func(t *testing.T) {
				g := NewGenerator(tc.options...)
				f, err := parser.ParseFile(g.fileSet, "test.go", tc.input, parser.ParseComments)
				require.NoError(t, err)

				output, err := g.Generate(f)
				require.NoError(t, err)
				outputStr := string(output)
				assert.Regexp(t, tc.wantConstPattern, outputStr)
				assert.NotContains(t, outputStr, tc.forbidFunc)
				_, err = checkGenerated(tc.input, output, nil)
				require.NoError(t, err)
			})
		}

		conditionalRejectedCases := map[string]struct {
			input       string
			options     []Option
			errContains []string
		}{
			"active if branch emits _go_enum_names": {
				input:       "package test\n\n// ENUM(names)\ntype HTTP int\n",
				options:     []Option{WithNames(), WithInitialisms("HTTP"), WithTemplates(conditionalNamesTmpl)},
				errContains: []string{`"HTTPNames"`},
			},
			"active if branch emits _go_enum_values": {
				input:       "package test\n\n// ENUM(values)\ntype HTTP int\n",
				options:     []Option{WithValues(), WithInitialisms("HTTP"), WithTemplates(conditionalValuesTmpl)},
				errContains: []string{`"HTTPValues"`},
			},
			"active range branch emits _go_enum_values": {
				input:       "package test\n\n// ENUM(values)\ntype HTTP int\n",
				options:     []Option{WithValues(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(rangeActiveValuesTmpl)},
				errContains: []string{`"HTTPValues"`},
			},
			"active with branch emits _go_enum_names": {
				input:       "package test\n\n// ENUM(names)\ntype HTTP int\n",
				options:     []Option{WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(withActiveNamesTmpl)},
				errContains: []string{`"HTTPNames"`},
			},
			"overridden _go_enum_names still declaring HTTPNames": {
				input:       "package test\n\n// ENUM(names)\ntype HTTP int\n",
				options:     []Option{WithNames(), WithNoParse(), WithInitialisms("HTTP"), WithTemplates(redeclareNamesTmpl)},
				errContains: []string{`"HTTPNames"`},
			},
			"custom header const collides with rewritten constant": {
				input:       "package test\n\n// ENUM(http)\ntype Method int\n",
				options:     []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(customHeaderTmpl)},
				errContains: []string{"generated header const declaration", `"HTTP"`},
			},
			"used custom header import alias collides with rewritten constant": {
				input:       "package test\n\n// ENUM(http)\ntype Method int\n",
				options:     []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(usedHeaderImportTmpl)},
				errContains: []string{"generated header import declaration", `"HTTP"`},
			},
			"custom header import used on RHS before short declaration binding": {
				input:       "package test\n\n// ENUM(http)\ntype Method int\n",
				options:     []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(rhsImportBeforeBindTmpl)},
				errContains: []string{"generated header import declaration", `"HTTP"`},
			},
			"custom header import used in outer block after inner block shadow": {
				input:       "package test\n\n// ENUM(http)\ntype Method int\n",
				options:     []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(outerBlockImportRefTmpl)},
				errContains: []string{"generated header import declaration", `"HTTP"`},
			},
			"custom header import used in method result type despite receiver name": {
				input:       "package test\n\n// ENUM(http)\ntype Method int\n",
				options:     []Option{WithNoPrefix(), WithInitialisms("HTTP"), WithTemplates(receiverShadowSigTmpl)},
				errContains: []string{"generated header import declaration", `"HTTP"`},
			},
		}

		for name, tc := range conditionalRejectedCases {
			t.Run(name, func(t *testing.T) {
				g := NewGenerator(tc.options...)
				f, err := parser.ParseFile(g.fileSet, "test.go", tc.input, parser.ParseComments)
				require.NoError(t, err)

				output, err := g.Generate(f)
				require.ErrorIs(t, err, errDuplicateEnumIdentifier)
				assert.Nil(t, output)
				for _, want := range tc.errContains {
					assert.Contains(t, err.Error(), want)
				}
			})
		}
	})
}

// TestInitialismCollisionsInCombinedTemplateOutput covers custom template
// fragments that only form valid Go when rendered together.
func TestInitialismCollisionsInCombinedTemplateOutput(t *testing.T) {
	const input = `package test

// ENUM(ready)
type Alpha string

// ENUM(http)
type Method int
`
	for _, tc := range []struct {
		name      string
		helper    string
		collision bool
	}{
		{name: "rejects duplicate constant", helper: "MethodHTTP", collision: true},
		{name: "allows distinct constant", helper: "AlphaReady"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The header opens a constant block and the custom string enum
			// template completes it before the built-in numeric enum is rendered.
			tmpl := fmt.Sprintf(`{{define "header"}}package {{.package}}
const (
{{end}}
{{define "enum_string"}}%s Alpha = "ready"
)
{{end}}`, tc.helper)
			tmplPath := filepath.Join(t.TempDir(), "combined.tmpl")
			require.NoError(t, os.WriteFile(tmplPath, []byte(tmpl), 0o600))

			g := NewGenerator(WithInitialisms("HTTP"), WithTemplates(tmplPath))
			f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			if tc.collision {
				require.ErrorIs(t, err, errDuplicateEnumIdentifier)
				assert.ErrorContains(t, err, `collides with generated helper "MethodHTTP"`)
				assert.Nil(t, output)
				return
			}
			require.NoError(t, err)
			constants := generatedConstants(t, input, output)
			require.Contains(t, constants, "AlphaReady")
			require.Contains(t, constants, "MethodHTTP")
			assert.Equal(t, "ready", constant.StringVal(constants["AlphaReady"]))
			assert.Equal(t, "0", constants["MethodHTTP"].ExactString())
		})
	}
}

// TestInitialismsWithSplitTemplateDeclarations checks the complete output when
// a custom header and enum template form a declaration together.
func TestInitialismsWithSplitTemplateDeclarations(t *testing.T) {
	const input = `package test

// ENUM(value)
type Custom string

// ENUM(http)
type Method int
`
	const template = `{{define "header"}}package {{.package}}
const (
{{end}}
{{define "enum_string"}}%s
{{end}}
`
	for _, tc := range []struct {
		name      string
		body      string
		collision bool
		formatErr bool
	}{
		{name: "rejects colliding declaration", body: "MethodHTTP = 1\n)", collision: true},
		{name: "accepts distinct declaration", body: "MethodHttp = 1\n)"},
		{name: "reports malformed output", body: "MethodHTTP = 1\n)\nvar =", formatErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "split.tmpl")
			require.NoError(t, os.WriteFile(path, fmt.Appendf(nil, template, tc.body), 0o600))
			g := NewGenerator(WithInitialisms("HTTP"), WithTemplates(path))
			f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
			require.NoError(t, err)

			output, err := g.Generate(f)
			switch {
			case tc.collision:
				require.ErrorIs(t, err, errDuplicateEnumIdentifier)
				assert.ErrorContains(t, err, `collides with generated helper "MethodHTTP"`)
				assert.Nil(t, output)
			case tc.formatErr:
				require.ErrorContains(t, err, "error formatting code")
				assert.NotErrorIs(t, err, errDuplicateEnumIdentifier)
			default:
				require.NoError(t, err)
				_, err = checkGenerated(input, output, nil)
				require.NoError(t, err)
			}
		})
	}
}

// TestSkippedOnlyFileExecutesHeaderTemplate verifies that header template errors
// surface before enum parsing, while a valid header still surfaces the
// malformed ENUM(...) error.
func TestSkippedOnlyFileExecutesHeaderTemplate(t *testing.T) {
	const input = `package test

// ENUM(
type Broken int
`
	t.Run("broken header returns error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "broken_header.tmpl")
		require.NoError(t, os.WriteFile(path, []byte(`{{define "header"}}{{template "missing" .}}{{end}}`), 0o600))

		g := NewGenerator(WithTemplates(path))
		f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
		require.NoError(t, err)

		output, err := g.Generate(f)
		require.ErrorContains(t, err, "failed writing header")
		assert.Nil(t, output)
	})

	t.Run("valid header surfaces malformed enum error", func(t *testing.T) {
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
		require.NoError(t, err)

		output, err := g.Generate(f)
		require.ErrorContains(t, err, `enum "Broken"`)
		require.ErrorContains(t, err, "unclosed ENUM(...) comment")
		assert.Nil(t, output)
	})
}

// TestInitialismsWithCommentJoinedTemplates verifies that declaration-like text
// commented out by a preceding template ending in a line comment is not treated
// as a colliding helper declaration.
func TestInitialismsWithCommentJoinedTemplates(t *testing.T) {
	const input = `package test

// ENUM(value)
type Custom string

// ENUM(http)
type Method int
`
	const tmpl = "{{define \"header\"}}package {{.package}}\n// note{{end}}\n{{define \"enum_string\"}}const MethodHTTP = 1\n{{end}}\n"
	path := filepath.Join(t.TempDir(), "comment_joined.tmpl")
	require.NoError(t, os.WriteFile(path, []byte(tmpl), 0o600))

	g := NewGenerator(WithInitialisms("HTTP"), WithTemplates(path))
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	assert.Contains(t, string(output), "MethodHTTP")
	_, err = checkGenerated(input, output, nil)
	require.NoError(t, err)
}

// TestInitialismsWithTitlecaseToken verifies Unicode titlecase letters act as
// token boundaries so following initialisms still match during generation.
func TestInitialismsWithTitlecaseToken(t *testing.T) {
	input := `package test

// ENUM(ǆ_http)
type Method int
`
	g := NewGenerator(WithInitialisms("HTTP"))
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	assert.Contains(t, string(output), "MethodǅHTTP")
	_, err = checkGenerated(input, output, nil)
	require.NoError(t, err)
}

// TestInitialismsInGeneration verifies initialisms are uppercased in generated const names
// without altering enum string values, and that generated code compiles cleanly.
func TestInitialismsInGeneration(t *testing.T) {
	input := `package test

// ENUM(
//   get_http_url,
//   post_api_request,
//   fetch_html_id,
// )
type Method int
`
	g := NewGenerator(WithInitialisms("HTTP", "URL", "API", "ID", "HTML"))
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)

	outputStr := string(output)
	// Verify initialisms are fully uppercased in const names
	assert.Contains(t, outputStr, "MethodGetHTTPURL")
	assert.Contains(t, outputStr, "MethodPostAPIRequest")
	assert.Contains(t, outputStr, "MethodFetchHTMLID")
	// Verify string values are NOT affected (stored in _MethodName concatenation)
	assert.Contains(t, outputStr, "get_http_urlpost_api_requestfetch_html_id")
	_, err = checkGenerated(input, output, nil)
	require.NoError(t, err)
}

// TestInitialismsKfeaturesStyle verifies consecutive and standalone initialisms match cleanly.
func TestInitialismsKfeaturesStyle(t *testing.T) {
	input := `package test

// ENUM(
//   bpf_lsm,
//   btf,
//   bpf_tracing,
//   ima,
// )
type Feature int
`
	g := NewGenerator(WithInitialisms("BPF", "LSM", "BTF", "IMA"))
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)

	outputStr := string(output)
	assert.Contains(t, outputStr, "FeatureBPFLSM")
	assert.Contains(t, outputStr, "FeatureBTF")
	assert.Contains(t, outputStr, "FeatureBPFTracing")
	assert.Contains(t, outputStr, "FeatureIMA")
}

// TestInitialismsWithLeaveSnakeCase verifies how initialism rewriting interacts with --nocamel.
func TestInitialismsWithLeaveSnakeCase(t *testing.T) {
	input := `package test

// ENUM(get_http_url, http_url, get_Http_url)
type Method int
`
	g := NewGenerator(WithoutSnakeToCamel(), WithInitialisms("HTTP", "URL"))
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)

	outputStr := string(output)
	// With nocamel, snakeToCamelCase is skipped. cases.Title only uppercases
	// the first rune of the entire rawName, so lowercase underscore-separated
	// segments after the first remain lowercase and are not matched, while the
	// first segment and already title-cased segments still match.
	assert.Contains(t, outputStr, "MethodGet_http_url")
	assert.Contains(t, outputStr, "MethodHTTP_url")
	assert.Contains(t, outputStr, "MethodGet_HTTP_url")
	_, err = checkGenerated(input, output, nil)
	require.NoError(t, err)
}

// TestInitialismsWithNoPrefix verifies initialism casing and normalization with --noprefix
// across both WithInitialisms and GeneratorConfig construction.
func TestInitialismsWithNoPrefix(t *testing.T) {
	input := `package test

// ENUM(http, http_url)
type Method int
`
	constructors := map[string]func([]string) *Generator{
		"options": func(initialisms []string) *Generator {
			return NewGenerator(WithNoPrefix(), WithInitialisms(initialisms...))
		},
		"config": func(initialisms []string) *Generator {
			return NewGeneratorWithConfig(GeneratorConfig{
				NoPrefix:    true,
				Initialisms: initialisms,
			})
		},
	}
	cases := map[string][]string{
		"uppercase":            {"HTTP", "URL"},
		"lowercase":            {"http", "url"},
		"mixed case":           {"hTtP", "uRl"},
		"duplicates":           {"HTTP", "http", "URL", "url"},
		"whitespace and empty": {"  http  ", "", "   ", "\turl\n"},
	}

	for constructorName, constructor := range constructors {
		t.Run(constructorName, func(t *testing.T) {
			for name, initialisms := range cases {
				t.Run(name, func(t *testing.T) {
					g := constructor(initialisms)
					f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
					require.NoError(t, err)

					output, err := g.Generate(f)
					require.NoError(t, err)

					outputStr := string(output)
					assert.Regexp(t, `(?m)^\s*HTTP\s+Method = iota$`, outputStr)
					assert.Regexp(t, `(?m)^\s*HTTPURL$`, outputStr)
					assert.Contains(t, outputStr, `"httphttp_url"`)
					_, err = checkGenerated(input, output, nil)
					require.NoError(t, err)
				})
			}
		})
	}
}

// TestInitialismsWithStringEnum verifies initialisms rewrite const names while leaving string enum values intact.
func TestInitialismsWithStringEnum(t *testing.T) {
	input := `package test

// ENUM(http_api, rest_url)
type Endpoint string
`
	g := NewGenerator(WithInitialisms("HTTP", "API", "URL", "REST"))
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)

	outputStr := string(output)
	assert.Contains(t, outputStr, "EndpointHTTPAPI")
	assert.Contains(t, outputStr, "EndpointRESTURL")
	// String values unchanged
	assert.Contains(t, outputStr, `"http_api"`)
	assert.Contains(t, outputStr, `"rest_url"`)
	_, err = checkGenerated(input, output, nil)
	require.NoError(t, err)
}

// TestInitialismsFullIdentifierAndFlagInteractions verifies initialism rewriting on type-derived
// and custom prefixes and across mixed numeric/string enums with interacting generator flags.
func TestInitialismsFullIdentifierAndFlagInteractions(t *testing.T) {
	t.Run("type-derived prefix", func(t *testing.T) {
		input := `package test

// ENUM(created)
type UserId int
`
		g := NewGenerator(WithInitialisms("ID"))
		f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
		require.NoError(t, err)

		output, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(output), "UserIDCreated")
		_, err = checkGenerated(input, output, nil)
		require.NoError(t, err)
	})

	t.Run("custom prefix replaces type prefix", func(t *testing.T) {
		input := `package test

// ENUM(http_id)
type Route int
`
		g := NewGenerator(WithNoPrefix(), WithPrefix("api_v2_"), WithInitialisms("API", "HTTP", "ID"))
		f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
		require.NoError(t, err)

		output, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(output), "APIV2HTTPID")
		_, err = checkGenerated(input, output, nil)
		require.NoError(t, err)
	})

	t.Run("mixed enums with interacting flags", func(t *testing.T) {
		input := `package test

// ENUM(get_http_url, get_api_id)
type Method int

// ENUM(http_api_id, user_id)
type Endpoint string
`
		g := NewGenerator(
			WithForceLower(),
			WithMarshal(),
			WithSQLDriver(),
			WithSQLInt(),
			WithNoParse(),
			WithNames(),
			WithValues(),
			WithNoIota(),
			WithInitialisms("HTTP", "API", "ID"),
		)
		f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
		require.NoError(t, err)

		output, err := g.Generate(f)
		require.NoError(t, err)

		outputStr := string(output)
		assert.Contains(t, outputStr, "MethodGetHTTPUrl")
		assert.Contains(t, outputStr, "MethodGetAPIID")
		assert.Contains(t, outputStr, `"get_http_urlget_api_id"`)
		assert.Contains(t, outputStr, "EndpointHTTPAPIID")
		assert.Contains(t, outputStr, "EndpointUserID")
		assert.Contains(t, outputStr, `"http_api_id"`)
		assert.Contains(t, outputStr, `"user_id"`)
		_, err = checkGenerated(input, output, nil)
		require.NoError(t, err)
	})
}

// TestInitialismOrdering verifies overlapping initialisms resolve by exact token match.
func TestInitialismOrdering(t *testing.T) {
	input := `package test

// ENUM(ide, id_value)
type Thing int
`
	// ID and IDE overlap should resolve by exact token match.
	g := NewGenerator(WithInitialisms("ID", "IDE"))
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)

	outputStr := string(output)
	assert.Contains(t, outputStr, "ThingIDE")
	assert.Contains(t, outputStr, "ThingIDValue")
}

// TestInitialismsDoNotReplaceSubstringsInsideTokens verifies non-matching superstrings are left untouched.
func TestInitialismsDoNotReplaceSubstringsInsideTokens(t *testing.T) {
	input := `package test

// ENUM(apiary, ideology, id_value, api_id)
type Thing int
`
	g := NewGenerator(WithInitialisms("API", "IDE", "ID"))
	f, err := parser.ParseFile(g.fileSet, "test.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)

	outputStr := string(output)
	assert.Contains(t, outputStr, "ThingApiary")
	assert.Contains(t, outputStr, "ThingIdeology")
	assert.Contains(t, outputStr, "ThingIDValue")
	assert.Contains(t, outputStr, "ThingAPIID")
	assert.NotContains(t, outputStr, "ThingAPIary")
	assert.NotContains(t, outputStr, "ThingIDEology")
}

// TestShouldSplitToken verifies token boundary rules used by splitIdentifierTokens.
func TestShouldSplitToken(t *testing.T) {
	tests := map[string]struct {
		value    string
		index    int
		expected bool
	}{
		"current rune underscore": {
			value:    "A_B",
			index:    1,
			expected: true,
		},
		"previous rune underscore": {
			value:    "A_B",
			index:    2,
			expected: true,
		},
		"digit to letter": {
			value:    "2A",
			index:    1,
			expected: true,
		},
		"letter to digit": {
			value:    "A2",
			index:    1,
			expected: true,
		},
		"lower to upper": {
			value:    "aB",
			index:    1,
			expected: true,
		},
		"upper run before trailing lower": {
			value:    "HTTPServer",
			index:    4, // P|S where next is lower e
			expected: true,
		},
		"upper run at end": {
			value:    "HTTP",
			index:    3,
			expected: false,
		},
		"upper to lower": {
			value:    "Ab",
			index:    1,
			expected: false,
		},
		"digit to digit": {
			value:    "22",
			index:    1,
			expected: false,
		},
		"lower to lower": {
			value:    "ab",
			index:    1,
			expected: false,
		},
		"titlecase to upper": {
			value:    "ǅH",
			index:    1,
			expected: true,
		},
		"lower to titlecase": {
			value:    "aǅ",
			index:    1,
			expected: true,
		},
		"upper to titlecase": {
			value:    "Hǅ",
			index:    1,
			expected: true,
		},
		"titlecase to lower": {
			value:    "ǅa",
			index:    1,
			expected: false,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			runes := []rune(tc.value)
			require.GreaterOrEqual(t, tc.index, 1)
			require.Less(t, tc.index, len(runes))
			assert.Equal(t, tc.expected, shouldSplitToken(runes, tc.index))
		})
	}
}

// TestSplitIdentifierTokens verifies identifier tokenization across underscore, digit, and camelCase boundaries.
func TestSplitIdentifierTokens(t *testing.T) {
	tests := map[string]struct {
		value    string
		expected []string
	}{
		"empty string": {
			value:    "",
			expected: nil,
		},
		"underscore boundaries": {
			value:    "API_ID",
			expected: []string{"API", "_", "ID"},
		},
		"digit boundaries": {
			value:    "V2API3ID",
			expected: []string{"V", "2", "API", "3", "ID"},
		},
		"camel boundaries": {
			value:    "MyHTTPServer",
			expected: []string{"My", "HTTP", "Server"},
		},
		"Unicode letters and digits": {
			value:    "préHttp٢٣IdÉtat",
			expected: []string{"pré", "Http", "٢٣", "Id", "État"},
		},
		"consecutive and trailing underscores": {
			value:    "_Http__Id_",
			expected: []string{"_", "Http", "_", "_", "Id", "_"},
		},
		"titlecase followed by capitalized token": {
			value:    "ǅHttp",
			expected: []string{"ǅ", "Http"},
		},
		"lowercase before titlecase": {
			value:    "fooǅHttp",
			expected: []string{"foo", "ǅ", "Http"},
		},
		"uppercase before titlecase": {
			value:    "HTTPǅ",
			expected: []string{"HTTP", "ǅ"},
		},
		"titlecase with trailing lowercase": {
			value:    "ǅaHttp",
			expected: []string{"ǅa", "Http"},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, splitIdentifierTokens(tc.value))
		})
	}
}

func TestStringDoubleQuotedWithWhitespaceOnly(t *testing.T) {
	input := `package test
	// ENUM(Empty=" ")
	type Char string
	`

	g := NewGenerator()
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Contains(t, string(output), "CharEmpty Char = \" \"")
}

func TestStringSingleQuotedWithWhitespaceOnly(t *testing.T) {
	input := `package test
	// ENUM(Empty=' ')
	type Char string
	`

	g := NewGenerator()
	f, err := parser.ParseFile(g.fileSet, "TestRequiredErrors", input, parser.ParseComments)
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Contains(t, string(output), "CharEmpty Char = \" \"")
}

func collectParityDecls(t *testing.T, src []byte) ([]string, bool) {
	t.Helper()

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "generated.go", src, 0)
	require.NoError(t, err)

	formatFieldList := func(fl *ast.FieldList) string {
		if fl == nil {
			return ""
		}
		var parts []string
		for _, field := range fl.List {
			typ := types.ExprString(field.Type)
			count := len(field.Names)
			if count == 0 {
				count = 1
			}
			for range count {
				parts = append(parts, typ)
			}
		}
		return strings.Join(parts, ", ")
	}

	var decls []string
	hasUnexportedParse := false
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if ast.IsExported(name.Name) {
							decls = append(decls, fmt.Sprintf("%s %s", d.Tok, name.Name))
						}
					}
				case *ast.TypeSpec:
					if !ast.IsExported(s.Name.Name) {
						continue
					}
					if st, ok := s.Type.(*ast.StructType); ok {
						var fields []string
						for _, field := range st.Fields.List {
							typ := types.ExprString(field.Type)
							if len(field.Names) == 0 {
								fields = append(fields, typ)
								continue
							}
							for _, name := range field.Names {
								fields = append(fields, fmt.Sprintf("%s %s", name.Name, typ))
							}
						}
						decls = append(decls, fmt.Sprintf("type %s struct{%s}", s.Name.Name, strings.Join(fields, "; ")))
					} else {
						decls = append(decls, fmt.Sprintf("type %s %s", s.Name.Name, types.ExprString(s.Type)))
					}
				}
			}
		case *ast.FuncDecl:
			if d.Name.Name == "parseStatus" {
				hasUnexportedParse = true
			}
			if !ast.IsExported(d.Name.Name) {
				continue
			}
			recv := ""
			if d.Recv != nil && len(d.Recv.List) > 0 {
				recv = "(" + types.ExprString(d.Recv.List[0].Type) + ") "
			}
			sig := fmt.Sprintf("func %s%s(%s)", recv, d.Name.Name, formatFieldList(d.Type.Params))
			if d.Type.Results != nil && len(d.Type.Results.List) > 0 {
				res := formatFieldList(d.Type.Results)
				if strings.Contains(res, ",") {
					sig += " (" + res + ")"
				} else {
					sig += " " + res
				}
			}
			decls = append(decls, sig)
		}
	}
	sort.Strings(decls)
	return decls, hasUnexportedParse
}

func nullScanSetsSetField(t *testing.T, src []byte, nullTypeName string) bool {
	t.Helper()

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "generated.go", src, 0)
	require.NoError(t, err)

	foundScan := false
	setsSetField := false
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "Scan" || fd.Recv == nil || len(fd.Recv.List) != 1 {
			continue
		}
		if types.ExprString(fd.Recv.List[0].Type) != "*"+nullTypeName {
			continue
		}
		foundScan = true
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for i, lhs := range assign.Lhs {
				sel, ok := lhs.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Set" {
					continue
				}
				if i < len(assign.Rhs) {
					if ident, ok := assign.Rhs[i].(*ast.Ident); ok && ident.Name == "true" {
						setsSetField = true
					}
				}
			}
			return true
		})
	}
	require.True(t, foundScan, "expected %s.Scan method in generated output", nullTypeName)
	return setsSetField
}

func TestNumericAndStringEnumParity(t *testing.T) {
	numInput := `package parity

// ENUM(pending, running, completed)
type Status int
`
	strInput := `package parity

// ENUM(pending, running, completed)
type Status string
`

	cases := []struct {
		name              string
		options           []Option
		expectNull        bool
		expectNullScanSet bool
		expectUnexported  bool
	}{
		{
			name: "all_sqlstr_features",
			options: []Option{
				WithMarshal(),
				WithSQLDriver(),
				WithSQLNullStr(),
				WithFlag(),
				WithPtr(),
				WithNames(),
				WithValues(),
				WithMustParse(),
				WithCaseInsensitiveParse(),
			},
			expectNull:        true,
			expectNullScanSet: true,
		},
		{
			name:              "sqlnullstr_with_marshal",
			options:           []Option{WithSQLNullStr(), WithMarshal()},
			expectNull:        true,
			expectNullScanSet: true,
		},
		{
			name:              "sqlnullint_with_marshal",
			options:           []Option{WithSQLNullInt(), WithMarshal()},
			expectNull:        true,
			expectNullScanSet: true,
		},
		{
			name:              "sqlnullstr_without_marshal",
			options:           []Option{WithSQLNullStr()},
			expectNull:        true,
			expectNullScanSet: false,
		},
		{
			name:              "sqlnullint_without_marshal",
			options:           []Option{WithSQLNullInt()},
			expectNull:        true,
			expectNullScanSet: false,
		},
		{
			name:              "noparse_with_marshal_sql_flag",
			options:           []Option{WithNoParse(), WithMarshal(), WithSQLDriver(), WithSQLNullStr(), WithFlag(), WithPtr(), WithNames(), WithValues()},
			expectNull:        true,
			expectNullScanSet: true,
			expectUnexported:  true,
		},
		{
			name:    "noparse_only",
			options: []Option{WithNoParse()},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			numGen := NewGenerator(tc.options...)
			numFile, err := parser.ParseFile(numGen.fileSet, "num.go", numInput, parser.ParseComments)
			require.NoError(t, err)
			numOut, err := numGen.Generate(numFile)
			require.NoError(t, err)

			strGen := NewGenerator(tc.options...)
			strFile, err := parser.ParseFile(strGen.fileSet, "str.go", strInput, parser.ParseComments)
			require.NoError(t, err)
			strOut, err := strGen.Generate(strFile)
			require.NoError(t, err)

			numDecls, numUnexportedParse := collectParityDecls(t, numOut)
			strDecls, strUnexportedParse := collectParityDecls(t, strOut)
			require.Equal(t, numDecls, strDecls)
			assert.Equal(t, tc.expectUnexported, numUnexportedParse)
			assert.Equal(t, tc.expectUnexported, strUnexportedParse)

			if tc.expectNull {
				assert.Equal(t, tc.expectNullScanSet, nullScanSetsSetField(t, numOut, "NullStatus"))
				assert.Equal(t, tc.expectNullScanSet, nullScanSetsSetField(t, strOut, "NullStatus"))
			}
		})
	}

	t.Run("null_str_wrapper_parity", func(t *testing.T) {
		opts := []Option{WithMarshal(), WithSQLNullInt(), WithSQLNullStr()}
		numGen := NewGenerator(opts...)
		numFile, err := parser.ParseFile(numGen.fileSet, "num.go", numInput, parser.ParseComments)
		require.NoError(t, err)
		numOut, err := numGen.Generate(numFile)
		require.NoError(t, err)

		strGen := NewGenerator(opts...)
		strFile, err := parser.ParseFile(strGen.fileSet, "str.go", strInput, parser.ParseComments)
		require.NoError(t, err)
		strOut, err := strGen.Generate(strFile)
		require.NoError(t, err)

		numDecls, _ := collectParityDecls(t, numOut)
		strDecls, _ := collectParityDecls(t, strOut)
		for _, expected := range []string{
			"type NullStatusStr struct{NullStatus}",
			"func NewNullStatusStr(any) NullStatusStr",
			"func (NullStatusStr) Value() (driver.Value, error)",
			"func (NullStatus) MarshalJSON() ([]byte, error)",
			"func (*NullStatus) UnmarshalJSON([]byte) error",
			"func (NullStatusStr) MarshalJSON() ([]byte, error)",
			"func (*NullStatusStr) UnmarshalJSON([]byte) error",
		} {
			assert.Contains(t, numDecls, expected)
			assert.Contains(t, strDecls, expected)
		}
		assert.True(t, nullScanSetsSetField(t, numOut, "NullStatus"))
		assert.True(t, nullScanSetsSetField(t, strOut, "NullStatus"))
	})
}

func TestNumericAndStringEnumNullScanParity(t *testing.T) {
	specs := []struct {
		name    string
		src     string
		options []Option
	}{
		{
			name: "num_marshal",
			src: `package parity
// ENUM(pending, running, completed)
type NumMarshal int
`,
			options: []Option{WithMarshal(), WithSQLNullStr(), WithSQLNullInt()},
		},
		{
			name: "str_nullstr_marshal",
			src: `package parity
// ENUM(pending, running, completed)
type StrNullOnly string
`,
			options: []Option{WithMarshal(), WithSQLNullStr()},
		},
		{
			name: "str_nullint_marshal",
			src: `package parity
// ENUM(pending=1, running=2, completed=3)
type StrNullIntOnly string
`,
			options: []Option{WithMarshal(), WithSQLNullInt()},
		},
		{
			name: "num_nomarshal",
			src: `package parity
// ENUM(pending, running, completed)
type NumNoMarshal int
`,
			options: []Option{WithSQLNullStr()},
		},
		{
			name: "str_nomarshal",
			src: `package parity
// ENUM(pending, running, completed)
type StrNoMarshal string
`,
			options: []Option{WithSQLNullStr()},
		},
	}

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module parity\n\ngo 1.26.0\n"), 0600))

	for _, spec := range specs {
		g := NewGenerator(spec.options...)
		f, err := parser.ParseFile(g.fileSet, spec.name+".go", spec.src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)

		require.NoError(t, os.WriteFile(filepath.Join(dir, spec.name+".go"), []byte(spec.src), 0600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, spec.name+"_enum.go"), out, 0600))
	}

	runtimeTest := `package parity

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestNullScanSetParity(t *testing.T) {
	t.Run("NumMarshal", func(t *testing.T) {
		var nilVal NullNumMarshal
		if err := nilVal.Scan(nil); err != nil || !nilVal.Set || nilVal.Valid {
			t.Fatalf("Scan(nil) = %+v, err=%v", nilVal, err)
		}
		var validVal NullNumMarshal
		if err := validVal.Scan("pending"); err != nil || !validVal.Set || !validVal.Valid || validVal.NumMarshal != NumMarshalPending {
			t.Fatalf("Scan(pending) = %+v, err=%v", validVal, err)
		}
		var invalidVal NullNumMarshal
		if err := invalidVal.Scan("bogus"); err == nil || !invalidVal.Set || invalidVal.Valid {
			t.Fatalf("Scan(bogus) = %+v, err=%v", invalidVal, err)
		}
		var strNilVal NullNumMarshalStr
		if err := strNilVal.Scan(nil); err != nil || !strNilVal.Set || strNilVal.Valid {
			t.Fatalf("NullNumMarshalStr.Scan(nil) = %+v, err=%v", strNilVal, err)
		}
		var strValidVal NullNumMarshalStr
		if err := strValidVal.Scan("pending"); err != nil || !strValidVal.Set || !strValidVal.Valid || strValidVal.NumMarshal != NumMarshalPending {
			t.Fatalf("NullNumMarshalStr.Scan(pending) = %+v, err=%v", strValidVal, err)
		}

		var _ json.Marshaler = NullNumMarshalStr{}
		var _ json.Unmarshaler = (*NullNumMarshalStr)(nil)

		ctorNil := NewNullNumMarshalStr(nil)
		if !ctorNil.Set || ctorNil.Valid {
			t.Fatalf("NewNullNumMarshalStr(nil) = %+v", ctorNil)
		}
		if marshaled, err := json.Marshal(ctorNil); err != nil || string(marshaled) != "null" {
			t.Fatalf("json.Marshal(NewNullNumMarshalStr(nil)) = %q, err=%v", marshaled, err)
		}

		ctorValid := NewNullNumMarshalStr("pending")
		if !ctorValid.Set || !ctorValid.Valid || ctorValid.NumMarshal != NumMarshalPending {
			t.Fatalf("NewNullNumMarshalStr(pending) = %+v", ctorValid)
		}
		if marshaled, err := json.Marshal(ctorValid); err != nil || string(marshaled) != ` + "`\"pending\"`" + ` {
			t.Fatalf("json.Marshal(NewNullNumMarshalStr(pending)) = %q, err=%v", marshaled, err)
		}

		var strPayload struct {
			S NullNumMarshalStr ` + "`json:\"s\"`" + `
		}
		if err := json.Unmarshal([]byte(` + "`{}`" + `), &strPayload); err != nil || strPayload.S.Set || strPayload.S.Valid {
			t.Fatalf("Unmarshal({}) = %+v, err=%v", strPayload, err)
		}
		if err := json.Unmarshal([]byte(` + "`{\"s\":null}`" + `), &strPayload); err != nil || !strPayload.S.Set || strPayload.S.Valid {
			t.Fatalf("Unmarshal(null) = %+v, err=%v", strPayload, err)
		}
		if err := json.Unmarshal([]byte(` + "`{\"s\":\"running\"}`" + `), &strPayload); err != nil || !strPayload.S.Set || !strPayload.S.Valid || strPayload.S.NumMarshal != NumMarshalRunning {
			t.Fatalf("Unmarshal(running) = %+v, err=%v", strPayload, err)
		}
	})

	t.Run("StrNullOnly_and_StrNullIntOnly", func(t *testing.T) {
		var a NullStrNullOnly
		if err := a.Scan(nil); err != nil || !a.Set || a.Valid {
			t.Fatalf("NullStrNullOnly.Scan(nil) = %+v, err=%v", a, err)
		}
		var b NullStrNullOnly
		if err := b.Scan("pending"); err != nil || !b.Set || !b.Valid || b.StrNullOnly != StrNullOnlyPending {
			t.Fatalf("NullStrNullOnly.Scan(pending) = %+v, err=%v", b, err)
		}
		var bBad NullStrNullOnly
		if err := bBad.Scan("bogus"); err == nil || !bBad.Set || bBad.Valid {
			t.Fatalf("NullStrNullOnly.Scan(bogus) = %+v, err=%v", bBad, err)
		}

		var c NullStrNullIntOnly
		if err := c.Scan(nil); err != nil || !c.Set || c.Valid {
			t.Fatalf("NullStrNullIntOnly.Scan(nil) = %+v, err=%v", c, err)
		}
		var d NullStrNullIntOnly
		if err := d.Scan("pending"); err != nil || !d.Set || !d.Valid || d.StrNullIntOnly != StrNullIntOnlyPending {
			t.Fatalf("NullStrNullIntOnly.Scan(pending) = %+v, err=%v", d, err)
		}
		var dInt NullStrNullIntOnly
		if err := dInt.Scan(int64(2)); err != nil || !dInt.Set || !dInt.Valid || dInt.StrNullIntOnly != StrNullIntOnlyRunning {
			t.Fatalf("NullStrNullIntOnly.Scan(2) = %+v, err=%v", dInt, err)
		}

		var payload struct {
			S NullStrNullOnly ` + "`json:\"s\"`" + `
		}
		if err := json.Unmarshal([]byte(` + "`{}`" + `), &payload); err != nil || payload.S.Set {
			t.Fatalf("Unmarshal({}) = %+v, err=%v", payload, err)
		}
		if err := json.Unmarshal([]byte(` + "`{\"s\":null}`" + `), &payload); err != nil || !payload.S.Set || payload.S.Valid {
			t.Fatalf("Unmarshal(null) = %+v, err=%v", payload, err)
		}
		if err := json.Unmarshal([]byte(` + "`{\"s\":\"running\"}`" + `), &payload); err != nil || !payload.S.Set || !payload.S.Valid || payload.S.StrNullOnly != StrNullOnlyRunning {
			t.Fatalf("Unmarshal(running) = %+v, err=%v", payload, err)
		}
	})

	t.Run("NoMarshal_has_no_Set_field", func(t *testing.T) {
		if _, ok := reflect.TypeOf(NullNumNoMarshal{}).FieldByName("Set"); ok {
			t.Fatal("NullNumNoMarshal unexpectedly has Set field")
		}
		if _, ok := reflect.TypeOf(NullStrNoMarshal{}).FieldByName("Set"); ok {
			t.Fatal("NullStrNoMarshal unexpectedly has Set field")
		}
	})
}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "parity_test.go"), []byte(runtimeTest), 0600))

	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	result, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", result)
}

func TestUserTemplateNamedSharedTmpl(t *testing.T) {
	dir := t.TempDir()
	sharedPath := filepath.Join(dir, "shared.tmpl")
	tmplSrc := "func {{.enum.Name}}SharedHelper() string { return \"ok\" }\n"
	require.NoError(t, os.WriteFile(sharedPath, []byte(tmplSrc), 0o600))

	input := `package test

// ENUM(pending, completed)
type Status int
`
	g := NewGenerator(WithTemplates(sharedPath))
	f, err := parser.ParseFile(g.fileSet, "status.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	assert.Contains(t, string(output), "func StatusSharedHelper() string")
}

func TestUserTemplateNoSharedBlockCollision(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "collision.tmpl")
	tmplSrc := `{{- define "names"}}func {{.enum.Name}}CustomNames() string { return "custom-names" }
{{end -}}
{{- define "values"}}func {{.enum.Name}}CustomValues() string { return "custom-values" }
{{end -}}
{{- define "flag"}}func {{.enum.Name}}CustomFlag() string { return "custom-flag" }
{{end -}}`
	require.NoError(t, os.WriteFile(tmplPath, []byte(tmplSrc), 0o600))

	input := `package test

// ENUM(pending, completed)
type Status int
`
	g := NewGenerator(WithNames(), WithValues(), WithFlag(), WithTemplates(tmplPath))
	f, err := parser.ParseFile(g.fileSet, "status.go", input, parser.ParseComments)
	require.NoError(t, err)

	output, err := g.Generate(f)
	require.NoError(t, err)
	outStr := string(output)

	assert.Contains(t, outStr, "func StatusNames() []string")
	assert.Contains(t, outStr, "func StatusValues() []Status")
	assert.Contains(t, outStr, "func (x *Status) Set(val string) error")
	assert.Contains(t, outStr, "func StatusCustomNames() string")
	assert.Contains(t, outStr, "func StatusCustomValues() string")
	assert.Contains(t, outStr, "func StatusCustomFlag() string")
}

func TestWithLen(t *testing.T) {
	cfg := NewGeneratorConfig()
	assert.False(t, cfg.Len)
	WithLen()(cfg)
	assert.True(t, cfg.Len)
}

func TestWithNoIter(t *testing.T) {
	cfg := NewGeneratorConfig()
	assert.False(t, cfg.NoIter)
	assert.False(t, NewGenerator().NoIter)
	WithNoIter()(cfg)
	assert.True(t, cfg.NoIter)
}

func TestLenAndIterIsolatedAndMixed(t *testing.T) {
	const numericOnly = "package probe\n\n// ENUM(alpha, beta)\ntype Num int\n"
	const stringOnly = "package probe\n\n// ENUM(alpha, beta)\ntype Str string\n"
	const mixed = "package probe\n\n// ENUM(_, alpha, beta = 10)\ntype Num int\n\n// ENUM(_, alpha, beta = other)\ntype Str string\n"

	cases := []struct {
		name     string
		src      string
		opts     []Option
		enums    []string
		wantLen  bool
		wantIter bool
	}{
		{name: "numeric defaults enable iter", src: numericOnly, opts: nil, enums: []string{"Num"}, wantIter: true},
		{name: "numeric noiter", src: numericOnly, opts: []Option{WithNoIter()}, enums: []string{"Num"}},
		{name: "numeric len+noiter", src: numericOnly, opts: []Option{WithLen(), WithNoIter()}, enums: []string{"Num"}, wantLen: true},
		{name: "numeric noiter+noparse", src: numericOnly, opts: []Option{WithNoIter(), WithNoParse()}, enums: []string{"Num"}},
		{name: "numeric len+noparse keeps default iter", src: numericOnly, opts: []Option{WithLen(), WithNoParse()}, enums: []string{"Num"}, wantLen: true, wantIter: true},
		{name: "string defaults enable iter", src: stringOnly, opts: nil, enums: []string{"Str"}, wantIter: true},
		{name: "string noiter", src: stringOnly, opts: []Option{WithNoIter()}, enums: []string{"Str"}},
		{name: "string len+noiter", src: stringOnly, opts: []Option{WithLen(), WithNoIter()}, enums: []string{"Str"}, wantLen: true},
		{name: "string noiter+noparse", src: stringOnly, opts: []Option{WithNoIter(), WithNoParse()}, enums: []string{"Str"}},
		{name: "string len+noparse keeps default iter", src: stringOnly, opts: []Option{WithLen(), WithNoParse()}, enums: []string{"Str"}, wantLen: true, wantIter: true},
		{
			name: "mixed with interacting flags and default iter",
			src:  mixed,
			opts: []Option{
				WithLen(), WithNoParse(), WithMarshal(), WithFlag(),
				WithSQLDriver(), WithSQLNullInt(), WithSQLNullStr(),
				WithNoIota(), WithNoComments(), WithNames(), WithValues(),
			},
			enums:    []string{"Num", "Str"},
			wantLen:  true,
			wantIter: true,
		},
		{
			name: "mixed with interacting flags and noiter",
			src:  mixed,
			opts: []Option{
				WithLen(), WithNoIter(), WithNoParse(), WithMarshal(), WithFlag(),
				WithSQLDriver(), WithSQLNullInt(), WithSQLNullStr(),
				WithNoIota(), WithNoComments(), WithNames(), WithValues(),
			},
			enums:    []string{"Num", "Str"},
			wantLen:  true,
			wantIter: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGenerator(tc.opts...)
			f, err := parser.ParseFile(g.fileSet, "probe.go", tc.src, parser.ParseComments)
			require.NoError(t, err)

			out, err := g.Generate(f)
			require.NoError(t, err)
			require.NotEmpty(t, out)
			require.NoError(t, typeCheckGenerated(t, tc.src, out))

			outStr := string(out)
			for _, name := range tc.enums {
				if tc.wantLen {
					assert.Contains(t, outStr, "func "+name+"Len() int")
					assert.Contains(t, outStr, "return 2")
				} else {
					assert.NotContains(t, outStr, "func "+name+"Len() int")
				}
				if tc.wantIter {
					assert.Contains(t, outStr, "func "+name+"Iter() iter.Seq["+name+"]")
					assert.Contains(t, outStr, "slices.Values(_"+name+"IterValues[:])")
				} else {
					assert.NotContains(t, outStr, "_"+name+"IterValues")
					assert.NotContains(t, outStr, "func "+name+"Iter()")
				}
			}
			if !tc.wantIter {
				assert.NotContains(t, outStr, `"iter"`)
				assert.NotContains(t, outStr, `"slices"`)
			}
		})
	}
}

func TestLenAndIterEdgeCases(t *testing.T) {
	t.Run("skipped and all-skipped values", func(t *testing.T) {
		const src = `package probe

// ENUM(_, a, _, b)
type Sparse int

// ENUM(_)
type EmptyNum int

// ENUM(_)
type EmptyStr string
`
		g := NewGenerator(WithLen())
		f, err := parser.ParseFile(g.fileSet, "probe.go", src, parser.ParseComments)
		require.NoError(t, err)

		out, err := g.Generate(f)
		require.NoError(t, err)
		require.NoError(t, typeCheckGenerated(t, src, out))
		outStr := string(out)

		assert.Contains(t, outStr, "func SparseLen() int {\n\treturn 2\n}")
		assert.Contains(t, outStr, "func EmptyNumLen() int {\n\treturn 0\n}")
		assert.Contains(t, outStr, "func EmptyStrLen() int {\n\treturn 0\n}")
		assert.Contains(t, outStr, "var _EmptyNumIterValues = [...]EmptyNum{}")
		assert.Contains(t, outStr, "var _EmptyStrIterValues = [...]EmptyStr{}")
	})

	t.Run("helper collisions without initialisms", func(t *testing.T) {
		rejectCases := []struct {
			name string
			src  string
			opts []Option
			want string
		}{
			{
				name: "numeric iter value collides with default Iter",
				src:  "package probe\n\n// ENUM(iter)\ntype Kind int\n",
				want: "KindIter",
			},
			{
				name: "string iter value collides with default Iter",
				src:  "package probe\n\n// ENUM(iter)\ntype Kind string\n",
				want: "KindIter",
			},
			{
				name: "numeric len value collides with Len",
				src:  "package probe\n\n// ENUM(len)\ntype Kind int\n",
				opts: []Option{WithLen(), WithNoIter()},
				want: "KindLen",
			},
			{
				name: "string len value collides with Len",
				src:  "package probe\n\n// ENUM(len)\ntype Kind string\n",
				opts: []Option{WithLen(), WithNoIter()},
				want: "KindLen",
			},
			{
				name: "numeric len and iter values collide when len enabled",
				src:  "package probe\n\n// ENUM(len, iter)\ntype Kind int\n",
				opts: []Option{WithLen()},
				want: "KindLen",
			},
		}

		for _, tc := range rejectCases {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				f, err := parser.ParseFile(g.fileSet, "probe.go", tc.src, parser.ParseComments)
				require.NoError(t, err)

				out, err := g.Generate(f)
				require.Error(t, err)
				assert.Nil(t, out)
				assert.ErrorIs(t, err, errDuplicateEnumIdentifier)
				assert.Contains(t, err.Error(), tc.want)
			})
		}

		allowCases := []struct {
			name string
			src  string
			opts []Option
		}{
			{
				name: "allows iter value when noiter is set",
				src:  "package probe\n\n// ENUM(iter)\ntype Kind int\n",
				opts: []Option{WithNoIter()},
			},
			{
				name: "allows ordinary enum with default iter",
				src:  "package probe\n\n// ENUM(one, two)\ntype Kind int\n",
			},
		}

		for _, tc := range allowCases {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				f, err := parser.ParseFile(g.fileSet, "probe.go", tc.src, parser.ParseComments)
				require.NoError(t, err)

				out, err := g.Generate(f)
				require.NoError(t, err)
				require.NoError(t, typeCheckGenerated(t, tc.src, out))
			})
		}
	})

	t.Run("same-file input declarations vs iterator and length helpers", func(t *testing.T) {
		for _, initCase := range []struct {
			name string
			opts []Option
		}{
			{name: "without initialisms"},
			{name: "with initialisms", opts: []Option{WithInitialisms("HTTP")}},
		} {
			t.Run(initCase.name, func(t *testing.T) {
				cases := []struct {
					name       string
					src        string
					want       string
					wantNoIter bool
					extraOpts  []Option
				}{
					{
						name:       "existing type KindIter collides with numeric enum",
						src:        "package probe\n\ntype KindIter int\n\n// ENUM(one, two)\ntype Kind int\n",
						want:       "KindIter",
						wantNoIter: true,
					},
					{
						name:       "existing func KindIter collides with numeric enum",
						src:        "package probe\n\nfunc KindIter() {}\n\n// ENUM(one, two)\ntype Kind int\n",
						want:       "KindIter",
						wantNoIter: true,
					},
					{
						name:       "existing type _KindIterValues collides with numeric enum",
						src:        "package probe\n\ntype _KindIterValues int\n\n// ENUM(one, two)\ntype Kind int\n",
						want:       "_KindIterValues",
						wantNoIter: true,
					},
					{
						name:       "existing var _KindIterValues collides with string enum",
						src:        "package probe\n\nvar _KindIterValues int\n\n// ENUM(one, two)\ntype Kind string\n",
						want:       "_KindIterValues",
						wantNoIter: true,
					},
					{
						name:       "existing type KindLen collides when len enabled",
						src:        "package probe\n\ntype KindLen int\n\n// ENUM(one, two)\ntype Kind int\n",
						want:       "KindLen",
						wantNoIter: false,
						extraOpts:  []Option{WithLen(), WithNoIter()},
					},
				}

				for _, tc := range cases {
					t.Run(tc.name, func(t *testing.T) {
						opts := append([]Option{}, initCase.opts...)
						opts = append(opts, tc.extraOpts...)
						g := NewGenerator(opts...)
						f, err := parser.ParseFile(g.fileSet, "probe.go", tc.src, parser.ParseComments)
						require.NoError(t, err)

						out, err := g.Generate(f)
						require.Error(t, err)
						assert.Nil(t, out)
						assert.ErrorIs(t, err, errDuplicateEnumIdentifier)
						assert.Contains(t, err.Error(), tc.want)
						if tc.wantNoIter {
							assert.Contains(t, err.Error(), "--noiter")

							allowOpts := append([]Option{}, initCase.opts...)
							allowOpts = append(allowOpts, WithNoIter())
							g2 := NewGenerator(allowOpts...)
							f2, err := parser.ParseFile(g2.fileSet, "probe.go", tc.src, parser.ParseComments)
							require.NoError(t, err)
							out2, err := g2.Generate(f2)
							require.NoError(t, err)
							require.NoError(t, typeCheckGenerated(t, tc.src, out2))
						}
					})
				}
			})
		}

		t.Run("existing import alias KindIter collides with generated iterator", func(t *testing.T) {
			const src = "package probe\n\nimport KindIter \"fmt\"\n\nvar _ = KindIter.Sprint\n\n// ENUM(one, two)\ntype Kind int\n"
			g := NewGenerator()
			f, err := parser.ParseFile(g.fileSet, "probe.go", src, parser.ParseComments)
			require.NoError(t, err)

			out, err := g.Generate(f)
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, errDuplicateEnumIdentifier)
			assert.Contains(t, err.Error(), "KindIter")
			assert.Contains(t, err.Error(), "import declaration")
			assert.Contains(t, err.Error(), "--noiter")

			g2 := NewGenerator(WithNoIter())
			f2, err := parser.ParseFile(g2.fileSet, "probe.go", src, parser.ParseComments)
			require.NoError(t, err)

			out2, err := g2.Generate(f2)
			require.NoError(t, err)
			require.NoError(t, typeCheckGenerated(t, src, out2))
		})

		t.Run("custom _go_enum_iter override skips input collision check", func(t *testing.T) {
			const src = "package probe\n\ntype KindIter int\ntype _KindIterValues int\n\n// ENUM(one, two)\ntype Kind int\n"
			tmplPath := filepath.Join(t.TempDir(), "no_iter.tmpl")
			require.NoError(t, os.WriteFile(tmplPath, []byte("{{define \"_go_enum_iter\"}}// iter omitted\n{{end}}"), 0o600))

			g := NewGenerator(WithTemplates(tmplPath))
			f, err := parser.ParseFile(g.fileSet, "probe.go", src, parser.ParseComments)
			require.NoError(t, err)

			out, err := g.Generate(f)
			require.NoError(t, err)
			require.NoError(t, typeCheckGenerated(t, src, out))
			assert.Contains(t, string(out), "// iter omitted")
		})
	})

	t.Run("test function name collisions in *_test.go files", func(t *testing.T) {
		rejectCases := []struct {
			name     string
			fileName string
			outFile  string
			src      string
			opts     []Option
			want     []string
		}{
			{
				name:     "TestFoo in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n",
				want:     []string{"TestFooIter", "--noiter"},
			},
			{
				name:     "Test in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype Test int\n",
				want:     []string{"TestIter", "--noiter"},
			},
			{
				name:     "Test1 in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype Test1 int\n",
				want:     []string{"Test1Iter", "--noiter"},
			},
			{
				name:     "Test_bar in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype Test_bar int\n",
				want:     []string{"Test_barIter", "--noiter"},
			},
			{
				name:     "BenchmarkMode in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype BenchmarkMode int\n",
				want:     []string{"BenchmarkModeIter", "--noiter"},
			},
			{
				name:     "FuzzInput string in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype FuzzInput string\n",
				want:     []string{"FuzzInputIter", "--noiter"},
			},
			{
				name:     "ExampleKind in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype ExampleKind int\n",
				want:     []string{"ExampleKindIter", "--noiter"},
			},
			{
				name:     "Examples lowercase suffix in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype Examples int\n",
				want:     []string{"ExamplesIter", "--noiter"},
			},
			{
				name:     "TestFoo via OutputFileName ending in _test.go",
				fileName: "foo.go",
				outFile:  "foo_enum_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n",
				want:     []string{"TestFooIter", "--noiter"},
			},
			{
				name:     "TestFooLen with --len and --noiter in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n",
				opts:     []Option{WithLen(), WithNoIter()},
				want:     []string{"TestFooLen", "--len"},
			},
		}

		for _, tc := range rejectCases {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				g.OutputFileName = tc.outFile
				var (
					out []byte
					err error
				)
				if tc.outFile == "" {
					srcPath := filepath.Join(t.TempDir(), tc.fileName)
					require.NoError(t, os.WriteFile(srcPath, []byte(tc.src), 0o600))
					out, err = g.GenerateFromFile(srcPath)
				} else {
					f, parseErr := parser.ParseFile(token.NewFileSet(), tc.fileName, tc.src, parser.ParseComments)
					require.NoError(t, parseErr)
					out, err = g.Generate(f)
				}
				require.Error(t, err)
				assert.Nil(t, out)
				assert.ErrorIs(t, err, errTestFunctionNameCollision)
				for _, want := range tc.want {
					assert.Contains(t, err.Error(), want)
				}
			})
		}

		allowCases := []struct {
			name     string
			fileName string
			outFile  string
			src      string
			opts     []Option
		}{
			{
				name:     "TestFoo allowed in *_test.go with WithNoIter",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n",
				opts:     []Option{WithNoIter()},
			},
			{
				name:     "TestFoo allowed via OutputFileName with WithNoIter",
				fileName: "foo.go",
				outFile:  "foo_enum_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n",
				opts:     []Option{WithNoIter()},
			},
			{
				name:     "Testing lowercase suffix allowed in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype Testing int\n",
			},
			{
				name:     "OnlyInTestEnum allowed in *_test.go",
				fileName: "foo_test.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype OnlyInTestEnum string\n",
			},
			{
				name:     "TestFoo allowed in non-test file",
				fileName: "foo.go",
				src:      "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n",
			},
		}

		for _, tc := range allowCases {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				g.OutputFileName = tc.outFile
				var (
					out []byte
					err error
				)
				if tc.outFile == "" {
					srcPath := filepath.Join(t.TempDir(), tc.fileName)
					require.NoError(t, os.WriteFile(srcPath, []byte(tc.src), 0o600))
					out, err = g.GenerateFromFile(srcPath)
				} else {
					f, parseErr := parser.ParseFile(token.NewFileSet(), tc.fileName, tc.src, parser.ParseComments)
					require.NoError(t, parseErr)
					out, err = g.Generate(f)
				}
				require.NoError(t, err)
				require.NoError(t, typeCheckGenerated(t, tc.src, out))
			})
		}

		t.Run("custom _go_enum_iter override allows TestFoo in *_test.go", func(t *testing.T) {
			const src = "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n"
			tmpDir := t.TempDir()
			tmplPath := filepath.Join(tmpDir, "no_iter.tmpl")
			srcPath := filepath.Join(tmpDir, "foo_test.go")
			require.NoError(t, os.WriteFile(tmplPath, []byte("{{define \"_go_enum_iter\"}}// iter omitted\n{{end}}"), 0o600))
			require.NoError(t, os.WriteFile(srcPath, []byte(src), 0o600))

			g := NewGenerator(WithTemplates(tmplPath))
			out, err := g.GenerateFromFile(srcPath)
			require.NoError(t, err)
			require.NoError(t, typeCheckGenerated(t, src, out))
			assert.Contains(t, string(out), "// iter omitted")
		})

		t.Run("reusing generator after *_test.go GenerateFromFile does not falsely reject caller-owned non-test AST", func(t *testing.T) {
			const oldSrc = "package probe\n\n// ENUM(one, two)\ntype OnlyInTestEnum string\n"
			const newSrc = "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n"

			oldTestPath := filepath.Join(t.TempDir(), "old_test.go")
			require.NoError(t, os.WriteFile(oldTestPath, []byte(oldSrc), 0o600))

			g := NewGenerator()
			_, err := g.GenerateFromFile(oldTestPath)
			require.NoError(t, err)

			f, err := parser.ParseFile(token.NewFileSet(), "new.go", newSrc, parser.ParseComments)
			require.NoError(t, err)

			out, err := g.Generate(f)
			require.NoError(t, err)
			require.NoError(t, typeCheckGenerated(t, newSrc, out))
		})

		t.Run("caller-owned *_test.go AST requires OutputFileName when calling Generate directly", func(t *testing.T) {
			const src = "package probe\n\n// ENUM(one, two)\ntype TestFoo int\n"
			f, err := parser.ParseFile(token.NewFileSet(), "foo_test.go", src, parser.ParseComments)
			require.NoError(t, err)

			g := NewGenerator()
			out, err := g.Generate(f)
			require.NoError(t, err)
			require.NoError(t, typeCheckGenerated(t, src, out))

			g.OutputFileName = "foo_enum_test.go"
			out, err = g.Generate(f)
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, errTestFunctionNameCollision)
			assert.Contains(t, err.Error(), "TestFooIter")
			assert.Contains(t, err.Error(), "--noiter")

			g2 := NewGenerator(WithNoIter())
			g2.OutputFileName = "foo_enum_test.go"
			out2, err := g2.Generate(f)
			require.NoError(t, err)
			require.NoError(t, typeCheckGenerated(t, src, out2))
		})
	})

	t.Run("initialism helper collision rejected for Len and Iter", func(t *testing.T) {
		cases := []struct {
			name string
			src  string
			opts []Option
			want string
		}{
			{
				name: "collides with Len",
				src:  "package probe\n\n// ENUM(len)\ntype Method int\n",
				opts: []Option{WithLen(), WithInitialisms("HTTP")},
				want: "MethodLen",
			},
			{
				name: "collides with default Iter",
				src:  "package probe\n\n// ENUM(iter)\ntype Method int\n",
				opts: []Option{WithInitialisms("HTTP")},
				want: "MethodIter",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				f, err := parser.ParseFile(g.fileSet, "probe.go", tc.src, parser.ParseComments)
				require.NoError(t, err)

				_, err = g.Generate(f)
				require.Error(t, err)
				assert.ErrorIs(t, err, errDuplicateEnumIdentifier)
				assert.Contains(t, err.Error(), tc.want)
			})
		}

		t.Run("allows iter value when noiter is set", func(t *testing.T) {
			const src = "package probe\n\n// ENUM(iter)\ntype Method int\n"
			g := NewGenerator(WithNoIter(), WithInitialisms("HTTP"))
			f, err := parser.ParseFile(g.fileSet, "probe.go", src, parser.ParseComments)
			require.NoError(t, err)

			out, err := g.Generate(f)
			require.NoError(t, err)
			require.NoError(t, typeCheckGenerated(t, src, out))
			assert.Contains(t, string(out), "MethodIter")
			assert.NotContains(t, string(out), "func MethodIter()")
		})
	})
}

func TestLenAndIterTempModule(t *testing.T) {
	const input = `package iterprobe

// ENUM(_, low, mid = 10, high)
type Num int

// ENUM(_, draft, active = live, done)
type Str string

// ENUM(_)
type Empty int
`
	g := NewGenerator(WithLen(), WithValues(), WithNames())
	f, err := parser.ParseFile(g.fileSet, "probe.go", input, parser.ParseComments)
	require.NoError(t, err)

	generated, err := g.Generate(f)
	require.NoError(t, err)
	require.NoError(t, typeCheckGenerated(t, input, generated))

	const tests = `package iterprobe

import (
	"slices"
	"testing"
)

func TestIteration(t *testing.T) {
	wantNumValues := []Num{NumLow, NumMid, NumHigh}
	wantNumNames := []string{"low", "mid", "high"}
	wantStrValues := []Str{StrDraft, StrActive, StrDone}
	wantStrNames := []string{"draft", "live", "done"}

	if NumLen() != 3 || !slices.Equal(NumValues(), wantNumValues) || !slices.Equal(NumNames(), wantNumNames) {
		t.Fatalf("unexpected Num len=%d values=%v names=%v", NumLen(), NumValues(), NumNames())
	}
	if StrLen() != 3 || !slices.Equal(StrValues(), wantStrValues) || !slices.Equal(StrNames(), wantStrNames) {
		t.Fatalf("unexpected Str len=%d values=%v names=%v", StrLen(), StrValues(), StrNames())
	}
	if EmptyLen() != 0 || len(EmptyValues()) != 0 || len(EmptyNames()) != 0 {
		t.Fatalf("unexpected EmptyLen()=%d", EmptyLen())
	}

	if got := slices.Collect(NumIter()); !slices.Equal(got, wantNumValues) {
		t.Fatalf("NumIter() = %v, want %v", got, wantNumValues)
	}
	if got := slices.Collect(StrIter()); !slices.Equal(got, wantStrValues) {
		t.Fatalf("StrIter() = %v, want %v", got, wantStrValues)
	}
	if got := slices.Collect(EmptyIter()); len(got) != 0 {
		t.Fatalf("EmptyIter() = %v, want empty", got)
	}

	seq := NumIter()
	if got1, got2 := slices.Collect(seq), slices.Collect(seq); !slices.Equal(got1, got2) {
		t.Fatalf("saved seq mismatch: %v vs %v", got1, got2)
	}

	count := 0
	for range StrIter() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("early break iterated %d times, want 1", count)
	}
}

func TestZeroAllocs(t *testing.T) {
	if allocs := testing.AllocsPerRun(20, func() {
		_ = NumLen()
		_ = StrLen()
		_ = EmptyLen()
	}); allocs != 0 {
		t.Fatalf("Len() allocated %v times, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(20, func() {
		for range NumIter() {
		}
		for range StrIter() {
		}
		for range EmptyIter() {
		}
	}); allocs != 0 {
		t.Fatalf("Iter() allocated %v times, want 0", allocs)
	}
}
`
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module iterprobe\n\ngo 1.26.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "probe.go"), []byte(input), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "probe_enum.go"), generated, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "probe_test.go"), []byte(tests), 0o600))

	vetCmd := exec.CommandContext(t.Context(), "go", "vet", "./...")
	vetCmd.Dir = dir
	vetCmd.Env = append(vetCmd.Environ(), "GOWORK=off")
	vetOut, err := vetCmd.CombinedOutput()
	require.NoError(t, err, "go vet failed:\n%s", string(vetOut))

	testCmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
	testCmd.Dir = dir
	testCmd.Env = append(testCmd.Environ(), "GOWORK=off")
	testOut, err := testCmd.CombinedOutput()
	require.NoError(t, err, "go test failed:\n%s", string(testOut))
}

func TestMalformedEnumComments(t *testing.T) {
	errorCases := []struct {
		name           string
		src            string
		errContains    []string
		errNotContains []string
	}{
		{
			name:        "unclosed single-line ENUM(",
			src:         "package p\n// ENUM(a, b\ntype Status int\n",
			errContains: []string{`enum "Status"`, "unclosed ENUM(...) comment", "close the declaration with ')'"},
		},
		{
			name:        "unclosed multi-line ENUM(",
			src:         "package p\n// ENUM(\n// a,\n// b\ntype Status int\n",
			errContains: []string{`enum "Status"`, "unclosed ENUM(...) comment", "close the declaration with ')'"},
		},
		{
			name:        "unclosed multiline ENUM with unquoted opening paren",
			src:         "package p\n// ENUM(\n// Open=(,\n// Word=word,\ntype Symbol string\n",
			errContains: []string{`enum "Symbol"`, "unclosed ENUM(...) comment", "close the declaration with ')'"},
		},
		{
			name:        "unclosed single-line ENUM with balanced inner parens",
			src:         "package p\n// ENUM(Fn=foo(bar)\ntype Call string\n",
			errContains: []string{`enum "Call"`, "unclosed ENUM(...) comment", "close the declaration with ')'"},
		},
		{
			name:        "unclosed single-line ENUM with unbalanced opening paren",
			src:         "package p\n// ENUM(Open=(, Word=word)\ntype Symbol string\n",
			errContains: []string{`enum "Symbol"`, "unclosed ENUM(...) comment", "close the declaration with ')'", `quote literal '(' values`},
		},
		{
			name:        "unclosed ENUM when unquoted // hides closing paren",
			src:         "package p\n// ENUM(a=http://x, b)\ntype Endpoint string\n",
			errContains: []string{`enum "Endpoint"`, "unclosed ENUM(...) comment", `quote values containing "//"`},
		},
		{
			name:        "unclosed ENUM with both unquoted open paren and // hiding closing paren",
			src:         "package p\n// ENUM(Open=(, a=http://x)\ntype Symbol string\n",
			errContains: []string{`enum "Symbol"`, "unclosed ENUM(...) comment", `quote literal '(' values`, `quote values containing "//"`},
		},
		{
			name:        "empty ENUM()",
			src:         "package p\n// ENUM()\ntype Status int\n",
			errContains: []string{`enum "Status"`, "empty ENUM() declaration", "list at least one value"},
		},
		{
			name:        "whitespace and comma only ENUM( , )",
			src:         "package p\n// ENUM( , )\ntype Status int\n",
			errContains: []string{`enum "Status"`, "empty ENUM() declaration", "list at least one value"},
		},
		{
			name:        "missing name before equals with value",
			src:         "package p\n// ENUM(=1)\ntype Status int\n",
			errContains: []string{`enum "Status"`, `missing enumerator name before "="`, "Active=1"},
		},
		{
			name:        "missing name before equals empty value",
			src:         "package p\n// ENUM(=)\ntype Status int\n",
			errContains: []string{`enum "Status"`, `missing enumerator name before "="`, "Active=1"},
		},
		{
			name:        "negative value on uint",
			src:         "package p\n// ENUM(a=-1)\ntype Count uint\n",
			errContains: []string{`enum "Count" (type uint)`, "unsigned enums require a non-negative integer", "signed integer such as int"},
		},
		{
			name:           "out-of-range explicit value on uint64",
			src:            "package p\n// ENUM(a=99999999999999999999999)\ntype Count uint64\n",
			errContains:    []string{`enum "Count" (type uint64)`, "exceeds uint64 range"},
			errNotContains: []string{"declare the type as string"},
		},
		{
			name:           "out-of-range explicit value on int64",
			src:            "package p\n// ENUM(a=99999999999999999999999)\ntype Count int64\n",
			errContains:    []string{`enum "Count" (type int64)`, "exceeds int64 range"},
			errNotContains: []string{"declare the type as string"},
		},
		{
			name:        "non-numeric value on uint",
			src:         `package p` + "\n// ENUM(a=foo)\ntype Count uint\n",
			errContains: []string{`enum "Count" (type uint)`, "unsigned enums require a non-negative integer", "type Count string"},
		},
		{
			name:        "quoted value on int",
			src:         `package p` + "\n// ENUM(failed=\"error\")\ntype Status int\n",
			errContains: []string{`enum "Status" (type int)`, "numeric enums require an integer", "type Status string"},
		},
		{
			name:        "fractional value on float64",
			src:         "package p\n// ENUM(a=1.5)\ntype Ratio float64\n",
			errContains: []string{`enum "Ratio" (type float64)`, "numeric enums require an integer", "type Ratio string"},
		},
		{
			name:        "unclosed double quote on string enum",
			src:         `package p` + "\n// ENUM(a=\"foo)\ntype Status string\n",
			errContains: []string{`enum "Status"`, "unclosed quote", `a="foo"`},
		},
		{
			name:        "unclosed single quote on string enum",
			src:         `package p` + "\n// ENUM(a='foo)\ntype Status string\n",
			errContains: []string{`enum "Status"`, "unclosed quote", `a="foo"`},
		},
		{
			name:        "comma inside quoted string enum value",
			src:         `package p` + "\n// ENUM(a=\"foo, bar\")\ntype Status string\n",
			errContains: []string{`enum "Status"`, "unclosed quote", "avoid commas inside quoted ENUM(...) values"},
		},
		{
			name:        "single lone double quote on string enum",
			src:         `package p` + "\n// ENUM(a=\")\ntype Status string\n",
			errContains: []string{`enum "Status"`, "unclosed quote", `a=""`},
		},
		{
			name:        "type alias int",
			src:         "package p\n// ENUM(a, b)\ntype Status = int\n",
			errContains: []string{`enum "Status"`, "type aliases (type Status = int)", "type Status int"},
		},
		{
			name:        "type alias string",
			src:         "package p\n// ENUM(a, b)\ntype Status = string\n",
			errContains: []string{`enum "Status"`, "type aliases (type Status = string)", "type Status string"},
		},
		{
			name:        "unsupported struct underlying type",
			src:         "package p\n// ENUM(a, b)\ntype Status struct{}\n",
			errContains: []string{`enum "Status"`, "unsupported underlying type", "type Status int or type Status string"},
		},
		{
			name:        "unsupported bool underlying type",
			src:         "package p\n// ENUM(a, b)\ntype Flag bool\n",
			errContains: []string{`enum "Flag"`, `unsupported underlying type "bool"`, "type Flag int or type Flag string"},
		},
		{
			name:        "type alias bool suggests int or string",
			src:         "package p\n// ENUM(a, b)\ntype Flag = bool\n",
			errContains: []string{`enum "Flag"`, `unsupported underlying type "bool"`, "type Flag int or type Flag string"},
		},
		{
			name:        "parenthesized predeclared alias rejected",
			src:         "package p\n// ENUM(a, b)\ntype Flag = (int)\n",
			errContains: []string{`enum "Flag"`, "type aliases (type Flag = int)", "type Flag int"},
		},
		{
			name:        "slice underlying type rejected",
			src:         "package p\n// ENUM(a, b)\ntype Bad []int\n",
			errContains: []string{`enum "Bad"`, "unsupported underlying type", "type Bad int or type Bad string"},
		},
		{
			name: "multi-enum file with one valid and one malformed enum",
			src: `package p
// ENUM(good1, good2)
type Good int
// ENUM(bad=nope)
type Bad int
`,
			errContains: []string{`enum "Bad" (type int)`, "numeric enums require an integer"},
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGenerator()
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
			if tc.name == "type alias bool suggests int or string" {
				assert.NotContains(t, err.Error(), "type Flag bool")
			}
		})
	}

	t.Run("custom template overriding enum allows non-standard underlying type", func(t *testing.T) {
		dir := t.TempDir()
		tmplPath := filepath.Join(dir, "custom.tmpl")
		require.NoError(t, os.WriteFile(tmplPath, []byte(`{{- define "enum"}}// custom {{.enum.Name}}{{end}}`), 0o600))

		g := NewGenerator(WithTemplates(tmplPath))
		f, err := parser.ParseFile(g.fileSet, "test.go", "package p\n// ENUM(a, b)\ntype Custom struct{}\n", parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(out), "// custom Custom")
	})

	t.Run("valid trailing equals and whitespace-only entries succeed", func(t *testing.T) {
		src := "package p\n// ENUM(alpha, , grey=, beta)\ntype Color int\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, "ColorAlpha")
		assert.Contains(t, outStr, "ColorGrey")
		assert.Contains(t, outStr, "ColorBeta")
	})

	t.Run("alias to local defined type succeeds", func(t *testing.T) {
		src := "package p\n\ntype Base int\n\n// ENUM(A, B)\ntype Status = Base\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(out), "StatusA Status = iota")
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("selector underlying type succeeds", func(t *testing.T) {
		src := "package p\n\nimport \"time\"\n\n// ENUM(Short, Long)\ntype Delay time.Duration\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(out), "DelayShort Delay = iota")
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("parenthesized numeric underlying type succeeds", func(t *testing.T) {
		src := "package p\n\n// ENUM(A, B)\ntype Status (int)\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(out), "StatusA Status = iota")
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("parenthesized string underlying type succeeds", func(t *testing.T) {
		src := "package p\n\n// ENUM(A, B)\ntype Label (string)\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(out), `LabelA Label = "A"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("quoted parentheses do not affect ENUM depth", func(t *testing.T) {
		src := "package p\n\n// ENUM(\n// Open=\"(\",\n// Close=\")\",\n// Word=\"word\",\n// )\ntype Symbol string\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, `SymbolOpen Symbol = "("`)
		assert.Contains(t, outStr, `SymbolClose Symbol = ")"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("unquoted apostrophe in enum value succeeds", func(t *testing.T) {
		src := "package p\n\n// ENUM(O'Brien, Foo)\ntype Name string\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		assert.Contains(t, string(out), `NameOBrien Name = "O'Brien"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("unquoted opening parenthesis in multiline string value succeeds", func(t *testing.T) {
		src := "package p\n\n// ENUM(\n// Open=(,\n// Word=word,\n// )\ntype Symbol string\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, `SymbolOpen Symbol = "("`)
		assert.Contains(t, outStr, `SymbolWord Symbol = "word"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("unquoted opening parenthesis without trailing comma succeeds", func(t *testing.T) {
		src := "package p\n\n// ENUM(\n// Open=(\n// Word=word\n// )\ntype Symbol string\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, `SymbolOpen Symbol = "("`)
		assert.Contains(t, outStr, `SymbolWord Symbol = "word"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("unquoted opening and closing parentheses in single-line declaration succeed", func(t *testing.T) {
		src := "package p\n\n// ENUM(Open=(, Close=), Word=word)\ntype Symbol string\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, `SymbolOpen Symbol = "("`)
		assert.Contains(t, outStr, `SymbolClose Symbol = ")"`)
		assert.Contains(t, outStr, `SymbolWord Symbol = "word"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("balanced parentheses in unquoted string value succeed", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			src  string
		}{
			{
				name: "single-line",
				src:  "package p\n\n// ENUM(Fn=foo(bar), Next=ok)\ntype Call string\n",
			},
			{
				name: "multi-line",
				src:  "package p\n\n// ENUM(\n// Fn=foo(bar),\n// Next=ok,\n// )\ntype Call string\n",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator()
				f, err := parser.ParseFile(g.fileSet, "test.go", tc.src, parser.ParseComments)
				require.NoError(t, err)
				out, err := g.Generate(f)
				require.NoError(t, err)
				outStr := string(out)
				assert.Contains(t, outStr, `CallFn Call = "foo(bar)"`)
				assert.Contains(t, outStr, `CallNext Call = "ok"`)
				_, err = checkGenerated(tc.src, out, nil)
				require.NoError(t, err)
			})
		}
	})

	t.Run("quoted string values containing // succeed in single-line and multiline declarations", func(t *testing.T) {
		t.Run("single-line", func(t *testing.T) {
			src := "package p\n\n// ENUM(home=\"https://example.com\", other=\"x\")\ntype URL string\n"
			g := NewGenerator()
			f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
			require.NoError(t, err)
			out, err := g.Generate(f)
			require.NoError(t, err)
			outStr := string(out)
			assert.Contains(t, outStr, `URLHome URL = "https://example.com"`)
			assert.Contains(t, outStr, `URLOther URL = "x"`)
			_, err = checkGenerated(src, out, nil)
			require.NoError(t, err)
		})

		t.Run("multiline with trailing doc comment", func(t *testing.T) {
			src := "package p\n\n// ENUM(\n// home=\"https://example.com\", // homepage URL\n// docs='https://docs.example.com',\n// other=\"x\",\n// )\ntype URL string\n"
			g := NewGenerator()
			f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
			require.NoError(t, err)
			out, err := g.Generate(f)
			require.NoError(t, err)
			outStr := string(out)
			assert.Contains(t, outStr, `URLHome URL = "https://example.com"`)
			assert.Contains(t, outStr, `URLDocs URL = "https://docs.example.com"`)
			assert.Contains(t, outStr, `URLOther URL = "x"`)
			assert.Contains(t, outStr, "// homepage URL")
			_, err = checkGenerated(src, out, nil)
			require.NoError(t, err)
		})
	})

	t.Run("unquoted closing before opening parenthesis on same line in multiline declaration succeeds", func(t *testing.T) {
		src := "package p\n\n// ENUM(\n// Close=), Open=(,\n// Word=word,\n// )\ntype Symbol string\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, `SymbolClose Symbol = ")"`)
		assert.Contains(t, outStr, `SymbolOpen Symbol = "("`)
		assert.Contains(t, outStr, `SymbolWord Symbol = "word"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("unquoted closing before opening parenthesis in single-line declaration succeeds", func(t *testing.T) {
		src := "package p\n\n// ENUM(Close=), Open=(, Word=word)\ntype Symbol string\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, `SymbolClose Symbol = ")"`)
		assert.Contains(t, outStr, `SymbolOpen Symbol = "("`)
		assert.Contains(t, outStr, `SymbolWord Symbol = "word"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("single-line ENUM with trailing parenthesized prose closes before prose", func(t *testing.T) {
		src := "package p\n\n// ENUM(a, b) (note)\ntype Kind int\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, "KindA Kind = iota")
		assert.Contains(t, outStr, "KindB")
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("single-line ENUM with empty trailing equals and prose closes before prose", func(t *testing.T) {
		src := "package p\n\n// ENUM(alpha, grey=) (note)\ntype Color int\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, "ColorAlpha Color = iota")
		assert.Contains(t, outStr, "ColorGrey")
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("unquoted opening and closing parentheses on separate multiline entries succeed", func(t *testing.T) {
		src := "package p\n\n// ENUM(\n// Open=(,\n// Close=),\n// Word=word,\n// )\ntype Symbol string\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, `SymbolOpen Symbol = "("`)
		assert.Contains(t, outStr, `SymbolClose Symbol = ")"`)
		assert.Contains(t, outStr, `SymbolWord Symbol = "word"`)
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("single-line ENUM with empty trailing equals followed by comma prose closes at first paren", func(t *testing.T) {
		src := "package p\n\n// ENUM(a, b=), and more prose\ntype Kind int\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, "KindA Kind = iota")
		assert.Contains(t, outStr, "KindB")
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("multiline ENUM with empty trailing equals and comma closes when no later line closes", func(t *testing.T) {
		src := "package p\n\n// ENUM(\n// a,\n// b=),\ntype Kind int\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, "KindA Kind = iota")
		assert.Contains(t, outStr, "KindB")
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("multiline ENUM with empty trailing equals and comma followed by parenthesized prose closes", func(t *testing.T) {
		src := "package p\n\n// ENUM(\n// a,\n// b=),\n// See (note) for details.\ntype Kind int\n"
		g := NewGenerator()
		f, err := parser.ParseFile(g.fileSet, "test.go", src, parser.ParseComments)
		require.NoError(t, err)
		out, err := g.Generate(f)
		require.NoError(t, err)
		outStr := string(out)
		assert.Contains(t, outStr, "KindA Kind = iota")
		assert.Contains(t, outStr, "KindB")
		_, err = checkGenerated(src, out, nil)
		require.NoError(t, err)
	})

	t.Run("large multiline ENUM with quoted parentheses parses linearly", func(t *testing.T) {
		const n = 4000
		comments := make([]*ast.Comment, 0, n+2)
		comments = append(comments, &ast.Comment{Text: "// ENUM("})
		for i := range n {
			comments = append(comments, &ast.Comment{Text: fmt.Sprintf("// V%d=\"value%d(bar)\",", i, i)})
		}
		comments = append(comments, &ast.Comment{Text: "// )"})

		decl, err := getEnumDeclFromComments(comments)
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(decl, "ENUM("))
		assert.Contains(t, decl, `V0="value0(bar)"`)
		assert.Contains(t, decl, `V3999="value3999(bar)"`)
	})
}
