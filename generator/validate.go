package generator

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"strings"
)

// errDuplicateEnumValue marks the validation errors raised when two or more
// non-skipped enumerators share the same value.
var errDuplicateEnumValue = errors.New("duplicate enum value")

func emittedEnumName(enumType string, val EnumValue, forceLower, forceUpper bool) string {
	if enumType == "string" {
		return val.ValueStr
	}
	return enumValueName(val, forceLower, forceUpper)
}

func (g *Generator) validateEnum(enum *Enum, generateParse bool) error {
	if !g.usesBuiltinTemplate(enum.Type) {
		// A user template redefined the built-in template for this enum type.
		// It decides which lookups, if any, it emits, so the uniqueness
		// requirements of the built-in lookups cannot be enforced on it.
		return nil
	}

	seenExact := make(map[string]string, len(enum.Values))
	var seenFolded map[string]string
	checkCaseInsensitive := g.LowercaseLookup && (generateParse || enum.Type == "string")
	if checkCaseInsensitive {
		seenFolded = make(map[string]string, len(enum.Values))
	}

	for _, val := range enum.Values {
		if val.Name == skipHolder {
			continue
		}
		emitted := emittedEnumName(enum.Type, val, g.ForceLower, g.ForceUpper)
		if prev, dup := seenExact[emitted]; dup {
			return fmt.Errorf("enum %q has duplicate serialized name %q for values %s and %s", enum.Name, emitted, prev, val.PrefixedName)
		}
		seenExact[emitted] = val.PrefixedName

		if checkCaseInsensitive {
			folded := strings.ToLower(emitted)
			if prev, dup := seenFolded[folded]; dup {
				return fmt.Errorf("enum %q has colliding case-insensitive name %q for values %s and %s", enum.Name, folded, prev, val.PrefixedName)
			}
			seenFolded[folded] = val.PrefixedName
		}
	}

	return g.validateUniqueValues(enum)
}

// validateUniqueValues rejects enums in which two or more non-skipped
// enumerators share the same value. The lookup maps of the built-in templates
// are keyed by that value, so duplicates would produce map literals with
// duplicate constant keys, which the Go compiler rejects.
func (g *Generator) validateUniqueValues(enum *Enum) error {
	if enum.Type == "string" {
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
			return fmt.Errorf("%w: enum %s: enumerators %s and %s share %s %v",
				errDuplicateEnumValue, enum.Name, prev, ev.PrefixedName, kind, k)
		}
		seen[k] = ev.PrefixedName
	}
	return nil
}

// errDuplicateEnumIdentifier marks validation errors raised when two or more
// non-skipped enumerators produce the same constant identifier.
var errDuplicateEnumIdentifier = errors.New("duplicate enum identifier")

type identifierOrigin struct {
	enumName string
	rawName  string
}

// collectFileDeclNames gathers top-level type, const, var, and non-method function
// names declared in f so constant identifiers can be checked for collisions.
func collectFileDeclNames(f *ast.File) map[string]string {
	decls := make(map[string]string)
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name != nil && s.Name.Name != skipHolder {
						decls[s.Name.Name] = "type declaration"
					}
				case *ast.ValueSpec:
					kind := "var declaration"
					if d.Tok == token.CONST {
						kind = "const declaration"
					}
					for _, ident := range s.Names {
						if ident != nil && ident.Name != skipHolder {
							decls[ident.Name] = kind
						}
					}
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name != nil && d.Name.Name != skipHolder {
				decls[d.Name.Name] = "func declaration"
			}
		}
	}
	return decls
}

// renderedRange tracks the byte span of a single prepared enum's rendered output
// within the combined generation buffer.
type renderedRange struct {
	start int
	end   int
}

// validateConstantIdentifiers rejects input files in which non-skipped enum
// constants rendered by built-in templates collide with top-level declarations
// in the same input file or with each other.
func (g *Generator) validateConstantIdentifiers(f *ast.File, prepared []preparedEnum) error {
	fileDecls := collectFileDeclNames(f)
	seen := make(map[string]identifierOrigin)
	for _, item := range prepared {
		enum := item.enum
		if !g.usesBuiltinTemplate(enum.Type) {
			continue
		}
		for _, val := range enum.Values {
			if val.Name == skipHolder || val.PrefixedName == skipHolder {
				continue
			}
			if kind, dup := fileDecls[val.PrefixedName]; dup {
				return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with existing %s %q",
					errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, kind, val.PrefixedName)
			}
			if prev, dup := seen[val.PrefixedName]; dup {
				if prev.enumName == enum.Name {
					return fmt.Errorf("%w: enum %q produces duplicate constant identifier %q for values %q and %q",
						errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, prev.rawName, val.RawName)
				}
				return fmt.Errorf("%w: enums %q and %q both produce constant identifier %q (values %q and %q)",
					errDuplicateEnumIdentifier, prev.enumName, enum.Name, val.PrefixedName, prev.rawName, val.RawName)
			}
			seen[val.PrefixedName] = identifierOrigin{
				enumName: enum.Name,
				rawName:  val.RawName,
			}
		}
	}
	return nil
}

// collectRenderedHelperDecls returns top-level type, const, var, and non-method
// function identifiers declared in f after consuming each matching built-in enum
// constant name from ownConsts once.
func collectRenderedHelperDecls(f *ast.File, ownConsts map[string]bool) []string {
	var helpers []string
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name != nil && s.Name.Name != skipHolder {
						helpers = append(helpers, s.Name.Name)
					}
				case *ast.ValueSpec:
					for _, ident := range s.Names {
						if ident == nil || ident.Name == skipHolder {
							continue
						}
						if d.Tok == token.CONST && ownConsts[ident.Name] {
							delete(ownConsts, ident.Name)
							continue
						}
						helpers = append(helpers, ident.Name)
					}
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name != nil && d.Name.Name != skipHolder {
				helpers = append(helpers, d.Name.Name)
			}
		}
	}
	return helpers
}

// parseRenderedSnippet wraps a rendered enum fragment in a package clause using
// a fresh buffer so the caller's rendered slice is never mutated.
func parseRenderedSnippet(pkg string, body []byte) (*ast.File, error) {
	prefix := "package " + pkg + "\n"
	src := make([]byte, len(prefix)+len(body))
	copy(src, prefix)
	copy(src[len(prefix):], body)
	return parser.ParseFile(token.NewFileSet(), "enum.go", src, 0)
}

// validateRenderedHelperCollisions rejects non-skipped constants of built-in
// enums that collide with package-level declarations actually emitted by the
// rendered header or enum templates.
func (g *Generator) validateRenderedHelperCollisions(pkg string, prepared []preparedEnum, rendered []byte, headerEnd int, itemRanges []renderedRange) error {
	headerFile, headerErr := parser.ParseFile(token.NewFileSet(), "header.go", rendered[:headerEnd], 0)
	itemFiles := make([]*ast.File, len(prepared))
	allParsed := headerErr == nil
	if allParsed {
		for i, r := range itemRanges {
			itemFile, err := parseRenderedSnippet(pkg, rendered[r.start:r.end])
			if err != nil {
				allParsed = false
				break
			}
			itemFiles[i] = itemFile
		}
	}

	if allParsed {
		headerDecls := collectFileDeclNames(headerFile)
		generatedHelpers := make(map[string]string)
		for i, item := range prepared {
			var ownConsts map[string]bool
			if g.usesBuiltinTemplate(item.enum.Type) {
				ownConsts = make(map[string]bool, len(item.enum.Values))
				for _, val := range item.enum.Values {
					if val.Name == skipHolder || val.PrefixedName == skipHolder {
						continue
					}
					ownConsts[val.PrefixedName] = true
				}
			}
			for _, helper := range collectRenderedHelperDecls(itemFiles[i], ownConsts) {
				if _, exists := generatedHelpers[helper]; !exists {
					generatedHelpers[helper] = item.enum.Name
				}
			}
		}

		for _, item := range prepared {
			enum := item.enum
			if !g.usesBuiltinTemplate(enum.Type) {
				continue
			}
			for _, val := range enum.Values {
				if val.Name == skipHolder || val.PrefixedName == skipHolder {
					continue
				}
				if kind, dup := headerDecls[val.PrefixedName]; dup {
					return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with generated header %s %q",
						errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, kind, val.PrefixedName)
				}
				if helperEnum, dup := generatedHelpers[val.PrefixedName]; dup {
					return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with generated helper %q for enum %q",
						errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, val.PrefixedName, helperEnum)
				}
			}
		}
		return nil
	}

	if fullFile, err := parser.ParseFile(token.NewFileSet(), "generated.go", rendered, 0); err == nil {
		allOwnConsts := make(map[string]bool)
		for _, item := range prepared {
			if !g.usesBuiltinTemplate(item.enum.Type) {
				continue
			}
			for _, val := range item.enum.Values {
				if val.Name == skipHolder || val.PrefixedName == skipHolder {
					continue
				}
				allOwnConsts[val.PrefixedName] = true
			}
		}

		generatedHelpers := make(map[string]bool)
		for _, helper := range collectRenderedHelperDecls(fullFile, allOwnConsts) {
			generatedHelpers[helper] = true
		}

		for _, item := range prepared {
			enum := item.enum
			if !g.usesBuiltinTemplate(enum.Type) {
				continue
			}
			for _, val := range enum.Values {
				if val.Name == skipHolder || val.PrefixedName == skipHolder {
					continue
				}
				if generatedHelpers[val.PrefixedName] {
					return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with generated helper %q",
						errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, val.PrefixedName)
				}
			}
		}
	}
	// Let imports.Process report syntax errors from invalid rendered output.
	return nil
}
