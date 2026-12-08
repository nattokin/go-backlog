package mock_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

// recordingTB is a testing.TB that records Error calls instead of failing the test.
// Calling any other method of testing.TB panics, because the embedded TB is nil.
type recordingTB struct {
	testing.TB
	errors   []string
	cleanups []func()
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Name() string { return "" }

// Cleanup records f so that the test can run it with runCleanups.
func (r *recordingTB) Cleanup(f func()) {
	r.cleanups = append(r.cleanups, f)
}

// runCleanups runs the functions registered with Cleanup in reverse order.
func (r *recordingTB) runCleanups() {
	for i := len(r.cleanups) - 1; i >= 0; i-- {
		r.cleanups[i]()
	}
}

func (r *recordingTB) Error(args ...any) {
	r.errors = append(r.errors, fmt.Sprint(args...))
}

func (r *recordingTB) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

// errReader is an io.Reader that always fails with mock.ErrNetwork.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, mock.ErrNetwork }

func TestDoer_Do(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		req *http.Request

		wantErrors int
	}{
		"request": {
			req: &http.Request{},
		},
		"nil-request": {
			wantErrors: 1,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			want := mock.NewNoContentResponse()
			var got *http.Request
			tb := &recordingTB{}
			doer := mock.NewDoer(tb, func(req *http.Request) (*http.Response, error) {
				got = req
				return want, nil
			})

			resp, err := doer.Do(tc.req)

			require.NoError(t, err)
			assert.Same(t, want, resp)
			assert.Same(t, tc.req, got)
			assert.Len(t, tb.errors, tc.wantErrors)
		})
	}
}

func TestNewCaptureClient(t *testing.T) {
	t.Parallel()

	t.Run("capture", func(t *testing.T) {
		t.Parallel()

		tb := &recordingTB{}
		c, capture := mock.NewCaptureClient(tb, "{}")
		req, err := http.NewRequest(http.MethodPost, "https://example.com/api/v2/wikis", strings.NewReader("name=test"))
		require.NoError(t, err)

		resp, err := c.Doer.Do(req)

		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, http.MethodPost, capture.Method)
		assert.Equal(t, "/api/v2/wikis", capture.URL.Path)
		assert.Equal(t, []byte("name=test"), capture.Body)
		assert.Empty(t, tb.errors)
	})

	t.Run("read-body-error", func(t *testing.T) {
		t.Parallel()

		tb := &recordingTB{}
		c, _ := mock.NewCaptureClient(tb, "{}")
		req, err := http.NewRequest(http.MethodPost, "https://example.com/api/v2/wikis", errReader{})
		require.NoError(t, err)

		resp, err := c.Doer.Do(req)

		assert.Nil(t, resp)
		require.ErrorIs(t, err, mock.ErrNetwork)
		assert.Len(t, tb.errors, 1)
	})
}

func TestNewUnexpectedFns(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	cases := map[string]struct {
		call    func(testing.TB) (*http.Response, error)
		wantMsg string
	}{
		"NewUnexpectedGetFn": {
			call: func(tb testing.TB) (*http.Response, error) {
				return mock.NewUnexpectedGetFn(tb)(ctx, "", nil, option.CallConfig{})
			},
			wantMsg: "Get must not be called",
		},
		"NewUnexpectedPostFn": {
			call: func(tb testing.TB) (*http.Response, error) {
				return mock.NewUnexpectedPostFn(tb)(ctx, "", nil, option.CallConfig{})
			},
			wantMsg: "Post must not be called",
		},
		"NewUnexpectedPatchFn": {
			call: func(tb testing.TB) (*http.Response, error) {
				return mock.NewUnexpectedPatchFn(tb)(ctx, "", nil, option.CallConfig{})
			},
			wantMsg: "Patch must not be called",
		},
		"NewUnexpectedPutFn": {
			call: func(tb testing.TB) (*http.Response, error) {
				return mock.NewUnexpectedPutFn(tb)(ctx, "", nil, option.CallConfig{})
			},
			wantMsg: "Put must not be called",
		},
		"NewUnexpectedDeleteFn": {
			call: func(tb testing.TB) (*http.Response, error) {
				return mock.NewUnexpectedDeleteFn(tb)(ctx, "", nil, option.CallConfig{})
			},
			wantMsg: "Delete must not be called",
		},
		"NewUnexpectedUploadFn": {
			call: func(tb testing.TB) (*http.Response, error) {
				return mock.NewUnexpectedUploadFn(tb)(ctx, "", "", nil, nil, option.CallConfig{})
			},
			wantMsg: "Upload must not be called",
		},
		"NewUnexpectedDownloadFn": {
			call: func(tb testing.TB) (*http.Response, error) {
				return mock.NewUnexpectedDownloadFn(tb)(ctx, "", nil, option.CallConfig{})
			},
			wantMsg: "Download must not be called",
		},
		"NewUnexpectedDoFunc": {
			call:    func(tb testing.TB) (*http.Response, error) { return mock.NewUnexpectedDoFunc(tb)(nil) },
			wantMsg: "Do must not be called",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tb := &recordingTB{}
			resp, err := tc.call(tb)

			assert.Nil(t, resp)
			require.EqualError(t, err, "unexpected call")
			assert.Equal(t, []string{tc.wantMsg}, tb.errors)
		})
	}
}

func TestNewMethod(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	cases := map[string]struct {
		call    func(*client.Method) (*http.Response, error)
		wantMsg string
	}{
		"Get": {
			call:    func(m *client.Method) (*http.Response, error) { return m.Get(ctx, "", nil, option.CallConfig{}) },
			wantMsg: "Get must not be called",
		},
		"Post": {
			call:    func(m *client.Method) (*http.Response, error) { return m.Post(ctx, "", nil, option.CallConfig{}) },
			wantMsg: "Post must not be called",
		},
		"Patch": {
			call:    func(m *client.Method) (*http.Response, error) { return m.Patch(ctx, "", nil, option.CallConfig{}) },
			wantMsg: "Patch must not be called",
		},
		"Put": {
			call:    func(m *client.Method) (*http.Response, error) { return m.Put(ctx, "", nil, option.CallConfig{}) },
			wantMsg: "Put must not be called",
		},
		"Delete": {
			call:    func(m *client.Method) (*http.Response, error) { return m.Delete(ctx, "", nil, option.CallConfig{}) },
			wantMsg: "Delete must not be called",
		},
		"Upload": {
			call: func(m *client.Method) (*http.Response, error) {
				return m.Upload(ctx, "", "", nil, nil, option.CallConfig{})
			},
			wantMsg: "Upload must not be called",
		},
		"Download": {
			call:    func(m *client.Method) (*http.Response, error) { return m.Download(ctx, "", nil, option.CallConfig{}) },
			wantMsg: "Download must not be called",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tb := &recordingTB{}
			m := mock.NewMethod(tb)
			assert.Empty(t, tb.errors)

			resp, err := tc.call(m)

			assert.Nil(t, resp)
			require.EqualError(t, err, "unexpected call")
			assert.Equal(t, []string{tc.wantMsg}, tb.errors)
		})
	}
}

func TestErrorAssertions(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		assertError assert.ErrorAssertionFunc
		err         error

		wantFail bool
	}{
		"ErrorAs-match": {
			assertError: mock.ErrorAs[*json.SyntaxError](),
			err:         &json.SyntaxError{},
		},
		"ErrorAs-wrapped": {
			assertError: mock.ErrorAs[*json.SyntaxError](),
			err:         fmt.Errorf("wrap: %w", &json.SyntaxError{}),
		},
		"ErrorAs-different-type": {
			assertError: mock.ErrorAs[*json.SyntaxError](),
			err:         mock.ErrNetwork,
			wantFail:    true,
		},
		"ErrorAs-nil": {
			assertError: mock.ErrorAs[*json.SyntaxError](),
			wantFail:    true,
		},
		"ErrorIs-match": {
			assertError: mock.ErrorIs(mock.ErrNetwork),
			err:         mock.ErrNetwork,
		},
		"ErrorIs-wrapped": {
			assertError: mock.ErrorIs(mock.ErrNetwork),
			err:         fmt.Errorf("wrap: %w", mock.ErrNetwork),
		},
		"ErrorIs-same-message": {
			assertError: mock.ErrorIs(mock.ErrNetwork),
			err:         errors.New(mock.ErrNetwork.Error()),
			wantFail:    true,
		},
		"ErrorIs-nil": {
			assertError: mock.ErrorIs(mock.ErrNetwork),
			wantFail:    true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tb := &recordingTB{}
			ok := tc.assertError(tb, tc.err)

			assert.Equal(t, !tc.wantFail, ok)
			if tc.wantFail {
				assert.NotEmpty(t, tb.errors)
				return
			}
			assert.Empty(t, tb.errors)
		})
	}
}

func TestValidationTargets(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		ves validation.Errors

		want []string
	}{
		"nil": {
			want: []string{},
		},
		"single": {
			ves:  validation.Errors{validation.NewError("projectIDOrKey", "msg")},
			want: []string{"projectIDOrKey"},
		},
		"multiple-in-order": {
			ves: validation.Errors{
				validation.NewError("projectIDOrKey", "msg"),
				validation.NewError("count", "msg"),
			},
			want: []string{"projectIDOrKey", "count"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, mock.ValidationTargets(tc.ves))
		})
	}
}

func TestJoinedValidationTargets(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		err error

		want []string
	}{
		"nil": {
			want: nil,
		},
		"not-joined": {
			err:  validation.NewError("projectIDOrKey", "msg"),
			want: nil,
		},
		"joined-in-order": {
			err: errors.Join(
				validation.NewError("projectIDOrKey", "msg"),
				validation.NewError("count", "msg"),
			),
			want: []string{"projectIDOrKey", "count"},
		},
		"joined-without-target": {
			err:  errors.Join(validation.NewError("count", "msg"), mock.ErrNetwork),
			want: []string{"count", ""},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, mock.JoinedValidationTargets(tc.err))
		})
	}
}

func TestNewMustCloseResponse(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		close      bool
		wantErrors int
	}{
		"closed": {
			close:      true,
			wantErrors: 0,
		},
		"not-closed": {
			close:      false,
			wantErrors: 1,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rec := &recordingTB{}
			resp := mock.NewMustCloseResponse(rec, `{"id":1}`)

			assert.Equal(t, http.StatusOK, resp.StatusCode)
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			assert.JSONEq(t, `{"id":1}`, string(body))
			if tc.close {
				require.NoError(t, resp.Body.Close())
			}

			rec.runCleanups()
			assert.Len(t, rec.errors, tc.wantErrors)
		})
	}
}
