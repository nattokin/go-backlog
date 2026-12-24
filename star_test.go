package backlog_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestStarService_Add(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Star.Option

	cases := map[string]struct {
		opt backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-withIssueID": {
			opt: o.WithIssueID(1),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/stars", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"issueId": {"1"},
				}, req.PostForm)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-withCommentID": {
			opt: o.WithCommentID(5),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"commentId": {"5"},
				}, req.PostForm)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-withWikiID": {
			opt: o.WithWikiID(10),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"wikiId": {"10"},
				}, req.PostForm)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-withPullRequestID": {
			opt: o.WithPullRequestID(3),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"pullRequestId": {"3"},
				}, req.PostForm)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-withPullRequestCommentID": {
			opt: o.WithPullRequestCommentID(7),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"pullRequestCommentId": {"7"},
				}, req.PostForm)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-ok-with-body": {
			opt: o.WithIssueID(1),
			doFunc: func(t *testing.T, _ *http.Request) (*http.Response, error) {
				return mock.NewMustCloseResponse(t, `{}`), nil
			},
		},

		"error-nil-option": {
			opt:         nil,
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-validation-opt-no-parameter": {
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt": {
			opt:                   o.WithIssueID(0),
			wantValidationTargets: []string{"id"},
		},

		"error-option-not-allowed": {
			opt:         oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1}),
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			opt:         &failingSetOption{key: option.ParamIssueID.Value()},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			opt: o.WithIssueID(1),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			opt:         o.WithIssueID(1),
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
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

			err = c.Star.Add(ctx, tc.opt)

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

func TestStarService_Remove(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		starID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			starID: 42,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/stars/42", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-ok-with-body": {
			starID: 42,
			doFunc: func(t *testing.T, _ *http.Request) (*http.Response, error) {
				return mock.NewMustCloseResponse(t, `{}`), nil
			},
		},

		"error-validation-starID-zero": {
			starID:                0,
			wantValidationTargets: []string{"starID"},
		},
		"error-validation-starID-negative": {
			starID:                -1,
			wantValidationTargets: []string{"starID"},
		},

		"error-client-network": {
			starID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			starID:      1,
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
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

			err = c.Star.Remove(ctx, tc.starID)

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
