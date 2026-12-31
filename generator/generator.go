package generator

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"unicode"

	"github.com/Masterminds/sprig/v3"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/tools/imports"
)

const (
	skipHolder         = `_`
	parseCommentPrefix = `//`
)

// Generator is responsible for generating validation files for the given in a go source file.
type Generator struct {
	Version   string
	Revision  string
	BuildDate string
	BuiltBy   string
	// OutputFileName optionally records the target output file path (for example
	// when set by the CLI) so *_test.go output validation covers --output-suffix
	// and direct Generate calls on caller-owned ASTs. Callers reusing a Generator
	// across files should update or clear this field per call.
	OutputFileName string
	GeneratorConfig
	t                 *template.Template
	knownTemplates    map[string]*template.Template
	builtinTemplates  map[string]*template.Template
	fileSet           *token.FileSet
	userTemplateNames []string
}

// Enum holds data for a discovered enum in the parsed source
type Enum struct {
	Name    string
	Prefix  string
	Type    string
	Values  []EnumValue
	Comment string
}

// EnumValue holds the individual data for each enum value within the found enum.
type EnumValue struct {
	RawName      string
	Name         string
	PrefixedName string
	ValueStr     string
	ValueInt     any
	Comment      string
}

// NewGenerator is a constructor method for creating a new Generator with default
// templates loaded.
func NewGenerator(options ...Option) *Generator {
	cfg := NewGeneratorConfig()

	// Apply all options
	for _, option := range options {
		option(cfg)
	}

	return NewGeneratorWithConfig(*cfg)
}

// NewGeneratorWithConfig is a constructor method for creating a new Generator with
// a configuration struct instead of using the functional options pattern.
func NewGeneratorWithConfig(config GeneratorConfig) *Generator {
	g := &Generator{
		Version:           "-",
		Revision:          "-",
		BuildDate:         "-",
		BuiltBy:           "-",
		knownTemplates:    make(map[string]*template.Template),
		t:                 template.New("generator"),
		fileSet:           token.NewFileSet(),
		userTemplateNames: make([]string, 0),
		GeneratorConfig:   config,
	}

	funcs := sprig.TxtFuncMap()

	funcs["stringify"] = Stringify
	funcs["mapify"] = func(e Enum) (string, error) {
		return mapifyForEnum(e, g.ForceLower, g.ForceUpper)
	}
	funcs["unmapify"] = func(e Enum, lowercase bool) (string, error) {
		return unmapifyForEnum(e, lowercase, g.ForceLower, g.ForceUpper)
	}
	funcs["namify"] = func(e Enum) (string, error) {
		return namifyForEnum(e, g.ForceLower, g.ForceUpper)
	}
	funcs["offset"] = Offset
	funcs["quote"] = strconv.Quote
	funcs["directVal"] = DirectValue
	funcs["intSpec"] = intSpec
	funcs["localVar"] = localVar
	funcs["numericLookup"] = numericLookupSpec
	funcs["parseLookup"] = parseLookupSpec
	funcs["joinInts"] = joinInts
	funcs["mapifyCase"] = mapifyForEnum
	funcs["unmapifyCase"] = unmapifyForEnum
	funcs["namifyCase"] = namifyForEnum
	funcs["enumLen"] = enumLen

	g.t.Funcs(funcs)

	g.addEmbeddedTemplates()
	g.updateTemplates()

	// Remember the built-in templates before user template files get the
	// chance to redefine them.
	g.builtinTemplates = maps.Clone(g.knownTemplates)

	// Process template files if any were provided
	// This must happen AFTER embedded templates are added and updated
	g.processUserTemplates()

	return g
}

// processUserTemplates handles loading and processing user template files
func (g *Generator) processUserTemplates() {
	if len(g.TemplateFileNames) > 0 {
		for _, ut := range template.Must(g.t.ParseFiles(g.TemplateFileNames...)).Templates() {
			if _, ok := g.knownTemplates[ut.Name()]; !ok {
				g.userTemplateNames = append(g.userTemplateNames, ut.Name())
			}
		}
		sort.Strings(g.userTemplateNames)
		g.updateTemplates()
	}
}

type enumSQLMode struct {
	enabled        bool
	scanInt        bool
	valueAsInt     bool
	nullEnabled    bool
	nullValueAsInt bool
	nullStrEnabled bool
}

// sqlModeFor computes the per-enum SQL generation flags.
// --sqlint selects an integer SQL mapping for string enums only, while
// --sqlnullint also requires the enum itself to scan integer IDs.
func (g *Generator) sqlModeFor(enum *Enum) enumSQLMode {
	isString := enum.Type == "string"
	nullEnabled := g.SQLNullInt || g.SQLNullStr
	enabled := g.SQL || nullEnabled || (isString && g.SQLInt)
	scanInt := g.SQLNullInt || (isString && g.SQLInt)
	// Preserve numeric enums' text Value when explicitly requested.
	// String enums need the integer mapping for Null<Enum>.Value.
	valueAsInt := scanInt && (isString || (!g.SQL && !g.SQLNullStr))
	return enumSQLMode{
		enabled:        enabled,
		scanInt:        scanInt,
		valueAsInt:     valueAsInt,
		nullEnabled:    nullEnabled,
		nullValueAsInt: g.SQLNullInt,
		nullStrEnabled: g.SQLNullInt && g.SQLNullStr,
	}
}

// ParseAliases is used to add aliases to replace during name sanitization.
func ParseAliases(aliases []string) (map[string]string, error) {
	aliasMap := map[string]string{}

	for _, str := range aliases {
		kvps := strings.SplitSeq(str, ",")
		for kvp := range kvps {
			parts := strings.Split(kvp, ":")
			if len(parts) != 2 {
				return nil, fmt.Errorf("invalid formatted alias entry %q, must be in the format \"key:value\" (e.g., --alias \"+:Plus,#:Sharp\")", kvp)
			}
			if parts[0] == "" {
				return nil, fmt.Errorf("invalid formatted alias entry %q, key before \":\" cannot be empty; use \"key:value\" (e.g., --alias \"+:Plus\")", kvp)
			}
			aliasMap[parts[0]] = parts[1]
		}
	}

	return aliasMap, nil
}

// ParseInitialisms parses and validates initialism entries from CLI input.
// Each entry can be comma-separated. Initialisms must be all uppercase ASCII letters.
func ParseInitialisms(entries []string) ([]string, error) {
	seen := make(map[string]struct{})
	var result []string

	for _, entry := range entries {
		for part := range strings.SplitSeq(entry, ",") {
			initialism := strings.TrimSpace(part)
			if initialism == "" {
				continue
			}
			for _, r := range initialism {
				if r < 'A' || r > 'Z' {
					allASCIILetters := true
					for _, check := range initialism {
						if (check < 'A' || check > 'Z') && (check < 'a' || check > 'z') {
							allASCIILetters = false
							break
						}
					}
					if allASCIILetters {
						upper := strings.ToUpper(initialism)
						return nil, fmt.Errorf("invalid initialism %q: must be all uppercase ASCII letters; use %q (e.g., --initialism %s)", initialism, upper, upper)
					}
					return nil, fmt.Errorf("invalid initialism %q: must be all uppercase ASCII letters (e.g., --initialism HTTP,URL,ID)", initialism)
				}
			}
			if _, ok := seen[initialism]; !ok {
				seen[initialism] = struct{}{}
				result = append(result, initialism)
			}
		}
	}

	return result, nil
}

// buildInitialismReplacements trims, validates, and normalizes programmatic initialism entries
// into a map from title-cased identifier token (e.g., "Http") to uppercase form (e.g., "HTTP").
// Empty entries are ignored, and entries containing non-ASCII-letter characters return an error.
func buildInitialismReplacements(initialisms []string) (map[string]string, error) {
	if len(initialisms) == 0 {
		return nil, nil
	}

	replacements := make(map[string]string, len(initialisms))
	for _, raw := range initialisms {
		initialism := strings.TrimSpace(raw)
		if initialism == "" {
			continue
		}
		for _, r := range initialism {
			if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') {
				return nil, fmt.Errorf("invalid initialism %q: must be ASCII letters", initialism)
			}
		}
		upper := strings.ToUpper(initialism)
		titleKey := upper[:1] + strings.ToLower(upper[1:])
		replacements[titleKey] = upper
	}

	if len(replacements) == 0 {
		return nil, nil
	}
	return replacements, nil
}

// applyInitialisms rewrites identifier tokens that match configured initialisms.
// For example, with initialism "HTTP", token "Http" becomes "HTTP".
func applyInitialisms(name string, replacements map[string]string) string {
	if len(replacements) == 0 {
		return name
	}

	tokens := splitIdentifierTokens(name)
	if len(tokens) == 0 {
		return name
	}

	var builder strings.Builder
	builder.Grow(len(name))
	for _, token := range tokens {
		if replacement, ok := replacements[token]; ok {
			builder.WriteString(replacement)
			continue
		}
		builder.WriteString(token)
	}

	return builder.String()
}

// splitIdentifierTokens splits an identifier into tokens at underscore boundaries,
// digit/non-digit transitions, camelCase transitions, and uppercase runs before lowercase runes.
func splitIdentifierTokens(value string) []string {
	if value == "" {
		return nil
	}

	runes := []rune(value)
	start := 0
	tokens := make([]string, 0, len(runes))

	for i := 1; i < len(runes); i++ {
		if shouldSplitToken(runes, i) {
			tokens = append(tokens, string(runes[start:i]))
			start = i
		}
	}

	tokens = append(tokens, string(runes[start:]))
	return tokens
}

// shouldSplitToken reports whether a token boundary occurs immediately before runes[index].
func shouldSplitToken(runes []rune, index int) bool {
	prev := runes[index-1]
	curr := runes[index]

	if prev == '_' || curr == '_' {
		return true
	}
	if unicode.IsDigit(prev) && !unicode.IsDigit(curr) {
		return true
	}
	if !unicode.IsDigit(prev) && unicode.IsDigit(curr) {
		return true
	}
	if (unicode.IsLower(prev) || unicode.IsTitle(prev)) && (unicode.IsUpper(curr) || unicode.IsTitle(curr)) {
		return true
	}
	if unicode.IsUpper(prev) && (unicode.IsTitle(curr) || (unicode.IsUpper(curr) && index+1 < len(runes) && unicode.IsLower(runes[index+1]))) {
		return true
	}

	return false
}

// GenerateFromFile is responsible for orchestrating the Code generation.  It results in a byte array
// that can be written to any file desired.  It has already had goimports run on the code before being returned.
func (g *Generator) GenerateFromFile(inputFile string) ([]byte, error) {
	f, err := g.parseFile(inputFile)
	if err != nil {
		return nil, fmt.Errorf("generate: error parsing input file '%s': %w", inputFile, err)
	}
	return g.generate(f, inputFile)
}

type preparedEnum struct {
	name string
	enum *Enum
	data map[string]any
}

// Generate does the heavy lifting for the code generation starting from the parsed AST file.
// Because *ast.File does not carry its own filename or token.FileSet, callers targeting a
// *_test.go output file should set OutputFileName (or use GenerateFromFile) so *_test.go
// test-function name validation runs.
func (g *Generator) Generate(f *ast.File) ([]byte, error) {
	return g.generate(f, "")
}

func (g *Generator) enumTemplateData(name string, enum *Enum) map[string]any {
	sqlMode := g.sqlModeFor(enum)
	parseNeeded := g.MustParse || g.Marshal || sqlMode.enabled || g.Flag
	generateParse := !g.NoParse || parseNeeded
	parseIsPublic := !g.NoParse
	parseName := "Parse"
	if !parseIsPublic && generateParse {
		parseName = "parse"
	}
	generateError := generateParse

	return map[string]any{
		"enum":          enum,
		"name":          name,
		"lowercase":     g.LowercaseLookup,
		"nocase":        g.CaseInsensitive,
		"nocomments":    g.NoComments,
		"noIota":        g.NoIota,
		"marshal":       g.Marshal,
		"sql":           g.SQL,
		"sqlint":        g.SQLInt,
		"flag":          g.Flag,
		"names":         g.Names,
		"ptr":           g.Ptr,
		"values":        g.Values,
		"len":           g.Len,
		"anySQLEnabled": sqlMode.enabled,
		"sqlnullint":    g.SQLNullInt,
		"sqlnullstr":    g.SQLNullStr,
		"mustparse":     g.MustParse,
		"forcelower":    g.ForceLower,
		"forceupper":    g.ForceUpper,
		"noparse":       g.NoParse,
		"noiter":        g.NoIter,
		// Computed values for cleaner templates
		"generateParse":     generateParse,
		"parseIsPublic":     parseIsPublic,
		"parseName":         parseName,
		"generateError":     generateError,
		"sqlEnabled":        sqlMode.enabled,
		"sqlScanInt":        sqlMode.scanInt,
		"sqlValueAsInt":     sqlMode.valueAsInt,
		"sqlNullEnabled":    sqlMode.nullEnabled,
		"sqlNullValueAsInt": sqlMode.nullValueAsInt,
		"sqlNullStrEnabled": sqlMode.nullStrEnabled,
	}
}

func (g *Generator) generate(f *ast.File, inputFile string) ([]byte, error) {
	initialismReplacements, err := buildInitialismReplacements(g.Initialisms)
	if err != nil {
		return nil, err
	}

	enums := g.inspect(f)
	if len(enums) <= 0 {
		return nil, nil
	}

	pkg := f.Name.Name

	vBuff := bytes.NewBuffer([]byte{})
	err = g.t.ExecuteTemplate(vBuff, "header", map[string]any{
		"package":   pkg,
		"version":   g.Version,
		"revision":  g.Revision,
		"buildDate": g.BuildDate,
		"builtBy":   g.BuiltBy,
		"buildTags": g.BuildTags,
		"jsonpkg":   g.JSONPkg,
	})
	if err != nil {
		return nil, fmt.Errorf("failed writing header: %w", err)
	}
	headerEnd := vBuff.Len()

	// Make the output more consistent by iterating over sorted keys of map
	var keys []string
	for key := range enums {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	prepared := make([]preparedEnum, 0, len(keys))

	for _, name := range keys {
		ts := enums[name]

		// Parse the enum doc statement
		enum, pErr := g.parseEnum(ts, initialismReplacements)
		if pErr != nil {
			return nil, pErr
		}

		// Determine parse method generation logic. --sqlint only adds SQL methods to
		// string enums, so it applies to SQL and parse generation only there.
		sqlMode := g.sqlModeFor(enum)
		parseNeeded := g.MustParse || g.Marshal || sqlMode.enabled || g.Flag
		generateParse := !g.NoParse || parseNeeded

		if err := g.validateEnum(f, enum, generateParse); err != nil {
			return nil, err
		}

		data := g.enumTemplateData(name, enum)

		prepared = append(prepared, preparedEnum{
			name: name,
			enum: enum,
			data: data,
		})
	}

	if len(initialismReplacements) > 0 {
		if err := g.validateConstantIdentifiers(f, prepared, initialismReplacements); err != nil {
			return nil, err
		}
	}

	checkRenderedCollisions := len(initialismReplacements) > 0 || g.Len || !g.NoIter
	var itemRanges []renderedRange
	if checkRenderedCollisions {
		itemRanges = make([]renderedRange, len(prepared))
	}

	for i, item := range prepared {
		start := vBuff.Len()
		err = g.t.ExecuteTemplate(vBuff, enumTemplateName(item.enum.Type), item.data)
		if err != nil {
			return vBuff.Bytes(), fmt.Errorf("failed writing enum data for enum: %q: %w", item.name, err)
		}

		for _, userTemplateName := range g.userTemplateNames {
			err = g.t.ExecuteTemplate(vBuff, userTemplateName, item.data)
			if err != nil {
				return vBuff.Bytes(), fmt.Errorf("failed writing enum data for enum: %q, template: %v: %w", item.name, userTemplateName, err)
			}
		}
		if checkRenderedCollisions {
			itemRanges[i] = renderedRange{start: start, end: vBuff.Len()}
		}
	}

	if checkRenderedCollisions {
		isTestOutput := false
		if g.OutputFileName != "" {
			isTestOutput = strings.HasSuffix(g.OutputFileName, "_test.go")
		} else if inputFile != "" {
			isTestOutput = strings.HasSuffix(inputFile, "_test.go")
		}
		if err := g.validateRenderedHelperCollisions(f, prepared, vBuff.Bytes(), headerEnd, itemRanges, isTestOutput); err != nil {
			return nil, err
		}
	}

	formatted, err := imports.Process(pkg, vBuff.Bytes(), nil)
	if err != nil {
		err = fmt.Errorf("generate: error formatting code %w\n\n%s", err, vBuff.String())
	}
	return formatted, err
}

// updateTemplates will update the lookup map for validation checks that are
// allowed within the template engine.
func (g *Generator) updateTemplates() {
	for _, template := range g.t.Templates() {
		g.knownTemplates[template.Name()] = template
	}
}

// parseFile simply calls the go/parser ParseFile function with an empty token.FileSet
func (g *Generator) parseFile(fileName string) (*ast.File, error) {
	// Parse the file given in arguments
	return parser.ParseFile(g.fileSet, fileName, nil, parser.ParseComments)
}

// parseEnum looks for the ENUM(x,y,z) formatted documentation from the type definition
func (g *Generator) parseEnum(ts *ast.TypeSpec, initialismReplacements map[string]string) (*Enum, error) {
	if ts.Doc == nil {
		return nil, errors.New("no doc on enum")
	}

	enum := &Enum{}

	enum.Name = ts.Name.Name
	switch t := ast.Unparen(ts.Type).(type) {
	case *ast.Ident:
		enum.Type = t.Name
		if g.usesBuiltinTemplate(enum.Type) {
			if isUnsupportedUnderlyingType(enum.Type) {
				return nil, fmt.Errorf("enum %q: unsupported underlying type %q; declare a named integer, float, or string type (e.g., type %s int or type %s string)", enum.Name, enum.Type, enum.Name, enum.Name)
			}
			if ts.Assign.IsValid() && isPredeclaredType(enum.Type) {
				return nil, fmt.Errorf("enum %q: type aliases (type %s = %s) cannot have generated methods; declare a defined type instead (type %s %s)", enum.Name, enum.Name, enum.Type, enum.Name, enum.Type)
			}
		}
	case *ast.StructType, *ast.InterfaceType, *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.FuncType, *ast.StarExpr:
		if g.usesBuiltinTemplate("enum") {
			return nil, fmt.Errorf("enum %q: unsupported underlying type; declare a named integer, float, or string type (e.g., type %s int or type %s string)", enum.Name, enum.Name, enum.Name)
		}
		enum.Type = fmt.Sprintf("%s", ts.Type)
	default:
		enum.Type = fmt.Sprintf("%s", ts.Type)
	}
	if !g.NoPrefix {
		enum.Prefix = ts.Name.Name
	}
	if g.Prefix != "" {
		enum.Prefix = g.Prefix + enum.Prefix
	}

	commentPreEnumDecl, _, _ := strings.Cut(ts.Doc.Text(), `ENUM(`)
	enum.Comment = strings.TrimSpace(commentPreEnumDecl)

	enumDecl, err := getEnumDeclFromComments(ts.Doc.List)
	if err != nil {
		return nil, fmt.Errorf("enum %q: %w", enum.Name, err)
	}

	values := strings.Split(strings.TrimSuffix(strings.TrimPrefix(enumDecl, `ENUM(`), `)`), `,`)
	var (
		data     any
		unsigned bool
		// overflowed records that the value following the previous enumerator
		// ran past the largest value an enumerator of the enum type can hold.
		overflowed bool
	)
	if strings.HasPrefix(enum.Type, "u") {
		data = uint64(0)
		unsigned = true
	} else {
		data = int64(0)
	}
	// largest is the largest value an enumerator of the enum type can hold,
	// and largestType the name of the type whose largest value that is.
	largest, largestType := maxEnumValue(enum.Type, unsigned)
	for _, value := range values {
		var comment string

		// Trim and store comments
		if before, after, ok := cutEnumComment(value); ok {
			comment = strings.TrimSpace(unescapeComment(after))
			// value without comment
			value = before
		}

		// Make sure to leave out any empty parts
		if strings.TrimSpace(value) != "" {
			rawName := value
			valueStr := value

			isQuoted := false
			// hasValue is set when the enumerator sets data itself. Otherwise
			// it takes the value that follows the previous enumerator.
			hasValue := false
			if before, after, ok := strings.Cut(value, `=`); ok {
				if strings.TrimSpace(before) == "" {
					return nil, fmt.Errorf("enum %q: missing enumerator name before \"=\" in %q; use \"name=value\" syntax (e.g., Active=1)", enum.Name, strings.TrimSpace(value))
				}
				// Get the value specified and set the data to that value.
				dataVal := strings.TrimSpace(after)
				if dataVal != "" {
					valueStr = dataVal
					rawName = before
					if enum.Type == "string" {
						if parsed, err := strconv.ParseInt(dataVal, 0, 64); err == nil {
							data = parsed
							hasValue = true
							valueStr = rawName
						}
						if q := identifyQuoted(dataVal); q != "" {
							valueStr = trimQuotes(q, dataVal)
							isQuoted = true
						} else if strings.HasPrefix(dataVal, `"`) || strings.HasPrefix(dataVal, `'`) {
							return nil, fmt.Errorf("enum %q: unclosed quote in value %q; wrap the value in matching quotes (e.g., %s=%q) and avoid commas inside quoted ENUM(...) values", enum.Name, strings.TrimSpace(value), strings.TrimSpace(before), strings.TrimLeft(dataVal, `"'`))
						}
					} else if unsigned {
						newData, err := strconv.ParseUint(dataVal, 0, 64)
						if err != nil {
							if errors.Is(err, strconv.ErrRange) {
								return nil, fmt.Errorf("enum %q (type %s): invalid value %q: value exceeds uint64 range; use a smaller non-negative integer: %w", enum.Name, enum.Type, strings.TrimSpace(value), err)
							}
							if strings.HasPrefix(dataVal, "-") {
								return nil, fmt.Errorf("enum %q (type %s): invalid value %q: unsigned enums require a non-negative integer after \"=\" (e.g., %s=0), or change the underlying type to a signed integer such as int: %w", enum.Name, enum.Type, strings.TrimSpace(value), strings.TrimSpace(before), err)
							}
							return nil, fmt.Errorf("enum %q (type %s): invalid value %q: unsigned enums require a non-negative integer after \"=\" (e.g., %s=1); for custom string values, declare the type as string (type %s string): %w", enum.Name, enum.Type, strings.TrimSpace(value), strings.TrimSpace(before), enum.Name, err)
						}
						data = newData
						hasValue = true
					} else {
						newData, err := strconv.ParseInt(dataVal, 0, 64)
						if err != nil {
							if errors.Is(err, strconv.ErrRange) {
								return nil, fmt.Errorf("enum %q (type %s): invalid value %q: value exceeds int64 range; use a value within int64 bounds: %w", enum.Name, enum.Type, strings.TrimSpace(value), err)
							}
							return nil, fmt.Errorf("enum %q (type %s): invalid value %q: numeric enums require an integer after \"=\" (e.g., %s=1); for custom string values, declare the type as string (type %s string): %w", enum.Name, enum.Type, strings.TrimSpace(value), strings.TrimSpace(before), enum.Name, err)
						}
						data = newData
						hasValue = true
					}
				} else {
					rawName = strings.TrimSuffix(rawName, `=`)
					fmt.Printf("Ignoring enum with '=' but no value after: %s\n", rawName)
				}
			}

			rawName = strings.TrimSpace(rawName)
			if !isQuoted {
				valueStr = strings.TrimSpace(valueStr)
			}
			name := cases.Title(language.Und, cases.NoLower).String(rawName)
			prefixedName := name
			if name != skipHolder {
				prefixedName = enum.Prefix + name
				prefixedName = g.sanitizeValue(prefixedName)
				if !g.LeaveSnakeCase {
					prefixedName = snakeToCamelCase(prefixedName)
				}
				prefixedName = applyInitialisms(prefixedName, initialismReplacements)
			}

			// The value that follows the previous enumerator ran past the
			// largest value an enumerator of the enum type can hold, so this
			// enumerator has no value of its own to take. The parser would
			// either wrap around to the smallest value or emit a constant
			// that overflows the enum type.
			exhausted := overflowed && !hasValue && g.usesIntegerValues(enum.Type)

			// A skipped enumerator of a string enum emits only a string
			// constant and is left out of the SQL integer maps, so it needs
			// no integer value of its own. It consumes none either, which
			// leaves the sequence exhausted until an explicit integer resets
			// it.
			skippedString := enum.Type == "string" && name == skipHolder
			if exhausted && !skippedString {
				return nil, enumValueOverflowError(enum, prefixedName, largest, largestType)
			}

			ev := EnumValue{Name: name, RawName: rawName, PrefixedName: prefixedName, ValueStr: valueStr, ValueInt: data, Comment: comment}
			enum.Values = append(enum.Values, ev)
			if !exhausted {
				data, overflowed = increment(data, largest)
			}
		}
	}

	if len(enum.Values) == 0 {
		return nil, fmt.Errorf("enum %q: empty ENUM() declaration; list at least one value inside ENUM(...) (e.g., // ENUM(value1, value2))", enum.Name)
	}

	// fmt.Printf("###\nENUM: %+v\n###\n", enum)

	return enum, nil
}

// errEnumValueOverflow marks the parseEnum errors raised when an enumerator
// without an explicit value would take a value that ran past the largest value
// an enumerator of the enum type can hold. Generate treats it as fatal instead
// of skipping the enum.
var errEnumValueOverflow = errors.New("enum value overflow")

// usesIntegerValues reports whether the generated code of an enum of the given
// type uses the integer value of its enumerators: the constants of a numeric
// enum, or the SQL integer mapping of a string enum.
func (g *Generator) usesIntegerValues(enumType string) bool {
	return enumType != "string" || g.SQLInt || g.SQLNullInt
}

// enumValueOverflowError returns an errEnumValueOverflow error for the
// enumerator that has no value left to take. largest is the largest value an
// enumerator of the enum type can hold, and largestType the name of the type
// whose largest value that is.
func enumValueOverflowError(enum *Enum, name string, largest uint64, largestType string) error {
	kind := "value"
	if enum.Type == "string" {
		kind = "SQL integer value"
	}
	hint := "; assign an explicit value (e.g., name=0)"
	if largestType != "int64" && largestType != "uint64" {
		hint = "; assign an explicit value (e.g., name=0) or use a wider integer type"
	}
	return fmt.Errorf("%w: enum %s: enumerator %s has no explicit %s and cannot follow %d, the largest value of %s%s",
		errEnumValueOverflow, enum.Name, name, kind, largest, largestType, hint)
}

// enumTemplateName returns the name of the template that renders enums of the
// given type.
func enumTemplateName(enumType string) string {
	if enumType == "string" {
		return "enum_string"
	}
	return "enum"
}

// usesBuiltinTemplateName reports whether the named template is still the
// built-in definition rather than one redefined by a user template file.
func (g *Generator) usesBuiltinTemplateName(templateName string) bool {
	builtin, ok := g.builtinTemplates[templateName]
	return ok && g.knownTemplates[templateName] == builtin
}

// usesBuiltinTemplate reports whether enumType is still rendered by the
// built-in template rather than one redefined by a user template file.
func (g *Generator) usesBuiltinTemplate(enumType string) bool {
	return g.usesBuiltinTemplateName(enumTemplateName(enumType))
}

func identifyQuoted(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) {
		return `"`
	}
	if len(s) >= 2 && strings.HasPrefix(s, `'`) && strings.HasSuffix(s, `'`) {
		return `'`
	}
	return ""
}

func trimQuotes(q, s string) string {
	return strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(s), q), q)
}

// increment returns the value that follows d, and reports whether that value
// ran past largest. It does when d is already at least largest, which spares
// computing a sum that does not have to be representable.
func increment(d any, largest uint64) (any, bool) {
	switch v := d.(type) {
	case uint64:
		return v + 1, v >= largest
	case int64:
		// A negative value is never at least largest, but converting it to
		// a uint64 would make it look like it is.
		return v + 1, v >= 0 && uint64(v) >= largest
	}
	return d, false
}

func unescapeComment(comment string) string {
	val, err := url.QueryUnescape(comment)
	if err != nil {
		return comment
	}
	return val
}

// sanitizeValue will ensure the value name generated adheres to golang's
// identifier syntax as described here: https://golang.org/ref/spec#Identifiers
// identifier = letter { letter | unicode_digit }
// where letter can be unicode_letter or '_'
func (g *Generator) sanitizeValue(value string) string {
	// Keep skip value holders
	if value == skipHolder {
		return skipHolder
	}

	replacedValue := value
	for k, v := range g.ReplacementNames {
		replacedValue = strings.ReplaceAll(replacedValue, k, v)
	}

	nameBuilder := strings.Builder{}
	nameBuilder.Grow(len(replacedValue))

	for i, r := range replacedValue {
		// If the start character is not a unicode letter (this check includes the case of '_')
		// then we need to add an exported prefix, so tack on a 'X' at the beginning
		if i == 0 && !unicode.IsLetter(r) {
			nameBuilder.WriteRune('X')
		}

		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' {
			nameBuilder.WriteRune(r)
		}
	}

	return nameBuilder.String()
}

func snakeToCamelCase(value string) string {
	parts := strings.Split(value, "_")
	title := cases.Title(language.Und, cases.NoLower)

	for i, part := range parts {
		parts[i] = title.String(part)
	}
	value = strings.Join(parts, "")

	return value
}

func isUnsupportedUnderlyingType(typeName string) bool {
	switch typeName {
	case "bool", "complex64", "complex128", "any", "error":
		return true
	default:
		return false
	}
}

func isPredeclaredType(typeName string) bool {
	if typeName == "string" || isUnsupportedUnderlyingType(typeName) {
		return true
	}
	spec := intSpec(typeName)
	return spec.Known || spec.Float
}

// isAfterEquals reports whether line[idx] immediately follows '='
// (with optional horizontal whitespace), indicating the start of a value.
func isAfterEquals(line string, idx int) bool {
	for i := idx - 1; i >= 0; i-- {
		if line[i] == ' ' || line[i] == '\t' {
			continue
		}
		return line[i] == '='
	}
	return false
}

// isFollowedByComma reports whether line[idx] is immediately followed by ','
// (with optional horizontal whitespace).
func isFollowedByComma(line string, idx int) bool {
	for i := idx + 1; i < len(line); i++ {
		if line[i] == ' ' || line[i] == '\t' {
			continue
		}
		return line[i] == ','
	}
	return false
}

// countUnbalancedValueOpens counts unquoted '(' characters in rest that appear
// after '=' within a comma-separated entry and are not closed by a matching ')'
// within that same entry.
func countUnbalancedValueOpens(rest string) int {
	total := 0
	inValue := false
	segDepth := 0
	for i := 0; i < len(rest); i++ {
		ch := rest[i]
		if (ch == '"' || ch == '\'') && isAfterEquals(rest, i) {
			if end := strings.IndexByte(rest[i+1:], ch); end >= 0 {
				i += 1 + end
				continue
			}
		}
		switch ch {
		case '=':
			inValue = true
		case ',':
			total += segDepth
			inValue = false
			segDepth = 0
		case '(':
			if inValue {
				segDepth++
			}
		case ')':
			if segDepth > 0 {
				segDepth--
			}
		}
	}
	return total + segDepth
}

// cutEnumComment splits s at the first inline "//" comment outside matched
// "..." or '...' value quotes immediately following '=' (matching scanEnumLine's
// quoting rule). If no inline comment is found, it returns (s, "", false).
func cutEnumComment(s string) (before, after string, found bool) {
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if (ch == '"' || ch == '\'') && isAfterEquals(s, i) {
			if end := strings.IndexByte(s[i+1:], ch); end >= 0 {
				i += 1 + end
				continue
			}
		}
		if ch == '/' && i+1 < len(s) && s[i+1] == '/' {
			return s[:i], s[i+len(parseCommentPrefix):], true
		}
	}
	return s, "", false
}

// scanEnumLine scans a single line of an ENUM(...) declaration (already stripped
// of inline // comments) to find the closing ')' that terminates ENUM(...).
// It skips parentheses inside matched "..." or '...' value quotes after '=',
// tracks nested parentheses within this line only (not across lines), and treats
// an unquoted ')' immediately after '=' and followed by ',' as value text when
// either allowTrailingCloseValue is true (a continuation line ending with ','
// when a later line in the comment block can still close the declaration) or
// enough unbalanced unquoted value '(' characters follow later on the same
// line, so single-line ENUM(Open=(, Close=), Word=word), reversed
// ENUM(Close=), Open=(, Word=word), and multiline Open=(, / Close=),
// declarations all close at the outer ')'. It returns the byte index of the
// closing ')' (or -1 if the declaration does not close on this line) and
// whether an unquoted '(' was encountered on the line.
func scanEnumLine(line string, allowTrailingCloseValue bool) (closeIdx int, sawOpenParen bool) {
	level := 1
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if (ch == '"' || ch == '\'') && isAfterEquals(line, i) {
			if end := strings.IndexByte(line[i+1:], ch); end >= 0 {
				i += 1 + end
				continue
			}
		}
		switch ch {
		case '(':
			level++
			sawOpenParen = true
		case ')':
			level--
			if level <= 0 {
				if isAfterEquals(line, i) && ((allowTrailingCloseValue && strings.TrimSpace(line[i+1:]) == ",") ||
					(isFollowedByComma(line, i) && countUnbalancedValueOpens(line[i+1:]) >= 1-level)) {
					continue
				}
				return i, sawOpenParen
			}
		}
	}
	return -1, sawOpenParen
}

// findLastClosingLineIndex returns the largest index strictly greater than
// afterIdx in lines whose comment-stripped content closes an ENUM(...)
// declaration, or -1 if no such line exists.
func findLastClosingLineIndex(lines []string, afterIdx int) int {
	for i := len(lines) - 1; i > afterIdx; i-- {
		nextWithoutComment, _, _ := cutEnumComment(lines[i])
		if closeIdx, _ := scanEnumLine(nextWithoutComment, false); closeIdx >= 0 {
			return i
		}
	}
	return -1
}

// getEnumDeclFromComments parses the array of comment strings and creates a single Enum Declaration statement
// that is easier to deal with for the remainder of parsing.  It turns multi line declarations and makes a single
// string declaration.
func getEnumDeclFromComments(comments []*ast.Comment) (string, error) {
	const EnumPrefix = "ENUM("
	var (
		parts                    []string
		lines                    []string
		store                    bool
		foundEnum                bool
		sawInnerOpenParen        bool
		sawCommentWithCloseParen bool
		filteredLines            []string
		lastClosingLineIdx       = -1
		lastClosingLineComputed  bool
	)

	for _, comment := range comments {
		lines = append(lines, breakCommentIntoLines(comment)...)
	}

	filteredLines = make([]string, 0, len(lines))
	for idx := range lines {
		line := lines[idx]
		// If we're not in the enum, and this line doesn't contain the
		// start string, then move along
		if !store && !strings.Contains(line, EnumPrefix) {
			continue
		}
		continued := store
		if !store {
			// We must have had the start value in here
			store = true
			foundEnum = true
			sawInnerOpenParen = false
			sawCommentWithCloseParen = false
			start := strings.Index(line, EnumPrefix)
			line = line[start+len(EnumPrefix):]
		}
		// we need to ignore anything after the value comment
		lineWithoutCommentSuffix, commentSuffix, hasComment := cutEnumComment(line)
		if hasComment && strings.Contains(commentSuffix, ")") {
			sawCommentWithCloseParen = true
		}
		allowTrailingCloseValue := false
		if continued && strings.Contains(lineWithoutCommentSuffix, ")") {
			if !lastClosingLineComputed {
				lastClosingLineIdx = findLastClosingLineIndex(lines, idx)
				lastClosingLineComputed = true
			}
			allowTrailingCloseValue = idx < lastClosingLineIdx
		}
		closeIdx, sawOpenParen := scanEnumLine(lineWithoutCommentSuffix, allowTrailingCloseValue)
		if sawOpenParen {
			sawInnerOpenParen = true
		}
		if closeIdx >= 0 {
			line = lineWithoutCommentSuffix[:closeIdx]
			store = false
		}

		filteredLines = append(filteredLines, line)
	}

	if !foundEnum {
		return "", errors.New("missing ENUM(...) comment; add // ENUM(value1, value2) above the type declaration")
	}
	if store {
		switch {
		case sawInnerOpenParen && sawCommentWithCloseParen:
			return "", errors.New(`unclosed ENUM(...) comment (missing closing ')'); close the declaration with ')', quote literal '(' values (e.g., Open="("), or quote values containing "//" (e.g., a="http://x")`)
		case sawInnerOpenParen:
			return "", errors.New(`unclosed ENUM(...) comment (missing closing ')'); close the declaration with ')' or quote literal '(' values (e.g., Open="(")`)
		case sawCommentWithCloseParen:
			return "", errors.New(`unclosed ENUM(...) comment (missing closing ')'); close the declaration with ')' or quote values containing "//" (e.g., a="http://x")`)
		default:
			return "", errors.New("unclosed ENUM(...) comment (missing closing ')'); close the declaration with ')' (e.g., // ENUM(value1, value2))")
		}
	}

	// Go over all the lines in this comment block
	for _, line := range filteredLines {
		_, trimmed := parseLinePart(line)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}

	joined := fmt.Sprintf("ENUM(%s)", strings.Join(parts, `,`))
	return joined, nil
}

func parseLinePart(line string) (paramLevel int, trimmed string) {
	trimmed = line
	comment := ""
	if before, after, ok := cutEnumComment(line); ok {
		trimmed = before
		comment = "//" + url.QueryEscape(strings.TrimSpace(after))
	}
	trimmed = trimAllTheThings(trimmed)
	trimmed += comment
	opens := strings.Count(line, `(`)
	closes := strings.Count(line, `)`)
	if opens > 0 {
		paramLevel += opens
	}
	if closes > 0 {
		paramLevel -= closes
	}
	return
}

// breakCommentIntoLines takes the comment and since single line comments are already broken into lines
// we break multiline comments into separate lines for processing.
func breakCommentIntoLines(comment *ast.Comment) []string {
	lines := []string{}
	text := comment.Text
	if after, ok := strings.CutPrefix(text, `/*`); ok {
		// deal with multi line comment
		multiline := strings.TrimSuffix(after, `*/`)
		lines = append(lines, strings.Split(multiline, "\n")...)
	} else {
		lines = append(lines, strings.TrimPrefix(text, `//`))
	}
	return lines
}

// trimAllTheThings takes off all the cruft of a line that we don't need.
// These lines should be pre-filtered so that we don't have to worry about
// the `ENUM(` prefix and the `)` suffix... those should already be removed.
func trimAllTheThings(thing string) string {
	preTrimmed := strings.TrimSuffix(strings.TrimSpace(thing), `,`)
	return strings.TrimSpace(preTrimmed)
}

// inspect will walk the ast and fill a map of names and their struct information
// for use in the generation template.
func (g *Generator) inspect(f ast.Node) map[string]*ast.TypeSpec {
	enums := make(map[string]*ast.TypeSpec)
	// Inspect the AST and find all structs.
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GenDecl:
			copyGenDeclCommentsToSpecs(x)
		case *ast.Ident:
			if x.Obj != nil {
				// fmt.Printf("Node: %#v\n", x.Obj)
				// Make sure it's a Type Identifier
				if x.Obj.Kind == ast.Typ {
					// Make sure it's a spec (Type Identifiers can be throughout the code)
					if ts, ok := x.Obj.Decl.(*ast.TypeSpec); ok {
						// fmt.Printf("Type: %+v\n", ts)
						isEnum := isTypeSpecEnum(ts)
						// Only store documented enums
						if isEnum {
							// fmt.Printf("EnumType: %T\n", ts.Type)
							enums[x.Name] = ts
						}
					}
				}
			}
		}
		// Return true to continue through the tree
		return true
	})

	return enums
}

// copyDocsToSpecs will take the GenDecl level documents and copy them
// to the children Type and Value specs.  I think this is actually working
// around a bug in the AST, but it works for now.
func copyGenDeclCommentsToSpecs(x *ast.GenDecl) {
	// Copy the doc spec to the type or value spec
	// cause they missed this... whoops
	if x.Doc != nil {
		for _, spec := range x.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				if s.Doc == nil {
					s.Doc = x.Doc
				}
			case *ast.ValueSpec:
				if s.Doc == nil {
					s.Doc = x.Doc
				}
			}
		}
	}
}

// isTypeSpecEnum checks the comments on the type spec to determine if there is an enum
// declaration for the type.
func isTypeSpecEnum(ts *ast.TypeSpec) bool {
	isEnum := false
	if ts.Doc != nil {
		for _, comment := range ts.Doc.List {
			if strings.Contains(comment.Text, `ENUM(`) {
				isEnum = true
			}
		}
	}

	return isEnum
}
