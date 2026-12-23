package generator

import (
	"fmt"
	"go/parser"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeNumericEnum(name, typ string, pairs ...any) Enum {
	e := Enum{Name: name, Type: typ}
	for i := 0; i < len(pairs); i += 2 {
		valName := pairs[i].(string)
		if valName == skipHolder {
			e.Values = append(e.Values, EnumValue{Name: skipHolder, RawName: skipHolder, PrefixedName: skipHolder, ValueInt: pairs[i+1]})
			continue
		}
		e.Values = append(e.Values, EnumValue{
			Name:         valName,
			RawName:      valName,
			PrefixedName: name + valName,
			ValueStr:     valName,
			ValueInt:     pairs[i+1],
		})
	}
	return e
}

func makeContiguousEnum(name, typ string, start any, count int) Enum {
	e := Enum{Name: name, Type: typ}
	for i := range count {
		valName := fmt.Sprintf("V%d", i)
		var v any
		switch s := start.(type) {
		case uint64:
			v = s + uint64(i)
		case int64:
			v = s + int64(i)
		case int:
			v = int64(s) + int64(i)
		default:
			panic(fmt.Sprintf("unsupported start type %T", start))
		}
		e.Values = append(e.Values, EnumValue{
			Name:         valName,
			RawName:      valName,
			PrefixedName: name + valName,
			ValueStr:     valName,
			ValueInt:     v,
		})
	}
	return e
}

func TestNumericLookupSpecStrategies(t *testing.T) {
	t.Run("empty enum falls back to map", func(t *testing.T) {
		e := makeNumericEnum("Empty", "int", "_", int64(0))
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyMap, got.Strategy)
		assert.Equal(t, 0, got.Count)
	})

	t.Run("single value contiguous", func(t *testing.T) {
		e := makeNumericEnum("Single", "int", "Only", int64(42))
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyContiguous, got.Strategy)
		assert.Equal(t, 1, got.Count)
		assert.Equal(t, "SingleOnly", got.MinConst)
		assert.Equal(t, "SingleOnly", got.MaxConst)
	})

	t.Run("large contiguous enum has no upper cutoff", func(t *testing.T) {
		e := makeContiguousEnum("Big", "int", 0, 20)
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyContiguous, got.Strategy)
		assert.Equal(t, 20, got.Count)
		assert.Equal(t, "uint8", got.IndexType)
		assert.True(t, got.MinIsZero)
		assert.True(t, got.CheckMin)
		assert.True(t, got.CheckMax)
		assert.False(t, got.NeedsWiden)
	})

	t.Run("contiguous negative range", func(t *testing.T) {
		e := makeContiguousEnum("Neg", "int", -5, 4)
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyContiguous, got.Strategy)
		assert.False(t, got.MinIsZero)
		assert.True(t, got.CheckMin)
		assert.True(t, got.CheckMax)
		assert.Equal(t, "NegV0", got.MinConst)
		assert.Equal(t, "NegV3", got.MaxConst)
	})

	t.Run("all integer widths boundary checks and widening", func(t *testing.T) {
		widths := []struct {
			typ        string
			start      any
			count      int
			checkMin   bool
			checkMax   bool
			needsWiden bool
		}{
			{"int", int64(0), 4, true, true, false},
			{"int8", int64(math.MinInt8), 256, false, false, true},
			{"int8", int64(0), 128, true, false, true},
			{"int8", int64(0), 127, true, true, false},
			{"int8", int64(math.MinInt8), 4, false, true, false},
			{"int16", int64(math.MinInt16), 3, false, true, false},
			{"int16", int64(math.MaxInt16 - 2), 3, true, false, false},
			{"int32", int64(math.MinInt32), 3, false, true, false},
			{"rune", int64(math.MaxInt32 - 2), 3, true, false, false},
			{"int64", int64(math.MinInt64), 3, false, true, false},
			{"int64", int64(math.MaxInt64 - 2), 3, true, false, false},
			{"uint", uint64(0), 4, false, true, false},
			{"uintptr", uint64(0), 4, false, true, false},
			{"uint8", uint64(0), 256, false, false, true},
			{"uint8", uint64(0), 255, false, true, false},
			{"byte", int64(0), 256, false, false, true}, // parseEnum uses int64 for "byte"
			{"uint16", uint64(0), 4, false, true, false},
			{"uint16", uint64(math.MaxUint16 - 2), 3, true, false, false},
			{"uint32", uint64(math.MaxUint32 - 2), 3, true, false, false},
			{"uint64", uint64(math.MaxUint64 - 2), 3, true, false, false},
		}
		for _, tc := range widths {
			t.Run(fmt.Sprintf("%s_%v_%d", tc.typ, tc.start, tc.count), func(t *testing.T) {
				e := makeContiguousEnum("W", tc.typ, tc.start, tc.count)
				got := numericLookupSpec(e, false, false)
				assert.Equal(t, numericStrategyContiguous, got.Strategy)
				assert.Equal(t, tc.checkMin, got.CheckMin)
				assert.Equal(t, tc.checkMax, got.CheckMax)
				assert.Equal(t, tc.needsWiden, got.NeedsWiden)
			})
		}
	})

	t.Run("index type upgrades to uint16 above 255 bytes", func(t *testing.T) {
		e := Enum{Name: "Long", Type: "int"}
		for i := range 30 {
			name := fmt.Sprintf("LongValueName_%02d", i)
			e.Values = append(e.Values, EnumValue{Name: name, RawName: name, PrefixedName: "Long" + name, ValueInt: int64(i)})
		}
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyContiguous, got.Strategy)
		assert.Equal(t, "uint16", got.IndexType)
	})

	t.Run("dense_slots out-of-order contiguous sets HasHoles false", func(t *testing.T) {
		e := makeNumericEnum("Buggy", "uint", "A", uint64(0), "B", uint64(2), "C", uint64(1))
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyDenseSlots, got.Strategy)
		assert.Equal(t, "uint8", got.SlotType)
		assert.Equal(t, 3, got.Span)
		assert.False(t, got.HasHoles)
		assert.True(t, got.MinIsZero)
		assert.False(t, got.CheckMin)
		assert.True(t, got.CheckMax)
		assert.Equal(t, "BuggyA", got.MinConst)
		assert.Equal(t, "BuggyB", got.MaxConst)
	})

	t.Run("dense_slots non-zero min uses decimal offsets without self-subtraction", func(t *testing.T) {
		e := makeNumericEnum("Shifted", "int", "A", int64(10), "B", int64(12), "C", int64(15))
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyDenseSlots, got.Strategy)
		assert.Equal(t, "uint8", got.SlotType)
		assert.Equal(t, 6, got.Span)
		assert.True(t, got.HasHoles)
		assert.False(t, got.MinIsZero)
		assert.Equal(t, "x-ShiftedA", got.SlotIndexExpr)
		assert.Equal(t, "0", got.Entries[0].SlotKey)
		assert.Equal(t, "2", got.Entries[1].SlotKey)
		assert.Equal(t, "5", got.Entries[2].SlotKey)
	})

	t.Run("dense_slots int8 full span widens slot index", func(t *testing.T) {
		e := Enum{Name: "WideI8", Type: "int8"}
		for i := range 32 {
			v := int64(-128 + i*8)
			if i == 31 {
				v = 127
			}
			n := fmt.Sprintf("V%d", i)
			e.Values = append(e.Values, EnumValue{Name: n, RawName: n, PrefixedName: "WideI8" + n, ValueInt: v})
		}
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyDenseSlots, got.Strategy)
		assert.Equal(t, 256, got.Span)
		assert.True(t, got.NeedsWiden)
		assert.False(t, got.CheckMin)
		assert.False(t, got.CheckMax)
		assert.Equal(t, "", got.InRangeExpr)
		assert.Equal(t, "int(x)-int(WideI8V0)", got.SlotIndexExpr)
	})

	t.Run("dense_slots uint16 slots for span 257..1024 with >= half density", func(t *testing.T) {
		e := Enum{Name: "Dense16", Type: "int"}
		for i := range 200 {
			n := fmt.Sprintf("V%d", i)
			e.Values = append(e.Values, EnumValue{Name: n, RawName: n, PrefixedName: "Dense16" + n, ValueInt: int64(i * 2)})
		}
		got := numericLookupSpec(e, false, false)
		assert.Equal(t, numericStrategyDenseSlots, got.Strategy)
		assert.Equal(t, "uint16", got.SlotType)
		assert.Equal(t, 399, got.Span)
		assert.True(t, got.HasHoles)
	})

	t.Run("density rejection and N=8 vs N=9 sparse cutoff", func(t *testing.T) {
		// 8 sparse values outside dense_slots span -> small_array
		e8 := makeNumericEnum("Sparse8", "int",
			"A", int64(0), "B", int64(100), "C", int64(200), "D", int64(300),
			"E", int64(400), "F", int64(500), "G", int64(600), "H", int64(1200),
		)
		got8 := numericLookupSpec(e8, false, false)
		assert.Equal(t, numericStrategySmallArray, got8.Strategy)

		// 9 sparse values outside dense_slots span -> map
		e9 := makeNumericEnum("Sparse9", "int",
			"A", int64(0), "B", int64(100), "C", int64(200), "D", int64(300),
			"E", int64(400), "F", int64(500), "G", int64(600), "H", int64(700),
			"I", int64(1200),
		)
		got9 := numericLookupSpec(e9, false, false)
		assert.Equal(t, numericStrategyMap, got9.Strategy)

		// Span > 8*N within 256 -> rejected by dense_slots, falls to small_array for N<=8
		tooSparse := makeNumericEnum("TooSparse", "int", "A", int64(0), "B", int64(20))
		gotTooSparse := numericLookupSpec(tooSparse, false, false)
		assert.Equal(t, numericStrategySmallArray, gotTooSparse.Strategy)

		// Span > 2*N in uint16 tier (257..1024) -> rejected by dense_slots, N=10 -> map
		e10 := makeContiguousEnum("TooSparse16", "int", 0, 9)
		e10.Values = append(e10.Values, EnumValue{Name: "Far", RawName: "Far", PrefixedName: "TooSparse16Far", ValueInt: int64(300)})
		got10 := numericLookupSpec(e10, false, false)
		assert.Equal(t, numericStrategyMap, got10.Strategy)
	})

	t.Run("non-builtin and float types fall back to map", func(t *testing.T) {
		for _, typ := range []string{"float32", "float64", "CustomType"} {
			e8 := makeContiguousEnum("F8", typ, 0, 8)
			assert.Equal(t, numericStrategyMap, numericLookupSpec(e8, false, false).Strategy, typ)

			e9 := makeContiguousEnum("F9", typ, 0, 9)
			assert.Equal(t, numericStrategyMap, numericLookupSpec(e9, false, false).Strategy, typ)
		}

		// Distinct int64 literals that collapse to the same float32 must keep map's compile-time check.
		collapseF32 := makeNumericEnum("CollapseF32", "float32", "A", int64(16777216), "B", int64(16777217))
		assert.Equal(t, numericStrategyMap, numericLookupSpec(collapseF32, false, false).Strategy)
	})

	t.Run("duplicate values and out-of-range fixed-width values fall back to map", func(t *testing.T) {
		dupInt := makeNumericEnum("Dup", "int", "A", int64(1), "B", int64(1))
		assert.Equal(t, numericStrategyMap, numericLookupSpec(dupInt, false, false).Strategy)

		dupFloat := makeNumericEnum("DupF", "float64", "A", int64(1), "B", int64(1))
		assert.Equal(t, numericStrategyMap, numericLookupSpec(dupFloat, false, false).Strategy)

		oobU8 := makeNumericEnum("OOBU8", "uint8", "A", uint64(300))
		assert.Equal(t, numericStrategyMap, numericLookupSpec(oobU8, false, false).Strategy)

		oobI8 := makeNumericEnum("OOBI8", "int8", "A", int64(200))
		assert.Equal(t, numericStrategyMap, numericLookupSpec(oobI8, false, false).Strategy)
	})
}

func TestParseLookupSpec(t *testing.T) {
	t.Run("empty enum returns UseArray false", func(t *testing.T) {
		assert.False(t, parseLookupSpec(Enum{Name: "E", Type: "int"}, false, false, false).UseArray)
		assert.False(t, parseLookupSpec(Enum{Name: "E", Type: "string"}, false, false, false).UseArray)
	})

	t.Run("numeric N=8 vs N=9 cutoff and lowercase deduplication", func(t *testing.T) {
		e4 := makeContiguousEnum("Mixed4", "int", 0, 4)
		// 4 mixed-case without lower -> 4 entries (array)
		assert.True(t, parseLookupSpec(e4, false, false, false).UseArray)
		// 4 mixed-case with lower -> 8 entries (array)
		p4Lower := parseLookupSpec(e4, true, false, false)
		assert.True(t, p4Lower.UseArray)
		assert.Len(t, p4Lower.Entries, 8)
		// 4 mixed-case with forceLower + lower -> deduplicated to 4 entries (array)
		p4Force := parseLookupSpec(e4, true, true, false)
		assert.True(t, p4Force.UseArray)
		assert.Len(t, p4Force.Entries, 4)

		e5 := makeContiguousEnum("Mixed5", "int", 0, 5)
		// 5 mixed-case without lower -> 5 entries (array)
		assert.True(t, parseLookupSpec(e5, false, false, false).UseArray)
		// 5 mixed-case with lower -> 10 entries > 8 -> map
		assert.False(t, parseLookupSpec(e5, true, false, false).UseArray)

		e8 := makeContiguousEnum("Exact8", "int", 0, 8)
		assert.True(t, parseLookupSpec(e8, false, false, false).UseArray)

		e9 := makeContiguousEnum("Exact9", "int", 0, 9)
		assert.False(t, parseLookupSpec(e9, false, false, false).UseArray)
	})

	t.Run("numeric duplicate lowercase preserves last-write-wins", func(t *testing.T) {
		e := Enum{
			Name: "DupName",
			Type: "int",
			Values: []EnumValue{
				{Name: "Foo", RawName: "Foo", PrefixedName: "DupNameFoo", ValueInt: int64(0)},
				{Name: "FOO", RawName: "FOO", PrefixedName: "DupNameFOO", ValueInt: int64(1)},
			},
		}
		got := parseLookupSpec(e, true, false, false)
		assert.True(t, got.UseArray)
		// Entries: "Foo"->Foo, "foo"->FOO (overwritten), "FOO"->FOO
		assert.Len(t, got.Entries, 3)
		assert.Equal(t, `"foo"`, got.Entries[1].KeyExpr)
		assert.Equal(t, "DupNameFOO", got.Entries[1].ValueExpr)
	})

	t.Run("string enum cutoff, StringDirect, and duplicates", func(t *testing.T) {
		makeStr := func(vals ...string) Enum {
			e := Enum{Name: "S", Type: "string"}
			for i, v := range vals {
				e.Values = append(e.Values, EnumValue{
					Name:         fmt.Sprintf("V%d", i),
					RawName:      v,
					PrefixedName: fmt.Sprintf("SV%d", i),
					ValueStr:     v,
				})
			}
			return e
		}

		// Already-lowercase 8 strings with --lower -> StringDirect=true, 8 entries -> array
		lower8 := makeStr("a", "b", "c", "d", "e", "f", "g", "h")
		pLower8 := parseLookupSpec(lower8, true, false, false)
		assert.True(t, pLower8.UseArray)
		assert.True(t, pLower8.StringDirect)
		assert.Len(t, pLower8.Entries, 8)

		// Mixed-case 4 strings with --lower -> StringDirect=false, 8 entries -> array
		mixed4 := makeStr("Alpha", "Beta", "Gamma", "Delta")
		pMixed4 := parseLookupSpec(mixed4, true, false, false)
		assert.True(t, pMixed4.UseArray)
		assert.False(t, pMixed4.StringDirect)
		assert.Len(t, pMixed4.Entries, 8)

		// Mixed-case 5 strings with --lower -> 10 entries -> map
		mixed5 := makeStr("Alpha", "Beta", "Gamma", "Delta", "Epsilon")
		assert.False(t, parseLookupSpec(mixed5, true, false, false).UseArray)

		// 9 lowercase strings -> map
		lower9 := makeStr("a", "b", "c", "d", "e", "f", "g", "h", "i")
		assert.False(t, parseLookupSpec(lower9, false, false, false).UseArray)

		// Duplicate string keys fall back to map
		dupStr := makeStr("Alpha", "alpha")
		assert.False(t, parseLookupSpec(dupStr, true, false, false).UseArray)
	})
}

func TestIsolatedLookupGenerationAndFlags(t *testing.T) {
	t.Run("isolated single-enum files across all strategies", func(t *testing.T) {
		cases := []struct {
			name     string
			src      string
			opts     []Option
			contains []string
			absent   []string
		}{
			{
				name:     "contiguous single",
				src:      "package p\n// ENUM(Only)\ntype Single int\n",
				contains: []string{"if x == SingleOnly {", "return _SingleName", "return x == SingleOnly", "var _SingleValue = [...]struct"},
				absent:   []string{"_SingleIndex", "_SingleMap"},
			},
			{
				name:     "contiguous full-width uint8 omits fmt when noparse",
				src:      buildContiguousSource("FullU8", "uint8", 0, 256),
				opts:     []Option{WithNoParse()},
				contains: []string{"var _FullU8Index = [...]uint16{", "idx := int(x)", "return true"},
				absent:   []string{`"fmt"`, "_FullU8Map", "if x <", "if x >"},
			},
			{
				name:     "dense_slots zero-based",
				src:      "package p\n// ENUM(A=0, B=1, C=4)\ntype Holey int\n",
				contains: []string{"var _HoleyIndex = [...]uint8", "var _HoleySlots = [5]uint8{", "HoleyA: 1,"},
				absent:   []string{"_HoleyMap"},
			},
			{
				name:     "dense_slots non-zero min",
				src:      "package p\n// ENUM(A=10, B=12, C=15)\ntype Off int\n",
				contains: []string{"var _OffSlots = [6]uint8{", "0: 1,", "2: 2,", "5: 3,", "_OffSlots[x-OffA]"},
			},
			{
				name:     "map fallback float64",
				src:      "package p\n// ENUM(Zero, One)\ntype F float64\n",
				contains: []string{"var _FMap = map[F]string{", `fmt.Sprintf("F(%g)", x)`},
				absent:   []string{"_FEntries", "_FIndex"},
			},
			{
				name:     "small_array sparse int",
				src:      "package p\n// ENUM(A=0, B=1000)\ntype SparseSmall int\n",
				contains: []string{"var _SparseSmallEntries = [...]struct", `fmt.Sprintf("SparseSmall(%d)", x)`},
				absent:   []string{"_SparseSmallMap", "_SparseSmallIndex"},
			},
			{
				name:     "map fallback >8 sparse",
				src:      "package p\n// ENUM(A=0,B=100,C=200,D=300,E=400,F=500,G=600,H=700,I=1200)\ntype Sparse int\n",
				contains: []string{"var _SparseMap = map[Sparse]string{", "var _SparseValue = map[string]Sparse{"},
			},
			{
				name:     "string <=8 direct",
				src:      "package p\n// ENUM(alpha, beta, gamma)\ntype S string\n",
				contains: []string{"var _SValue = [...]S{", "SAlpha,"},
				absent:   []string{"map[string]S"},
			},
			{
				name:     "string <=8 mixed-case lower",
				src:      "package p\n// ENUM(Alpha, Beta)\ntype S string\n",
				opts:     []Option{WithLowercaseVariant()},
				contains: []string{"var _SValue = [...]struct {", `"alpha", SAlpha`},
				absent:   []string{`"strings"`},
			},
			{
				name:     "string <=8 mixed-case noparse nocase",
				src:      "package p\n// ENUM(Alpha, Beta)\ntype S string\n",
				opts:     []Option{WithNoParse(), WithCaseInsensitiveParse()},
				contains: []string{"var _SValue = [...]string{", `"Alpha"`, `"alpha"`},
				absent:   []string{"func ParseS", "func parseS", `"strings"`, "strings.ToLower"},
			},
			{
				name:     "string >8 map nocase",
				src:      "package p\n// ENUM(a,b,c,d,e,f,g,h,i)\ntype BigS string\n",
				opts:     []Option{WithNoParse(), WithCaseInsensitiveParse()},
				contains: []string{"var _BigSValue = map[string]BigS{"},
				absent:   []string{"func ParseBigS", "func parseBigS", `"strings"`, "strings.ToLower"},
			},
			{
				name:     "string >8 map nocase with parse",
				src:      "package p\n// ENUM(a,b,c,d,e,f,g,h,i)\ntype BigS string\n",
				opts:     []Option{WithCaseInsensitiveParse()},
				contains: []string{"var _BigSValue = map[string]BigS{", "strings.ToLower(string(x))"},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				f, err := parser.ParseFile(g.fileSet, "test.go", tc.src, parser.ParseComments)
				require.NoError(t, err)
				out, err := g.Generate(f)
				require.NoError(t, err)
				s := string(out)
				for _, want := range tc.contains {
					assert.Contains(t, s, want)
				}
				for _, avoid := range tc.absent {
					assert.NotContains(t, s, avoid)
				}
			})
		}
	})

	t.Run("mixed numeric and string enums with interacting flags", func(t *testing.T) {
		src := `package mixed
// ENUM(One, Two, Three)
type SmallNum int
// ENUM(Alpha, Beta, Gamma)
type SmallStr string
// ENUM(A,B,C,D,E,F,G,H,I,J)
type BigStr string
`
		combos := []struct {
			name     string
			opts     []Option
			contains []string
			absent   []string
		}{
			{"noparse+sql", []Option{WithNoParse(), WithSQLDriver()}, nil, nil},
			{"noparse+sqlint+sqlnullint", []Option{WithNoParse(), WithSQLInt(), WithSQLNullInt()}, nil, nil},
			{
				name:     "noparse+sqlnullstr+marshal+flag",
				opts:     []Option{WithNoParse(), WithSQLNullStr(), WithMarshal(), WithFlag()},
				contains: []string{"func parseSmallNum(", "func parseSmallStr(", "func parseBigStr("},
				absent:   []string{"func ParseSmallNum(", "func ParseSmallStr(", "func ParseBigStr("},
			},
			{"noparse+nocase+forcelower+names+values", []Option{WithNoParse(), WithCaseInsensitiveParse(), WithForceLower(), WithNames(), WithValues()}, nil, nil},
			{"mustparse+nocase+forceupper+marshal", []Option{WithMustParse(), WithCaseInsensitiveParse(), WithForceUpper(), WithMarshal()}, nil, nil},
		}
		for _, tc := range combos {
			t.Run(tc.name, func(t *testing.T) {
				g := NewGenerator(tc.opts...)
				f, err := parser.ParseFile(g.fileSet, "mixed.go", src, parser.ParseComments)
				require.NoError(t, err)
				out, err := g.Generate(f)
				require.NoError(t, err)
				require.NotEmpty(t, out)
				outStr := string(out)
				for _, s := range tc.contains {
					assert.Contains(t, outStr, s)
				}
				for _, s := range tc.absent {
					assert.NotContains(t, outStr, s)
				}
			})
		}
	})
}

func buildContiguousSource(typeName, baseType string, start int, count int) string {
	var b strings.Builder
	b.WriteString("package p\n// ENUM(")
	for i := range count {
		if i > 0 {
			b.WriteString(", ")
		}
		if i == 0 {
			fmt.Fprintf(&b, "V%d=%d", i, start)
		} else {
			fmt.Fprintf(&b, "V%d", i)
		}
	}
	fmt.Fprintf(&b, ")\ntype %s %s\n", typeName, baseType)
	return b.String()
}

func TestLookupRuntimeAndAllocsSubprocess(t *testing.T) {
	var b strings.Builder
	b.WriteString(`package lookups

type CustomSigned int8
type CustomFloat float64

// ENUM(Only=7)
type SingleInt int

// ENUM(A=0, B, C, D)
type ContigZero int

// ENUM(A=-3, B, C, D)
type ContigNeg int

// ENUM(A=20, B, C, D)
type ContigOffset uint

// ENUM(A=0, B, C, D)
type ByteEnum byte

// ENUM(A=-5, B, C)
type RuneEnum rune

// ENUM(Min=-9223372036854775808, Next=-9223372036854775807)
type MinI64 int64

// ENUM(Prev=18446744073709551614, Max=18446744073709551615)
type MaxU64 uint64

// ENUM(A=0, B=1, C=4, D=5)
type DenseZero int

// ENUM(A=10, B=12, C=15)
type DenseOffset int

// ENUM(A=-5, B=-2, C=3)
type DenseNeg int

// ENUM(A=0, B=100, C=2000)
type SparseSmall int

// ENUM(A=0, B=100, C=200, D=300, E=400, F=500, G=600, H=700, I=1200)
type SparseMap int

// ENUM(Zero, One)
type FloatEnum float64

// ENUM(Zero, One)
type CustomS CustomSigned

// ENUM(Zero, One)
type CustomF CustomFloat

// ENUM(A=0, B=2, C=4)
type s int

// ENUM(A=0, B=2000, C=4000)
type i int

// ENUM(Alpha, Beta)
type lowerName string

// ENUM(pending, running, completed, failed)
type SmallDirectStr string

// ENUM(Alpha, Beta, Gamma)
type SmallMixedStr string

// ENUM(V0, V1, V2, V3, V4, V5, V6, V7, V8)
type LargeStr string
`)

	// Full-width uint8 (0..255) named `idx` to also verify identifier-shadowing safety.
	b.WriteString("// ENUM(")
	for v := range 256 {
		if v > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "U%d", v)
	}
	b.WriteString(")\ntype idx uint8\n")

	// Full-width int8 (-128..127)
	b.WriteString("// ENUM(")
	for idxVal := range 256 {
		if idxVal > 0 {
			b.WriteString(", ")
		}
		if idxVal == 0 {
			b.WriteString("N0=-128")
		} else {
			fmt.Fprintf(&b, "N%d", idxVal)
		}
	}
	b.WriteString(")\ntype FullI8 int8\n")

	// int8 -100..100 contiguous (Count=201 > 127, NeedsWiden=true)
	b.WriteString("// ENUM(")
	for v := range 201 {
		if v > 0 {
			b.WriteString(", ")
		}
		if v == 0 {
			b.WriteString("M0=-100")
		} else {
			fmt.Fprintf(&b, "M%d", v)
		}
	}
	b.WriteString(")\ntype MidI8 int8\n")

	// int8 dense_slots across -128..127 with holes (32 values)
	b.WriteString("// ENUM(")
	for v := range 32 {
		if v > 0 {
			b.WriteString(", ")
		}
		val := -128 + v*8
		if v == 31 {
			val = 127
		}
		fmt.Fprintf(&b, "H%d=%d", v, val)
	}
	b.WriteString(")\ntype HoleyI8 int8\n")

	// uint16 dense_slots (200 values, span 399)
	b.WriteString("// ENUM(")
	for v := range 200 {
		if v > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "D%d=%d", v, v*2)
	}
	b.WriteString(")\ntype Dense16 int\n")

	input := b.String()
	g := NewGenerator(WithCaseInsensitiveParse(), WithMarshal())
	f, err := parser.ParseFile(g.fileSet, "lookups.go", input, parser.ParseComments)
	require.NoError(t, err)
	generated, err := g.Generate(f)
	require.NoError(t, err)

	// Separate subpackage to test numeric `type lowerName int` with --nocase.
	shadowInput := `package shadowint

// ENUM(Alpha, Beta)
type lowerName int
`
	sg := NewGenerator(WithCaseInsensitiveParse())
	sf, err := parser.ParseFile(sg.fileSet, "shadow.go", shadowInput, parser.ParseComments)
	require.NoError(t, err)
	shadowGen, err := sg.Generate(sf)
	require.NoError(t, err)

	// Separate subpackage to test out-of-order uint with --no-iota.
	noIotaInput := `package noiotapkg

// ENUM(B=2, A=0, C=1)
type OutOfOrder uint
`
	nig := NewGenerator(WithNoIota())
	nif, err := parser.ParseFile(nig.fileSet, "noiota.go", noIotaInput, parser.ParseComments)
	require.NoError(t, err)
	noIotaGen, err := nig.Generate(nif)
	require.NoError(t, err)

	noParseInput := `package noparsepkg

// ENUM(Alpha, Beta)
type MixedNoParse string

// ENUM(alpha, beta)
type DirectNoParse string

// ENUM(Alpha, Beta, Gamma, Delta, Epsilon)
type LargeMixedNoParse string

// ENUM(alpha, beta)
type strings string
`
	ng := NewGenerator(WithNoParse(), WithCaseInsensitiveParse())
	nf, err := parser.ParseFile(ng.fileSet, "noparse.go", noParseInput, parser.ParseComments)
	require.NoError(t, err)
	noParseGen, err := ng.Generate(nf)
	require.NoError(t, err)
	noParseTestSrc := `package noparsepkg

import "testing"

func TestStringsTypeNoParseNoCase(t *testing.T) {
	if !strings("alpha").IsValid() || strings("ALPHA").IsValid() || strings("nope").IsValid() {
		t.Fatalf("unexpected IsValid result for type strings string")
	}
}
`

	// Separate subpackage to compile-check --noparse --sqlnullstr --marshal --flag.
	mixedFlagsInput := `package mixedflags

// ENUM(One, Two, Three)
type SmallNum int

// ENUM(Alpha, Beta, Gamma)
type SmallStr string

// ENUM(A,B,C,D,E,F,G,H,I,J)
type BigStr string
`
	mg := NewGenerator(WithNoParse(), WithSQLNullStr(), WithMarshal(), WithFlag())
	mf, err := parser.ParseFile(mg.fileSet, "mixedflags.go", mixedFlagsInput, parser.ParseComments)
	require.NoError(t, err)
	mixedFlagsGen, err := mg.Generate(mf)
	require.NoError(t, err)

	// Separate subpackage to verify Unicode --forcelower --nocase --names consistency
	// across both array (N<=8) and map (N>=9) lookup strategies.
	unicodeInput := `package unicodecase

// ENUM(Ⱥ, B, İ)
type UniSmall int

// ENUM(a,b,c,d,e,f,g,h,Ⱥ)
type UniLarge int
`
	ug := NewGenerator(WithForceLower(), WithCaseInsensitiveParse(), WithNames())
	uf, err := parser.ParseFile(ug.fileSet, "unicodecase.go", unicodeInput, parser.ParseComments)
	require.NoError(t, err)
	unicodeGen, err := ug.Generate(uf)
	require.NoError(t, err)

	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "shadowint"), 0750))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "noiotapkg"), 0750))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "noparsepkg"), 0750))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "mixedflags"), 0750))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "unicodecase"), 0750))

	files := map[string]string{
		"go.mod":                       "module lookups\n\ngo 1.26.0\n",
		"lookups.go":                   input,
		"lookups_enum.go":              string(generated),
		"lookups_test.go":              lookupRuntimeTestSrc,
		"shadowint/shadow.go":          shadowInput,
		"shadowint/shadow_enum.go":     string(shadowGen),
		"noiotapkg/noiota.go":          noIotaInput,
		"noiotapkg/noiota_enum.go":     string(noIotaGen),
		"noparsepkg/noparse.go":        noParseInput,
		"noparsepkg/noparse_enum.go":   string(noParseGen),
		"noparsepkg/noparse_test.go":   noParseTestSrc,
		"mixedflags/mixedflags.go":     mixedFlagsInput,
		"mixedflags/mixedflags_enum.go": string(mixedFlagsGen),
		"unicodecase/unicodecase.go":     unicodeInput,
		"unicodecase/unicodecase_enum.go": string(unicodeGen),
	}
	for rel, contents := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, rel), []byte(contents), 0600))
	}

	vetCmd := exec.CommandContext(t.Context(), "go", "vet", "./...")
	vetCmd.Dir = dir
	vetCmd.Env = append(vetCmd.Environ(), "GOWORK=off")
	vetOut, err := vetCmd.CombinedOutput()
	require.NoError(t, err, "go vet failed:\n%s", string(vetOut))

	testCmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "./...")
	testCmd.Dir = dir
	testCmd.Env = append(testCmd.Environ(), "GOWORK=off")
	testOut, err := testCmd.CombinedOutput()
	require.NoError(t, err, "go test failed:\n%s", string(testOut))
}

const lookupRuntimeTestSrc = `package lookups

import (
	"fmt"
	"math"
	"testing"

	"lookups/mixedflags"
	"lookups/noiotapkg"
	"lookups/noparsepkg"
	"lookups/shadowint"
	"lookups/unicodecase"
)

func assertZeroAllocs(t *testing.T, name string, fn func()) {
	t.Helper()
	if allocs := testing.AllocsPerRun(20, fn); allocs != 0 {
		t.Fatalf("%s allocated %v times, want 0", name, allocs)
	}
}

func TestAllLookupTiersAndEdgeCases(t *testing.T) {
	if SingleIntOnly.String() != "Only" || !SingleIntOnly.IsValid() || SingleInt(0).IsValid() || SingleInt(0).String() != "SingleInt(0)" {
		t.Fatalf("SingleInt failed")
	}
	if ContigNegA.String() != "A" || ContigNegD.String() != "D" || ContigNeg(-4).IsValid() || ContigNeg(1).IsValid() {
		t.Fatalf("ContigNeg failed")
	}
	if ContigOffsetA.String() != "A" || ContigOffsetD.String() != "D" || ContigOffset(19).IsValid() || ContigOffset(24).IsValid() {
		t.Fatalf("ContigOffset failed")
	}
	if ByteEnumA.String() != "A" || ByteEnumD.String() != "D" || ByteEnum(4).IsValid() {
		t.Fatalf("ByteEnum failed")
	}
	if RuneEnumA.String() != "A" || RuneEnumC.String() != "C" || RuneEnum(-6).IsValid() {
		t.Fatalf("RuneEnum failed")
	}
	if MinI64Min.String() != "Min" || MinI64Next.String() != "Next" || !MinI64Min.IsValid() || MinI64(0).IsValid() {
		t.Fatalf("MinI64 failed")
	}
	if MaxU64Prev.String() != "Prev" || MaxU64Max.String() != "Max" || !MaxU64Max.IsValid() || MaxU64(0).IsValid() {
		t.Fatalf("MaxU64 failed")
	}
	if noiotapkg.OutOfOrder(0).String() != "A" || noiotapkg.OutOfOrder(1).String() != "C" || noiotapkg.OutOfOrder(2).String() != "B" || noiotapkg.OutOfOrder(3).IsValid() {
		t.Fatalf("OutOfOrder failed")
	}
	if DenseZeroA.String() != "A" || DenseZeroC.String() != "C" || DenseZero(2).IsValid() || DenseZero(2).String() != "DenseZero(2)" {
		t.Fatalf("DenseZero failed")
	}
	if DenseOffsetA.String() != "A" || DenseOffsetB.String() != "B" || DenseOffsetC.String() != "C" || DenseOffset(11).IsValid() || DenseOffset(9).IsValid() {
		t.Fatalf("DenseOffset failed")
	}
	if DenseNegA.String() != "A" || DenseNegB.String() != "B" || DenseNegC.String() != "C" || DenseNeg(0).IsValid() {
		t.Fatalf("DenseNeg failed")
	}
	if SparseSmallA.String() != "A" || SparseSmallC.String() != "C" || SparseSmall(1).IsValid() {
		t.Fatalf("SparseSmall failed")
	}
	if SparseMapA.String() != "A" || SparseMapI.String() != "I" || SparseMap(50).IsValid() {
		t.Fatalf("SparseMap failed")
	}
	if FloatEnumZero.String() != "Zero" || FloatEnum(0.5).IsValid() || FloatEnum(math.NaN()).IsValid() {
		t.Fatalf("FloatEnum failed")
	}
	if CustomSZero.String() != "Zero" || CustomS(5).IsValid() || CustomFZero.String() != "Zero" || CustomF(0.5).IsValid() {
		t.Fatalf("Custom types failed")
	}

	// Full-width uint8 (idx) and int8 (FullI8)
	for v := range 256 {
		x := idx(v)
		wantU := fmt.Sprintf("U%d", v)
		if !x.IsValid() || x.String() != wantU {
			t.Fatalf("idx(%d): valid=%v, String()=%q, want %q", v, x.IsValid(), x.String(), wantU)
		}
		fi := FullI8(v - 128)
		wantN := fmt.Sprintf("N%d", v)
		if !fi.IsValid() || fi.String() != wantN {
			t.Fatalf("FullI8(%d): valid=%v, String()=%q, want %q", v-128, fi.IsValid(), fi.String(), wantN)
		}
	}
	if idx(255).String() != "U255" || FullI8(127).String() != "N255" || FullI8(-128).String() != "N0" {
		t.Fatalf("full-width boundary string mismatch")
	}

	// MidI8 (-100..100)
	if MidI8(-100).String() != "M0" || MidI8(100).String() != "M200" || MidI8(-101).IsValid() || MidI8(101).IsValid() {
		t.Fatalf("MidI8 failed")
	}

	// HoleyI8 (-128..127 with holes)
	if HoleyI8(-128).String() != "H0" || HoleyI8(127).String() != "H31" || HoleyI8(-127).IsValid() {
		t.Fatalf("HoleyI8 failed")
	}

	// Dense16 (uint16 slots)
	if Dense16(0).String() != "D0" || Dense16(398).String() != "D199" || Dense16(1).IsValid() {
		t.Fatalf("Dense16 failed")
	}

	// Identifier shadowing types
	if s(0).String() != "A" || s(2).String() != "B" || s(1).IsValid() {
		t.Fatalf("type s failed")
	}
	if v, err := Parsei("B"); err != nil || v != 2000 || i(2000).String() != "B" {
		t.Fatalf("type i failed")
	}
	if v, err := ParselowerName("ALPHA"); err != nil || v != LowerNameAlpha || !lowerName("ALPHA").IsValid() {
		t.Fatalf("type lowerName string failed")
	}
	if v, err := shadowint.ParselowerName("BETA"); err != nil || v != shadowint.LowerNameBeta {
		t.Fatalf("shadowint.lowerName int failed")
	}

	// String enums
	if !SmallDirectStr("PENDING").IsValid() || SmallDirectStr("nope").IsValid() {
		t.Fatalf("SmallDirectStr failed")
	}
	if v, err := ParseSmallDirectStr("RUNNING"); err != nil || v != SmallDirectStrRunning {
		t.Fatalf("ParseSmallDirectStr failed")
	}
	if !SmallMixedStr("ALPHA").IsValid() || SmallMixedStr("nope").IsValid() {
		t.Fatalf("SmallMixedStr failed")
	}
	if v, err := ParseSmallMixedStr("gamma"); err != nil || v != SmallMixedStrGamma {
		t.Fatalf("ParseSmallMixedStr failed")
	}
	if !LargeStr("V0").IsValid() || !LargeStr("v8").IsValid() || LargeStr("nope").IsValid() {
		t.Fatalf("LargeStr failed")
	}
	if !noparsepkg.MixedNoParse("Alpha").IsValid() || !noparsepkg.MixedNoParse("alpha").IsValid() || noparsepkg.MixedNoParse("ALPHA").IsValid() || noparsepkg.MixedNoParse("nope").IsValid() {
		t.Fatalf("MixedNoParse failed")
	}
	if !noparsepkg.DirectNoParse("alpha").IsValid() || noparsepkg.DirectNoParse("ALPHA").IsValid() || noparsepkg.DirectNoParse("nope").IsValid() {
		t.Fatalf("DirectNoParse failed")
	}
	if !noparsepkg.LargeMixedNoParse("Alpha").IsValid() || !noparsepkg.LargeMixedNoParse("alpha").IsValid() || noparsepkg.LargeMixedNoParse("ALPHA").IsValid() || noparsepkg.LargeMixedNoParse("nope").IsValid() {
		t.Fatalf("LargeMixedNoParse failed")
	}

	// Mixed --noparse --sqlnullstr --marshal --flag runtime checks
	var mfNum mixedflags.SmallNum
	if err := mfNum.Set("Two"); err != nil || mfNum != mixedflags.SmallNumTwo {
		t.Fatalf("mixedflags.SmallNum.Set failed: %v, %v", mfNum, err)
	}
	if err := mfNum.UnmarshalText([]byte("Three")); err != nil || mfNum != mixedflags.SmallNumThree {
		t.Fatalf("mixedflags.SmallNum.UnmarshalText failed: %v, %v", mfNum, err)
	}
	var mfNullNum mixedflags.NullSmallNum
	if err := mfNullNum.Scan("One"); err != nil || !mfNullNum.Valid || mfNullNum.SmallNum != mixedflags.SmallNumOne {
		t.Fatalf("mixedflags.NullSmallNum.Scan failed: %+v, %v", mfNullNum, err)
	}
	var mfStr mixedflags.SmallStr
	if err := mfStr.Set("Beta"); err != nil || mfStr != mixedflags.SmallStrBeta {
		t.Fatalf("mixedflags.SmallStr.Set failed: %v, %v", mfStr, err)
	}
	if err := mfStr.UnmarshalText([]byte("Gamma")); err != nil || mfStr != mixedflags.SmallStrGamma {
		t.Fatalf("mixedflags.SmallStr.UnmarshalText failed: %v, %v", mfStr, err)
	}
	var mfNullStr mixedflags.NullSmallStr
	if err := mfNullStr.Scan("Alpha"); err != nil || !mfNullStr.Valid || mfNullStr.SmallStr != mixedflags.SmallStrAlpha {
		t.Fatalf("mixedflags.NullSmallStr.Scan failed: %+v, %v", mfNullStr, err)
	}
	var mfBig mixedflags.BigStr
	if err := mfBig.Set("J"); err != nil || mfBig != mixedflags.BigStrJ {
		t.Fatalf("mixedflags.BigStr.Set failed: %v, %v", mfBig, err)
	}

	// Unicode --forcelower --nocase --names consistency (array and map paths)
	uniSmallVals := []unicodecase.UniSmall{0, 1, 2}
	uniSmallNames := unicodecase.UniSmallNames()
	if len(uniSmallNames) != len(uniSmallVals) {
		t.Fatalf("UniSmallNames len = %d, want %d", len(uniSmallNames), len(uniSmallVals))
	}
	for idx, v := range uniSmallVals {
		if uniSmallNames[idx] != v.String() {
			t.Fatalf("UniSmallNames[%d] = %q, String() = %q", idx, uniSmallNames[idx], v.String())
		}
		got, err := unicodecase.ParseUniSmall(v.String())
		if err != nil || got != v {
			t.Fatalf("ParseUniSmall(%q) = %v, %v; want %v", v.String(), got, err, v)
		}
	}
	uniLargeVals := []unicodecase.UniLarge{0, 1, 2, 3, 4, 5, 6, 7, 8}
	uniLargeNames := unicodecase.UniLargeNames()
	if len(uniLargeNames) != len(uniLargeVals) {
		t.Fatalf("UniLargeNames len = %d, want %d", len(uniLargeNames), len(uniLargeVals))
	}
	for idx, v := range uniLargeVals {
		if uniLargeNames[idx] != v.String() {
			t.Fatalf("UniLargeNames[%d] = %q, String() = %q", idx, uniLargeNames[idx], v.String())
		}
		got, err := unicodecase.ParseUniLarge(v.String())
		if err != nil || got != v {
			t.Fatalf("ParseUniLarge(%q) = %v, %v; want %v", v.String(), got, err, v)
		}
	}

	// Zero-allocation guarantees
	assertZeroAllocs(t, "ContigZero.String", func() { _ = ContigZeroD.String() })
	assertZeroAllocs(t, "ContigZero.IsValid(hit)", func() { _ = ContigZeroD.IsValid() })
	assertZeroAllocs(t, "ContigZero.IsValid(miss)", func() { _ = ContigZero(99).IsValid() })
	assertZeroAllocs(t, "ParseContigZero", func() { _, _ = ParseContigZero("D") })

	assertZeroAllocs(t, "DenseOffset.String", func() { _ = DenseOffsetC.String() })
	assertZeroAllocs(t, "DenseOffset.IsValid(hit)", func() { _ = DenseOffsetC.IsValid() })
	assertZeroAllocs(t, "DenseOffset.IsValid(miss)", func() { _ = DenseOffset(11).IsValid() })
	assertZeroAllocs(t, "ParseDenseOffset", func() { _, _ = ParseDenseOffset("C") })

	assertZeroAllocs(t, "SparseSmall.String", func() { _ = SparseSmallC.String() })
	assertZeroAllocs(t, "SparseSmall.IsValid(hit)", func() { _ = SparseSmallC.IsValid() })
	assertZeroAllocs(t, "SparseSmall.IsValid(miss)", func() { _ = SparseSmall(1).IsValid() })
	assertZeroAllocs(t, "ParseSparseSmall", func() { _, _ = ParseSparseSmall("C") })

	assertZeroAllocs(t, "SmallDirectStr.IsValid(hit)", func() { _ = SmallDirectStrRunning.IsValid() })
	assertZeroAllocs(t, "SmallDirectStr.IsValid(miss)", func() { _ = SmallDirectStr("nope").IsValid() })
	assertZeroAllocs(t, "ParseSmallDirectStr", func() { _, _ = ParseSmallDirectStr("running") })

	assertZeroAllocs(t, "SmallMixedStr.IsValid(hit)", func() { _ = SmallMixedStrBeta.IsValid() })
	assertZeroAllocs(t, "SmallMixedStr.IsValid(miss)", func() { _ = SmallMixedStr("nope").IsValid() })
	assertZeroAllocs(t, "ParseSmallMixedStr", func() { _, _ = ParseSmallMixedStr("Beta") })

	// Exact hits and lowercase misses avoid both strings.ToLower and fmt.Errorf allocations;
	// uppercase inputs still fall back to strings.ToLower.
	assertZeroAllocs(t, "LargeStr.IsValid(hit)", func() { _ = LargeStrV0.IsValid() })
	assertZeroAllocs(t, "LargeStr.IsValid(miss)", func() { _ = LargeStr("nope").IsValid() })
}
`
