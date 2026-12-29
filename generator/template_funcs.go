package generator

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

func enumValueName(val EnumValue, forceLower, forceUpper bool) string {
	next := val.RawName
	if next == "" {
		next = val.Name
	}
	if forceLower {
		next = strings.ToLower(next)
	}
	if forceUpper {
		next = strings.ToUpper(next)
	}
	return next
}

// Stringify returns a string that is all of the enum value names concatenated without a separator
func Stringify(e Enum, forceLower, forceUpper bool) (ret string, err error) {
	for _, val := range e.Values {
		if val.Name != skipHolder {
			ret = ret + enumValueName(val, forceLower, forceUpper)
		}
	}
	return
}

// Mapify returns a map that is all of the indexes for a string value lookup
func Mapify(e Enum) (ret string, err error) {
	return mapifyForEnum(e, false, false)
}

func mapifyForEnum(e Enum, forceLower, forceUpper bool) (ret string, err error) {
	strName := fmt.Sprintf(`_%sName`, e.Name)
	ret = fmt.Sprintf("map[%s]string{\n", e.Name)
	index := 0
	for _, val := range e.Values {
		if val.Name != skipHolder {
			nextIndex := index + len(enumValueName(val, forceLower, forceUpper))
			ret = fmt.Sprintf("%s%s: %s[%d:%d],\n", ret, val.PrefixedName, strName, index, nextIndex)
			index = nextIndex
		}
	}
	ret = ret + `}`
	return
}

// Unmapify returns a map that is all of the indexes for a string value lookup
func Unmapify(e Enum, lowercase bool) (ret string, err error) {
	return unmapifyForEnum(e, lowercase, false, false)
}

func unmapifyForEnum(e Enum, lowercase, forceLower, forceUpper bool) (ret string, err error) {
	if e.Type == "string" {
		return UnmapifyStringEnum(e, lowercase)
	}
	strName := fmt.Sprintf(`_%sName`, e.Name)
	ret = fmt.Sprintf("map[string]%s{\n", e.Name)
	index := 0
	for _, val := range e.Values {
		if val.Name != skipHolder {
			nextIndex := index + len(enumValueName(val, forceLower, forceUpper))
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
			_, err = fmt.Fprintf(&builder, "%q:%s,\n", val.ValueStr, val.PrefixedName)
			if err != nil {
				return
			}
			if lowercase && strings.ToLower(val.ValueStr) != val.ValueStr {
				_, err = fmt.Fprintf(&builder, "%q:%s,\n", strings.ToLower(val.ValueStr), val.PrefixedName)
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
	return namifyForEnum(e, false, false)
}

func namifyForEnum(e Enum, forceLower, forceUpper bool) (ret string, err error) {
	if e.Type == "string" {
		return namifyStringEnum(e)
	}
	strName := fmt.Sprintf(`_%sName`, e.Name)
	ret = "[]string{\n"
	index := 0
	for _, val := range e.Values {
		if val.Name != skipHolder {
			nextIndex := index + len(enumValueName(val, forceLower, forceUpper))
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
	switch v := val.ValueInt.(type) {
	case uint64:
		// Unsigned
		return strconv.FormatUint(v, 10)
	case int64:
		// Signed
		return strconv.FormatInt(v, 10)
	default:
		panic(fmt.Sprintf("directVal: enum value of type %s has unsupported value type %T", enumType, val.ValueInt))
	}
}

type intTypeSpec struct {
	Known    bool // predeclared integer type (int*, uint*, byte, rune, uintptr)
	Float    bool // predeclared floating-point type (float32, float64)
	Unsigned bool // unsigned predeclared integer type
	BitSize  int  // fixed width (8, 16, 32, 64), or 0 for arch-dependent int/uint/uintptr
}

var knownIntSpecs = map[string]intTypeSpec{
	"int":     {Known: true},
	"int8":    {Known: true, BitSize: 8},
	"int16":   {Known: true, BitSize: 16},
	"int32":   {Known: true, BitSize: 32},
	"rune":    {Known: true, BitSize: 32},
	"int64":   {Known: true, BitSize: 64},
	"uint":    {Known: true, Unsigned: true},
	"uintptr": {Known: true, Unsigned: true},
	"uint8":   {Known: true, Unsigned: true, BitSize: 8},
	"byte":    {Known: true, Unsigned: true, BitSize: 8},
	"uint16":  {Known: true, Unsigned: true, BitSize: 16},
	"uint32":  {Known: true, Unsigned: true, BitSize: 32},
	"uint64":  {Known: true, Unsigned: true, BitSize: 64},
	"float32": {Float: true, BitSize: 32},
	"float64": {Float: true, BitSize: 64},
}

func (s intTypeSpec) FixedWidth() bool {
	return s.Known && s.BitSize > 0
}

func (s intTypeSpec) FullWidth() bool {
	return s.BitSize == 64
}

func (s intTypeSpec) MayExceedInt64() bool {
	return s.Unsigned && (s.BitSize == 0 || s.BitSize == 64)
}

func (s intTypeSpec) MinSigned() int64 {
	switch s.BitSize {
	case 8:
		return math.MinInt8
	case 16:
		return math.MinInt16
	case 32:
		return math.MinInt32
	case 64:
		return math.MinInt64
	default:
		return 0
	}
}

func (s intTypeSpec) MaxSigned() int64 {
	switch s.BitSize {
	case 8:
		return math.MaxInt8
	case 16:
		return math.MaxInt16
	case 32:
		return math.MaxInt32
	case 64:
		return math.MaxInt64
	default:
		return 0
	}
}

func (s intTypeSpec) MaxUnsigned() uint64 {
	switch s.BitSize {
	case 8:
		return math.MaxUint8
	case 16:
		return math.MaxUint16
	case 32:
		return math.MaxUint32
	case 64:
		return math.MaxUint64
	default:
		return 0
	}
}

func (s intTypeSpec) MaxPositive() uint64 {
	if s.Unsigned {
		if s.BitSize == 0 {
			return math.MaxUint32
		}
		return s.MaxUnsigned()
	}
	switch s.BitSize {
	case 8:
		return math.MaxInt8
	case 16:
		return math.MaxInt16
	case 32, 0:
		return math.MaxInt32
	case 64:
		return math.MaxInt64
	default:
		return 0
	}
}

func (s intTypeSpec) Bits() string {
	if s.BitSize == 0 {
		return "strconv.IntSize"
	}
	return strconv.Itoa(s.BitSize)
}

func (s intTypeSpec) FloatMin() string {
	if s.Unsigned {
		return "0"
	}
	if s.BitSize == 0 {
		return "-(1 << (strconv.IntSize - 1))"
	}
	return fmt.Sprintf("-0x1p%d", s.BitSize-1)
}

func (s intTypeSpec) FloatMax() string {
	if s.BitSize == 0 {
		if s.Unsigned {
			return "1 << strconv.IntSize"
		}
		return "1 << (strconv.IntSize - 1)"
	}
	exp := s.BitSize
	if !s.Unsigned {
		exp--
	}
	return fmt.Sprintf("0x1p%d", exp)
}

func (s intTypeSpec) MinConst() string {
	if s.BitSize == 0 {
		return "math.MinInt"
	}
	return fmt.Sprintf("math.MinInt%d", s.BitSize)
}

func (s intTypeSpec) MaxConst() string {
	prefix := "math.MaxInt"
	if s.Unsigned {
		prefix = "math.MaxUint"
	}
	if s.BitSize == 0 {
		return prefix
	}
	return fmt.Sprintf("%s%d", prefix, s.BitSize)
}

func (s intTypeSpec) ParseFunc() string {
	if s.Unsigned {
		return "ParseUint"
	}
	return "ParseInt"
}

func intSpec(enumType string) intTypeSpec {
	return knownIntSpecs[enumType]
}

// localVar returns base unless it matches enumName, in which case it returns
// "_" + base so generated parameters and locals never shadow the enum type.
func localVar(base, enumName string) string {
	if enumName == base {
		return "_" + base
	}
	return base
}

// maxEnumValue returns the largest value an enumerator of the given enum type
// can hold, and the name of the type whose largest value that is.
//
// For the predeclared integer types of a fixed width, that is the largest
// value of the declared type. For any other enum type, it is the largest
// value of the type the parsed values are stored in, int64 or, when unsigned
// is set, uint64: the SQL integer values of a string enum, the values of a
// float or named type, and the values of int, uint and uintptr, whose width
// depends on the platform the generated code is compiled for.
func maxEnumValue(enumType string, unsigned bool) (uint64, string) {
	if spec := intSpec(enumType); spec.Known && spec.FixedWidth() {
		return spec.MaxPositive(), enumType
	}

	if unsigned {
		return math.MaxUint64, "uint64"
	}
	return math.MaxInt64, "int64"
}

func enumLen(e Enum) int {
	count := 0
	for _, val := range e.Values {
		if val.Name != skipHolder {
			count++
		}
	}
	return count
}
