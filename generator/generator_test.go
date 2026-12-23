package generator

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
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
			err:   errors.New(`invalid formatted alias entry "c", must be in the format "key:value"`),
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
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Empty(t, string(output))
	if false { // Debugging statement
		fmt.Println(string(output))
	}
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
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Empty(t, string(output))
	if false { // Debugging statement
		fmt.Println(string(output))
	}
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
	assert.Nil(t, err, "Error parsing no struct input")

	output, err := g.Generate(f)
	assert.Nil(t, err, "Error generating formatted code")
	assert.Empty(t, string(output))
	if false { // Debugging statement
		fmt.Println(string(output))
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
		NoComments:      true,
		Values:          true,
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
	assert.Equal(t, config.NoComments, g.NoComments)
	assert.Equal(t, config.Values, g.Values)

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
		WithJsonPkg("custom/json"),
		WithNoComments(),
		WithBuildTags("integration", "test"),
	)

	assert.True(t, g.SQLInt)
	assert.True(t, g.Values)
	assert.Equal(t, "custom/json", g.JSONPkg)
	assert.True(t, g.NoComments)
	assert.Equal(t, []string{"integration", "test"}, g.BuildTags)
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
	assert.Equal(t, []string{`"fmt"`}, importsList)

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
