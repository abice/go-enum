//go:build example

package example

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildTagEnum(t *testing.T) {
	assert.Equal(t, "Alpha", BuildTagModeAlpha.String())
	assert.Equal(t, "Beta", BuildTagModeBeta.String())
	assert.Equal(t, "Gamma", BuildTagModeGamma.String())
	assert.Equal(t, "BuildTagMode(99)", BuildTagMode(99).String())

	assert.True(t, BuildTagModeAlpha.IsValid())
	assert.False(t, BuildTagMode(99).IsValid())

	parsed, err := ParseBuildTagMode("Beta")
	require.NoError(t, err)
	assert.Equal(t, BuildTagModeBeta, parsed)

	_, err = ParseBuildTagMode("Delta")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidBuildTagMode)
}

func TestBuildTagGeneratedHeader(t *testing.T) {
	raw, err := os.ReadFile("buildtag_enum.go")
	require.NoError(t, err)
	content := string(raw)
	assert.Contains(t, content, "//go:build example")
	assert.Contains(t, content, "// +build example")
}
