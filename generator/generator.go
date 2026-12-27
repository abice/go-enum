package generator

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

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
				return nil, fmt.Errorf("invalid formatted alias entry %q, must be in the format \"key:value\"", kvp)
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
					return nil, fmt.Errorf("invalid initialism %q: must be all uppercase ASCII letters", initialism)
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
	return g.Generate(f)
}

type preparedEnum struct {
	name string
	enum *Enum
	data map[string]any
}

// Generate does the heavy lifting for the code generation starting from the parsed AST file.
func (g *Generator) Generate(f *ast.File) ([]byte, error) {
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
			// Overflowing implicit values cannot be skipped like the other parse
			// errors: the enum would silently go missing from the output.
			if errors.Is(pErr, errEnumValueOverflow) {
				return nil, pErr
			}
			continue
		}

		// Determine parse method generation logic. --sqlint only adds SQL methods to
		// string enums, so it applies to SQL and parse generation only there.
		sqlMode := g.sqlModeFor(enum)
		parseNeeded := g.MustParse || g.Marshal || sqlMode.enabled || g.Flag
		generateParse := !g.NoParse || parseNeeded
		parseIsPublic := !g.NoParse
		parseName := "Parse"
		if !parseIsPublic && generateParse {
			parseName = "parse"
		}

		if err := g.validateEnum(enum, generateParse); err != nil {
			return nil, err
		}

		// Determine if error variable is needed
		generateError := generateParse

		data := map[string]any{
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
			"anySQLEnabled": sqlMode.enabled,
			"sqlnullint":    g.SQLNullInt,
			"sqlnullstr":    g.SQLNullStr,
			"mustparse":     g.MustParse,
			"forcelower":    g.ForceLower,
			"forceupper":    g.ForceUpper,
			"noparse":       g.NoParse,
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

		prepared = append(prepared, preparedEnum{
			name: name,
			enum: enum,
			data: data,
		})
	}

	if len(prepared) < 1 {
		// Don't save anything if we didn't actually generate any successful enums.
		return nil, nil
	}

	if len(initialismReplacements) > 0 {
		if err := g.validateConstantIdentifiers(f, prepared); err != nil {
			return nil, err
		}
	}

	var itemRanges []renderedRange
	if len(initialismReplacements) > 0 {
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
		if len(initialismReplacements) > 0 {
			itemRanges[i] = renderedRange{start: start, end: vBuff.Len()}
		}
	}

	if len(initialismReplacements) > 0 {
		if err := g.validateRenderedHelperCollisions(prepared, vBuff.Bytes(), headerEnd, itemRanges); err != nil {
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
	enum.Type = fmt.Sprintf("%s", ts.Type)
	if !g.NoPrefix {
		enum.Prefix = ts.Name.Name
	}
	if g.Prefix != "" {
		enum.Prefix = g.Prefix + enum.Prefix
	}

	commentPreEnumDecl, _, _ := strings.Cut(ts.Doc.Text(), `ENUM(`)
	enum.Comment = strings.TrimSpace(commentPreEnumDecl)

	entries, err := extractEnumEntries(ts.Doc.List)
	if err != nil {
		fmt.Printf("ENUM Parse error for %s: %s\n", enum.Name, err)
		return nil, err
	}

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
	for _, entry := range entries {
		rawName := entry.rawName
		valueStr := rawName
		comment := entry.comment

		// hasValue is set when the enumerator sets data itself. Otherwise
		// it takes the value that follows the previous enumerator.
		hasValue := false
		if entry.hasEquals {
			if !entry.hasValue {
				fmt.Printf("Ignoring enum with '=' but no value after: %s\n", rawName)
			} else if enum.Type == "string" {
				if entry.isQuoted {
					valueStr = entry.value
				} else if parsed, err := strconv.ParseInt(entry.value, 0, 64); err == nil {
					data = parsed
					hasValue = true
					valueStr = rawName
				} else {
					valueStr = entry.value
				}
			} else if entry.isQuoted {
				err := fmt.Errorf("failed parsing the data part of enum value '%s=%q': quoted values are only supported for string enums", rawName, entry.value)
				fmt.Println(err)
				return nil, err
			} else if unsigned {
				newData, err := strconv.ParseUint(entry.value, 0, 64)
				if err != nil {
					err = fmt.Errorf("failed parsing the data part of enum value '%s=%s': %w", rawName, entry.value, err)
					fmt.Println(err)
					return nil, err
				}
				data = newData
				hasValue = true
				valueStr = entry.value
			} else {
				newData, err := strconv.ParseInt(entry.value, 0, 64)
				if err != nil {
					err = fmt.Errorf("failed parsing the data part of enum value '%s=%s': %w", rawName, entry.value, err)
					fmt.Println(err)
					return nil, err
				}
				data = newData
				hasValue = true
				valueStr = entry.value
			}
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
	return fmt.Errorf("%w: enum %s: enumerator %s has no explicit %s and cannot follow %d, the largest value of %s",
		errEnumValueOverflow, enum.Name, name, kind, largest, largestType)
}

// enumTemplateName returns the name of the template that renders enums of the
// given type.
func enumTemplateName(enumType string) string {
	if enumType == "string" {
		return "enum_string"
	}
	return "enum"
}

// usesBuiltinTemplate reports whether enumType is still rendered by the
// built-in template rather than one redefined by a user template file.
func (g *Generator) usesBuiltinTemplate(enumType string) bool {
	templateName := enumTemplateName(enumType)
	builtin, ok := g.builtinTemplates[templateName]
	return ok && g.knownTemplates[templateName] == builtin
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

type parsedEnumEntry struct {
	rawName   string
	hasEquals bool
	hasValue  bool
	value     string
	isQuoted  bool
	comment   string
}

type enumScanResult struct {
	entry      parsedEnumEntry
	next       int
	closed     bool
	comment    string
	hasComment bool
}

func skipEnumSpaces(s string, i int) int {
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !unicode.IsSpace(r) {
			break
		}
		i += size
	}
	return i
}

// extractEnumEntries locates the first ENUM(...) declaration in comments and
// scans its entries line by line with multiline parenthesis tracking and
// quote-aware string values.
func extractEnumEntries(comments []*ast.Comment) ([]parsedEnumEntry, error) {
	const enumPrefix = "ENUM("
	var (
		lines      []string
		entries    []parsedEnumEntry
		inEnum     bool
		parenDepth int
	)

	for _, comment := range comments {
		lines = append(lines, breakCommentIntoLines(comment)...)
	}

	for _, line := range lines {
		if !inEnum {
			start := strings.Index(line, enumPrefix)
			if start < 0 {
				continue
			}
			inEnum = true
			parenDepth = 1
			line = line[start+len(enumPrefix):]
		}

		lineEntries, closed, err := parseEnumLine(line, &parenDepth)
		if err != nil {
			return nil, err
		}
		entries = append(entries, lineEntries...)
		if closed {
			break
		}
	}

	if !inEnum {
		return nil, errors.New("no ENUM declaration found")
	}
	if parenDepth > 0 {
		return nil, errors.New("dangling '(' in ENUM declaration")
	}

	return entries, nil
}

func parseEnumLine(line string, parenDepth *int) ([]parsedEnumEntry, bool, error) {
	var (
		entries     []parsedEnumEntry
		lineComment string
		hasComment  bool
		closed      bool
	)

	for i := 0; i < len(line); {
		i = skipEnumSpaces(line, i)
		if i >= len(line) {
			break
		}
		if strings.HasPrefix(line[i:], parseCommentPrefix) {
			lineComment = strings.TrimSpace(line[i+len(parseCommentPrefix):])
			hasComment = true
			break
		}
		if line[i] == ',' {
			i++
			continue
		}
		if line[i] == ')' {
			*parenDepth--
			if *parenDepth == 0 {
				closed = true
				break
			}
			i++
			continue
		}

		res, err := scanEnumEntry(line, i, parenDepth)
		if err != nil {
			return nil, false, err
		}
		i = res.next
		if res.entry.rawName != "" || res.entry.hasEquals {
			entries = append(entries, res.entry)
		}
		if res.closed {
			closed = true
			break
		}
		if res.hasComment {
			lineComment = res.comment
			hasComment = true
			break
		}
	}

	if hasComment && len(entries) > 0 {
		entries[len(entries)-1].comment = lineComment
	}
	return entries, closed, nil
}

func scanEnumEntry(line string, start int, parenDepth *int) (enumScanResult, error) {
	for i := start; i < len(line); {
		if strings.HasPrefix(line[i:], parseCommentPrefix) {
			return enumScanResult{
				entry:      parsedEnumEntry{rawName: strings.TrimSpace(line[start:i])},
				next:       len(line),
				comment:    strings.TrimSpace(line[i+len(parseCommentPrefix):]),
				hasComment: true,
			}, nil
		}
		switch line[i] {
		case ',':
			return enumScanResult{
				entry: parsedEnumEntry{rawName: strings.TrimSpace(line[start:i])},
				next:  i + 1,
			}, nil
		case '=':
			entry := parsedEnumEntry{
				rawName:   strings.TrimSpace(line[start:i]),
				hasEquals: true,
			}
			if entry.rawName == "" {
				return enumScanResult{}, errors.New("missing enum name before '='")
			}
			return scanEnumValue(line, i+1, entry, parenDepth)
		case '(':
			*parenDepth++
			i++
		case ')':
			*parenDepth--
			if *parenDepth == 0 {
				return enumScanResult{
					entry:  parsedEnumEntry{rawName: strings.TrimSpace(line[start:i])},
					next:   i + 1,
					closed: true,
				}, nil
			}
			i++
		default:
			i++
		}
	}
	return enumScanResult{
		entry: parsedEnumEntry{rawName: strings.TrimSpace(line[start:])},
		next:  len(line),
	}, nil
}

func scanEnumValue(line string, start int, entry parsedEnumEntry, parenDepth *int) (enumScanResult, error) {
	i := skipEnumSpaces(line, start)
	if i >= len(line) {
		return enumScanResult{entry: entry, next: i}, nil
	}
	if strings.HasPrefix(line[i:], parseCommentPrefix) {
		return enumScanResult{
			entry:      entry,
			next:       len(line),
			comment:    strings.TrimSpace(line[i+len(parseCommentPrefix):]),
			hasComment: true,
		}, nil
	}
	if line[i] == ',' {
		return enumScanResult{entry: entry, next: i + 1}, nil
	}
	if line[i] == ')' && *parenDepth == 1 {
		*parenDepth = 0
		return enumScanResult{entry: entry, next: i + 1, closed: true}, nil
	}
	if line[i] == '"' || line[i] == '\'' {
		return scanQuotedEnumValue(line, i, entry, parenDepth)
	}

	valStart := i
	for i < len(line) {
		if strings.HasPrefix(line[i:], parseCommentPrefix) {
			entry.value = strings.TrimSpace(line[valStart:i])
			entry.hasValue = entry.value != ""
			return enumScanResult{
				entry:      entry,
				next:       len(line),
				comment:    strings.TrimSpace(line[i+len(parseCommentPrefix):]),
				hasComment: true,
			}, nil
		}
		switch line[i] {
		case ',':
			entry.value = strings.TrimSpace(line[valStart:i])
			entry.hasValue = entry.value != ""
			return enumScanResult{entry: entry, next: i + 1}, nil
		case '(':
			*parenDepth++
			i++
		case ')':
			*parenDepth--
			if *parenDepth == 0 {
				entry.value = strings.TrimSpace(line[valStart:i])
				entry.hasValue = entry.value != ""
				return enumScanResult{entry: entry, next: i + 1, closed: true}, nil
			}
			i++
		default:
			i++
		}
	}

	entry.value = strings.TrimSpace(line[valStart:])
	entry.hasValue = entry.value != ""
	return enumScanResult{entry: entry, next: len(line)}, nil
}

type valueTerminator uint8

const (
	valueTermEOL valueTerminator = iota
	valueTermComma
	valueTermComment
	valueTermCloseParen
)

func finishQuotedValue(line string, valStart, closeIdx, after int, entry parsedEnumEntry, parenDepth *int) (enumScanResult, bool) {
	entry.hasValue = true
	entry.isQuoted = true
	entry.value = line[valStart:closeIdx]

	if after >= len(line) {
		return enumScanResult{entry: entry, next: after}, true
	}
	if strings.HasPrefix(line[after:], parseCommentPrefix) {
		return enumScanResult{
			entry:      entry,
			next:       len(line),
			comment:    strings.TrimSpace(line[after+len(parseCommentPrefix):]),
			hasComment: true,
		}, true
	}
	if line[after] == ',' {
		return enumScanResult{entry: entry, next: after + 1}, true
	}
	if line[after] == ')' && *parenDepth == 1 {
		*parenDepth = 0
		return enumScanResult{entry: entry, next: after + 1, closed: true}, true
	}
	return enumScanResult{}, false
}

func findOuterValueTerminator(line string, start, parenDepth int) (int, valueTerminator) {
	depth := parenDepth
	for i := start; i < len(line); i++ {
		if strings.HasPrefix(line[i:], parseCommentPrefix) {
			return i, valueTermComment
		}
		switch line[i] {
		case ',':
			return i, valueTermComma
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i, valueTermCloseParen
			}
		}
	}
	return len(line), valueTermEOL
}

func scanQuotedEnumValue(line string, start int, entry parsedEnumEntry, parenDepth *int) (enumScanResult, error) {
	quote := line[start]
	valStart := start + 1
	closeOffset := strings.IndexByte(line[valStart:], quote)
	if closeOffset < 0 {
		return enumScanResult{}, fmt.Errorf("unterminated quoted enum value for %q", entry.rawName)
	}

	after := skipEnumSpaces(line, valStart+closeOffset+1)
	if res, ok := finishQuotedValue(line, valStart, valStart+closeOffset, after, entry, parenDepth); ok {
		return res, nil
	}

	termIdx, termKind := findOuterValueTerminator(line, valStart+closeOffset+1, *parenDepth)
	seg := strings.TrimRightFunc(line[valStart:termIdx], unicode.IsSpace)
	if len(seg) > 0 && seg[len(seg)-1] == quote {
		entry.hasValue = true
		entry.isQuoted = true
		entry.value = seg[:len(seg)-1]
		switch termKind {
		case valueTermEOL:
			return enumScanResult{entry: entry, next: termIdx}, nil
		case valueTermComment:
			return enumScanResult{
				entry:      entry,
				next:       len(line),
				comment:    strings.TrimSpace(line[termIdx+len(parseCommentPrefix):]),
				hasComment: true,
			}, nil
		case valueTermComma:
			return enumScanResult{entry: entry, next: termIdx + 1}, nil
		case valueTermCloseParen:
			*parenDepth = 0
			return enumScanResult{entry: entry, next: termIdx + 1, closed: true}, nil
		}
	}

	return enumScanResult{}, fmt.Errorf("unexpected trailing characters after quoted enum value for %q", entry.rawName)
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
