package example

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIterPriority(t *testing.T) {
	wantValues := []IterPriority{IterPriorityLow, IterPriorityMedium, IterPriorityHigh}
	wantNames := []string{"low", "medium", "high"}

	assert.Equal(t, 3, IterPriorityLen())
	assert.Equal(t, wantValues, IterPriorityValues())
	assert.Equal(t, wantNames, IterPriorityNames())
	assert.Equal(t, wantValues, slices.Collect(IterPriorityIter()))

	seq := IterPriorityIter()
	assert.Equal(t, wantValues, slices.Collect(seq))
	assert.Equal(t, wantValues, slices.Collect(seq))

	var first []IterPriority
	for v := range IterPriorityIter() {
		first = append(first, v)
		break
	}
	assert.Equal(t, []IterPriority{IterPriorityLow}, first)
}

func TestIterMode(t *testing.T) {
	wantValues := []IterMode{IterModeFast, IterModeBalanced, IterModeThorough}
	wantNames := []string{"fast", "standard", "thorough"}

	assert.Equal(t, 3, IterModeLen())
	assert.Equal(t, wantValues, IterModeValues())
	assert.Equal(t, wantNames, IterModeNames())
	assert.Equal(t, wantValues, slices.Collect(IterModeIter()))

	seq := IterModeIter()
	assert.Equal(t, wantValues, slices.Collect(seq))
	assert.Equal(t, wantValues, slices.Collect(seq))

	var first []IterMode
	for v := range IterModeIter() {
		first = append(first, v)
		break
	}
	assert.Equal(t, []IterMode{IterModeFast}, first)
}
