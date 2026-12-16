package generator

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

var (
	benchSinkStr  string
	benchSinkBool bool
	benchSinkInt  int
)

var benchRealisticNames = []string{
	"pending", "running", "completed", "error", "cancelled", "queued", "paused", "retrying",
	"timeout", "aborted", "skipped", "blocked", "active", "inactive", "archived", "deleted",
	"draft", "published", "scheduled", "expired", "suspended", "verified", "unverified", "locked",
	"open", "closed", "merged", "approved", "rejected", "stale", "ready", "initializing",
}

// BenchmarkLookupCutoff compares Go map lookups against the generated array/slot patterns
// across sizes N = 1, 2, 4, 6, 8, 9, 12, 16, 64 to reproduce the empirical N <= 8 cutoff.
func BenchmarkLookupCutoff(b *testing.B) {
	sizes := []int{1, 2, 4, 6, 8, 9, 12, 16, 64}
	for _, n := range sizes {
		constNames := ""
		offsets := make([]int, n+1)
		sparseKeys := make([]int, n)
		holeKeys := make([]int, n)
		strVals := make([]string, n)

		contigMap := make(map[int]string, n)
		sparseMap := make(map[int]string, n)
		holeMap := make(map[int]string, n)
		strMap := make(map[string]int, n)

		type sparseEntry struct {
			key  int
			name string
		}
		type parseBenchEntry struct {
			name  string
			value int
		}
		sparseArr := make([]sparseEntry, n)
		parseArr := make([]parseBenchEntry, n)
		strDirectArr := make([]string, n)
		holeSlots := make([]uint16, 2*n)

		for i := range n {
			word := benchRealisticNames[i%len(benchRealisticNames)]
			if i >= len(benchRealisticNames) {
				word = fmt.Sprintf("%s%d", word, i)
			}
			offsets[i] = len(constNames)
			constNames += word
			offsets[i+1] = len(constNames)

			sparseKeys[i] = i*100 + 7
			holeKeys[i] = i * 2
			strVals[i] = word

			contigMap[i] = word
			sparseMap[sparseKeys[i]] = word
			holeMap[holeKeys[i]] = word
			strMap[word] = i

			sparseArr[i] = sparseEntry{key: sparseKeys[i], name: word}
			parseArr[i] = parseBenchEntry{name: word, value: i}
			strDirectArr[i] = word
			holeSlots[holeKeys[i]] = uint16(i + 1)
		}

		r := rand.New(rand.NewPCG(42, 99))
		const mask = 4095
		contigIn := make([]int, mask+1)
		sparseIn := make([]int, mask+1)
		holeIn := make([]int, mask+1)
		strIn := make([]string, mask+1)
		strMiss := make([]string, mask+1)
		missPool := []string{"unknown", "invalid", "pendings", "run", "xyz", "completed_extra", "none"}
		for i := range mask + 1 {
			idx := r.IntN(n)
			contigIn[i] = idx
			sparseIn[i] = sparseKeys[idx]
			holeIn[i] = holeKeys[idx]
			strIn[i] = strVals[idx]
			strMiss[i] = missPool[i%len(missPool)]
		}

		b.Run(fmt.Sprintf("N=%02d/ContigString/Map", n), func(b *testing.B) {
			var s string
			for i := range b.N {
				if v, ok := contigMap[contigIn[i&mask]]; ok {
					s = v
				}
			}
			benchSinkStr = s
		})
		b.Run(fmt.Sprintf("N=%02d/ContigString/IndexArray", n), func(b *testing.B) {
			var s string
			for i := range b.N {
				x := contigIn[i&mask]
				if x >= 0 && x < len(offsets)-1 {
					s = constNames[offsets[x]:offsets[x+1]]
				}
			}
			benchSinkStr = s
		})
		b.Run(fmt.Sprintf("N=%02d/ContigIsValid/Map", n), func(b *testing.B) {
			var ok bool
			for i := range b.N {
				_, ok = contigMap[contigIn[i&mask]]
			}
			benchSinkBool = ok
		})
		b.Run(fmt.Sprintf("N=%02d/ContigIsValid/Bounds", n), func(b *testing.B) {
			var ok bool
			maxV := n - 1
			for i := range b.N {
				x := contigIn[i&mask]
				ok = x >= 0 && x <= maxV
			}
			benchSinkBool = ok
		})
		b.Run(fmt.Sprintf("N=%02d/DenseSlotsString/Map", n), func(b *testing.B) {
			var s string
			for i := range b.N {
				if v, ok := holeMap[holeIn[i&mask]]; ok {
					s = v
				}
			}
			benchSinkStr = s
		})
		b.Run(fmt.Sprintf("N=%02d/DenseSlotsString/SlotArray", n), func(b *testing.B) {
			var s string
			maxV := 2 * (n - 1)
			for i := range b.N {
				x := holeIn[i&mask]
				if x >= 0 && x <= maxV {
					if slot := holeSlots[x]; slot != 0 {
						s = constNames[offsets[slot-1]:offsets[slot]]
					}
				}
			}
			benchSinkStr = s
		})
		b.Run(fmt.Sprintf("N=%02d/SparseString/Map", n), func(b *testing.B) {
			var s string
			for i := range b.N {
				if v, ok := sparseMap[sparseIn[i&mask]]; ok {
					s = v
				}
			}
			benchSinkStr = s
		})
		b.Run(fmt.Sprintf("N=%02d/SparseString/LinearArray", n), func(b *testing.B) {
			var s string
			for i := range b.N {
				x := sparseIn[i&mask]
				for j := range sparseArr {
					if sparseArr[j].key == x {
						s = sparseArr[j].name
						break
					}
				}
			}
			benchSinkStr = s
		})
		b.Run(fmt.Sprintf("N=%02d/ParseHit/Map", n), func(b *testing.B) {
			var val int
			for i := range b.N {
				if v, ok := strMap[strIn[i&mask]]; ok {
					val = v
				}
			}
			benchSinkInt = val
		})
		b.Run(fmt.Sprintf("N=%02d/ParseHit/LinearArray", n), func(b *testing.B) {
			var val int
			for i := range b.N {
				name := strIn[i&mask]
				for j := range parseArr {
					if parseArr[j].name == name {
						val = parseArr[j].value
						break
					}
				}
			}
			benchSinkInt = val
		})
		b.Run(fmt.Sprintf("N=%02d/StrIsValidMiss/Map", n), func(b *testing.B) {
			var ok bool
			for i := range b.N {
				_, ok = strMap[strMiss[i&mask]]
			}
			benchSinkBool = ok
		})
		b.Run(fmt.Sprintf("N=%02d/StrIsValidMiss/LinearArray", n), func(b *testing.B) {
			var ok bool
			for i := range b.N {
				ok = slices.Contains(strDirectArr, strMiss[i&mask])
			}
			benchSinkBool = ok
		})
	}
}
