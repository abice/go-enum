package generator

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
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
			hint := "; make each enum value unique in ENUM(...)"
			if enum.Type != "string" && prev != val.PrefixedName {
				if g.ForceLower {
					if checkCaseInsensitive {
						if g.CaseInsensitive {
							hint = "; ensure values remain unique under --forcelower, or remove --forcelower and --nocase (and --lower if set)"
						} else {
							hint = "; ensure values remain unique under --forcelower, or remove --forcelower and --lower"
						}
					} else {
						hint = "; ensure values remain unique under --forcelower or remove --forcelower"
					}
				} else if g.ForceUpper {
					if checkCaseInsensitive {
						if g.CaseInsensitive {
							hint = "; ensure values remain unique under --forceupper, or remove --forceupper and --nocase (and --lower if set)"
						} else {
							hint = "; ensure values remain unique under --forceupper, or remove --forceupper and --lower"
						}
					} else {
						hint = "; ensure values remain unique under --forceupper or remove --forceupper"
					}
				}
			}
			return fmt.Errorf("enum %q has duplicate serialized name %q for values %s and %s%s", enum.Name, emitted, prev, val.PrefixedName, hint)
		}
		seenExact[emitted] = val.PrefixedName

		if checkCaseInsensitive {
			folded := strings.ToLower(emitted)
			if prev, dup := seenFolded[folded]; dup {
				hint := "; rename one value in ENUM(...)"
				if prev != val.PrefixedName {
					if g.CaseInsensitive {
						hint = "; rename one value in ENUM(...) or remove --nocase (and --lower if set)"
					} else {
						hint = "; rename one value in ENUM(...) or remove --lower"
					}
				}
				return fmt.Errorf("enum %q has colliding case-insensitive name %q for values %s and %s%s", enum.Name, folded, prev, val.PrefixedName, hint)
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
			return fmt.Errorf("%w: enum %s: enumerators %s and %s share %s %v; assign distinct values in ENUM(...)",
				errDuplicateEnumValue, enum.Name, prev, ev.PrefixedName, kind, k)
		}
		seen[k] = ev.PrefixedName
	}
	return nil
}

// errDuplicateEnumIdentifier marks validation errors raised when two or more
// non-skipped enumerators produce the same constant identifier.
var errDuplicateEnumIdentifier = errors.New("duplicate enum identifier")

// errTestFunctionNameCollision marks validation errors raised when a generated
// helper in a *_test.go file matches Go's Test/Benchmark/Fuzz/Example naming rules.
var errTestFunctionNameCollision = errors.New("test function name collision")

type identifierOrigin struct {
	enumName string
	rawName  string
}

// collectFileDeclNames gathers top-level type, const, var, non-method function,
// and explicit import alias names declared in f so constant and generated helper
// identifiers can be checked for collisions.
func collectFileDeclNames(f *ast.File) map[string]string {
	decls := make(map[string]string)
	if f == nil {
		return decls
	}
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

// isGoTestFunctionName reports whether name matches Go's test, benchmark,
// fuzz, or example function discovery rules in a *_test.go file.
func isGoTestFunctionName(name string) bool {
	if strings.HasPrefix(name, "Example") {
		return true
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz"} {
		if suffix, ok := strings.CutPrefix(name, prefix); ok {
			if suffix == "" {
				return true
			}
			r, _ := utf8.DecodeRuneInString(suffix)
			if !unicode.IsLower(r) {
				return true
			}
		}
	}
	return false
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

// localScope tracks locally declared identifier names across nested lexical blocks.
type localScope struct {
	parent *localScope
	names  map[string]bool
}

// child returns a new nested scope inheriting bindings from s.
func (s *localScope) child() *localScope {
	return &localScope{parent: s}
}

// has reports whether name is bound in s or any enclosing local scope.
func (s *localScope) has(name string) bool {
	for cur := s; cur != nil; cur = cur.parent {
		if cur.names[name] {
			return true
		}
	}
	return false
}

// bind records ident.Name in s unless ident is nil or the blank identifier.
func (s *localScope) bind(ident *ast.Ident) {
	if ident == nil || ident.Name == skipHolder {
		return
	}
	if s.names == nil {
		s.names = make(map[string]bool)
	}
	s.names[ident.Name] = true
}

// bindFieldList records all non-blank field names declared in fl into s.
func (s *localScope) bindFieldList(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for _, field := range fl.List {
		for _, name := range field.Names {
			s.bind(name)
		}
	}
}

// walkFieldListTypes walks each field's type expression in fl using scope.
func walkFieldListTypes(fl *ast.FieldList, scope *localScope, walk func(ast.Node, *localScope)) {
	if fl == nil {
		return
	}
	for _, field := range fl.List {
		walk(field.Type, scope)
	}
}

// collectUnboundSelectorQualifiers returns the set of identifier names used as
// the qualifier of an exported selector expression (e.g., pkg.Exported) in f
// when that qualifier is not shadowed by an enclosing local binding.
func collectUnboundSelectorQualifiers(f *ast.File) map[string]bool {
	quals := make(map[string]bool)
	var walk func(node ast.Node, scope *localScope)
	walk = func(node ast.Node, scope *localScope) {
		if node == nil {
			return
		}
		ast.Inspect(node, func(n ast.Node) bool {
			if n == nil {
				return false
			}
			switch v := n.(type) {
			case *ast.SelectorExpr:
				if ident, ok := v.X.(*ast.Ident); ok {
					if ast.IsExported(v.Sel.Name) && !scope.has(ident.Name) {
						quals[ident.Name] = true
					}
					return false
				}
				walk(v.X, scope)
				return false
			case *ast.FuncDecl:
				fnScope := scope.child()
				if v.Type != nil && v.Type.TypeParams != nil {
					fnScope.bindFieldList(v.Type.TypeParams)
					walkFieldListTypes(v.Type.TypeParams, fnScope, walk)
				}
				walkFieldListTypes(v.Recv, fnScope, walk)
				if v.Type != nil {
					walkFieldListTypes(v.Type.Params, fnScope, walk)
					walkFieldListTypes(v.Type.Results, fnScope, walk)
					fnScope.bindFieldList(v.Type.Params)
					fnScope.bindFieldList(v.Type.Results)
				}
				fnScope.bindFieldList(v.Recv)
				if v.Body != nil {
					for _, stmt := range v.Body.List {
						walk(stmt, fnScope)
					}
				}
				return false
			case *ast.FuncLit:
				fnScope := scope.child()
				if v.Type != nil {
					walkFieldListTypes(v.Type.Params, fnScope, walk)
					walkFieldListTypes(v.Type.Results, fnScope, walk)
					fnScope.bindFieldList(v.Type.Params)
					fnScope.bindFieldList(v.Type.Results)
				}
				if v.Body != nil {
					for _, stmt := range v.Body.List {
						walk(stmt, fnScope)
					}
				}
				return false
			case *ast.TypeSpec:
				if v.TypeParams != nil {
					tsScope := scope.child()
					tsScope.bindFieldList(v.TypeParams)
					walkFieldListTypes(v.TypeParams, tsScope, walk)
					walk(v.Type, tsScope)
					return false
				}
				return true
			case *ast.BlockStmt:
				blockScope := scope.child()
				for _, stmt := range v.List {
					walk(stmt, blockScope)
				}
				return false
			case *ast.DeclStmt:
				if gd, ok := v.Decl.(*ast.GenDecl); ok {
					for _, spec := range gd.Specs {
						switch s := spec.(type) {
						case *ast.ValueSpec:
							walk(s.Type, scope)
							for _, val := range s.Values {
								walk(val, scope)
							}
							for _, ident := range s.Names {
								scope.bind(ident)
							}
						case *ast.TypeSpec:
							scope.bind(s.Name)
							walk(s, scope)
						}
					}
				}
				return false
			case *ast.AssignStmt:
				for _, rhs := range v.Rhs {
					walk(rhs, scope)
				}
				if v.Tok == token.DEFINE {
					for _, lhs := range v.Lhs {
						if ident, ok := lhs.(*ast.Ident); ok {
							scope.bind(ident)
						}
					}
				} else {
					for _, lhs := range v.Lhs {
						walk(lhs, scope)
					}
				}
				return false
			case *ast.IfStmt:
				ifScope := scope.child()
				walk(v.Init, ifScope)
				walk(v.Cond, ifScope)
				if v.Body != nil {
					walk(v.Body, ifScope)
				}
				walk(v.Else, ifScope)
				return false
			case *ast.ForStmt:
				forScope := scope.child()
				walk(v.Init, forScope)
				walk(v.Cond, forScope)
				walk(v.Post, forScope)
				if v.Body != nil {
					walk(v.Body, forScope)
				}
				return false
			case *ast.RangeStmt:
				rangeScope := scope.child()
				walk(v.X, rangeScope)
				if v.Tok == token.DEFINE {
					if keyIdent, ok := v.Key.(*ast.Ident); ok {
						rangeScope.bind(keyIdent)
					}
					if valIdent, ok := v.Value.(*ast.Ident); ok {
						rangeScope.bind(valIdent)
					}
				} else {
					walk(v.Key, rangeScope)
					walk(v.Value, rangeScope)
				}
				if v.Body != nil {
					walk(v.Body, rangeScope)
				}
				return false
			case *ast.SwitchStmt:
				switchScope := scope.child()
				walk(v.Init, switchScope)
				walk(v.Tag, switchScope)
				if v.Body != nil {
					walk(v.Body, switchScope)
				}
				return false
			case *ast.TypeSwitchStmt:
				switchScope := scope.child()
				walk(v.Init, switchScope)
				var guardIdent *ast.Ident
				if assign, ok := v.Assign.(*ast.AssignStmt); ok {
					for _, rhs := range assign.Rhs {
						walk(rhs, switchScope)
					}
					if len(assign.Lhs) > 0 {
						if ident, ok := assign.Lhs[0].(*ast.Ident); ok {
							guardIdent = ident
						}
					}
				} else {
					walk(v.Assign, switchScope)
				}
				if v.Body != nil {
					for _, stmt := range v.Body.List {
						if cc, ok := stmt.(*ast.CaseClause); ok {
							for _, expr := range cc.List {
								walk(expr, switchScope)
							}
							bodyScope := switchScope.child()
							bodyScope.bind(guardIdent)
							for _, bs := range cc.Body {
								walk(bs, bodyScope)
							}
						}
					}
				}
				return false
			case *ast.CaseClause:
				caseScope := scope.child()
				for _, expr := range v.List {
					walk(expr, caseScope)
				}
				for _, stmt := range v.Body {
					walk(stmt, caseScope)
				}
				return false
			case *ast.CommClause:
				commScope := scope.child()
				walk(v.Comm, commScope)
				for _, stmt := range v.Body {
					walk(stmt, commScope)
				}
				return false
			}
			return true
		})
	}
	walk(f, &localScope{})
	return quals
}

// validateRenderedHelperCollisions rejects:
//  1. non-skipped constants of built-in enums that collide with package-level
//     declarations actually emitted in the complete rendered output file,
//  2. emitted iterator/length declarations that collide with top-level
//     declarations (including explicit import aliases) in the same input file, and
//  3. emitted iterator/length functions in *_test.go output files whose names
//     match Go's Test/Benchmark/Fuzz/Example discovery rules.
func (g *Generator) validateRenderedHelperCollisions(f *ast.File, prepared []preparedEnum, rendered []byte, headerEnd int, itemRanges []renderedRange, isTestOutput bool) error {
	fset := token.NewFileSet()
	if fullFile, err := parser.ParseFile(fset, "generated.go", rendered, 0); err == nil {
		tokFile := fset.File(fullFile.Package)
		if tokFile == nil {
			return nil
		}

		ownConstsByItem := make([]map[string]bool, len(prepared))
		emittedHelpersByItem := make([]map[string]bool, len(prepared))
		emittedFuncsByItem := make([]map[string]bool, len(prepared))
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
		recordDecl := func(ident *ast.Ident, kind string, isConst bool, isFunc bool) {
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
			if itemIdx >= 0 {
				if emittedHelpersByItem[itemIdx] == nil {
					emittedHelpersByItem[itemIdx] = make(map[string]bool)
				}
				emittedHelpersByItem[itemIdx][ident.Name] = true
				if isFunc {
					if emittedFuncsByItem[itemIdx] == nil {
						emittedFuncsByItem[itemIdx] = make(map[string]bool)
					}
					emittedFuncsByItem[itemIdx][ident.Name] = true
				}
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
			usedQuals := collectUnboundSelectorQualifiers(fullFile)
			for _, imp := range fullFile.Imports {
				if imp.Name == nil || imp.Name.Name == skipHolder || imp.Name.Name == "." {
					continue
				}
				if usedQuals[imp.Name.Name] {
					recordDecl(imp.Name, "import declaration", false, false)
				}
			}
		}

		for _, decl := range fullFile.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						recordDecl(s.Name, "type declaration", false, false)
					case *ast.ValueSpec:
						kind := "var declaration"
						isConst := d.Tok == token.CONST
						if isConst {
							kind = "const declaration"
						}
						for _, ident := range s.Names {
							recordDecl(ident, kind, isConst, false)
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil {
					recordDecl(d.Name, "func declaration", false, true)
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

		if !g.NoIter || g.Len {
			fileDecls := collectFileDeclNames(f)
			for i, item := range prepared {
				if !g.usesBuiltinTemplate(item.enum.Type) {
					continue
				}
				if !g.NoIter {
					for _, ident := range []string{item.enum.Name + "Iter", "_" + item.enum.Name + "IterValues"} {
						if !emittedHelpersByItem[i][ident] {
							continue
						}
						if kind, dup := fileDecls[ident]; dup {
							return fmt.Errorf("%w: enum %q generated iterator identifier %q collides with existing %s %q (use --noiter to disable iterator generation)",
								errDuplicateEnumIdentifier, item.enum.Name, ident, kind, ident)
						}
					}
				}
				if g.Len {
					lenIdent := item.enum.Name + "Len"
					if emittedHelpersByItem[i][lenIdent] {
						if kind, dup := fileDecls[lenIdent]; dup {
							return fmt.Errorf("%w: enum %q generated length identifier %q collides with existing %s %q",
								errDuplicateEnumIdentifier, item.enum.Name, lenIdent, kind, lenIdent)
						}
					}
				}
			}
		}

		if isTestOutput {
			for i, item := range prepared {
				if !g.usesBuiltinTemplate(item.enum.Type) {
					continue
				}
				if !g.NoIter {
					iterFunc := item.enum.Name + "Iter"
					if emittedFuncsByItem[i][iterFunc] && isGoTestFunctionName(iterFunc) {
						return fmt.Errorf("%w: enum %q generated iterator function %q in a *_test.go file matches Go's test function naming rules; rename the enum type or pass --noiter",
							errTestFunctionNameCollision, item.enum.Name, iterFunc)
					}
				}
				if g.Len {
					lenFunc := item.enum.Name + "Len"
					if emittedFuncsByItem[i][lenFunc] && isGoTestFunctionName(lenFunc) {
						return fmt.Errorf("%w: enum %q generated length function %q in a *_test.go file matches Go's test function naming rules; rename the enum type or omit --len",
							errTestFunctionNameCollision, item.enum.Name, lenFunc)
					}
				}
			}
		}
	}
	// Let imports.Process report syntax errors from invalid rendered output.
	return nil
}
