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
	assert.False(t, Letter(99).IsValid())
	_, err = ParseLetter("invalid")
	require.ErrorIs(t, err, ErrInvalidLetter)

	num, err := ParseNumber("5")
	require.NoError(t, err)
	assert.Equal(t, Number5, num)
	assert.Equal(t, "5", num.String())
	assert.True(t, Number0.IsValid())
	assert.False(t, Number(99).IsValid())
	_, err = ParseNumber("invalid")
	require.ErrorIs(t, err, ErrInvalidNumber)
}
