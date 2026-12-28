package example

import (
	"encoding/json"
	"flag"
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrState(t *testing.T) {
	x := StrState("")
	assert.Equal(t, "", x.String())

	assert.Equal(t, StrState("pending"), StrStatePending)
	assert.Equal(t, StrState("running"), StrStateRunning)
	assert.Equal(t, &x, StrState("").Ptr())
	assert.Implements(t, (*flag.Value)(nil), &x)
	assert.Implements(t, (*flag.Getter)(nil), &x)
	assert.Implements(t, (*pflag.Value)(nil), &x)
}

func TestStrStatePFlagFlagSet(t *testing.T) {
	var s StrState
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.Var(&s, "state", "job state")

	f := fs.Lookup("state")
	require.NotNil(t, f)
	assert.Equal(t, "StrState", f.Value.Type())

	require.NoError(t, fs.Parse([]string{"--state", "completed"}))
	assert.Equal(t, StrStateCompleted, s)
	assert.Equal(t, "completed", f.Value.String())

	err := fs.Parse([]string{"--state", "invalid"})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidStrState)
}

func TestStrStateMustParse(t *testing.T) {
	x := `avocado`

	assert.PanicsWithError(t, x+" is not a valid StrState, try [pending, running, completed, error]", func() { MustParseStrState(x) })
	assert.NotPanics(t, func() { MustParseStrState(StrStateFailed.String()) })
}

func TestStrStateUnmarshal(t *testing.T) {
	type testData struct {
		StrStateX StrState `json:"state"`
	}
	tests := []struct {
		name          string
		input         string
		output        *testData
		errorExpected bool
		err           error
	}{
		{
			name:          "pending",
			input:         `{"state":"Pending"}`,
			output:        &testData{StrStateX: StrStatePending},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "pendinglower",
			input:         `{"state":"pending"}`,
			output:        &testData{StrStateX: StrStatePending},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "running",
			input:         `{"state":"RUNNING"}`,
			output:        &testData{StrStateX: StrStateRunning},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "running",
			input:         `{"state":"running"}`,
			output:        &testData{StrStateX: StrStateRunning},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "completed",
			input:         `{"state":"Completed"}`,
			output:        &testData{StrStateX: StrStateCompleted},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "completedlower",
			input:         `{"state":"completed"}`,
			output:        &testData{StrStateX: StrStateCompleted},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "failed",
			input:         `{"state":"Error"}`,
			output:        &testData{StrStateX: StrStateFailed},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "failedlower",
			input:         `{"state":"error"}`,
			output:        &testData{StrStateX: StrStateFailed},
			errorExpected: false,
			err:           nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(tt *testing.T) {
			x := &testData{}
			err := json.Unmarshal([]byte(test.input), x)
			if !test.errorExpected {
				require.NoError(tt, err, "failed unmarshalling the json.")
				assert.Equal(tt, test.output.StrStateX, x.StrStateX)
			} else {
				require.Error(tt, err)
				assert.EqualError(tt, err, test.err.Error())
			}
		})
	}
}

func TestStrStateMarshal(t *testing.T) {
	type testData struct {
		StrStateX StrState `json:"state"`
	}
	tests := []struct {
		name          string
		input         *testData
		output        string
		errorExpected bool
		err           error
	}{
		{
			name:          "black",
			output:        `{"state":"pending"}`,
			input:         &testData{StrStateX: StrStatePending},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "white",
			output:        `{"state":"running"}`,
			input:         &testData{StrStateX: StrStateRunning},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "red",
			output:        `{"state":"completed"}`,
			input:         &testData{StrStateX: StrStateCompleted},
			errorExpected: false,
			err:           nil,
		},
		{
			name:          "green",
			output:        `{"state":"error"}`,
			input:         &testData{StrStateX: StrStateFailed},
			errorExpected: false,
			err:           nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(tt *testing.T) {
			raw, err := json.Marshal(test.input)
			require.NoError(tt, err, "failed marshalling to json")
			assert.JSONEq(tt, test.output, string(raw))
		})
	}
}

func TestStrStateSQLExtras(t *testing.T) {
	_, err := ParseStrState(`NotAState`)
	assert.Error(t, err, "Should have had an error parsing a non status")

	var (
		intVal       = 3
		strVal       = "completed"
		enumVal      = StrStateCompleted
		nullInt      *int
		nullInt64    *int64
		nullUint     *uint
		nullUint64   *uint64
		nullString   *string
		nullStrState *StrState
	)

	tests := map[string]struct {
		input  any
		result NullStrState
	}{
		"nil": {},
		"val": {
			input: StrStatePending,
			result: NullStrState{
				StrState: StrStatePending,
				Valid:    true,
			},
		},
		"ptr": {
			input: &enumVal,
			result: NullStrState{
				StrState: StrStateCompleted,
				Valid:    true,
			},
		},
		"string": {
			input: strVal,
			result: NullStrState{
				StrState: StrStateCompleted,
				Valid:    true,
			},
		},
		"*string": {
			input: &strVal,
			result: NullStrState{
				StrState: StrStateCompleted,
				Valid:    true,
			},
		},
		"invalid string": {
			input: "random value",
		},
		"[]byte": {
			input: []byte(StrStateRunning.String()),
			result: NullStrState{
				StrState: StrStateRunning,
				Valid:    true,
			},
		},
		"int": {
			input: intVal,
		},
		"*int": {
			input: &intVal,
		},
		"nullInt": {
			input: nullInt,
		},
		"nullInt64": {
			input: nullInt64,
		},
		"nullUint": {
			input: nullUint,
		},
		"nullUint64": {
			input: nullUint64,
		},
		"nullString": {
			input: nullString,
		},
		"nullImageType": {
			input: nullStrState,
		},
		"int as []byte": { // must have --sqlnullint flag to get this feature.
			input: []byte("3"),
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			status := NewNullStrState(tc.input)
			tc.result.Set = true
			assert.Equal(t, tc.result, status)
		})
	}
}

func TestNullStrStateScanSet(t *testing.T) {
	t.Run("Scan(nil)", func(t *testing.T) {
		var s NullStrState
		require.False(t, s.Set)
		require.False(t, s.Valid)

		require.NoError(t, s.Scan(nil))
		assert.True(t, s.Set)
		assert.False(t, s.Valid)
		assert.Equal(t, StrState(""), s.StrState)
	})

	t.Run("Scan(pending)", func(t *testing.T) {
		var s NullStrState
		require.False(t, s.Set)
		require.False(t, s.Valid)

		require.NoError(t, s.Scan("pending"))
		assert.True(t, s.Set)
		assert.True(t, s.Valid)
		assert.Equal(t, StrStatePending, s.StrState)
	})

	t.Run("Scan(invalid)", func(t *testing.T) {
		var s NullStrState
		require.False(t, s.Set)

		require.Error(t, s.Scan("invalid"))
		assert.True(t, s.Set)
		assert.False(t, s.Valid)
	})

	t.Run("JSON unmarshal sets Set appropriately", func(t *testing.T) {
		type payload struct {
			State NullStrState `json:"state"`
		}

		var omitted payload
		require.NoError(t, json.Unmarshal([]byte(`{}`), &omitted))
		assert.False(t, omitted.State.Set)
		assert.False(t, omitted.State.Valid)

		var nullVal payload
		require.NoError(t, json.Unmarshal([]byte(`{"state":null}`), &nullVal))
		assert.True(t, nullVal.State.Set)
		assert.False(t, nullVal.State.Valid)

		var validVal payload
		require.NoError(t, json.Unmarshal([]byte(`{"state":"pending"}`), &validVal))
		assert.True(t, validVal.State.Set)
		assert.True(t, validVal.State.Valid)
		assert.Equal(t, StrStatePending, validVal.State.StrState)
	})
}
