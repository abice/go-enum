package example

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIterPriority(t *testing.T) {
	assert.Equal(t, 3, IterPriorityLen())
	assert.Len(t, IterPriorityValues(), IterPriorityLen())
	assert.Len(t, IterPriorityNames(), IterPriorityLen())

	want := IterPriorityValues()
	assert.Equal(t, want, slices.Collect(IterPriorityIter()))

	seq := IterPriorityIter()
	assert.Equal(t, want, slices.Collect(seq))
	assert.Equal(t, want, slices.Collect(seq))

	var first []IterPriority
	for v := range IterPriorityIter() {
		first = append(first, v)
		break
	}
	assert.Equal(t, []IterPriority{IterPriorityLow}, first)
}

func TestIterMode(t *testing.T) {
	assert.Equal(t, 3, IterModeLen())
	assert.Len(t, IterModeValues(), IterModeLen())
	assert.Len(t, IterModeNames(), IterModeLen())

	want := IterModeValues()
	assert.Equal(t, want, slices.Collect(IterModeIter()))

	seq := IterModeIter()
	assert.Equal(t, want, slices.Collect(seq))
	assert.Equal(t, want, slices.Collect(seq))

	var first []IterMode
	for v := range IterModeIter() {
		first = append(first, v)
		break
	}
	assert.Equal(t, []IterMode{IterModeFast}, first)
}
