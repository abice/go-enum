package generator

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	// Benchmark-derived cutoff on Go 1.26 SwissTable maps (abi.SwissMapGroupSlots = 8):
	// single-group unhashed maps up to 8 entries lose to linear array scans; at >= 9 entries
	// Go switches to hashed multi-group probing and map lookups win.
	maxArrayLookupSize     = 8
	maxDenseSlotSpanUint8  = 256
	maxDenseSlotSpanUint16 = 1024
	maxDenseSpanRatio      = 8

	numericStrategyContiguous = "contiguous"
	numericStrategyDenseSlots = "dense_slots"
	numericStrategySmallArray = "small_array"
	numericStrategyMap        = "map"
)

type numericEntry struct {
	ConstName string
	Start     int
	End       int
	SlotKey   string
	SlotValue int
}

type numericLookup struct {
	Strategy      string
	Count         int
	IndexType     string
	Offsets       []int
	MinConst      string
	MaxConst      string
	MinIsZero     bool
	CheckMin      bool
	CheckMax      bool
	NeedsWiden    bool
	SlotType      string
	Span          int
	HasHoles      bool
	InRangeExpr   string
	SlotIndexExpr string
	Entries       []numericEntry
}

type parseEntry struct {
	KeyExpr   string
	ValueExpr string
}

type parseLookup struct {
	UseArray     bool
	StringDirect bool
	Entries      []parseEntry
}

type intValueKey struct {
	negative bool
	signed   int64
	unsigned uint64
}

func toUint64Value(v any) (uint64, bool) {
	switch x := v.(type) {
	case uint64:
		return x, true
	case int64:
		if x < 0 {
			return 0, false
		}
		return uint64(x), true
	default:
		return 0, false
	}
}

func toInt64Value(v any) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case uint64:
		if x > math.MaxInt64 {
			return 0, false
		}
		return int64(x), true
	default:
		return 0, false
	}
}

func toIntValueKey(v any) (intValueKey, bool) {
	switch x := v.(type) {
	case int64:
		if x < 0 {
			return intValueKey{negative: true, signed: x}, true
		}
		return intValueKey{negative: false, unsigned: uint64(x)}, true
	case uint64:
		return intValueKey{negative: false, unsigned: x}, true
	default:
		return intValueKey{}, false
	}
}

func signedDiff(a, b int64) uint64 {
	if (a >= 0) == (b >= 0) {
		if d := b - a; d >= 0 {
			return uint64(d)
		}
		return 0
	}
	negPart := -(a + 1)
	if negPart >= 0 && b >= 0 {
		return uint64(b) + uint64(negPart) + 1
	}
	return 0
}

func indexTypeForLength(maxOffset int) string {
	switch {
	case maxOffset <= math.MaxUint8:
		return "uint8"
	case maxOffset <= math.MaxUint16:
		return "uint16"
	case int64(maxOffset) <= math.MaxUint32:
		return "uint32"
	default:
		return "uint64"
	}
}

func formatRangeExpr(minConst, maxConst string, checkMin, checkMax bool) string {
	switch {
	case checkMin && checkMax:
		return "x >= " + minConst + " && x <= " + maxConst
	case checkMin:
		return "x >= " + minConst
	case checkMax:
		return "x <= " + maxConst
	default:
		return ""
	}
}

func chooseSlotType(count, span int) string {
	switch {
	case count <= math.MaxUint8 && span <= maxDenseSlotSpanUint8 && span <= count*maxDenseSpanRatio:
		return "uint8"
	case count <= math.MaxUint16 && span <= maxDenseSlotSpanUint16 && span <= count*2:
		return "uint16"
	default:
		return ""
	}
}

func numericLookupSpec(e Enum, forceLower, forceUpper bool) numericLookup {
	entries := make([]numericEntry, 0, len(e.Values))
	values := make([]EnumValue, 0, len(e.Values))
	offsets := make([]int, 1, len(e.Values)+1)
	offsets[0] = 0

	pos := 0
	for _, val := range e.Values {
		if val.Name == skipHolder {
			continue
		}
		name := enumValueName(val, forceLower, forceUpper)
		end := pos + len(name)
		entries = append(entries, numericEntry{
			ConstName: val.PrefixedName,
			Start:     pos,
			End:       end,
		})
		offsets = append(offsets, end)
		values = append(values, val)
		pos = end
	}

	result := numericLookup{
		Strategy:  numericStrategyMap,
		Count:     len(entries),
		IndexType: indexTypeForLength(pos),
		Offsets:   offsets,
		Entries:   entries,
	}

	if result.Count == 0 {
		return result
	}

	spec := intSpec(e.Type)
	if !spec.Known {
		seen := make(map[intValueKey]struct{}, result.Count)
		for _, val := range values {
			key, ok := toIntValueKey(val.ValueInt)
			if !ok {
				return result
			}
			if _, dup := seen[key]; dup {
				return result
			}
			seen[key] = struct{}{}
		}
		if result.Count <= maxArrayLookupSize {
			result.Strategy = numericStrategySmallArray
		}
		return result
	}

	var (
		minIdx     int
		maxIdx     int
		contiguous bool
		diff       uint64
		minIsZero  bool
		checkMin   bool
		checkMax   bool
		uvals      []uint64
		svals      []int64
	)

	if spec.Unsigned {
		uvals = make([]uint64, result.Count)
		seen := make(map[uint64]struct{}, result.Count)
		for i, val := range values {
			v, ok := toUint64Value(val.ValueInt)
			if !ok {
				return result
			}
			if spec.FixedWidth && v > spec.MaxUnsigned {
				return result
			}
			if _, dup := seen[v]; dup {
				return result
			}
			seen[v] = struct{}{}
			uvals[i] = v
		}

		minVal, maxVal := uvals[0], uvals[0]
		for i := 1; i < len(uvals); i++ {
			if uvals[i] < minVal {
				minVal = uvals[i]
				minIdx = i
			}
			if uvals[i] > maxVal {
				maxVal = uvals[i]
				maxIdx = i
			}
		}

		minIsZero = minVal == 0
		checkMin = minVal > 0
		checkMax = !(spec.FixedWidth && maxVal == spec.MaxUnsigned)
		diff = maxVal - minVal

		contiguous = true
		for i := 1; i < len(uvals); i++ {
			if uvals[i] <= uvals[i-1] || uvals[i]-uvals[i-1] != 1 {
				contiguous = false
				break
			}
		}
	} else {
		svals = make([]int64, result.Count)
		seen := make(map[int64]struct{}, result.Count)
		for i, val := range values {
			v, ok := toInt64Value(val.ValueInt)
			if !ok {
				return result
			}
			if spec.FixedWidth && (v < spec.MinSigned || v > spec.MaxSigned) {
				return result
			}
			if _, dup := seen[v]; dup {
				return result
			}
			seen[v] = struct{}{}
			svals[i] = v
		}

		minVal, maxVal := svals[0], svals[0]
		for i := 1; i < len(svals); i++ {
			if svals[i] < minVal {
				minVal = svals[i]
				minIdx = i
			}
			if svals[i] > maxVal {
				maxVal = svals[i]
				maxIdx = i
			}
		}

		minIsZero = minVal == 0
		checkMin = !(spec.FixedWidth && minVal == spec.MinSigned)
		checkMax = !(spec.FixedWidth && maxVal == spec.MaxSigned)
		diff = signedDiff(minVal, maxVal)

		contiguous = true
		for i := 1; i < len(svals); i++ {
			if svals[i] <= svals[i-1] || signedDiff(svals[i-1], svals[i]) != 1 {
				contiguous = false
				break
			}
		}
	}

	result.MinConst = entries[minIdx].ConstName
	result.MaxConst = entries[maxIdx].ConstName
	result.MinIsZero = minIsZero
	result.CheckMin = checkMin
	result.CheckMax = checkMax
	result.InRangeExpr = formatRangeExpr(result.MinConst, result.MaxConst, checkMin, checkMax)

	if contiguous {
		result.Strategy = numericStrategyContiguous
		result.NeedsWiden = result.Count > 0 && uint64(result.Count) > spec.MaxPositive
		return result
	}

	if diff < uint64(maxDenseSlotSpanUint16) {
		span := int(diff) + 1
		if slotType := chooseSlotType(result.Count, span); slotType != "" {
			result.Strategy = numericStrategyDenseSlots
			result.SlotType = slotType
			result.Span = span
			result.HasHoles = span > result.Count
			result.NeedsWiden = diff > spec.MaxPositive

			switch {
			case minIsZero:
				result.SlotIndexExpr = "x"
			case result.NeedsWiden:
				result.SlotIndexExpr = "int(x)-int(" + result.MinConst + ")"
			default:
				result.SlotIndexExpr = "x-" + result.MinConst
			}

			for i := range result.Entries {
				result.Entries[i].SlotValue = i + 1
				if minIsZero {
					result.Entries[i].SlotKey = result.Entries[i].ConstName
				} else {
					var offsetFromMin uint64
					if spec.Unsigned {
						offsetFromMin = uvals[i] - uvals[minIdx]
					} else {
						offsetFromMin = signedDiff(svals[minIdx], svals[i])
					}
					result.Entries[i].SlotKey = strconv.FormatUint(offsetFromMin, 10)
				}
			}
			return result
		}
	}

	if result.Count <= maxArrayLookupSize {
		result.Strategy = numericStrategySmallArray
	}
	return result
}

func parseLookupSpec(e Enum, lowercase, forceLower, forceUpper bool) parseLookup {
	if e.Type == "string" {
		entries := make([]parseEntry, 0, len(e.Values))
		seen := make(map[string]struct{}, len(e.Values))
		nonSkippedCount := 0

		for _, val := range e.Values {
			if val.Name == skipHolder {
				continue
			}
			nonSkippedCount++
			exact := val.ValueStr
			if _, dup := seen[exact]; dup {
				return parseLookup{UseArray: false}
			}
			seen[exact] = struct{}{}
			entries = append(entries, parseEntry{
				KeyExpr:   strconv.Quote(exact),
				ValueExpr: val.PrefixedName,
			})

			if lowercase {
				lower := strings.ToLower(exact)
				if lower != exact {
					if _, dup := seen[lower]; dup {
						return parseLookup{UseArray: false}
					}
					seen[lower] = struct{}{}
					entries = append(entries, parseEntry{
						KeyExpr:   strconv.Quote(lower),
						ValueExpr: val.PrefixedName,
					})
				}
			}
		}

		if len(entries) == 0 || len(entries) > maxArrayLookupSize {
			return parseLookup{UseArray: false}
		}

		return parseLookup{
			UseArray:     true,
			StringDirect: len(entries) == nonSkippedCount,
			Entries:      entries,
		}
	}

	strName := fmt.Sprintf("_%sName", e.Name)
	entries := make([]parseEntry, 0, len(e.Values))
	seen := make(map[string]int, len(e.Values))
	pos := 0

	upsert := func(key, keyExpr, valExpr string) {
		entry := parseEntry{KeyExpr: keyExpr, ValueExpr: valExpr}
		if idx, ok := seen[key]; ok {
			entries[idx] = entry
			return
		}
		seen[key] = len(entries)
		entries = append(entries, entry)
	}

	for _, val := range e.Values {
		if val.Name == skipHolder {
			continue
		}
		exact := enumValueName(val, forceLower, forceUpper)
		end := pos + len(exact)
		upsert(exact, fmt.Sprintf("%s[%d:%d]", strName, pos, end), val.PrefixedName)
		if lowercase {
			if lower := strings.ToLower(exact); lower != exact {
				upsert(lower, strconv.Quote(lower), val.PrefixedName)
			}
		}
		pos = end
	}

	if len(entries) == 0 || len(entries) > maxArrayLookupSize {
		return parseLookup{UseArray: false}
	}

	return parseLookup{
		UseArray: true,
		Entries:  entries,
	}
}

func joinInts(vals []int) string {
	if len(vals) == 0 {
		return ""
	}
	var b strings.Builder
	for i, v := range vals {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(strconv.Itoa(v))
	}
	return b.String()
}
