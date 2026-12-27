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

func TestSQLStringIntegerScan(t *testing.T) {
	const input = `package scan

// ENUM(negative=-1, zero, one, alias="1", min=-9223372036854775808, max=9223372036854775807)
type State string
`
	const checks = `package scan

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestScan(t *testing.T) {
	var state State
	text, alias := "-1", "1"
	for _, v := range []any{text, &text, []byte(text), float64(-1), "negative"} {
		if err := state.Scan(v); err != nil || state != StateNegative {
			t.Errorf("Scan(%T %v) = %q, %v, want negative", v, v, state, err)
		}
	}
	for _, v := range []any{alias, &alias, []byte(alias)} {
		if err := state.Scan(v); err != nil || state != StateAlias {
			t.Errorf("Scan(%T %v) = %q, %v, want alias", v, v, state, err)
		}
	}
	if val, err := state.Value(); err != nil || val != int64(2) {
		t.Errorf("alias.Value() = %v, %v, want int64(2)", val, err)
	}
	if err := state.Scan(float64(math.MinInt64)); err != nil || state != StateMin {
		t.Errorf("Scan(MinInt64) = %q, %v", state, err)
	}
	if err := state.Scan(uint64(math.MaxInt64)); err != nil || state != StateMax {
		t.Errorf("Scan(MaxInt64) = %q, %v", state, err)
	}
	overflow := uint64(math.MaxUint64)
	bad := []any{overflow, &overflow, "9223372036854775808"}
	if strconv.IntSize == 64 {
		u := ^uint(0)
		bad = append(bad, u, &u)
	}
	for _, f := range []float64{1.5, -1.5, math.NaN(), math.Inf(1), math.Inf(-1), 0x1p63, -0x1p64} {
		bad = append(bad, f, &f)
	}
	for _, v := range bad {
		if err := state.Scan(v); !errors.Is(err, strconv.ErrRange) {
			t.Errorf("Scan(%T %v) error = %v, want range error", v, v, err)
		}
	}
	if err := state.Scan(int64(99)); !errors.Is(err, ErrInvalidState) || err.Error() != "99 is not a valid State" {
		t.Errorf("unexpected lookup error: %v", err)
	}
	if err := state.Scan((*float64)(nil)); !errors.Is(err, errStateNilPtr) {
		t.Errorf("typed nil error = %v", err)
	}
}
`
	for _, tc := range []struct {
		name, extra, test string
		options           []Option
	}{
		{"sqlint", "", "", []Option{WithSQLInt()}},
		{"sqlnullint", "\n// ENUM(zero, one)\ntype Count int\n", `
func TestUnsupportedInput(t *testing.T) {
	if NewNullState(true).Valid || NewNullCount(true).Valid {
		t.Fatal("unsupported input marked valid")
	}
}
`, []Option{WithSQLNullInt(), WithNoParse(), WithMarshal()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGenerator(tc.options...)
			f, err := parser.ParseFile(g.fileSet, "scan.go", input+tc.extra, parser.ParseComments)
			require.NoError(t, err)
			output, err := g.Generate(f)
			require.NoError(t, err)
			dir := t.TempDir()
			for name, contents := range map[string]string{
				"go.mod":       "module scan\n\ngo 1.26.0\n",
				"scan.go":      input + tc.extra,
				"scan_enum.go": string(output),
				"scan_test.go": checks + tc.test,
			} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600))
			}
			cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
			cmd.Dir = dir
			cmd.Env = append(cmd.Environ(), "GOWORK=off")
			result, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", result)
		})
	}
}

// Exercise the generated Scanner, including conversions that wrap to a named value,
// float-based enums, closure-name collisions, and typed-nil inputs on named types.
func TestSQLIntegerOverflow(t *testing.T) {
	input := `package bounds

type CustomSigned int8
type CustomUnsigned uint8
type CustomInt64 int64
type CustomUint64 uint64
type CustomFloat float64
type CustomFloat32 float32

// ENUM(Zero, One)
type scanSigned int
// ENUM(Zero, One)
type scanUnsigned uint8
// ENUM(Zero, One)
type scanFloat int
// ENUM(Zero, One)
type scanString int
// ENUM(Zero, One)
type n int
// ENUM(Zero, One)
type limit int
// ENUM(Zero, One)
type parsed CustomSigned
// ENUM(Zero, One)
type Float32Enum float32
// ENUM(Zero, One)
type CustomFloat32Enum CustomFloat32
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
				"go.mod":         "module bounds\n\ngo 1.26.0\n",
				"bounds.go":      input,
				"bounds_enum.go": string(output),
				"bounds_test.go": strings.ReplaceAll(sqlIntegerBoundsTest, "NUMERIC_STRINGS", fmt.Sprint(mode.numericStrings)),
			} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600))
			}
			if mode.numericStrings {
				nullTest := `package bounds
import (
	"errors"
	"math"
	"strconv"
	"testing"
)
func TestNullIntValue(t *testing.T) {
	var nu64 NullNumber9
	if err := nu64.Scan("9223372036854775808"); err != nil || !nu64.Valid {
		t.Fatalf("NullNumber9.Scan(2^63) = %+v, err=%v", nu64, err)
	}
	if _, err := nu64.Value(); !errors.Is(err, strconv.ErrRange) {
		t.Fatalf("NullNumber9(2^63).Value() err = %v, want strconv.ErrRange", err)
	}
	if err := nu64.Scan(uint64(math.MaxInt64)); err != nil || !nu64.Valid {
		t.Fatalf("NullNumber9.Scan(MaxInt64) = %+v, err=%v", nu64, err)
	}
	if val, err := nu64.Value(); err != nil || val != int64(math.MaxInt64) {
		t.Fatalf("NullNumber9(MaxInt64).Value() = %v, %v", val, err)
	}
	var nf64 NullFloat64Enum
	if err := nf64.Scan("1.5"); err != nil || !nf64.Valid {
		t.Fatalf("NullFloat64Enum.Scan(1.5) = %+v, err=%v", nf64, err)
	}
	if _, err := nf64.Value(); !errors.Is(err, strconv.ErrRange) {
		t.Fatalf("NullFloat64Enum(1.5).Value() err = %v, want strconv.ErrRange", err)
	}
	if err := nf64.Scan("2"); err != nil || !nf64.Valid {
		t.Fatalf("NullFloat64Enum.Scan(2) = %+v, err=%v", nf64, err)
	}
	if val, err := nf64.Value(); err != nil || val != int64(2) {
		t.Fatalf("NullFloat64Enum(2).Value() = %v, %v", val, err)
	}
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1.5, 0x1p63} {
		if _, err := Float64Enum(bad).Value(); !errors.Is(err, strconv.ErrRange) {
			t.Fatalf("Float64Enum(%v).Value() err = %v, want strconv.ErrRange", bad, err)
		}
		if _, err := (NullFloat64Enum{Float64Enum: Float64Enum(bad), Valid: true}).Value(); !errors.Is(err, strconv.ErrRange) {
			t.Fatalf("NullFloat64Enum(%v).Value() err = %v, want strconv.ErrRange", bad, err)
		}
		if _, err := Float32Enum(bad).Value(); !errors.Is(err, strconv.ErrRange) {
			t.Fatalf("Float32Enum(%v).Value() err = %v, want strconv.ErrRange", bad, err)
		}
		if _, err := (NullFloat32Enum{Float32Enum: Float32Enum(bad), Valid: true}).Value(); !errors.Is(err, strconv.ErrRange) {
			t.Fatalf("NullFloat32Enum(%v).Value() err = %v, want strconv.ErrRange", bad, err)
		}
	}
	for _, vc := range []struct {
		in   float64
		want int64
	}{
		{2, 2},
		{-0x1p63, math.MinInt64},
	} {
		if val, err := Float64Enum(vc.in).Value(); err != nil || val != vc.want {
			t.Fatalf("Float64Enum(%v).Value() = %v, %v; want %d", vc.in, val, err, vc.want)
		}
		if val, err := (NullFloat64Enum{Float64Enum: Float64Enum(vc.in), Valid: true}).Value(); err != nil || val != vc.want {
			t.Fatalf("NullFloat64Enum(%v).Value() = %v, %v; want %d", vc.in, val, err, vc.want)
		}
		if val, err := Float32Enum(vc.in).Value(); err != nil || val != vc.want {
			t.Fatalf("Float32Enum(%v).Value() = %v, %v; want %d", vc.in, val, err, vc.want)
		}
		if val, err := (NullFloat32Enum{Float32Enum: Float32Enum(vc.in), Valid: true}).Value(); err != nil || val != vc.want {
			t.Fatalf("NullFloat32Enum(%v).Value() = %v, %v; want %d", vc.in, val, err, vc.want)
		}
	}
}
`
				require.NoError(t, os.WriteFile(filepath.Join(dir, "null_value_test.go"), []byte(nullTest), 0600))
			}
			cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
			cmd.Dir = dir
			cmd.Env = append(cmd.Environ(), "GOWORK=off")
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
 maxF32Str := strconv.FormatFloat(math.MaxFloat32, 'g', -1, 32)
 minF32Str := strconv.FormatFloat(-math.MaxFloat32, 'g', -1, 32)
 cases := []struct {
  name        string
  create      func() scanner
  invalid     []interface{}
  valid       []validCase
  stringValid []validCase
 }{
  {
   "float32",
   func() scanner { x := Float32EnumOne; return &x },
   []interface{}{math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64, -math.MaxFloat64, float64(3.4028236e38), float64(-3.4028236e38)},
   []validCase{{float64(3.4028235e38), maxF32Str}, {float64(-3.4028235e38), minF32Str}},
   []validCase{{"3.4028235e38", maxF32Str}, {"-3.4028235e38", minF32Str}},
  },
  {
   "CustomFloat32",
   func() scanner { x := CustomFloat32EnumOne; return &x },
   []interface{}{math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64, -math.MaxFloat64, float64(3.4028236e38), float64(-3.4028236e38)},
   []validCase{{float64(3.4028235e38), maxF32Str}, {float64(-3.4028235e38), minF32Str}},
   []validCase{{"3.4028235e38", maxF32Str}, {"-3.4028235e38", minF32Str}},
  },
  {"float64", func() scanner { x := Float64EnumOne; return &x }, []interface{}{math.NaN(), math.Inf(1), math.Inf(-1)}, nil, nil},
  {"CustomFloat", func() scanner { x := CustomFloatEnumOne; return &x }, []interface{}{math.NaN(), math.Inf(1), math.Inf(-1)}, nil, nil},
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
   validInputs = append(validInputs, tc.valid...)
   if NUMERIC_STRINGS {
    validInputs = append(validInputs, validCase{"2.5", "2.5"}, validCase{[]byte("-3.5"), "-3.5"})
    validInputs = append(validInputs, tc.stringValid...)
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

 // Verify float32 converts int64/uint64 directly without double rounding via float64.
 const exactTestInt64 int64 = 18014399583223809
 const exactTestUint64 uint64 = 18014399583223809
 var f32 Float32Enum
 if err := f32.Scan(exactTestInt64); err != nil || f32 != Float32Enum(exactTestInt64) {
  t.Fatalf("Float32Enum.Scan(int64) = %g, err=%v; want %g", f32, err, Float32Enum(exactTestInt64))
 }
 if err := f32.Scan(exactTestUint64); err != nil || f32 != Float32Enum(exactTestUint64) {
  t.Fatalf("Float32Enum.Scan(uint64) = %g, err=%v; want %g", f32, err, Float32Enum(exactTestUint64))
 }
 var cf32 CustomFloat32Enum
 if err := cf32.Scan(exactTestInt64); err != nil || cf32 != CustomFloat32Enum(exactTestInt64) {
  t.Fatalf("CustomFloat32Enum.Scan(int64) = %g, err=%v; want %g", cf32, err, CustomFloat32Enum(exactTestInt64))
 }
 if err := cf32.Scan(exactTestUint64); err != nil || cf32 != CustomFloat32Enum(exactTestUint64) {
  t.Fatalf("CustomFloat32Enum.Scan(uint64) = %g, err=%v; want %g", cf32, err, CustomFloat32Enum(exactTestUint64))
 }
}

func TestClosureNameCollisionsAndTypedNil(t *testing.T) {
 // Enum types named after scan helpers or local variables must compile and scan cleanly.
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
 sn := NOne
 if err := sn.Scan(float64(3.5)); err != nil || sn != 3 {
  t.Fatalf("n float64 Scan = %v, %v", sn, err)
 }
 sl := LimitOne
 if err := sl.Scan(float64(4.5)); err != nil || sl != 4 {
  t.Fatalf("limit float64 Scan = %v, %v", sl, err)
 }
 sp := ParsedOne
 if err := sp.Scan(int64(42)); err != nil || sp != 42 {
  t.Fatalf("parsed int64 Scan = %v, %v", sp, err)
 }
 if NUMERIC_STRINGS {
  if err := sp.Scan("12"); err != nil || sp != 12 {
   t.Fatalf("parsed numeric string Scan = %v, %v", sp, err)
  }
 }

 // Typed-nil input on a nil named-integer receiver must return errNilPtr, not panic.
 var nilDst *Number13
 if err := nilDst.Scan((*int64)(nil)); !errors.Is(err, errNumber13NilPtr) {
  t.Fatalf("nil receiver typed-nil Scan err = %v, want %v", err, errNumber13NilPtr)
 }

 // In integer SQL mode (--sqlnullint), Value() must reject unsigned values > MaxInt64
 // and fractional float values rather than silently wrapping or truncating.
 if NUMERIC_STRINGS {
  u64 := Number9(uint64(1) << 63)
  if _, err := u64.Value(); !errors.Is(err, strconv.ErrRange) {
   t.Fatalf("uint64(1<<63).Value() err = %v, want strconv.ErrRange", err)
  }
  u64OK := Number9(math.MaxInt64)
  if val, err := u64OK.Value(); err != nil || val != int64(math.MaxInt64) {
   t.Fatalf("uint64(MaxInt64).Value() = %v, %v", val, err)
  }
  cu64 := Number16(uint64(1) << 63)
  if _, err := cu64.Value(); !errors.Is(err, strconv.ErrRange) {
   t.Fatalf("CustomUint64(1<<63).Value() err = %v, want strconv.ErrRange", err)
  }
  f64Frac := Float64Enum(1.5)
  if _, err := f64Frac.Value(); !errors.Is(err, strconv.ErrRange) {
   t.Fatalf("Float64Enum(1.5).Value() err = %v, want strconv.ErrRange", err)
  }
  f64Int := Float64Enum(2)
  if val, err := f64Int.Value(); err != nil || val != int64(2) {
   t.Fatalf("Float64Enum(2).Value() = %v, %v", val, err)
  }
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

func TestSQLShadowedFloat32(t *testing.T) {
	input := `package shadow

type float32 struct{}
type Base int8

// ENUM(Zero, One)
type Code Base
`
	const shadowTest = `package shadow

import (
	"errors"
	"strconv"
	"testing"
)

func TestShadowedFloat32Scan(t *testing.T) {
	c := CodeOne
	if err := c.Scan(int64(42)); err != nil || c != 42 {
		t.Fatalf("Scan(int64(42)) = %d, %v", c, err)
	}
	if err := c.Scan(uint64(42)); err != nil || c != 42 {
		t.Fatalf("Scan(uint64(42)) = %d, %v", c, err)
	}
	if err := c.Scan(float64(12.9)); err != nil || c != 12 {
		t.Fatalf("Scan(float64(12.9)) = %d, %v", c, err)
	}
	c = CodeOne
	if err := c.Scan(int64(128)); !errors.Is(err, strconv.ErrRange) || c != CodeOne {
		t.Fatalf("Scan(int64(128)) = %d, err=%v", c, err)
	}
	if err := c.Scan(uint64(256)); !errors.Is(err, strconv.ErrRange) || c != CodeOne {
		t.Fatalf("Scan(uint64(256)) = %d, err=%v", c, err)
	}
}
`
	for _, mode := range []struct {
		name   string
		option Option
	}{
		{"sql", WithSQLDriver()},
		{"sqlnullstr", WithSQLNullStr()},
		{"sqlnullint", WithSQLNullInt()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			g := NewGenerator(mode.option)
			f, err := parser.ParseFile(g.fileSet, "shadow.go", input, parser.ParseComments)
			require.NoError(t, err)
			output, err := g.Generate(f)
			require.NoError(t, err)
			dir := t.TempDir()
			for name, contents := range map[string]string{
				"go.mod":         "module shadow\n\ngo 1.26.0\n",
				"shadow.go":      input,
				"shadow_enum.go": string(output),
				"shadow_test.go": shadowTest,
			} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600))
			}
			cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
			cmd.Dir = dir
			cmd.Env = append(cmd.Environ(), "GOWORK=off")
			result, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", result)
		})
	}
}

func TestSQLGeneratedCodeSimplification(t *testing.T) {
	modes := []struct {
		name    string
		option  Option
		nullInt bool
	}{
		{"sql", WithSQLDriver(), false},
		{"sqlnullstr", WithSQLNullStr(), false},
		{"sqlnullint", WithSQLNullInt(), true},
	}

	builtinInts := []string{"int", "int8", "uint8", "int64", "uint64", "uint", "uintptr"}
	builtinFloats := []string{"float32", "float64"}

	for _, typ := range append(append([]string{}, builtinInts...), builtinFloats...) {
		isFloat := typ == "float32" || typ == "float64"
		for _, mode := range modes {
			t.Run(typ+"_"+mode.name, func(t *testing.T) {
				src := fmt.Sprintf("package sample\n\n// ENUM(Zero, One)\ntype SampleVal %s\n", typ)
				g := NewGenerator(mode.option)
				f, err := parser.ParseFile(g.fileSet, "sample.go", src, parser.ParseComments)
				require.NoError(t, err)
				out, err := g.Generate(f)
				require.NoError(t, err)
				generated := string(out)

				for _, forbidden := range []string{
					`"reflect"`,
					"reflect.",
					"scanSigned",
					"scanUnsigned",
					"scanFloat",
					"scanString",
					"nSampleVal",
					"limitSampleVal",
				} {
					require.NotContains(t, generated, forbidden)
				}
				require.Contains(t, generated, "errSampleValNilPtr")
				if mode.nullInt && !isFloat {
					require.Contains(t, generated, "*x = SampleVal(parsedNum)")
				}
			})
		}
	}

	t.Run("named_type_no_closures", func(t *testing.T) {
		const src = "package named\n\ntype Base int8\n\n// ENUM(Zero, One)\ntype Code Base\n"
		for _, mode := range modes {
			g := NewGenerator(mode.option)
			f, err := parser.ParseFile(g.fileSet, "named.go", src, parser.ParseComments)
			require.NoError(t, err)
			out, err := g.Generate(f)
			require.NoError(t, err)
			generated := string(out)

			for _, forbidden := range []string{
				"scanSigned",
				"scanUnsigned",
				"scanFloat",
				"scanString",
				"nCode",
				"limitCode",
			} {
				require.NotContains(t, generated, forbidden)
			}
			require.Contains(t, generated, "errCodeNilPtr")
		}
	})

	t.Run("parsed_builtin_int_no_shadow", func(t *testing.T) {
		const src = `package shadow

// ENUM(Zero, One)
type parsed int

// ENUM(Zero, One)
type parsedNum int

// ENUM(Zero, One)
type intErr int

// ENUM(Zero, One)
type value int

// ENUM(Zero, One)
type v int

// ENUM(Zero, One)
type err int

// ENUM(Zero, One)
type x int
`
		const testSrc = `package shadow

import (
	"errors"
	"strconv"
	"testing"
)

func checkEnum[T interface {
	~int
}](t *testing.T, name string, zero, one T, scan func(*T, any) error, nilPtrErr error, nullInt bool) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		dst := one
		if err := scan(&dst, nil); err != nil || dst != 0 {
			t.Fatalf("Scan(nil) = %d, %v; want 0, nil", dst, err)
		}
		if err := scan(&dst, int64(2)); err != nil || dst != 2 {
			t.Fatalf("Scan(int64(2)) = %d, %v; want 2, nil", dst, err)
		}
		if err := scan(&dst, uint64(3)); err != nil || dst != 3 {
			t.Fatalf("Scan(uint64(3)) = %d, %v; want 3, nil", dst, err)
		}
		if err := scan(&dst, float64(4.5)); err != nil || dst != 4 {
			t.Fatalf("Scan(float64(4.5)) = %d, %v; want 4, nil", dst, err)
		}
		if err := scan(&dst, "Zero"); err != nil || dst != zero {
			t.Fatalf("Scan(\"Zero\") = %d, %v; want %d, nil", dst, err, zero)
		}
		dst = one
		if err := scan(&dst, "bogus"); err == nil || dst != one {
			t.Fatalf("Scan(\"bogus\") = %d, %v; want error and unchanged receiver %d", dst, err, one)
		}
		if err := scan(&dst, (*int64)(nil)); !errors.Is(err, nilPtrErr) {
			t.Fatalf("Scan((*int64)(nil)) err = %v; want %v", err, nilPtrErr)
		}
		if nullInt {
			if err := scan(&dst, "42"); err != nil || dst != 42 {
				t.Fatalf("Scan(\"42\") = %d, %v; want 42, nil", dst, err)
			}
			dst = one
			if err := scan(&dst, "99999999999999999999999"); !errors.Is(err, strconv.ErrRange) || dst != one {
				t.Fatalf("Scan(overflow) = %d, %v; want ErrRange and unchanged receiver %d", dst, err, one)
			}
		}
	})
}

func TestShadowScan(t *testing.T) {
	const nullInt = NULL_INT
	checkEnum(t, "parsed", ParsedZero, ParsedOne, func(p *parsed, val any) error { return p.Scan(val) }, errparsedNilPtr, nullInt)
	checkEnum(t, "parsedNum", ParsedNumZero, ParsedNumOne, func(p *parsedNum, val any) error { return p.Scan(val) }, errparsedNumNilPtr, nullInt)
	checkEnum(t, "intErr", IntErrZero, IntErrOne, func(p *intErr, val any) error { return p.Scan(val) }, errintErrNilPtr, nullInt)
	checkEnum(t, "value", ValueZero, ValueOne, func(p *value, val any) error { return p.Scan(val) }, errvalueNilPtr, nullInt)
	checkEnum(t, "v", VZero, VOne, func(p *v, val any) error { return p.Scan(val) }, errvNilPtr, nullInt)
	checkEnum(t, "err", ErrZero, ErrOne, func(p *err, val any) error { return p.Scan(val) }, errerrNilPtr, nullInt)
	checkEnum(t, "x", XZero, XOne, func(p *x, val any) error { return p.Scan(val) }, errxNilPtr, nullInt)
}
`
		const nullTestSrc = `package shadow

import "testing"

func TestNullShadowScan(t *testing.T) {
	var np Nullparsed
	var nn NullparsedNum
	var ni NullintErr
	var nval Nullvalue
	var nv Nullv
	var nerr Nullerr
	var nx Nullx
	for name, s := range map[string]interface{ Scan(any) error }{
		"parsed":    &np,
		"parsedNum": &nn,
		"intErr":    &ni,
		"value":     &nval,
		"v":         &nv,
		"err":       &nerr,
		"x":         &nx,
	} {
		if err := s.Scan(nil); err != nil {
			t.Fatalf("Null%s.Scan(nil) err = %v", name, err)
		}
	}
}
`
		for _, mode := range []struct {
			name    string
			option  Option
			nullInt bool
		}{
			{"sql", WithSQLDriver(), false},
			{"sqlnullint", WithSQLNullInt(), true},
		} {
			t.Run(mode.name, func(t *testing.T) {
				g := NewGenerator(mode.option)
				f, err := parser.ParseFile(g.fileSet, "shadow.go", src, parser.ParseComments)
				require.NoError(t, err)
				out, err := g.Generate(f)
				require.NoError(t, err)
				generated := string(out)
				require.Contains(t, generated, "Scan(_value any)")
				require.Contains(t, generated, "switch _v := value.(type)")
				require.Contains(t, generated, "(_err error)")
				require.Contains(t, generated, "(_x *x) Scan(")
				if mode.nullInt {
					require.Contains(t, generated, "*x = parsed(parsedNum)")
					require.Contains(t, generated, "*x = parsedNum(_parsedNum)")
					require.Contains(t, generated, "*x = intErr(parsedNum)")
				}

				dir := t.TempDir()
				files := map[string]string{
					"go.mod":         "module shadow\n\ngo 1.26.0\n",
					"shadow.go":      src,
					"shadow_enum.go": generated,
					"shadow_test.go": strings.ReplaceAll(testSrc, "NULL_INT", fmt.Sprint(mode.nullInt)),
				}
				if mode.nullInt {
					files["null_shadow_test.go"] = nullTestSrc
				}
				for name, contents := range files {
					require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600))
				}
				vetCmd := exec.CommandContext(t.Context(), "go", "vet", "./...")
				vetCmd.Dir = dir
				vetCmd.Env = append(vetCmd.Environ(), "GOWORK=off")
				vetResult, err := vetCmd.CombinedOutput()
				require.NoError(t, err, "%s", vetResult)

				cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
				cmd.Dir = dir
				cmd.Env = append(cmd.Environ(), "GOWORK=off")
				result, err := cmd.CombinedOutput()
				require.NoError(t, err, "%s", result)
			})
		}
	})

	t.Run("string_enum_no_shadow_and_preserve_receiver", func(t *testing.T) {
		const src = `package shadowstr

// ENUM(Zero=1, One=2)
type value string

// ENUM(Zero=1, One=2)
type v string

// ENUM(Zero=1, One=2)
type err string

// ENUM(Zero=1, One=2)
type x string

// ENUM(Zero=1, One=2)
type parsed string

// ENUM(Zero=1, One=2)
type val string
`
		const testSrc = `package shadowstr

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func checkStrEnum[T interface {
	~string
}](t *testing.T, name string, zero, one T, scan func(*T, any) error, nilPtrErr error, scanInt bool) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		strZero := "Zero"
		strBogus := "bogus"

		dst := one
		if err := scan(&dst, nil); err != nil || dst != "" {
			t.Fatalf("Scan(nil) = %q, %v; want \"\", nil", dst, err)
		}
		if err := scan(&dst, "Zero"); err != nil || dst != zero {
			t.Fatalf("Scan(\"Zero\") = %q, %v; want %q, nil", dst, err, zero)
		}
		if err := scan(&dst, []byte("One")); err != nil || dst != one {
			t.Fatalf("Scan([]byte(\"One\")) = %q, %v; want %q, nil", dst, err, one)
		}
		if err := scan(&dst, &strZero); err != nil || dst != zero {
			t.Fatalf("Scan(&strZero) = %q, %v; want %q, nil", dst, err, zero)
		}

		dst = one
		if err := scan(&dst, (*string)(nil)); !errors.Is(err, nilPtrErr) || dst != one {
			t.Fatalf("Scan((*string)(nil)) = %q, %v; want %q, %v", dst, err, one, nilPtrErr)
		}
		for label, input := range map[string]any{
			"bogus string": "bogus",
			"bogus bytes":  []byte("bogus"),
			"bogus ptr":    &strBogus,
			"invalid type": true,
		} {
			dst = one
			if err := scan(&dst, input); err == nil || dst != one {
				t.Fatalf("Scan(%s) = %q, %v; want error and unchanged receiver %q", label, dst, err, one)
			}
		}

		if scanInt {
			intOne := 1
			int64Two := int64(2)
			uintOne := uint(1)
			uint64Two := uint64(2)
			float64One := float64(1)

			for _, tc := range []struct {
				label string
				input any
				want  T
			}{
				{"int64(2)", int64(2), one},
				{"int(1)", int(1), zero},
				{"uint(2)", uint(2), one},
				{"uint64(1)", uint64(1), zero},
				{"float64(2)", float64(2), one},
				{"string 1", "1", zero},
				{"bytes 2", []byte("2"), one},
				{"*int", &intOne, zero},
				{"*int64", &int64Two, one},
				{"*uint", &uintOne, zero},
				{"*uint64", &uint64Two, one},
				{"*float64", &float64One, zero},
			} {
				dst = ""
				if err := scan(&dst, tc.input); err != nil || dst != tc.want {
					t.Fatalf("Scan(%s) = %q, %v; want %q, nil", tc.label, dst, err, tc.want)
				}
			}

			for _, tc := range []struct {
				label   string
				input   any
				wantErr error
			}{
				{"int64(999)", int64(999), nil},
				{"int(999)", int(999), nil},
				{"string 999", "999", nil},
				{"bytes 999", []byte("999"), nil},
				{"string overflow", "99999999999999999999999", strconv.ErrRange},
				{"float64(1.5)", float64(1.5), strconv.ErrRange},
				{"uint64 overflow", uint64(math.MaxInt64) + 1, strconv.ErrRange},
				{"(*int)(nil)", (*int)(nil), nilPtrErr},
				{"(*int64)(nil)", (*int64)(nil), nilPtrErr},
				{"(*uint)(nil)", (*uint)(nil), nilPtrErr},
				{"(*uint64)(nil)", (*uint64)(nil), nilPtrErr},
				{"(*float64)(nil)", (*float64)(nil), nilPtrErr},
			} {
				dst = one
				err := scan(&dst, tc.input)
				if err == nil || dst != one {
					t.Fatalf("Scan(%s) = %q, %v; want error and unchanged receiver %q", tc.label, dst, err, one)
				}
				if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
					t.Fatalf("Scan(%s) err = %v; want %v", tc.label, err, tc.wantErr)
				}
			}
		}
	})
}

func TestShadowStrScan(t *testing.T) {
	const scanInt = SCAN_INT
	checkStrEnum(t, "value", ValueZero, ValueOne, func(p *value, val any) error { return p.Scan(val) }, errvalueNilPtr, scanInt)
	checkStrEnum(t, "v", VZero, VOne, func(p *v, val any) error { return p.Scan(val) }, errvNilPtr, scanInt)
	checkStrEnum(t, "err", ErrZero, ErrOne, func(p *err, val any) error { return p.Scan(val) }, errerrNilPtr, scanInt)
	checkStrEnum(t, "x", XZero, XOne, func(p *x, val any) error { return p.Scan(val) }, errxNilPtr, scanInt)
	checkStrEnum(t, "parsed", ParsedZero, ParsedOne, func(p *parsed, val any) error { return p.Scan(val) }, errparsedNilPtr, scanInt)
	checkStrEnum(t, "val", ValZero, ValOne, func(p *val, val any) error { return p.Scan(val) }, errvalNilPtr, scanInt)
}
`
		const nullTestSrc = `package shadowstr

import "testing"

func checkNullStrEnum[T ~string](t *testing.T, name string, one T, scan func(any) error, get func() (T, bool)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		if err := scan("One"); err != nil {
			t.Fatalf("Scan(\"One\") err = %v", err)
		}
		if got, valid := get(); !valid || got != one {
			t.Fatalf("after Scan(\"One\") got (%q, %v); want (%q, true)", got, valid, one)
		}
		if err := scan("bogus"); err == nil {
			t.Fatal("Scan(\"bogus\") expected error")
		}
		if got, valid := get(); valid || got != one {
			t.Fatalf("after Scan(\"bogus\") got (%q, %v); want (%q, false)", got, valid, one)
		}
		if err := scan(nil); err != nil {
			t.Fatalf("Scan(nil) err = %v", err)
		}
		if got, valid := get(); valid || got != "" {
			t.Fatalf("after Scan(nil) got (%q, %v); want (\"\", false)", got, valid)
		}
	})
}

func TestNullShadowStrScan(t *testing.T) {
	var nvalue Nullvalue
	checkNullStrEnum(t, "value", ValueOne, nvalue.Scan, func() (value, bool) { return nvalue.value, nvalue.Valid })
	var nv Nullv
	checkNullStrEnum(t, "v", VOne, nv.Scan, func() (v, bool) { return nv.v, nv.Valid })
	var nerr Nullerr
	checkNullStrEnum(t, "err", ErrOne, nerr.Scan, func() (err, bool) { return nerr.err, nerr.Valid })
	var nx Nullx
	checkNullStrEnum(t, "x", XOne, nx.Scan, func() (x, bool) { return nx.x, nx.Valid })
	var nparsed Nullparsed
	checkNullStrEnum(t, "parsed", ParsedOne, nparsed.Scan, func() (parsed, bool) { return nparsed.parsed, nparsed.Valid })
	var nval Nullval
	checkNullStrEnum(t, "val", ValOne, nval.Scan, func() (val, bool) { return nval.val, nval.Valid })
}
`
		for _, mode := range []struct {
			name    string
			option  Option
			scanInt bool
			hasNull bool
		}{
			{"sql", WithSQLDriver(), false, false},
			{"sqlint", WithSQLInt(), true, false},
			{"sqlnullint", WithSQLNullInt(), true, true},
		} {
			t.Run(mode.name, func(t *testing.T) {
				g := NewGenerator(mode.option)
				f, err := parser.ParseFile(g.fileSet, "shadow_str.go", src, parser.ParseComments)
				require.NoError(t, err)
				out, err := g.Generate(f)
				require.NoError(t, err)
				generated := string(out)
				require.Contains(t, generated, "Scan(_value any)")
				require.Contains(t, generated, "switch _v := value.(type)")
				require.Contains(t, generated, "(_err error)")
				require.Contains(t, generated, "(_x *x) Scan(")

				dir := t.TempDir()
				files := map[string]string{
					"go.mod":              "module shadowstr\n\ngo 1.26.0\n",
					"shadow_str.go":       src,
					"shadow_str_enum.go":  generated,
					"shadow_str_test.go":  strings.ReplaceAll(testSrc, "SCAN_INT", fmt.Sprint(mode.scanInt)),
				}
				if mode.hasNull {
					files["null_shadow_str_test.go"] = nullTestSrc
				}
				for name, contents := range files {
					require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600))
				}
				vetCmd := exec.CommandContext(t.Context(), "go", "vet", "./...")
				vetCmd.Dir = dir
				vetCmd.Env = append(vetCmd.Environ(), "GOWORK=off")
				vetResult, err := vetCmd.CombinedOutput()
				require.NoError(t, err, "%s", vetResult)

				cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
				cmd.Dir = dir
				cmd.Env = append(cmd.Environ(), "GOWORK=off")
				result, err := cmd.CombinedOutput()
				require.NoError(t, err, "%s", result)
			})
		}
	})
}
