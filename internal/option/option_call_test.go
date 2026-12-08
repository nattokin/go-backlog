package option_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestCaptureHeader(t *testing.T) {
	t.Parallel()

	var got []http.Header
	opt := option.CaptureHeader("h", func(h http.Header) { got = append(got, h) })

	assert.Empty(t, opt.Type)
	assert.Empty(t, opt.Key())
	assert.Nil(t, opt.Check())

	v := url.Values{}
	require.NoError(t, opt.Set(v))
	assert.Empty(t, v)

	var cfg option.CallConfig
	opt.ConfigFunc(&cfg)
	require.NotNil(t, cfg.ResponseFunc)

	resp := &http.Response{Header: http.Header{"X-Ratelimit-Remaining": {"42"}}}
	cfg.ResponseFunc(resp)

	require.Len(t, got, 1)
	assert.Equal(t, "42", got[0].Get("X-RateLimit-Remaining"))

	// store gets a copy, so changing it does not change the response.
	got[0].Set("X-RateLimit-Remaining", "0")
	assert.Equal(t, "42", resp.Header.Get("X-RateLimit-Remaining"))
}

func TestCaptureHeader_keepsResponseFunc(t *testing.T) {
	t.Parallel()

	var calls []string
	first := option.CaptureHeader("h", func(http.Header) { calls = append(calls, "first") })
	second := option.CaptureHeader("h", func(http.Header) { calls = append(calls, "second") })

	var cfg option.CallConfig
	first.ConfigFunc(&cfg)
	second.ConfigFunc(&cfg)
	cfg.ResponseFunc(&http.Response{Header: http.Header{}})

	assert.Equal(t, []string{"first", "second"}, calls)
}

func TestCaptureHeader_nilStore(t *testing.T) {
	t.Parallel()

	ve := option.CaptureHeader("h", nil).Check()

	require.NotNil(t, ve)
	assert.Equal(t, "h", ve.Target())
	assert.Equal(t, "invalid h: must not be nil", ve.Message())
}
