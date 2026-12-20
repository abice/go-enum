package generator

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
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
	funcs["mapify"] = Mapify
	funcs["unmapify"] = Unmapify
	funcs["namify"] = Namify
	funcs["offset"] = Offset
	funcs["quote"] = strconv.Quote
	funcs["directVal"] = DirectValue
	funcs["intSpec"] = intSpec

	g.t.Funcs(funcs)

	g.addEmbeddedTemplates()
	g.updateTemplates()

	// Remember the built-in templates before user template files get the
	// chance to redefine them.
	g.builtinTemplates = make(map[string]*template.Template, len(g.knownTemplates))
	for name, tmpl := range g.knownTemplates {
		g.builtinTemplates[name] = tmpl
	}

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

func (g *Generator) anySQLEnabled() bool {
	return g.SQL || g.SQLNullStr || g.SQLInt || g.SQLNullInt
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

// GenerateFromFile is responsible for orchestrating the Code generation.  It results in a byte array
// that can be written to any file desired.  It has already had goimports run on the code before being returned.
func (g *Generator) GenerateFromFile(inputFile string) ([]byte, error) {
	f, err := g.parseFile(inputFile)
	if err != nil {
		return nil, fmt.Errorf("generate: error parsing input file '%s': %s", inputFile, err)
	}
	return g.Generate(f)
}

// Generate does the heavy lifting for the code generation starting from the parsed AST file.
func (g *Generator) Generate(f *ast.File) ([]byte, error) {
	enums := g.inspect(f)
	if len(enums) <= 0 {
		return nil, nil
	}

	pkg := f.Name.Name

	vBuff := bytes.NewBuffer([]byte{})
	err := g.t.ExecuteTemplate(vBuff, "header", map[string]any{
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

	// Make the output more consistent by iterating over sorted keys of map
	var keys []string
	for key := range enums {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var created int
	for _, name := range keys {
		ts := enums[name]

		// Parse the enum doc statement
		enum, pErr := g.parseEnum(ts)
		if pErr != nil {
			// Duplicate values and overflowing implicit values cannot be
			// skipped like the other parse errors: the enum would silently go
			// missing from the output.
			if errors.Is(pErr, errDuplicateEnumValue) || errors.Is(pErr, errEnumValueOverflow) {
				return nil, pErr
			}
			continue
		}

		created++

		// Determine parse method generation logic
		parseNeeded := g.MustParse || g.Marshal || g.anySQLEnabled() || g.Flag
		generateParse := !g.NoParse || parseNeeded
		parseIsPublic := !g.NoParse
		parseName := "Parse"
		if !parseIsPublic && generateParse {
			parseName = "parse"
		}

		// Determine if error variable is needed
		generateError := generateParse || (enum.Type == "string" && g.SQLInt)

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
			"anySQLEnabled": g.anySQLEnabled(),
			"sqlnullint":    g.SQLNullInt,
			"sqlnullstr":    g.SQLNullStr,
			"mustparse":     g.MustParse,
			"forcelower":    g.ForceLower,
			"forceupper":    g.ForceUpper,
			"noparse":       g.NoParse,
			// Computed values for cleaner templates
			"generateParse": generateParse,
			"parseIsPublic": parseIsPublic,
			"parseName":     parseName,
			"generateError": generateError,
		}

		err = g.t.ExecuteTemplate(vBuff, enumTemplateName(enum.Type), data)
		if err != nil {
			return vBuff.Bytes(), fmt.Errorf("failed writing enum data for enum: %q: %w", name, err)
		}

		for _, userTemplateName := range g.userTemplateNames {
			err = g.t.ExecuteTemplate(vBuff, userTemplateName, data)
			if err != nil {
				return vBuff.Bytes(), fmt.Errorf("failed writing enum data for enum: %q, template: %v: %w", name, userTemplateName, err)
			}
		}
	}

	if created < 1 {
		// Don't save anything if we didn't actually generate any successful enums.
		return nil, nil
	}

	formatted, err := imports.Process(pkg, vBuff.Bytes(), nil)
	if err != nil {
		err = fmt.Errorf("generate: error formatting code %s\n\n%s", err, vBuff.String())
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
func (g *Generator) parseEnum(ts *ast.TypeSpec) (*Enum, error) {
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

	enumDecl := getEnumDeclFromComments(ts.Doc.List)
	if enumDecl == "" {
		return nil, errors.New("failed parsing enum")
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
		if before, after, ok := strings.Cut(value, parseCommentPrefix); ok {
			comment = strings.TrimSpace(unescapeComment(after))
			// value without comment
			value = before
		}

		// Make sure to leave out any empty parts
		if value != "" {
			rawName := value
			valueStr := value

			isQuoted := false
			// hasValue is set when the enumerator sets data itself. Otherwise
			// it takes the value that follows the previous enumerator.
			hasValue := false
			if before, after, ok := strings.Cut(value, `=`); ok {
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
						}
					} else if unsigned {
						newData, err := strconv.ParseUint(dataVal, 0, 64)
						if err != nil {
							err = fmt.Errorf("failed parsing the data part of enum value '%s': %w", value, err)
							fmt.Println(err)
							return nil, err
						}
						data = newData
						hasValue = true
					} else {
						newData, err := strconv.ParseInt(dataVal, 0, 64)
						if err != nil {
							err = fmt.Errorf("failed parsing the data part of enum value '%s': %w", value, err)
							fmt.Println(err)
							return nil, err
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

	// fmt.Printf("###\nENUM: %+v\n###\n", enum)

	if err := g.validateUniqueValues(enum); err != nil {
		return nil, err
	}

	return enum, nil
}

// errDuplicateEnumValue marks the parseEnum errors raised when two or more
// non-skipped enumerators share the same value. Generate treats it as fatal
// instead of skipping the enum.
var errDuplicateEnumValue = errors.New("duplicate enum value")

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

// validateUniqueValues rejects enums in which two or more non-skipped
// enumerators share the same value. The lookup maps of the built-in templates
// are keyed by that value, so duplicates would produce map literals with
// duplicate constant keys, which the Go compiler rejects.
func (g *Generator) validateUniqueValues(enum *Enum) error {
	templateName := enumTemplateName(enum.Type)
	if g.knownTemplates[templateName] != g.builtinTemplates[templateName] {
		// A user template redefined the template for this enum type. It
		// decides which lookup maps, if any, it emits, so the requirement of
		// the built-in maps cannot be enforced on it.
		return nil
	}

	if enum.Type == "string" {
		// _<Enum>Value is keyed by the string value of every enumerator and,
		// with lowercase lookups, by its lowercase form as well.
		err := checkDuplicateStringEnumKeys(enum, g.LowercaseLookup)
		if err != nil {
			return err
		}
		if g.SQLInt || g.SQLNullInt {
			// sqlInt<Enum>Map is keyed by the integer mapping of every enumerator.
			return checkDuplicateEnumValues(enum, "SQL integer value", func(ev EnumValue) any { return ev.ValueInt })
		}
		return nil
	}

	// _<Enum>Map is keyed by the numeric value of every enumerator, as a
	// constant of the enum type. Offset is exact, so the emitted constant is
	// the parsed integer, both with and without iota.
	switch enum.Type {
	case "float32", "float64":
		// Float enums parse their values as integers, but the compiler rounds
		// the constants to the float type, so integers that differ can still
		// share a key.
		return checkDuplicateEnumValues(enum, enum.Type+" value", func(ev EnumValue) any { return floatEnumKey(enum.Type, ev) })
	}
	return checkDuplicateEnumValues(enum, "value", func(ev EnumValue) any { return ev.ValueInt })
}

// floatEnumKey returns the key under which the built-in template files the
// enumerator in the lookup map of a float32 or float64 enum. The map is keyed
// by constants of the enum type, so the emitted constant is rounded to that
// type the way the compiler rounds a constant conversion: to the nearest
// representable value, ties to even.
func floatEnumKey(enumType string, ev EnumValue) any {
	v, ok := ev.ValueInt.(int64)
	if !ok {
		// parseEnum stores the values of float enums as int64.
		return ev.ValueInt
	}

	prec := uint(53)
	if enumType == "float32" {
		prec = 24
	}
	rounded := new(big.Float).SetPrec(prec).SetMode(big.ToNearestEven).SetInt64(v)
	if enumType == "float32" {
		key, _ := rounded.Float32()
		return key
	}
	key, _ := rounded.Float64()
	return key
}

// checkDuplicateStringEnumKeys returns an errDuplicateEnumValue error for the
// first pair of non-skipped enumerators that emit the same key into
// _<Enum>Value. UnmapifyStringEnum keys that map by the value of every
// enumerator and, with lowercase lookups, by the lowercase form of that value.
func checkDuplicateStringEnumKeys(enum *Enum, lowercase bool) error {
	type keyOwner struct {
		name    string
		derived bool // the key is the lowercase form of the owner's value
	}

	seen := make(map[string]keyOwner, len(enum.Values))
	for _, ev := range enum.Values {
		if ev.Name == skipHolder {
			// Skipped enumerators are left out of every generated lookup map.
			continue
		}

		// An already lowercase value emits a single key, so it cannot
		// collide with itself.
		keys := []string{ev.ValueStr}
		if lower := strings.ToLower(ev.ValueStr); lowercase && lower != ev.ValueStr {
			keys = append(keys, lower)
		}

		for i, key := range keys {
			cur := keyOwner{name: ev.PrefixedName, derived: i > 0}
			if prev, ok := seen[key]; ok {
				kind := "lowercase lookup key"
				if !prev.derived && !cur.derived {
					kind = "value"
				}
				return duplicateEnumValueError(enum, prev.name, cur.name, kind, key)
			}
			seen[key] = cur
		}
	}
	return nil
}

// checkDuplicateEnumValues returns an errDuplicateEnumValue error for the
// first pair of non-skipped enumerators whose key is identical.
func checkDuplicateEnumValues(enum *Enum, kind string, key func(EnumValue) any) error {
	seen := make(map[any]string, len(enum.Values))
	for _, ev := range enum.Values {
		if ev.Name == skipHolder {
			// Skipped enumerators are left out of every generated lookup map.
			continue
		}

		k := key(ev)
		if prev, ok := seen[k]; ok {
			return duplicateEnumValueError(enum, prev, ev.PrefixedName, kind, k)
		}
		seen[k] = ev.PrefixedName
	}
	return nil
}

func duplicateEnumValueError(enum *Enum, prev, cur, kind string, key any) error {
	return fmt.Errorf("%w: enum %s: enumerators %s and %s share %s %s",
		errDuplicateEnumValue, enum.Name, prev, cur, kind, formatEnumValue(key))
}

func formatEnumValue(v any) string {
	if s, ok := v.(string); ok {
		return strconv.Quote(s)
	}
	return fmt.Sprint(v)
}

func identifyQuoted(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) {
		return `"`
	}
	if strings.HasPrefix(s, `'`) && strings.HasSuffix(s, `'`) {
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
		// an uint64 would make it look like it is.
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

// getEnumDeclFromComments parses the array of comment strings and creates a single Enum Declaration statement
// that is easier to deal with for the remainder of parsing.  It turns multi line declarations and makes a single
// string declaration.
func getEnumDeclFromComments(comments []*ast.Comment) string {
	const EnumPrefix = "ENUM("
	var (
		parts          []string
		lines          []string
		store          bool
		enumParamLevel int
		filteredLines  []string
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
		if !store {
			// We must have had the start value in here
			store = true
			enumParamLevel = 1
			start := strings.Index(line, EnumPrefix)
			line = line[start+len(EnumPrefix):]
		}
		// we need to ignore anything after the value comment
		lineWithoutCommentSuffix, _, _ := strings.Cut(line, parseCommentPrefix)
		lineParamLevel := strings.Count(lineWithoutCommentSuffix, "(")
		lineParamLevel = lineParamLevel - strings.Count(lineWithoutCommentSuffix, ")")

		if enumParamLevel+lineParamLevel < 1 {
			// We've ended, either with more than we need, or with just enough.  Now we need to find the end.
			for lineIdx, ch := range lineWithoutCommentSuffix {
				if ch == '(' {
					enumParamLevel = enumParamLevel + 1
					continue
				}
				if ch == ')' {
					enumParamLevel = enumParamLevel - 1
					if enumParamLevel == 0 {
						// We've found the end of the ENUM() definition,
						// Cut off the suffix and break out of the loop
						line = lineWithoutCommentSuffix[:lineIdx]
						store = false
						break
					}
				}
			}
		}

		filteredLines = append(filteredLines, line)
	}

	if enumParamLevel > 0 {
		fmt.Println("ENUM Parse error, there is a dangling '(' in your comment.")
		return ""
	}

	// Go over all the lines in this comment block
	for _, line := range filteredLines {
		_, trimmed := parseLinePart(line)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}

	joined := fmt.Sprintf("ENUM(%s)", strings.Join(parts, `,`))
	return joined
}

func parseLinePart(line string) (paramLevel int, trimmed string) {
	trimmed = line
	comment := ""
	if before, after, ok := strings.Cut(line, parseCommentPrefix); ok {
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
