// Package mock provides test doubles and helpers for the package tests: a
// mock Doer and Wrapper, canned HTTP responses, stub functions for
// client.Method, and test clients that capture outgoing requests.
package mock

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  Doer mock
// ──────────────────────────────────────────────────────────────

// Doer is a client.Doer that delegates to a doFunc. Create it with NewDoer.
type Doer struct {
	t      testing.TB
	doFunc func(req *http.Request) (*http.Response, error)
}

// NewDoer returns a Doer that calls doFunc and fails t if a request is nil.
func NewDoer(t testing.TB, doFunc func(req *http.Request) (*http.Response, error)) *Doer {
	t.Helper()
	return &Doer{t: t, doFunc: doFunc}
}

// Do asserts that req is not nil and calls doFunc.
func (m *Doer) Do(req *http.Request) (*http.Response, error) {
	m.t.Helper()
	assert.NotNil(m.t, req)
	return m.doFunc(req)
}

// ──────────────────────────────────────────────────────────────
//  Wrapper mock
// ──────────────────────────────────────────────────────────────

// Wrapper is a client.Wrapper whose operations fail with the configured
// errors, for testing upload error paths.
type Wrapper struct {
	WriteFieldErr error
	CreateErr     error
	CopyErr       error
	CloseErr      error
}

// NewMultipartWriter returns a client.MultipartWriter that fails with
// WriteFieldErr, CreateErr or CloseErr when they are set.
func (w Wrapper) NewMultipartWriter(_ io.Writer) client.MultipartWriter {
	return &multipartWriter{wrapper: w}
}

// Copy returns CopyErr without copying anything.
func (w Wrapper) Copy(_ io.Writer, _ io.Reader) error {
	return w.CopyErr
}

type multipartWriter struct {
	wrapper Wrapper
}

func (mw *multipartWriter) WriteField(_, _ string) error { return mw.wrapper.WriteFieldErr }
func (mw *multipartWriter) CreateFormFile(fieldname, filename string) (io.Writer, error) {
	if mw.wrapper.CreateErr != nil {
		return nil, mw.wrapper.CreateErr
	}
	return io.Discard, nil
}
func (mw *multipartWriter) FormDataContentType() string { return "mock/type" }
func (mw *multipartWriter) Close() error                { return mw.wrapper.CloseErr }

// ──────────────────────────────────────────────────────────────
//  RequestOption mock
// ──────────────────────────────────────────────────────────────

// NewFailingCheckOption returns a RequestOption whose check function always fails.
func NewFailingCheckOption(t option.ParamType) *option.Option {
	return &option.Option{
		Type: t,
		CheckFunc: func() *validation.Error {
			return validation.NewError("test", "check error")
		},
		SetFunc: func(_ url.Values) error { return nil },
	}
}

// ErrSetFailed is the error returned by the set function of NewFailingSetOption.
var ErrSetFailed = errors.New("set error")

// NewFailingSetOption returns a RequestOption whose set function always fails
// with ErrSetFailed.
func NewFailingSetOption(t option.ParamType) *option.Option {
	return &option.Option{
		Type:      t,
		CheckFunc: func() *validation.Error { return nil },
		SetFunc: func(_ url.Values) error {
			return ErrSetFailed
		},
	}
}

// NewInvalidTypeOption returns a RequestOption with an invalid type.
func NewInvalidTypeOption() *option.Option {
	return &option.Option{
		Type:      "invalid",
		CheckFunc: func() *validation.Error { return nil },
		SetFunc:   func(_ url.Values) error { return nil },
	}
}

// ──────────────────────────────────────────────────────────────
//  Error helpers
// ──────────────────────────────────────────────────────────────

// ErrNetwork is a sentinel error for mocks that simulate a transport failure.
// Return it from a mock and check it with ErrorIs(ErrNetwork).
var ErrNetwork = errors.New("network error")

// ErrorAs returns an assert.ErrorAssertionFunc that checks that err has an
// error of type T in its chain.
func ErrorAs[T error]() assert.ErrorAssertionFunc {
	return func(t assert.TestingT, err error, msgAndArgs ...any) bool {
		if h, ok := t.(interface{ Helper() }); ok {
			h.Helper()
		}
		var target T
		return assert.ErrorAs(t, err, &target, msgAndArgs...)
	}
}

// ErrorIs returns an assert.ErrorAssertionFunc that checks that err has target
// in its chain.
func ErrorIs(target error) assert.ErrorAssertionFunc {
	return func(t assert.TestingT, err error, msgAndArgs ...any) bool {
		if h, ok := t.(interface{ Helper() }); ok {
			h.Helper()
		}
		return assert.ErrorIs(t, err, target, msgAndArgs...)
	}
}

// ValidationTargets returns the targets of ves in order, so that tests can
// check which arguments and options failed validation.
func ValidationTargets(ves validation.Errors) []string {
	targets := make([]string, len(ves))
	for i, ve := range ves {
		targets[i] = ve.Target()
	}
	return targets
}

// JoinedValidationTargets returns the targets of the errors joined in err, in
// order. It is for tests of the root package, which joins the validation
// errors of a call as *backlog.ValidationError values. mock cannot import the
// root package, so it reads the Target method of each joined error; an error
// without one gives an empty target. It returns nil if err does not join errors.
func JoinedValidationTargets(err error) []string {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return nil
	}
	errs := joined.Unwrap()
	targets := make([]string, len(errs))
	for i, e := range errs {
		if v, ok := e.(interface{ Target() string }); ok {
			targets[i] = v.Target()
		}
	}
	return targets
}

// ──────────────────────────────────────────────────────────────
//  HTTP response helpers
// ──────────────────────────────────────────────────────────────

// NewResponse returns an HTTP 200 OK response with the given JSON string as body.
// It allocates a fresh reader on each call so the body can only be consumed once,
// matching the behaviour of a real HTTP response.
func NewResponse(json string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(json)),
	}
}

// NewMustCloseResponse returns an HTTP 200 OK response with the given JSON
// string as body, and fails t at the end of the test if the body was not
// closed. Use it to check that a method closes a body it does not decode.
func NewMustCloseResponse(t testing.TB, json string) *http.Response {
	t.Helper()
	body := &mustCloseBody{Reader: strings.NewReader(json)}
	t.Cleanup(func() {
		if !body.closed.Load() {
			t.Error("response body was not closed")
		}
	})
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       body,
	}
}

// mustCloseBody is a response body that records whether it was closed.
type mustCloseBody struct {
	io.Reader
	closed atomic.Bool
}

func (b *mustCloseBody) Close() error {
	b.closed.Store(true)
	return nil
}

// NewCreatedResponse returns an HTTP 201 Created response with the given JSON string as body.
// It allocates a fresh reader on each call so the body can only be consumed once,
// matching the behaviour of a real HTTP response.
func NewCreatedResponse(json string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusCreated,
		Body:       io.NopCloser(strings.NewReader(json)),
	}
}

// NewNoContentResponse returns an HTTP 204 No Content response with an empty body.
func NewNoContentResponse() *http.Response {
	return &http.Response{
		StatusCode: http.StatusNoContent,
		Body:       http.NoBody,
	}
}

// NewBinaryResponse returns an HTTP 200 OK response simulating a binary file download.
// filename is used to construct the Content-Disposition header.
// contentType is set as the Content-Type header.
// body is the raw bytes of the file content.
func NewBinaryResponse(filename, contentType string, body []byte) *http.Response {
	header := http.Header{}
	header.Set("Content-Disposition", "attachment; filename="+filename)
	header.Set("Content-Type", contentType)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     header,
		Body:       io.NopCloser(bytes.NewReader(body)),
	}
}

// NewErrorResponse returns an HTTP response with the given status code and JSON error body.
// It allocates a fresh reader on each call so the body can only be consumed once,
// matching the behaviour of a real HTTP response.
func NewErrorResponse(statusCode int, json string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Body:       io.NopCloser(strings.NewReader(json)),
	}
}

// NewUnauthorizedResponse returns an HTTP 401 Unauthorized response with a Backlog
// authentication failure error body.
func NewUnauthorizedResponse() *http.Response {
	return NewErrorResponse(
		http.StatusUnauthorized,
		`{"errors":[{"message":"Authentication failure.","code":11,"moreInfo":""}]}`,
	)
}

// NewNotFoundResponse returns an HTTP 404 Not Found response with a generic Backlog
// not-found error body.
func NewNotFoundResponse() *http.Response {
	return NewErrorResponse(
		http.StatusNotFound,
		`{"errors":[{"message":"No such resource.","code":6,"moreInfo":""}]}`,
	)
}

// NewInternalServerErrorResponse returns an HTTP 500 Internal Server Error response
// with a generic Backlog internal server error body.
func NewInternalServerErrorResponse() *http.Response {
	return NewErrorResponse(
		http.StatusInternalServerError,
		`{"errors":[{"message":"Internal Server Error","code":1,"moreInfo":""}]}`,
	)
}

// ──────────────────────────────────────────────────────────────
//  DoFunc helpers
// ──────────────────────────────────────────────────────────────

// NewDoFunc returns a doFunc that always responds with HTTP 200 and the given JSON body.
func NewDoFunc(json string) func(*http.Request) (*http.Response, error) {
	return func(_ *http.Request) (*http.Response, error) {
		return NewResponse(json), nil
	}
}

// NewCreatedDoFunc returns a doFunc that always responds with HTTP 201 and the given JSON body.
func NewCreatedDoFunc(json string) func(*http.Request) (*http.Response, error) {
	return func(_ *http.Request) (*http.Response, error) {
		return NewCreatedResponse(json), nil
	}
}

// NewNoContentDoFunc returns a doFunc that always responds with HTTP 204 No Content.
func NewNoContentDoFunc() func(*http.Request) (*http.Response, error) {
	return func(_ *http.Request) (*http.Response, error) {
		return NewNoContentResponse(), nil
	}
}

// NewBinaryDoFunc returns a doFunc that always responds with HTTP 200 and a binary
// file download response with the given filename, Content-Type, and body.
func NewBinaryDoFunc(filename, contentType string, body []byte) func(*http.Request) (*http.Response, error) {
	return func(_ *http.Request) (*http.Response, error) {
		return NewBinaryResponse(filename, contentType, body), nil
	}
}

// NewUnauthorizedDoFunc returns a doFunc that always responds with HTTP 401 Unauthorized.
func NewUnauthorizedDoFunc() func(*http.Request) (*http.Response, error) {
	return func(_ *http.Request) (*http.Response, error) {
		return NewUnauthorizedResponse(), nil
	}
}

// NewNotFoundDoFunc returns a doFunc that always responds with HTTP 404 Not Found.
func NewNotFoundDoFunc() func(*http.Request) (*http.Response, error) {
	return func(_ *http.Request) (*http.Response, error) {
		return NewNotFoundResponse(), nil
	}
}

// NewInternalServerErrorDoFunc returns a doFunc that always responds with HTTP 500 Internal Server Error.
func NewInternalServerErrorDoFunc() func(*http.Request) (*http.Response, error) {
	return func(_ *http.Request) (*http.Response, error) {
		return NewInternalServerErrorResponse(), nil
	}
}

// NewUnexpectedDoFunc returns a doFunc for mock.Doer that fails the test if called.
// It mirrors NewUnexpectedGetFn and friends, but for the lower-level Doer used by
// root-package tests (which is not verb-specific, unlike client.Method).
func NewUnexpectedDoFunc(t testing.TB) func(*http.Request) (*http.Response, error) {
	t.Helper()
	return func(*http.Request) (*http.Response, error) {
		t.Helper()
		t.Error("Do must not be called")
		return nil, errors.New("unexpected call")
	}
}

// IgnoreT adapts doFunc, which makes no assertions, to a test table field that
// receives the subtest's t as its first parameter.
func IgnoreT(doFunc func(*http.Request) (*http.Response, error)) func(*testing.T, *http.Request) (*http.Response, error) {
	return func(_ *testing.T, req *http.Request) (*http.Response, error) {
		return doFunc(req)
	}
}

// ──────────────────────────────────────────────────────────────
//  Client helpers
// ──────────────────────────────────────────────────────────────

const (
	testBaseURL = "https://example.com"
	testAPIKey  = "apiKey"
)

// NewClient creates a test Client with the given doFunc as its Doer.
// If doFunc is nil, the client responds to every request with HTTP 200 and an empty JSON object.
// baseURL and API key are fixed to well-known test values.
func NewClient(t testing.TB, doFunc func(*http.Request) (*http.Response, error)) *client.Client {
	t.Helper()

	if doFunc == nil {
		doFunc = func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(`{}`)),
				Header:     make(http.Header),
			}, nil
		}
	}

	c, err := client.New(testBaseURL, testAPIKey, client.WithDoer(NewDoer(t, doFunc)))
	require.NoError(t, err)

	return c
}

// Capture holds the details of the most recent HTTP request executed by the
// client returned from NewCaptureClient. It is used in tests to inspect the
// outgoing request and verify that the Client constructs it correctly.
//
// Captured fields:
//   - Method: HTTP method used (GET, POST, PATCH, PUT, etc.)
//   - URL:    Full request URL, including query parameters
//   - Header: All headers set on the request
//   - Body:   Raw request body bytes
type Capture struct {
	Method string
	URL    *url.URL
	Header http.Header
	Body   []byte
}

// NewCaptureClient creates a test Client whose Doer records each outgoing
// request into the returned *Capture and responds with HTTP 200 and the given
// responseJSON as the body. Use the *Capture to assert on the request that the
// Client built.
//
// Pass "{}" as responseJSON when the response content is not relevant to the
// test, making it explicit that the return value carries no meaning.
//
// Example:
//
//	client, capture := mock.NewCaptureClient(t, "{}")
//	_, _ = client.Method.Get(ctx, "/wikis", nil, option.CallConfig{})
//	assert.Equal(t, "GET", capture.Method)
//	assert.Equal(t, "/api/v2/wikis", capture.URL.Path)
func NewCaptureClient(t testing.TB, responseJSON string) (*client.Client, *Capture) {
	t.Helper()

	captured := &Capture{}

	c := NewClient(t, func(req *http.Request) (*http.Response, error) {
		var bodyBytes []byte
		if req.Body != nil {
			var err error
			bodyBytes, err = io.ReadAll(req.Body)
			if err != nil {
				t.Errorf("failed to read the request body: %v", err)
				return nil, err
			}
		}

		captured.Method = req.Method
		captured.URL = req.URL
		captured.Header = req.Header
		captured.Body = bodyBytes

		return NewResponse(responseJSON), nil
	})

	return c, captured
}

// ──────────────────────────────────────────────────────────────
//  Method mock helpers
// ──────────────────────────────────────────────────────────────

// NewMethod returns a *client.Method with all fields initialized to their
// corresponding NewUnexpected*Fn(t) functions. Tests should replace only the
// fields they intend to exercise, so that any accidental call to an unintended
// HTTP method causes an immediate test failure instead of a nil-pointer panic.
func NewMethod(t testing.TB) *client.Method {
	t.Helper()
	return &client.Method{
		Get:      NewUnexpectedGetFn(t),
		Post:     NewUnexpectedPostFn(t),
		Patch:    NewUnexpectedPatchFn(t),
		Put:      NewUnexpectedPutFn(t),
		Delete:   NewUnexpectedDeleteFn(t),
		Upload:   NewUnexpectedUploadFn(t),
		Download: NewUnexpectedDownloadFn(t),
	}
}

// NewUnexpectedGetFn returns a mock function for http GET that fails if called.
func NewUnexpectedGetFn(t testing.TB) func(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*http.Response, error) {
	t.Helper()
	return func(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*http.Response, error) {
		t.Helper()
		t.Error("Get must not be called")
		return nil, errors.New("unexpected call")
	}
}

// NewUnexpectedPostFn returns a mock function for http POST that fails if called.
func NewUnexpectedPostFn(t testing.TB) func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	t.Helper()
	return func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
		t.Helper()
		t.Error("Post must not be called")
		return nil, errors.New("unexpected call")
	}
}

// NewUnexpectedPatchFn returns a mock function for http PATCH that fails if called.
func NewUnexpectedPatchFn(t testing.TB) func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	t.Helper()
	return func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
		t.Helper()
		t.Error("Patch must not be called")
		return nil, errors.New("unexpected call")
	}
}

// NewUnexpectedPutFn returns a mock function for http PUT that fails if called.
func NewUnexpectedPutFn(t testing.TB) func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	t.Helper()
	return func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
		t.Helper()
		t.Error("Put must not be called")
		return nil, errors.New("unexpected call")
	}
}

// NewUnexpectedDeleteFn returns a mock function for http DELETE that fails if called.
func NewUnexpectedDeleteFn(t testing.TB) func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	t.Helper()
	return func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
		t.Helper()
		t.Error("Delete must not be called")
		return nil, errors.New("unexpected call")
	}
}

// NewUnexpectedUploadFn returns a mock function for http Upload that fails if called.
func NewUnexpectedUploadFn(t testing.TB) func(ctx context.Context, spath, fileName string, r io.Reader, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	t.Helper()
	return func(ctx context.Context, spath, fileName string, r io.Reader, form url.Values, cfg option.CallConfig) (*http.Response, error) {
		t.Helper()
		t.Error("Upload must not be called")
		return nil, errors.New("unexpected call")
	}
}

// NewUnexpectedDownloadFn returns a mock function for Download that fails if called.
func NewUnexpectedDownloadFn(t testing.TB) func(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*http.Response, error) {
	t.Helper()
	return func(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*http.Response, error) {
		t.Helper()
		t.Error("Download must not be called")
		return nil, errors.New("unexpected call")
	}
}
