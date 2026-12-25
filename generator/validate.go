package generator

import (
	"errors"
	"fmt"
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

// validateUniqueIdentifiers rejects files in which two or more non-skipped
// enumerators across enums rendered by built-in templates produce the same
// constant identifier.
func (g *Generator) validateUniqueIdentifiers(enums []*Enum) error {
	seen := make(map[string]identifierOrigin)
	for _, enum := range enums {
		if !g.usesBuiltinTemplate(enum.Type) {
			continue
		}
		for _, val := range enum.Values {
			if val.Name == skipHolder {
				continue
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
