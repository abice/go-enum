package generator

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// Stringify returns a string that is all of the enum value names concatenated without a separator
func Stringify(e Enum, forceLower, forceUpper bool) (ret string, err error) {
	for _, val := range e.Values {
		if val.Name != skipHolder {
			next := val.RawName
			if forceLower {
				next = strings.ToLower(next)
			}
			if forceUpper {
				next = strings.ToUpper(next)
			}
			ret = ret + next
		}
	}
	return
}

// Mapify returns a map that is all of the indexes for a string value lookup
func Mapify(e Enum) (ret string, err error) {
	strName := fmt.Sprintf(`_%sName`, e.Name)
	ret = fmt.Sprintf("map[%s]string{\n", e.Name)
	index := 0
	for _, val := range e.Values {
		if val.Name != skipHolder {
			nextIndex := index + len(val.Name)
			ret = fmt.Sprintf("%s%s: %s[%d:%d],\n", ret, val.PrefixedName, strName, index, nextIndex)
			index = nextIndex
		}
	}
	ret = ret + `}`
	return
}

// Unmapify returns a map that is all of the indexes for a string value lookup
func Unmapify(e Enum, lowercase bool) (ret string, err error) {
	if e.Type == "string" {
		return UnmapifyStringEnum(e, lowercase)
	}
	strName := fmt.Sprintf(`_%sName`, e.Name)
	ret = fmt.Sprintf("map[string]%s{\n", e.Name)
	index := 0
	for _, val := range e.Values {
		if val.Name != skipHolder {
			nextIndex := index + len(val.Name)
			ret = fmt.Sprintf("%s%s[%d:%d]: %s,\n", ret, strName, index, nextIndex, val.PrefixedName)
			if lowercase {
				ret = fmt.Sprintf("%sstrings.ToLower(%s[%d:%d]): %s,\n", ret, strName, index, nextIndex, val.PrefixedName)
			}
			index = nextIndex
		}
	}
	ret = ret + `}`
	return
}

// Unmapify returns a map that is all of the indexes for a string value lookup
func UnmapifyStringEnum(e Enum, lowercase bool) (ret string, err error) {
	var builder strings.Builder
	_, err = builder.WriteString("map[string]" + e.Name + "{\n")
	if err != nil {
		return
	}
	for _, val := range e.Values {
		if val.Name != skipHolder {
			_, err = builder.WriteString(fmt.Sprintf("%q:%s,\n", val.ValueStr, val.PrefixedName))
			if err != nil {
				return
			}
			if lowercase && strings.ToLower(val.ValueStr) != val.ValueStr {
				_, err = builder.WriteString(fmt.Sprintf("%q:%s,\n", strings.ToLower(val.ValueStr), val.PrefixedName))
				if err != nil {
					return
				}
			}
		}
	}
	builder.WriteByte('}')
	ret = builder.String()
	return
}

// Namify returns a slice that is all of the possible names for an enum in a slice
func Namify(e Enum) (ret string, err error) {
	if e.Type == "string" {
		return namifyStringEnum(e)
	}
	strName := fmt.Sprintf(`_%sName`, e.Name)
	ret = "[]string{\n"
	index := 0
	for _, val := range e.Values {
		if val.Name != skipHolder {
			nextIndex := index + len(val.Name)
			ret = fmt.Sprintf("%s%s[%d:%d],\n", ret, strName, index, nextIndex)
			index = nextIndex
		}
	}
	ret = ret + "}"
	return
}

// Namify returns a slice that is all of the possible names for an enum in a slice
func namifyStringEnum(e Enum) (ret string, err error) {
	ret = "[]string{\n"
	for _, val := range e.Values {
		if val.Name != skipHolder {
			ret = fmt.Sprintf("%sstring(%s),\n", ret, val.PrefixedName)
		}
	}
	ret = ret + "}"
	return
}

// Offset returns what has to be added to iota so that the enumerator at index
// gets its parsed value: that value minus index.
//
// The subtraction is exact. When the result does not fit in the type of the
// parsed value, the true decimal number is returned instead of one that
// wrapped around. The Go compiler evaluates constant expressions with
// arbitrary precision, so `iota + <offset>` still yields the parsed value,
// and only that result has to fit the enum type.
func Offset(index int, enumType string, val EnumValue) (strResult string) {
	i := big.NewInt(int64(index))
	switch v := val.ValueInt.(type) {
	case uint64:
		// Unsigned
		return new(big.Int).Sub(new(big.Int).SetUint64(v), i).String()
	case int64:
		// Signed
		return new(big.Int).Sub(new(big.Int).SetInt64(v), i).String()
	default:
		panic(fmt.Sprintf("offset: enum value of type %s has unsupported value type %T", enumType, val.ValueInt))
	}
}

// DirectValue returns the exact value of the enum, not adjusted for iota at all.
func DirectValue(enumType string, val EnumValue) (strResult string) {
	if enumType == "string" {
		return strconv.Quote(val.ValueStr)
	}
	if strings.HasPrefix(enumType, "u") {
		// Unsigned
		return strconv.FormatUint(val.ValueInt.(uint64), 10)
	} else {
		// Signed
		return strconv.FormatInt(val.ValueInt.(int64), 10)
	}
}

type intTypeSpec struct {
	Known          bool
	Unsigned       bool
	FullWidth      bool
	MayExceedInt64 bool
	Bits           string
	FloatExp       string
	MinConst       string
	MaxConst       string
	ParseFunc      string
	ScanHelper     string
}

var knownIntSpecs = map[string]intTypeSpec{
	"int":     {Known: true, Bits: "strconv.IntSize", FloatExp: "strconv.IntSize-1", MinConst: "math.MinInt", MaxConst: "math.MaxInt", ParseFunc: "ParseInt", ScanHelper: "scanSigned"},
	"int8":    {Known: true, Bits: "8", FloatExp: "7", MinConst: "math.MinInt8", MaxConst: "math.MaxInt8", ParseFunc: "ParseInt", ScanHelper: "scanSigned"},
	"int16":   {Known: true, Bits: "16", FloatExp: "15", MinConst: "math.MinInt16", MaxConst: "math.MaxInt16", ParseFunc: "ParseInt", ScanHelper: "scanSigned"},
	"int32":   {Known: true, Bits: "32", FloatExp: "31", MinConst: "math.MinInt32", MaxConst: "math.MaxInt32", ParseFunc: "ParseInt", ScanHelper: "scanSigned"},
	"rune":    {Known: true, Bits: "32", FloatExp: "31", MinConst: "math.MinInt32", MaxConst: "math.MaxInt32", ParseFunc: "ParseInt", ScanHelper: "scanSigned"},
	"int64":   {Known: true, FullWidth: true, Bits: "64", FloatExp: "63", MinConst: "math.MinInt64", MaxConst: "math.MaxInt64", ParseFunc: "ParseInt", ScanHelper: "scanSigned"},
	"uint":    {Known: true, Unsigned: true, MayExceedInt64: true, Bits: "strconv.IntSize", FloatExp: "strconv.IntSize", MaxConst: "math.MaxUint", ParseFunc: "ParseUint", ScanHelper: "scanUnsigned"},
	"uintptr": {Known: true, Unsigned: true, MayExceedInt64: true, Bits: "strconv.IntSize", FloatExp: "strconv.IntSize", MaxConst: "math.MaxUint", ParseFunc: "ParseUint", ScanHelper: "scanUnsigned"},
	"uint8":   {Known: true, Unsigned: true, Bits: "8", FloatExp: "8", MaxConst: "math.MaxUint8", ParseFunc: "ParseUint", ScanHelper: "scanUnsigned"},
	"byte":    {Known: true, Unsigned: true, Bits: "8", FloatExp: "8", MaxConst: "math.MaxUint8", ParseFunc: "ParseUint", ScanHelper: "scanUnsigned"},
	"uint16":  {Known: true, Unsigned: true, Bits: "16", FloatExp: "16", MaxConst: "math.MaxUint16", ParseFunc: "ParseUint", ScanHelper: "scanUnsigned"},
	"uint32":  {Known: true, Unsigned: true, Bits: "32", FloatExp: "32", MaxConst: "math.MaxUint32", ParseFunc: "ParseUint", ScanHelper: "scanUnsigned"},
	"uint64":  {Known: true, Unsigned: true, FullWidth: true, MayExceedInt64: true, Bits: "64", FloatExp: "64", MaxConst: "math.MaxUint64", ParseFunc: "ParseUint", ScanHelper: "scanUnsigned"},
}

func intSpec(enumType string) intTypeSpec {
	return knownIntSpecs[enumType]
}
