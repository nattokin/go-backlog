package model

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertDecode decodes input into a T and compares the whole result with want.
//
// A typo in a json tag leaves the field at its zero value, so every field of
// want must be non-zero for the comparison to notice it. assertDecode fails if
// any top-level field of want is zero. Nested types are covered by their own
// tests, so only the top level is checked.
func assertDecode[T any](t *testing.T, input string, want T) {
	t.Helper()

	v := reflect.ValueOf(want)
	for i := range v.NumField() {
		assert.Falsef(t, v.Field(i).IsZero(),
			"want.%s is zero; set it in the input so that a typo in its json tag is detected",
			v.Type().Field(i).Name)
	}

	var got T
	require.NoError(t, json.Unmarshal([]byte(input), &got))
	assert.Equal(t, want, got)
}
