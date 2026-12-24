package backlog_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestWatchingService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Watching.Option

	cases := map[string]struct {
		userID int
		opts   []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			userID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/1/watchings", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Watching.ListJSON), nil
			},
			want: fixture.Watching.List,
		},
		"success-multiple-options": {
			userID: 2,
			opts: []backlog.RequestOption{
				o.WithOrder(backlog.OrderAsc),
				o.WithSort(backlog.WatchingSortIssueUpdated),
				o.WithCount(10),
				o.WithOffset(20),
				o.WithResourceAlreadyRead(false),
				o.WithIssueIDs([]int{3, 4}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/users/2/watchings", req.URL.Path)
				assert.Equal(t, url.Values{
					"order":               {"asc"},
					"sort":                {"issueUpdated"},
					"count":               {"10"},
					"offset":              {"20"},
					"resourceAlreadyRead": {"false"},
					"issueId[]":           {"3", "4"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Watching.ListJSON), nil
			},
			want: fixture.Watching.List,
		},
		"success-empty": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Watching{},
		},

		"error-validation-userID-zero": {
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-userID-negative": {
			userID:                -1,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-opt-single": {
			userID:                1,
			opts:                  []backlog.RequestOption{o.WithSort("")},
			wantValidationTargets: []string{"sort"},
		},
		"error-validation-opt-empty-slice": {
			userID:                1,
			opts:                  []backlog.RequestOption{o.WithIssueIDs(nil)},
			wantValidationTargets: []string{"ids"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []backlog.RequestOption{o.WithCount(0), o.WithSort("")},
			wantValidationTargets: []string{"userID", "count", "sort"},
		},

		"error-nil-option-with-valid-values": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithCount(5), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			userID:      0,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithAlreadyRead(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			userID:      1,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamCount.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			userID:      1,
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Watching.List(ctx, tc.userID, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWatchingService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Watching.Option

	cases := map[string]struct {
		userID int
		opts   []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			userID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/1/watchings/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Watching.CountJSON), nil
			},
			want: 138,
		},
		"success-multiple-options": {
			userID: 1,
			opts: []backlog.RequestOption{
				o.WithResourceAlreadyRead(true),
				o.WithAlreadyRead(false),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"resourceAlreadyRead": {"true"},
					"alreadyRead":         {"false"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Watching.CountJSON), nil
			},
			want: 138,
		},

		"error-validation-userID-zero": {
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-userID-negative": {
			userID:                -1,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-opt-single": {
			userID:                1,
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamAlreadyRead.Value()}},
			wantValidationTargets: []string{"alreadyRead"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamAlreadyRead.Value()}},
			wantValidationTargets: []string{"userID", "alreadyRead"},
		},

		"error-nil-option-with-valid-values": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithAlreadyRead(true), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			userID:      0,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithCount(10)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			userID:      1,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamAlreadyRead.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			userID:      1,
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Watching.Count(ctx, tc.userID, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Zero(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Zero(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWatchingService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		watchingID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			watchingID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/watchings/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},

		"error-validation-watchingID-zero": {
			watchingID:            0,
			wantValidationTargets: []string{"watchingID"},
		},
		"error-validation-watchingID-negative": {
			watchingID:            -1,
			wantValidationTargets: []string{"watchingID"},
		},

		"error-client-network": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			watchingID:  1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Watching.One(ctx, tc.watchingID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWatchingService_Add(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Watching.Option

	cases := map[string]struct {
		issueIDOrKey string
		opts         []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-issue-key": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/watchings", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"issueIdOrKey": {"PRJ-1"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},
		"success-issue-id-withNote": {
			issueIDOrKey: "1",
			opts:         []backlog.RequestOption{o.WithNote("Check before release")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"issueIdOrKey": {"1"},
					"note":         {"Check before release"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-opt-single": {
			issueIDOrKey:          "PRJ-1",
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamNote.Value()}},
			wantValidationTargets: []string{"note"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamNote.Value()}},
			wantValidationTargets: []string{"issueIDOrKey", "note"},
		},

		"error-nil-option-with-valid-values": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithNote("note"), nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey: "",
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithCount(10)},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{&failingSetOption{key: option.ParamNote.Value()}},
			assertError:  mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Watching.Add(ctx, tc.issueIDOrKey, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWatchingService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		watchingID int
		note       string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			watchingID: 1,
			note:       "Check before release",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/watchings/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"note": {"Check before release"}}, req.PostForm)
				return mock.NewResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},
		"success-empty-note": {
			watchingID: 1,
			note:       "",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"note": {""}}, req.PostForm)
				return mock.NewResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},

		"error-validation-watchingID-zero": {
			watchingID:            0,
			wantValidationTargets: []string{"watchingID"},
		},
		"error-validation-watchingID-negative": {
			watchingID:            -1,
			wantValidationTargets: []string{"watchingID"},
		},

		"error-client-network": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			watchingID:  1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Watching.Update(ctx, tc.watchingID, tc.note)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWatchingService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		watchingID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			watchingID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/watchings/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},

		"error-validation-watchingID-zero": {
			watchingID:            0,
			wantValidationTargets: []string{"watchingID"},
		},
		"error-validation-watchingID-negative": {
			watchingID:            -1,
			wantValidationTargets: []string{"watchingID"},
		},

		"error-client-network": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			watchingID:  1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Watching.Delete(ctx, tc.watchingID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWatchingService_MarkAsRead(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		watchingID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			watchingID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/watchings/1/markAsRead", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Empty(t, req.PostForm)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-ok-with-body": {
			watchingID: 1,
			doFunc: func(t *testing.T, _ *http.Request) (*http.Response, error) {
				return mock.NewMustCloseResponse(t, `{}`), nil
			},
		},

		"error-validation-watchingID-zero": {
			watchingID:            0,
			wantValidationTargets: []string{"watchingID"},
		},
		"error-validation-watchingID-negative": {
			watchingID:            -1,
			wantValidationTargets: []string{"watchingID"},
		},

		"error-client-network": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			watchingID:  1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			err = c.Watching.MarkAsRead(ctx, tc.watchingID)

			if len(tc.wantValidationTargets) > 0 {
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
