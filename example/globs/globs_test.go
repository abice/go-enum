package globs

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGlobs(t *testing.T) {
	letter, err := ParseLetter("a")
	require.NoError(t, err)
	assert.Equal(t, LetterA, letter)
	assert.Equal(t, "a", letter.String())
	assert.True(t, LetterZ.IsValid())

	num, err := ParseNumber("5")
	require.NoError(t, err)
	assert.Equal(t, Number5, num)
	assert.Equal(t, "5", num.String())
	assert.True(t, Number0.IsValid())
}
