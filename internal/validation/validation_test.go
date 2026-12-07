package validation_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/validation"
)

func TestValidationError_Error(t *testing.T) {
	msg := "validation error"
	e := validation.NewError("someTarget", msg)
	assert.EqualError(t, e, msg)
}

func TestValidationError_Fields(t *testing.T) {
	e := validation.NewError("offset", "offset must not be negative")
	assert.Equal(t, "offset", e.Target())
	assert.Equal(t, "offset must not be negative", e.Message())
}

func TestValidationErrors_Error_single(t *testing.T) {
	t.Parallel()
	ves := validation.Errors{
		validation.NewError("count", "count must be greater than 0"),
	}
	assert.Equal(t, "count must be greater than 0", ves.Error())
}

func TestValidationErrors_Error_multiple(t *testing.T) {
	t.Parallel()
	ves := validation.Errors{
		validation.NewError("count", "count must be greater than 0"),
		validation.NewError("order", "order must be asc or desc"),
	}
	assert.Equal(t, "count must be greater than 0\norder must be asc or desc", ves.Error())
}

func TestValidationError_errorsAs(t *testing.T) {
	err := validation.NewError("key", "invalid argument")
	wrapped := fmt.Errorf("wrap: %w", err)

	var target *validation.Error
	require.ErrorAs(t, wrapped, &target)
	assert.Equal(t, "invalid argument", target.Error())
	assert.Equal(t, "key", target.Target())
}

func TestInvalid(t *testing.T) {
	t.Parallel()

	e := validation.Invalid("count", "must be between 1 and 100")
	assert.Equal(t, "count", e.Target())
	assert.Equal(t, "invalid count: must be between 1 and 100", e.Message())
}

func TestError_WithTarget(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		err         *validation.Error
		wantTarget  string
		wantMessage string
	}{
		"rebuilds-message-of-Invalid": {
			err:         validation.Invalid("count", "must be between 1 and 100"),
			wantTarget:  "perPage",
			wantMessage: "invalid perPage: must be between 1 and 100",
		},
		"keeps-error-of-NewError": {
			err:         validation.NewError("count", "always fails"),
			wantTarget:  "count",
			wantMessage: "always fails",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := tc.err.WithTarget("perPage")
			assert.Equal(t, tc.wantTarget, e.Target())
			assert.Equal(t, tc.wantMessage, e.Message())
		})
	}
}

func TestError_WithPrefix(t *testing.T) {
	t.Parallel()

	e := validation.Invalid("count", "must be between 1 and 100").WithPrefix("WithCount")
	assert.Equal(t, "count", e.Target())
	assert.Equal(t, "WithCount: invalid count: must be between 1 and 100", e.Message())

	// The reason is kept, so the target can still be replaced afterwards.
	e = e.WithTarget("n")
	assert.Equal(t, "invalid n: must be between 1 and 100", e.Message())
}
