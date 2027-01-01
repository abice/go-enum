package generator

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"math/big"
	"strings"
	"text/template"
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

// canResolveByRemovingCaseFlags reports whether every built-in enum in prepared
// has unique Go constant identifiers (not colliding with same-file declarations,
// other enums, or rendered package-level declarations), unique serialized names
// under (forceLower, forceUpper) (and folded names when case-insensitive lookup
// remains active), unique underlying values, and no *_test.go test-function name
// collisions, so removing the active case flag(s) will actually resolve a name
// collision on retry.
func (g *Generator) canResolveByRemovingCaseFlags(f *ast.File, prepared []preparedEnum, forceLower, forceUpper, clearCaseInsensitive, isTestOutput bool) bool {
	fileDecls := collectFileDeclNames(f)
	seenIdent := make(map[string]struct{})
	candidate := make([]preparedEnum, len(prepared))
	for i, item := range prepared {
		enum := item.enum
		data := maps.Clone(item.data)
		if data == nil {
			data = g.enumTemplateData(item.name, enum)
		}
		data["forcelower"] = forceLower
		data["forceupper"] = forceUpper
		if clearCaseInsensitive {
			data["lowercase"] = false
			data["nocase"] = false
		}
		candidate[i] = preparedEnum{name: item.name, enum: enum, data: data}
		if !g.usesBuiltinTemplate(enum.Type) {
			continue
		}
		seenName := make(map[string]struct{}, len(enum.Values))
		var seenFolded map[string]struct{}
		generateParse, _ := data["generateParse"].(bool)
		checkCaseInsensitive := !clearCaseInsensitive && g.LowercaseLookup && (generateParse || enum.Type == "string")
		if checkCaseInsensitive {
			seenFolded = make(map[string]struct{}, len(enum.Values))
		}
		for _, ev := range enum.Values {
			if ev.Name == skipHolder {
				continue
			}
			if ev.PrefixedName != skipHolder {
				if _, dup := fileDecls[ev.PrefixedName]; dup {
					return false
				}
				if _, dup := seenIdent[ev.PrefixedName]; dup {
					return false
				}
				seenIdent[ev.PrefixedName] = struct{}{}
			}
			name := emittedEnumName(enum.Type, ev, forceLower, forceUpper)
			if _, dup := seenName[name]; dup {
				return false
			}
			seenName[name] = struct{}{}
			if checkCaseInsensitive {
				folded := strings.ToLower(name)
				if _, dup := seenFolded[folded]; dup {
					return false
				}
				seenFolded[folded] = struct{}{}
			}
		}
		if g.validateUniqueValues(enum) != nil {
			return false
		}
	}
	cg := *g
	cg.ForceLower = forceLower
	cg.ForceUpper = forceUpper
	if clearCaseInsensitive {
		cg.LowercaseLookup = false
		cg.CaseInsensitive = false
	}
	if forceLower != g.ForceLower || forceUpper != g.ForceUpper {
		tClone, err := g.t.Clone()
		if err != nil {
			return false
		}
		tClone.Funcs(template.FuncMap{
			"mapify": func(e Enum) (string, error) {
				return mapifyForEnum(e, forceLower, forceUpper)
			},
			"unmapify": func(e Enum, lowercase bool) (string, error) {
				return unmapifyForEnum(e, lowercase, forceLower, forceUpper)
			},
			"namify": func(e Enum) (string, error) {
				return namifyForEnum(e, forceLower, forceUpper)
			},
		})
		cg.t = tClone
	}
	decls, ok := cg.renderCandidateDecls(packageName(f), candidate)
	if !ok {
		return false
	}
	return cg.candidateRenderedDeclsAreClean(fileDecls, candidate, decls, isTestOutput)
}

func (g *Generator) validateEnum(f *ast.File, prepared []preparedEnum, enum *Enum, generateParse, isTestOutput bool) error {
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
			if enum.Type != "string" && (g.ForceLower || g.ForceUpper) && g.canResolveByRemovingCaseFlags(f, prepared, false, false, checkCaseInsensitive, isTestOutput) {
				switch {
				case g.ForceLower && g.ForceUpper:
					if checkCaseInsensitive {
						if g.CaseInsensitive {
							hint = "; ensure values remain unique under --forcelower/--forceupper, or remove --forcelower, --forceupper, and --nocase (and --lower if set)"
						} else {
							hint = "; ensure values remain unique under --forcelower/--forceupper, or remove --forcelower, --forceupper, and --lower"
						}
					} else {
						hint = "; ensure values remain unique under --forcelower/--forceupper, or remove --forcelower and --forceupper"
					}
				case g.ForceLower:
					if checkCaseInsensitive {
						if g.CaseInsensitive {
							hint = "; ensure values remain unique under --forcelower, or remove --forcelower and --nocase (and --lower if set)"
						} else {
							hint = "; ensure values remain unique under --forcelower, or remove --forcelower and --lower"
						}
					} else {
						hint = "; ensure values remain unique under --forcelower or remove --forcelower"
					}
				case g.ForceUpper:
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
				if g.canResolveByRemovingCaseFlags(f, prepared, g.ForceLower, g.ForceUpper, true, isTestOutput) {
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
	enum *Enum
	val  EnumValue
}

func joinRemedies(remedies []string) string {
	switch len(remedies) {
	case 0:
		return ""
	case 1:
		return remedies[0]
	case 2:
		return remedies[0] + " or " + remedies[1]
	default:
		return strings.Join(remedies[:len(remedies)-1], ", ") + ", or " + remedies[len(remedies)-1]
	}
}

func (g *Generator) constantIdentifierWithPrefix(enum *Enum, val EnumValue, prefix string, initialismReplacements map[string]string) string {
	if val.Name == skipHolder {
		return skipHolder
	}
	ident := prefix + val.Name
	ident = g.sanitizeValue(ident)
	if !g.LeaveSnakeCase {
		ident = snakeToCamelCase(ident)
	}
	return applyInitialisms(ident, initialismReplacements)
}

func (g *Generator) baseConstantIdentifier(enum *Enum, val EnumValue) string {
	return g.constantIdentifierWithPrefix(enum, val, enum.Prefix, nil)
}

func packageName(f *ast.File) string {
	if f != nil && f.Name != nil && f.Name.Name != "" {
		return f.Name.Name
	}
	return "p"
}

func (g *Generator) renderCandidateDecls(pkg string, prepared []preparedEnum) (*renderedDecls, bool) {
	var vBuff bytes.Buffer
	err := g.t.ExecuteTemplate(&vBuff, "header", map[string]any{
		"package":   pkg,
		"version":   g.Version,
		"revision":  g.Revision,
		"buildDate": g.BuildDate,
		"builtBy":   g.BuiltBy,
		"buildTags": g.BuildTags,
		"jsonpkg":   g.JSONPkg,
	})
	if err != nil {
		return nil, false
	}
	headerEnd := vBuff.Len()

	itemRanges := make([]renderedRange, len(prepared))
	for i, item := range prepared {
		start := vBuff.Len()
		if err := g.t.ExecuteTemplate(&vBuff, enumTemplateName(item.enum.Type), item.data); err != nil {
			return nil, false
		}
		for _, userTemplateName := range g.userTemplateNames {
			if err := g.t.ExecuteTemplate(&vBuff, userTemplateName, item.data); err != nil {
				return nil, false
			}
		}
		itemRanges[i] = renderedRange{start: start, end: vBuff.Len()}
	}

	return g.parseRenderedDecls(prepared, vBuff.Bytes(), headerEnd, itemRanges)
}

func (g *Generator) candidateRenderedDeclsAreClean(fileDecls map[string]string, prepared []preparedEnum, decls *renderedDecls, isTestOutput bool) bool {
	for i, item := range prepared {
		enum := item.enum
		if !g.usesBuiltinTemplate(enum.Type) {
			continue
		}
		for _, val := range enum.Values {
			if val.Name == skipHolder || val.PrefixedName == skipHolder {
				continue
			}
			if _, dup := decls.headerDecls[val.PrefixedName]; dup {
				return false
			}
			if _, dup := decls.generatedHelpers[val.PrefixedName]; dup {
				return false
			}
		}
		if !g.NoIter {
			for _, ident := range []string{enum.Name + "Iter", "_" + enum.Name + "IterValues"} {
				if decls.emittedHelpersByItem[i][ident] {
					if _, dup := fileDecls[ident]; dup {
						return false
					}
				}
			}
			if isTestOutput {
				iterFunc := enum.Name + "Iter"
				if decls.emittedFuncsByItem[i][iterFunc] && isGoTestFunctionName(iterFunc) {
					return false
				}
			}
		}
		if g.Len {
			lenIdent := enum.Name + "Len"
			if decls.emittedHelpersByItem[i][lenIdent] {
				if _, dup := fileDecls[lenIdent]; dup {
					return false
				}
			}
			if isTestOutput && decls.emittedFuncsByItem[i][lenIdent] && isGoTestFunctionName(lenIdent) {
				return false
			}
		}
	}
	return true
}

func (g *Generator) canResolveWithGeneratorConfig(f *ast.File, prepared []preparedEnum, isTestOutput bool, mutate func(*Generator), clearedIdents ...string) bool {
	cg := *g
	mutate(&cg)
	candidate := make([]preparedEnum, len(prepared))
	for i, item := range prepared {
		candidate[i] = preparedEnum{
			name: item.name,
			enum: item.enum,
			data: cg.enumTemplateData(item.name, item.enum),
		}
	}
	decls, ok := cg.renderCandidateDecls(packageName(f), candidate)
	if !ok {
		return false
	}
	for _, ident := range clearedIdents {
		if _, exists := decls.headerDecls[ident]; exists {
			return false
		}
		if _, exists := decls.generatedHelpers[ident]; exists {
			return false
		}
	}
	return cg.candidateRenderedDeclsAreClean(collectFileDeclNames(f), candidate, decls, isTestOutput)
}

func (g *Generator) canResolveByRemovingNoPrefix(f *ast.File, prepared []preparedEnum, initialismReplacements map[string]string, isTestOutput bool) bool {
	fileDecls := collectFileDeclNames(f)
	seen := make(map[string]struct{})
	candidate := make([]preparedEnum, len(prepared))
	for i, item := range prepared {
		isBuiltin := g.usesBuiltinTemplate(item.enum.Type)
		enumCopy := *item.enum
		restoredPrefix := g.Prefix + enumCopy.Name
		enumCopy.Prefix = restoredPrefix
		valuesCopy := make([]EnumValue, len(enumCopy.Values))
		for j, val := range enumCopy.Values {
			if val.Name != skipHolder && val.PrefixedName != skipHolder {
				ident := g.constantIdentifierWithPrefix(&enumCopy, val, restoredPrefix, initialismReplacements)
				val.PrefixedName = ident
				if isBuiltin && ident != skipHolder {
					if _, dup := fileDecls[ident]; dup {
						return false
					}
					if _, dup := seen[ident]; dup {
						return false
					}
					seen[ident] = struct{}{}
				}
			}
			valuesCopy[j] = val
		}
		enumCopy.Values = valuesCopy
		dataCopy := maps.Clone(item.data)
		if dataCopy == nil {
			dataCopy = g.enumTemplateData(item.name, &enumCopy)
		} else {
			dataCopy["enum"] = &enumCopy
		}
		candidate[i] = preparedEnum{name: item.name, enum: &enumCopy, data: dataCopy}
	}
	decls, ok := g.renderCandidateDecls(packageName(f), candidate)
	if !ok {
		return false
	}
	return g.candidateRenderedDeclsAreClean(fileDecls, candidate, decls, isTestOutput)
}

func (g *Generator) canResolveByRemovingInitialisms(f *ast.File, prepared []preparedEnum, isTestOutput bool) bool {
	fileDecls := collectFileDeclNames(f)
	seen := make(map[string]struct{})
	changed := false
	candidate := make([]preparedEnum, len(prepared))
	for i, item := range prepared {
		isBuiltin := g.usesBuiltinTemplate(item.enum.Type)
		enumCopy := *item.enum
		valuesCopy := make([]EnumValue, len(enumCopy.Values))
		for j, val := range enumCopy.Values {
			if val.Name != skipHolder && val.PrefixedName != skipHolder {
				base := g.baseConstantIdentifier(&enumCopy, val)
				if isBuiltin && base != val.PrefixedName {
					changed = true
				}
				val.PrefixedName = base
				if isBuiltin && base != skipHolder {
					if _, dup := fileDecls[base]; dup {
						return false
					}
					if _, dup := seen[base]; dup {
						return false
					}
					seen[base] = struct{}{}
				}
			}
			valuesCopy[j] = val
		}
		enumCopy.Values = valuesCopy
		dataCopy := maps.Clone(item.data)
		if dataCopy == nil {
			dataCopy = g.enumTemplateData(item.name, &enumCopy)
		} else {
			dataCopy["enum"] = &enumCopy
		}
		candidate[i] = preparedEnum{name: item.name, enum: &enumCopy, data: dataCopy}
	}
	if !changed {
		return false
	}
	decls, ok := g.renderCandidateDecls(packageName(f), candidate)
	if !ok {
		return false
	}
	return g.candidateRenderedDeclsAreClean(fileDecls, candidate, decls, isTestOutput)
}

func hasDuplicateConstantIdent(enum *Enum, ident string) bool {
	count := 0
	for _, ev := range enum.Values {
		if ev.Name == skipHolder || ev.PrefixedName == skipHolder {
			continue
		}
		if ev.PrefixedName == ident {
			count++
			if count > 1 {
				return true
			}
		}
	}
	return false
}

func (g *Generator) sqlNullRemedy() (string, func(*Generator)) {
	switch {
	case g.SQLNullInt && g.SQLNullStr:
		return "omit --sqlnullint and --sqlnullstr", func(cg *Generator) {
			cg.SQLNullInt = false
			cg.SQLNullStr = false
		}
	case g.SQLNullInt:
		return "omit --sqlnullint", func(cg *Generator) {
			cg.SQLNullInt = false
		}
	case g.SQLNullStr:
		return "omit --sqlnullstr", func(cg *Generator) {
			cg.SQLNullStr = false
		}
	default:
		return "", nil
	}
}

func (g *Generator) helperFlagRemedy(ident string, helperEnum *Enum) (string, func(*Generator)) {
	if helperEnum == nil || !g.usesBuiltinTemplate(helperEnum.Type) {
		return "", nil
	}
	emitsStringerChildren := helperEnum.Type == "string" || g.usesBuiltinTemplateName("stringer")
	switch ident {
	case helperEnum.Name + "Iter", "_" + helperEnum.Name + "IterValues":
		if !g.NoIter && emitsStringerChildren && g.usesBuiltinTemplateName("_go_enum_iter") {
			return "pass --noiter", func(cg *Generator) { cg.NoIter = true }
		}
	case helperEnum.Name + "Len":
		if g.Len && emitsStringerChildren && g.usesBuiltinTemplateName("_go_enum_len") {
			return "omit --len", func(cg *Generator) { cg.Len = false }
		}
	case helperEnum.Name + "Names", "_" + helperEnum.Name + "Names":
		if g.Names && emitsStringerChildren && g.usesBuiltinTemplateName("_go_enum_names") {
			return "omit --names", func(cg *Generator) { cg.Names = false }
		}
	case helperEnum.Name + "Values":
		if g.Values && emitsStringerChildren && g.usesBuiltinTemplateName("_go_enum_values") {
			return "omit --values", func(cg *Generator) { cg.Values = false }
		}
	case "MustParse" + helperEnum.Name:
		if g.MustParse && g.usesBuiltinTemplateName("_go_enum_mustparse") {
			return "omit --mustparse", func(cg *Generator) { cg.MustParse = false }
		}
	case "Parse" + helperEnum.Name:
		if !g.NoParse && !g.MustParse {
			return "pass --noparse", func(cg *Generator) { cg.NoParse = true }
		}
	case "Null" + helperEnum.Name:
		if g.usesBuiltinTemplateName("_go_enum_nullStruct") {
			return g.sqlNullRemedy()
		}
	case "NewNull" + helperEnum.Name:
		if g.usesBuiltinTemplateName("_go_enum_newNull") {
			return g.sqlNullRemedy()
		}
	case "Null" + helperEnum.Name + "Str", "NewNull" + helperEnum.Name + "Str":
		if g.SQLNullInt && g.SQLNullStr && g.usesBuiltinTemplateName("_go_enum_nullStr") {
			return "omit --sqlnullstr", func(cg *Generator) { cg.SQLNullStr = false }
		}
	}
	return "", nil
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
func (g *Generator) validateConstantIdentifiers(f *ast.File, prepared []preparedEnum, initialismReplacements map[string]string, isTestOutput bool) error {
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
				remedies := []string{"rename the enum value or conflicting " + kind}
				if !hasDuplicateConstantIdent(enum, val.PrefixedName) {
					remedies = append(remedies, "adjust --prefix/--noprefix")
				}
				if g.baseConstantIdentifier(enum, val) != val.PrefixedName && g.canResolveByRemovingInitialisms(f, prepared, isTestOutput) {
					remedies = append(remedies, "remove the conflicting --initialism")
				}
				return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with existing %s %q; %s",
					errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, kind, val.PrefixedName, joinRemedies(remedies))
			}
			if prev, dup := seen[val.PrefixedName]; dup {
				if prev.enum.Name == enum.Name {
					remedies := []string{"rename one value in ENUM(...)"}
					if g.baseConstantIdentifier(enum, prev.val) != g.baseConstantIdentifier(enum, val) && g.canResolveByRemovingInitialisms(f, prepared, isTestOutput) {
						remedies = append(remedies, "remove the conflicting --initialism")
					}
					return fmt.Errorf("%w: enum %q produces duplicate constant identifier %q for values %q and %q; %s",
						errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, prev.val.RawName, val.RawName, joinRemedies(remedies))
				}
				var remedies []string
				if g.NoPrefix {
					remedies = []string{"rename one value"}
					if g.canResolveByRemovingNoPrefix(f, prepared, initialismReplacements, isTestOutput) {
						remedies = append(remedies, "remove --noprefix")
					}
				} else {
					remedies = []string{"rename one value or enum type"}
				}
				if g.baseConstantIdentifier(prev.enum, prev.val) != g.baseConstantIdentifier(enum, val) && g.canResolveByRemovingInitialisms(f, prepared, isTestOutput) {
					remedies = append(remedies, "remove the conflicting --initialism")
				}
				return fmt.Errorf("%w: enums %q and %q both produce constant identifier %q (values %q and %q); %s",
					errDuplicateEnumIdentifier, prev.enum.Name, enum.Name, val.PrefixedName, prev.val.RawName, val.RawName, joinRemedies(remedies))
			}
			seen[val.PrefixedName] = identifierOrigin{
				enum: enum,
				val:  val,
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

// renderedDecls holds package-level declarations extracted from a rendered Go file.
type renderedDecls struct {
	headerDecls          map[string]string
	generatedHelpers     map[string]*Enum
	emittedHelpersByItem []map[string]bool
	emittedFuncsByItem   []map[string]bool
}

func (g *Generator) parseRenderedDecls(prepared []preparedEnum, rendered []byte, headerEnd int, itemRanges []renderedRange) (*renderedDecls, bool) {
	fset := token.NewFileSet()
	fullFile, err := parser.ParseFile(fset, "generated.go", rendered, 0)
	if err != nil {
		return nil, false
	}
	tokFile := fset.File(fullFile.Package)
	if tokFile == nil {
		return nil, false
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
	generatedHelpers := make(map[string]*Enum)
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
			var owner *Enum
			if itemIdx >= 0 {
				owner = prepared[itemIdx].enum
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

	return &renderedDecls{
		headerDecls:          headerDecls,
		generatedHelpers:     generatedHelpers,
		emittedHelpersByItem: emittedHelpersByItem,
		emittedFuncsByItem:   emittedFuncsByItem,
	}, true
}

// validateRenderedHelperCollisions rejects:
//  1. non-skipped constants of built-in enums that collide with package-level
//     declarations actually emitted in the complete rendered output file,
//  2. emitted iterator/length declarations that collide with top-level
//     declarations (including explicit import aliases) in the same input file, and
//  3. emitted iterator/length functions in *_test.go output files whose names
//     match Go's Test/Benchmark/Fuzz/Example discovery rules.
func (g *Generator) validateRenderedHelperCollisions(f *ast.File, prepared []preparedEnum, rendered []byte, headerEnd int, itemRanges []renderedRange, isTestOutput bool) error {
	decls, ok := g.parseRenderedDecls(prepared, rendered, headerEnd, itemRanges)
	if !ok {
		// Let imports.Process report syntax errors from invalid rendered output.
		return nil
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
			if kind, dup := decls.headerDecls[val.PrefixedName]; dup {
				remedies := []string{"rename the enum value"}
				if !hasDuplicateConstantIdent(enum, val.PrefixedName) {
					remedies = append(remedies, "adjust --prefix/--noprefix")
				}
				remedies = append(remedies, "rename the conflicting header declaration")
				if g.baseConstantIdentifier(enum, val) != val.PrefixedName && g.canResolveByRemovingInitialisms(f, prepared, isTestOutput) {
					remedies = append(remedies, "remove the conflicting --initialism")
				}
				return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with generated header %s %q; %s",
					errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, kind, val.PrefixedName, joinRemedies(remedies))
			}
			if helperEnum, dup := decls.generatedHelpers[val.PrefixedName]; dup {
				remedies := []string{"rename the enum value"}
				if !hasDuplicateConstantIdent(enum, val.PrefixedName) {
					remedies = append(remedies, "adjust --prefix/--noprefix")
					if flagRemedy, mutate := g.helperFlagRemedy(val.PrefixedName, helperEnum); flagRemedy != "" && g.canResolveWithGeneratorConfig(f, prepared, isTestOutput, mutate) {
						remedies = append(remedies, flagRemedy)
					}
					if g.baseConstantIdentifier(enum, val) != val.PrefixedName && g.canResolveByRemovingInitialisms(f, prepared, isTestOutput) {
						remedies = append(remedies, "remove the conflicting --initialism")
					}
				}
				if helperEnum != nil {
					return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with generated helper %q for enum %q; %s",
						errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, val.PrefixedName, helperEnum.Name, joinRemedies(remedies))
				}
				return fmt.Errorf("%w: enum %q constant identifier %q (value %q) collides with generated helper %q; %s",
					errDuplicateEnumIdentifier, enum.Name, val.PrefixedName, val.RawName, val.PrefixedName, joinRemedies(remedies))
			}
		}
	}

	if !g.NoIter || g.Len {
		fileDecls := collectFileDeclNames(f)
		for i, item := range prepared {
			if !g.usesBuiltinTemplate(item.enum.Type) {
				continue
			}
			emitsStringerChildren := item.enum.Type == "string" || g.usesBuiltinTemplateName("stringer")
			if !g.NoIter {
				for _, ident := range []string{item.enum.Name + "Iter", "_" + item.enum.Name + "IterValues"} {
					if !decls.emittedHelpersByItem[i][ident] {
						continue
					}
					if kind, dup := fileDecls[ident]; dup {
						hint := fmt.Sprintf("; rename the conflicting %s", kind)
						if emitsStringerChildren && g.usesBuiltinTemplateName("_go_enum_iter") &&
							g.canResolveWithGeneratorConfig(f, prepared, isTestOutput, func(cg *Generator) { cg.NoIter = true }, ident) {
							hint += " or pass --noiter"
						}
						return fmt.Errorf("%w: enum %q generated iterator identifier %q collides with existing %s %q%s",
							errDuplicateEnumIdentifier, item.enum.Name, ident, kind, ident, hint)
					}
				}
			}
			if g.Len {
				lenIdent := item.enum.Name + "Len"
				if decls.emittedHelpersByItem[i][lenIdent] {
					if kind, dup := fileDecls[lenIdent]; dup {
						hint := fmt.Sprintf("; rename the conflicting %s", kind)
						if emitsStringerChildren && g.usesBuiltinTemplateName("_go_enum_len") &&
							g.canResolveWithGeneratorConfig(f, prepared, isTestOutput, func(cg *Generator) { cg.Len = false }, lenIdent) {
							hint += " or omit --len"
						}
						return fmt.Errorf("%w: enum %q generated length identifier %q collides with existing %s %q%s",
							errDuplicateEnumIdentifier, item.enum.Name, lenIdent, kind, lenIdent, hint)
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
			emitsStringerChildren := item.enum.Type == "string" || g.usesBuiltinTemplateName("stringer")
			if !g.NoIter {
				iterFunc := item.enum.Name + "Iter"
				if decls.emittedFuncsByItem[i][iterFunc] && isGoTestFunctionName(iterFunc) {
					hint := "; rename the enum type"
					if emitsStringerChildren && g.usesBuiltinTemplateName("_go_enum_iter") {
						if g.canResolveWithGeneratorConfig(f, prepared, isTestOutput, func(cg *Generator) { cg.NoIter = true }, iterFunc) {
							hint = "; rename the enum type or pass --noiter"
						} else if g.Len && g.usesBuiltinTemplateName("_go_enum_len") &&
							g.canResolveWithGeneratorConfig(f, prepared, isTestOutput, func(cg *Generator) {
								cg.NoIter = true
								cg.Len = false
							}, iterFunc, item.enum.Name+"Len") {
							hint = "; rename the enum type, or pass --noiter and omit --len"
						}
					}
					return fmt.Errorf("%w: enum %q generated iterator function %q in a *_test.go file matches Go's test function naming rules%s",
						errTestFunctionNameCollision, item.enum.Name, iterFunc, hint)
				}
			}
			if g.Len {
				lenFunc := item.enum.Name + "Len"
				if decls.emittedFuncsByItem[i][lenFunc] && isGoTestFunctionName(lenFunc) {
					hint := "; rename the enum type"
					if emitsStringerChildren && g.usesBuiltinTemplateName("_go_enum_len") &&
						g.canResolveWithGeneratorConfig(f, prepared, isTestOutput, func(cg *Generator) { cg.Len = false }, lenFunc) {
						hint = "; rename the enum type or omit --len"
					}
					return fmt.Errorf("%w: enum %q generated length function %q in a *_test.go file matches Go's test function naming rules%s",
						errTestFunctionNameCollision, item.enum.Name, lenFunc, hint)
				}
			}
		}
	}
	return nil
}
