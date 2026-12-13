package generator

import (
	"fmt"
	"go/parser"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Exercise the generated Scanner, including conversions that wrap to a named value,
// float-based enums, closure-name collisions, and typed-nil inputs on named types.
func TestSQLIntegerOverflow(t *testing.T) {
	input := `package bounds

type CustomSigned int8
type CustomUnsigned uint8
type CustomInt64 int64
type CustomUint64 uint64
type CustomFloat float64

// ENUM(Zero, One)
type scanSigned int
// ENUM(Zero, One)
type scanUnsigned uint8
// ENUM(Zero, One)
type scanFloat int
// ENUM(Zero, One)
type scanString int
// ENUM(Zero, One)
type Float32Enum float32
// ENUM(Zero, One)
type Float64Enum float64
// ENUM(Zero, One)
type CustomFloatEnum CustomFloat
`
	types := []string{"int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune", "CustomSigned", "CustomUnsigned", "CustomInt64", "CustomUint64"}
	for i, typ := range types {
		input += fmt.Sprintf("// ENUM(Zero, One)\ntype Number%d %s\n", i, typ)
	}
	for _, mode := range []struct {
		name           string
		option         Option
		numericStrings bool
	}{
		{"sql", WithSQLDriver(), false},
		{"sqlnullstr", WithSQLNullStr(), false},
		{"sqlnullint", WithSQLNullInt(), true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			g := NewGenerator(mode.option)
			f, err := parser.ParseFile(g.fileSet, "bounds.go", input, parser.ParseComments)
			require.NoError(t, err)
			output, err := g.Generate(f)
			require.NoError(t, err)
			dir := t.TempDir()
			for name, contents := range map[string]string{
				"go.mod":         "module bounds\n\ngo 1.25.0\n",
				"bounds.go":      input,
				"bounds_enum.go": string(output),
				"bounds_test.go": strings.ReplaceAll(sqlIntegerBoundsTest, "NUMERIC_STRINGS", fmt.Sprint(mode.numericStrings)),
			} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600))
			}
			cmd := exec.Command("go", "test", "-count=1", "./...")
			cmd.Dir = dir
			result, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", result)
		})
	}
}

const sqlIntegerBoundsTest = `package bounds
import (
 "errors"
 "fmt"
 "math"
 "reflect"
 "strconv"
 "testing"
)
type scanner interface { Scan(interface{}) error }
type validCase struct {
 input interface{}
 want  string
}
func TestBounds(t *testing.T) {
 signed64Limit := math.Ldexp(1, 63)
 signed64MaxFloat := math.Nextafter(signed64Limit, 0)
 unsigned64Limit := math.Ldexp(1, 64)
 unsigned64MaxFloat := math.Nextafter(unsigned64Limit, 0)
 intSignedLimit := math.Ldexp(1, strconv.IntSize-1)
 cases := []struct {
  name    string
  create  func() scanner
  invalid []interface{}
  valid   []validCase
 }{
  {
   "int",
   func() scanner { x := Number0One; return &x },
   []interface{}{uint64(math.MaxUint64), intSignedLimit, math.Nextafter(-intSignedLimit-1, math.Inf(-1))},
   []validCase{
    {int64(1 << (strconv.IntSize - 2)), strconv.FormatInt(int64(1<<(strconv.IntSize-2)), 10)},
    {float64(-0.75), "0"},
    {math.Nextafter(intSignedLimit, 0), strconv.FormatInt(int64(math.Nextafter(intSignedLimit, 0)), 10)},
    {-intSignedLimit, strconv.FormatInt(int64(-intSignedLimit), 10)},
   },
  },
  {
   "int8",
   func() scanner { x := Number1One; return &x },
   []interface{}{uint64(math.MaxUint64), int64(math.MaxInt8) + 1, int64(math.MinInt8) - 1, float64(128), float64(-129)},
   []validCase{{int64(math.MaxInt8), "127"}, {int64(math.MinInt8), "-128"}, {float64(-0.75), "0"}, {float64(-128.9), "-128"}, {float64(127.9), "127"}},
  },
  {
   "int16",
   func() scanner { x := Number2One; return &x },
   []interface{}{uint64(math.MaxUint64), int64(math.MaxInt16) + 1, int64(math.MinInt16) - 1, float64(32768), float64(-32769)},
   []validCase{{int64(math.MaxInt16), "32767"}, {int64(math.MinInt16), "-32768"}, {float64(-0.75), "0"}},
  },
  {
   "int32",
   func() scanner { x := Number3One; return &x },
   []interface{}{uint64(math.MaxUint64), int64(math.MaxInt32) + 1, int64(math.MinInt32) - 1, math.Ldexp(1, 31), math.Nextafter(-math.Ldexp(1, 31)-1, math.Inf(-1))},
   []validCase{{int64(math.MaxInt32), "2147483647"}, {int64(math.MinInt32), "-2147483648"}, {float64(-2147483648.5), "-2147483648"}, {float64(-0.75), "0"}},
  },
  {
   "int64",
   func() scanner { x := Number4One; return &x },
   []interface{}{uint64(math.MaxUint64), signed64Limit, math.Nextafter(-signed64Limit-1, math.Inf(-1))},
   []validCase{
    {int64(math.MaxInt64), strconv.FormatInt(math.MaxInt64, 10)},
    {int64(math.MinInt64), strconv.FormatInt(math.MinInt64, 10)},
    {float64(-0.75), "0"},
    {signed64MaxFloat, strconv.FormatInt(int64(signed64MaxFloat), 10)},
    {-signed64Limit, strconv.FormatInt(math.MinInt64, 10)},
   },
  },
  {
   "uint",
   func() scanner { x := Number5One; return &x },
   []interface{}{int64(-1), float64(-1), math.Ldexp(1, strconv.IntSize)},
   []validCase{
    {uint64(1 << (strconv.IntSize - 1)), strconv.FormatUint(uint64(1<<(strconv.IntSize-1)), 10)},
    {float64(-0.75), "0"},
    {math.Nextafter(math.Ldexp(1, strconv.IntSize), 0), strconv.FormatUint(uint64(math.Nextafter(math.Ldexp(1, strconv.IntSize), 0)), 10)},
   },
  },
  {
   "uint8",
   func() scanner { x := Number6One; return &x },
   []interface{}{int64(-1), uint64(1) << 8, float64(-1), float64(256)},
   []validCase{{uint64(math.MaxUint8), "255"}, {float64(-0.75), "0"}, {float64(255.9), "255"}},
  },
  {
   "uint16",
   func() scanner { x := Number7One; return &x },
   []interface{}{int64(-1), uint64(1) << 16, float64(-1), float64(65536)},
   []validCase{{uint64(math.MaxUint16), "65535"}, {float64(-0.75), "0"}},
  },
  {
   "uint32",
   func() scanner { x := Number8One; return &x },
   []interface{}{int64(-1), uint64(1) << 32, float64(-1), math.Ldexp(1, 32)},
   []validCase{{uint64(math.MaxUint32), "4294967295"}, {float64(-0.75), "0"}},
  },
  {
   "uint64",
   func() scanner { x := Number9One; return &x },
   []interface{}{int64(-1), float64(-1), unsigned64Limit},
   []validCase{
    {uint64(math.MaxUint64), strconv.FormatUint(math.MaxUint64, 10)},
    {float64(-0.75), "0"},
    {unsigned64MaxFloat, strconv.FormatUint(uint64(unsigned64MaxFloat), 10)},
   },
  },
  {
   "uintptr",
   func() scanner { x := Number10One; return &x },
   []interface{}{int64(-1), float64(-1), math.Ldexp(1, strconv.IntSize)},
   []validCase{
    {uint64(1 << (strconv.IntSize - 1)), strconv.FormatUint(uint64(1<<(strconv.IntSize-1)), 10)},
    {float64(-0.75), "0"},
    {math.Nextafter(math.Ldexp(1, strconv.IntSize), 0), strconv.FormatUint(uint64(math.Nextafter(math.Ldexp(1, strconv.IntSize), 0)), 10)},
   },
  },
  {
   "byte",
   func() scanner { x := Number11One; return &x },
   []interface{}{int64(-1), int64(256), uint64(256), float64(-1), float64(256)},
   []validCase{{uint64(math.MaxUint8), "255"}, {float64(-0.75), "0"}},
  },
  {
   "rune",
   func() scanner { x := Number12One; return &x },
   []interface{}{int64(math.MinInt32) - 1, int64(math.MaxInt32) + 1, uint64(math.MaxUint64), math.Ldexp(1, 31)},
   []validCase{{int64(math.MaxInt32), "2147483647"}, {float64(-0.75), "0"}},
  },
  {
   "CustomSigned",
   func() scanner { x := Number13One; return &x },
   []interface{}{int64(-129), int64(128), uint64(256), float64(128), float64(-129)},
   []validCase{{int64(127), "127"}, {int64(-128), "-128"}, {float64(-0.75), "0"}},
  },
  {
   "CustomUnsigned",
   func() scanner { x := Number14One; return &x },
   []interface{}{int64(-1), int64(256), uint64(256), float64(-1), float64(256)},
   []validCase{{uint64(255), "255"}, {float64(-0.75), "0"}},
  },
  {
   "CustomInt64",
   func() scanner { x := Number15One; return &x },
   []interface{}{uint64(math.MaxUint64), signed64Limit, math.Nextafter(-signed64Limit-1, math.Inf(-1))},
   []validCase{
    {int64(math.MaxInt64), strconv.FormatInt(math.MaxInt64, 10)},
    {int64(math.MinInt64), strconv.FormatInt(math.MinInt64, 10)},
    {float64(-0.75), "0"},
    {signed64MaxFloat, strconv.FormatInt(int64(signed64MaxFloat), 10)},
    {-signed64Limit, strconv.FormatInt(math.MinInt64, 10)},
   },
  },
  {
   "CustomUint64",
   func() scanner { x := Number16One; return &x },
   []interface{}{int64(-1), float64(-1), unsigned64Limit},
   []validCase{
    {uint64(math.MaxUint64), strconv.FormatUint(math.MaxUint64, 10)},
    {float64(-0.75), "0"},
    {unsigned64MaxFloat, strconv.FormatUint(uint64(unsigned64MaxFloat), 10)},
   },
  },
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   for _, invalid := range append(tc.invalid, math.NaN(), math.Inf(1), math.Inf(-1), math.Exp2(64), -math.Exp2(64)) {
    inputs := []interface{}{invalid}
    ptr := reflect.New(reflect.TypeOf(invalid)); ptr.Elem().Set(reflect.ValueOf(invalid))
    inputs = append(inputs, ptr.Interface())
    if NUMERIC_STRINGS && reflect.TypeOf(invalid).Kind() != reflect.Float64 {
     text := fmt.Sprint(invalid)
     inputs = append(inputs, text, []byte(text), &text)
    }
    for _, value := range inputs {
     x := tc.create()
     err := x.Scan(value)
     if err == nil { t.Errorf("Scan(%T %v) accepted overflow", value, value) }
     // Numeric/float overflows must report strconv.ErrRange (negative strings on unsigned return ErrInvalid).
     if reflect.TypeOf(value).Kind() != reflect.String && reflect.TypeOf(value).Kind() != reflect.Slice && !(reflect.TypeOf(value).Kind() == reflect.Ptr && reflect.TypeOf(value).Elem().Kind() == reflect.String) {
      if !errors.Is(err, strconv.ErrRange) { t.Errorf("Scan(%T %v) err = %v, want strconv.ErrRange", value, value, err) }
     }
     if number(x) != "1" { t.Errorf("Scan(%T %v) changed receiver: %s", value, value, number(x)) }
    }
   }
   validInputs := []validCase{
    {int(2), "2"},
    {int64(2), "2"},
    {uint(2), "2"},
    {uint64(2), "2"},
    {float64(2.75), "2"},
    {"Zero", "0"},
    {[]byte("Zero"), "0"},
   }
   validInputs = append(validInputs, tc.valid...)
   for _, vc := range append([]validCase{}, validInputs...) {
    if reflect.TypeOf(vc.input).Kind() != reflect.Slice {
     ptr := reflect.New(reflect.TypeOf(vc.input)); ptr.Elem().Set(reflect.ValueOf(vc.input))
     validInputs = append(validInputs, validCase{ptr.Interface(), vc.want})
    }
   }
   for _, vc := range validInputs {
    x := tc.create()
    if err := x.Scan(vc.input); err != nil { t.Errorf("Scan(%T %v): %v", vc.input, vc.input, err) }
    if got := number(x); got != vc.want { t.Errorf("Scan(%T %v) = %s, want %s", vc.input, vc.input, got, vc.want) }
   }
   x := tc.create()
   if err := x.Scan(nil); err != nil || number(x) != "0" { t.Errorf("nil Scan = %s, %v", number(x), err) }
  })
 }
}

func TestFloatEnums(t *testing.T) {
 cases := []struct {
  name    string
  create  func() scanner
  invalid []interface{}
 }{
  {"float32", func() scanner { x := Float32EnumOne; return &x }, []interface{}{math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64, -math.MaxFloat64}},
  {"float64", func() scanner { x := Float64EnumOne; return &x }, []interface{}{math.NaN(), math.Inf(1), math.Inf(-1)}},
  {"CustomFloat", func() scanner { x := CustomFloatEnumOne; return &x }, []interface{}{math.NaN(), math.Inf(1), math.Inf(-1)}},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   for _, invalid := range tc.invalid {
    x := tc.create()
    err := x.Scan(invalid)
    if !errors.Is(err, strconv.ErrRange) {
     t.Errorf("Scan(%T %v) err = %v, want strconv.ErrRange", invalid, invalid, err)
    }
    if number(x) != "1" {
     t.Errorf("Scan(%T %v) changed receiver: %s", invalid, invalid, number(x))
    }
   }
   validInputs := []validCase{
    {int(2), "2"},
    {int64(-3), "-3"},
    {uint(4), "4"},
    {uint64(5), "5"},
    {float64(2.5), "2.5"},
    {"Zero", "0"},
    {[]byte("Zero"), "0"},
   }
   if NUMERIC_STRINGS {
    validInputs = append(validInputs, validCase{"2.5", "2.5"}, validCase{[]byte("-3.5"), "-3.5"})
    for _, badText := range []string{"NaN", "Inf", "-Inf", "1e309"} {
     x := tc.create()
     if err := x.Scan(badText); err == nil {
      t.Errorf("Scan(%q) accepted invalid float string", badText)
     }
     if number(x) != "1" {
      t.Errorf("Scan(%q) changed receiver: %s", badText, number(x))
     }
    }
   }
   for _, vc := range validInputs {
    x := tc.create()
    if err := x.Scan(vc.input); err != nil {
     t.Errorf("Scan(%T %v): %v", vc.input, vc.input, err)
    }
    if got := number(x); got != vc.want {
     t.Errorf("Scan(%T %v) = %s, want %s", vc.input, vc.input, got, vc.want)
    }
   }
  })
 }
}

func TestClosureNameCollisionsAndTypedNil(t *testing.T) {
 // Enum types named after scan helpers must compile and scan cleanly (including same-type case).
 s1 := ScanSignedOne
 if err := s1.Scan(scanSigned(2)); err != nil || s1 != 2 {
  t.Fatalf("scanSigned same-type Scan = %v, %v", s1, err)
 }
 if err := s1.Scan(int64(3)); err != nil || s1 != 3 {
  t.Fatalf("scanSigned int64 Scan = %v, %v", s1, err)
 }
 s2 := ScanUnsignedOne
 if err := s2.Scan(scanUnsigned(2)); err != nil || s2 != 2 {
  t.Fatalf("scanUnsigned same-type Scan = %v, %v", s2, err)
 }
 if err := s2.Scan(uint64(256)); !errors.Is(err, strconv.ErrRange) || s2 != 2 {
  t.Fatalf("scanUnsigned overflow = %v, %v", s2, err)
 }
 s3 := ScanFloatOne
 if err := s3.Scan(scanFloat(2)); err != nil || s3 != 2 {
  t.Fatalf("scanFloat same-type Scan = %v, %v", s3, err)
 }
 if err := s3.Scan(float64(3.75)); err != nil || s3 != 3 {
  t.Fatalf("scanFloat float64 Scan = %v, %v", s3, err)
 }
 s4 := ScanStringOne
 if err := s4.Scan(scanString(2)); err != nil || s4 != 2 {
  t.Fatalf("scanString same-type Scan = %v, %v", s4, err)
 }
 if err := s4.Scan("Zero"); err != nil || s4 != 0 {
  t.Fatalf("scanString string Scan = %v, %v", s4, err)
 }

 // Typed-nil input on a nil named-integer receiver must return errNilPtr, not panic.
 var nilDst *Number13
 if err := nilDst.Scan((*int64)(nil)); !errors.Is(err, errNumber13NilPtr) {
  t.Fatalf("nil receiver typed-nil Scan err = %v, want %v", err, errNumber13NilPtr)
 }
}

func number(x scanner) string {
 v := reflect.ValueOf(x).Elem()
 switch {
 case v.Kind() == reflect.Float32 || v.Kind() == reflect.Float64:
  return strconv.FormatFloat(v.Float(), 'g', -1, v.Type().Bits())
 case v.Kind() >= reflect.Uint && v.Kind() <= reflect.Uintptr:
  return strconv.FormatUint(v.Uint(), 10)
 default:
  return strconv.FormatInt(v.Int(), 10)
 }
}
`
