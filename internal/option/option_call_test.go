package option_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestCaptureHeader(t *testing.T) {
	t.Parallel()

	var got, gotRedirects []http.Header
	opt := option.CaptureHeader("h",
		func(h http.Header) { got = append(got, h) },
		func(h http.Header) { gotRedirects = append(gotRedirects, h) },
	)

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
	assert.Empty(t, gotRedirects)

	require.NotNil(t, cfg.RedirectFunc)
	redirected := &http.Response{Header: http.Header{"Etag": {"a"}}}
	cfg.RedirectFunc(redirected)

	require.Len(t, gotRedirects, 1)
	assert.Equal(t, "a", gotRedirects[0].Get("ETag"))
	assert.Len(t, got, 1)

	gotRedirects[0].Set("ETag", "b")
	assert.Equal(t, "a", redirected.Header.Get("ETag"))
}

func TestCaptureHeader_keepsFuncs(t *testing.T) {
	t.Parallel()

	var calls []string
	record := func(name string) func(http.Header) {
		return func(http.Header) { calls = append(calls, name) }
	}
	first := option.CaptureHeader("h", record("first"), record("first redirect"))
	second := option.CaptureHeader("h", record("second"), record("second redirect"))

	var cfg option.CallConfig
	first.ConfigFunc(&cfg)
	second.ConfigFunc(&cfg)
	cfg.ResponseFunc(&http.Response{Header: http.Header{}})
	cfg.RedirectFunc(&http.Response{Header: http.Header{}})

	assert.Equal(t, []string{"first", "second", "first redirect", "second redirect"}, calls)
}

func TestCaptureHeader_nilStore(t *testing.T) {
	t.Parallel()

	ve := option.CaptureHeader("h", nil, nil).Check()

	require.NotNil(t, ve)
	assert.Equal(t, "h", ve.Target())
	assert.Equal(t, "invalid h: must not be nil", ve.Message())
}

func TestCaptureRawJSON(t *testing.T) {
	t.Parallel()

	var got []json.RawMessage
	opt := option.CaptureRawJSON("raw", func(raw json.RawMessage) { got = append(got, raw) })

	assert.Empty(t, opt.Type)
	assert.Empty(t, opt.Key())
	assert.Nil(t, opt.Check())

	v := url.Values{}
	require.NoError(t, opt.Set(v))
	assert.Empty(t, v)

	var cfg option.CallConfig
	opt.ConfigFunc(&cfg)
	require.NotNil(t, cfg.JSONFunc)

	cfg.JSONFunc(json.RawMessage(`{"id":1}`))

	assert.Equal(t, []json.RawMessage{json.RawMessage(`{"id":1}`)}, got)
}

func TestCaptureRawJSON_keepsJSONFunc(t *testing.T) {
	t.Parallel()

	var calls []string
	first := option.CaptureRawJSON("raw", func(json.RawMessage) { calls = append(calls, "first") })
	second := option.CaptureRawJSON("raw", func(json.RawMessage) { calls = append(calls, "second") })

	var cfg option.CallConfig
	first.ConfigFunc(&cfg)
	second.ConfigFunc(&cfg)
	cfg.JSONFunc(nil)

	assert.Equal(t, []string{"first", "second"}, calls)
}

func TestCaptureRawJSON_nilStore(t *testing.T) {
	t.Parallel()

	ve := option.CaptureRawJSON("raw", nil).Check()

	require.NotNil(t, ve)
	assert.Equal(t, "raw", ve.Target())
	assert.Equal(t, "invalid raw: must not be nil", ve.Message())
}
