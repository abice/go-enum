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

// collectFileDeclNames gathers top-level type, const, var, non-method function,
// and explicit import alias names declared in f so constant identifiers can be
// checked for collisions.
func collectFileDeclNames(f *ast.File) map[string]string {
	decls := make(map[string]string)
	for _, imp := range f.Imports {
		if imp.Name != nil && imp.Name.Name != skipHolder && imp.Name.Name != "." {
			decls[imp.Name.Name] = "import declaration"
		}
	}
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

// findRenderedItemIndex returns the index of the prepared enum whose rendered
// byte range contains offset, or -1 if offset falls outside all item ranges.
func findRenderedItemIndex(offset int, itemRanges []renderedRange) int {
	for i, r := range itemRanges {
		if offset >= r.start && offset < r.end {
			return i
		}
	}
	return -1
}

// collectSelectorQualifiers returns the set of identifier names used as the
// qualifier of an exported selector expression (e.g., pkg.Exported) in f.
func collectSelectorQualifiers(f *ast.File) map[string]bool {
	quals := make(map[string]bool)
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if ident, ok := sel.X.(*ast.Ident); ok && ast.IsExported(sel.Sel.Name) {
				quals[ident.Name] = true
			}
		}
		return true
	})
	return quals
}

// validateRenderedHelperCollisions rejects non-skipped constants of built-in
// enums that collide with package-level declarations actually emitted in the
// complete rendered output file.
func (g *Generator) validateRenderedHelperCollisions(prepared []preparedEnum, rendered []byte, headerEnd int, itemRanges []renderedRange) error {
	fset := token.NewFileSet()
	if fullFile, err := parser.ParseFile(fset, "generated.go", rendered, 0); err == nil {
		tokFile := fset.File(fullFile.Package)
		if tokFile == nil {
			return nil
		}

		ownConstsByItem := make([]map[string]bool, len(prepared))
		for i, item := range prepared {
			if !g.usesBuiltinTemplate(item.enum.Type) {
				continue
			}
			ownConsts := make(map[string]bool, len(item.enum.Values))
			for _, val := range item.enum.Values {
				if val.Name == skipHolder || val.PrefixedName == skipHolder {
					continue
				}
				ownConsts[val.PrefixedName] = true
			}
			ownConstsByItem[i] = ownConsts
		}

		headerDecls := make(map[string]string)
		generatedHelpers := make(map[string]string)
		recordDecl := func(ident *ast.Ident, kind string, isConst bool) {
			if ident == nil || ident.Name == skipHolder {
				return
			}
			offset := tokFile.Offset(ident.Pos())
			if offset < headerEnd {
				if _, exists := headerDecls[ident.Name]; !exists {
					headerDecls[ident.Name] = kind
				}
				return
			}
			itemIdx := findRenderedItemIndex(offset, itemRanges)
			if isConst && itemIdx >= 0 && ownConstsByItem[itemIdx][ident.Name] {
				delete(ownConstsByItem[itemIdx], ident.Name)
				return
			}
			if _, exists := generatedHelpers[ident.Name]; !exists {
				owner := ""
				if itemIdx >= 0 {
					owner = prepared[itemIdx].enum.Name
				}
				generatedHelpers[ident.Name] = owner
			}
		}

		hasNamedImport := false
		for _, imp := range fullFile.Imports {
			if imp.Name != nil && imp.Name.Name != skipHolder && imp.Name.Name != "." {
				hasNamedImport = true
				break
			}
		}
		if hasNamedImport {
			usedQuals := collectSelectorQualifiers(fullFile)
			for _, imp := range fullFile.Imports {
				if imp.Name == nil || imp.Name.Name == skipHolder || imp.Name.Name == "." {
					continue
				}
				if usedQuals[imp.Name.Name] {
					recordDecl(imp.Name, "import declaration", false)
				}
			}
		}

		for _, decl := range fullFile.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						recordDecl(s.Name, "type declaration", false)
					case *ast.ValueSpec:
						kind := "var declaration"
						isConst := d.Tok == token.CONST
						if isConst {
							kind = "const declaration"
						}
						for _, ident := range s.Names {
							recordDecl(ident, kind, isConst)
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil {
					recordDecl(d.Name, "func declaration", false)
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
					if helperEnum != "" {
						return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with generated helper %q for enum %q",
							errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, val.PrefixedName, helperEnum)
					}
					return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with generated helper %q",
						errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, val.PrefixedName)
				}
			}
		}
	}
	// Let imports.Process report syntax errors from invalid rendered output.
	return nil
}
