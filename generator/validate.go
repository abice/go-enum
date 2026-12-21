package generator

import (
	"fmt"
	"strings"
)

func emittedEnumName(enumType string, val EnumValue, forceLower, forceUpper bool) string {
	if enumType == "string" {
		return val.ValueStr
	}
	name := val.RawName
	if name == "" {
		name = val.Name
	}
	if forceLower {
		name = strings.ToLower(name)
	}
	if forceUpper {
		name = strings.ToUpper(name)
	}
	return name
}

func (g *Generator) validateEnum(enum *Enum, generateParse bool) error {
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

	return nil
}
