// Package fixture provides JSON payloads and the matching decoded values
// used as test data across the package tests.
package fixture

import "time"

// InvalidJSON is a malformed JSON string used to test JSON parse error handling.
const InvalidJSON = `
{invalid}
`

// mustTime parses an RFC3339 time string and panics on error.
// Used only for initializing package-level test fixture variables.
func mustTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic("fixture: failed to parse time: " + err.Error())
	}
	return t
}

// ptrFloat64 returns a pointer to v.
// Used only for initializing package-level test fixture variables.
func ptrFloat64(v float64) *float64 {
	return &v
}
