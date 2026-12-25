package backlog_test

import (
	"context"
	"encoding/json"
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

func TestPullRequestCommentService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.PullRequest.Comment.Option

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		opts               []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.PullRequestComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-options": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1/comments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.PullRequestComment.ListJSON), nil
			},
			want: fixture.PullRequestComment.List,
		},
		"success-with-count-and-order": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			opts:               []backlog.RequestOption{o.WithCount(20), o.WithOrder(backlog.OrderAsc)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"20"},
					"order": {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.PullRequestComment.ListJSON), nil
			},
			want: fixture.PullRequestComment.List,
		},
		"success-with-minID-maxID": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			opts:               []backlog.RequestOption{o.WithIDAfter(10), o.WithIDBefore(100)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"minId": {"10"},
					"maxId": {"100"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.PullRequestComment.ListJSON), nil
			},
			want: fixture.PullRequestComment.List,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "0",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              0,
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-opt-count-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "count"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			opts:               []backlog.RequestOption{o.WithCount(10), nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			prNumber:           0,
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			opts:               []backlog.RequestOption{o.WithNotifiedUserIDs([]int{1})},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},

		"error-client-network": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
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

			got, err := c.PullRequest.Comment.List(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.opts...)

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

func TestPullRequestCommentService_Add(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.PullRequest.Comment.Option

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		content            string
		opts               []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.PullRequestComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-required-only": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "This is a comment.",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1/comments", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content": {"This is a comment."},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.PullRequestComment.SingleJSON), nil
			},
			want: fixture.PullRequestComment.Single,
		},
		"success-with-notifiedUserIDs": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "Notifying users.",
			opts:               []backlog.RequestOption{o.WithNotifiedUserIDs([]int{5, 6})},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content":          {"Notifying users."},
					"notifiedUserId[]": {"5", "6"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.PullRequestComment.SingleJSON), nil
			},
			want: fixture.PullRequestComment.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			content:               "x",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			content:               "x",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "",
			prNumber:              1,
			content:               "x",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "0",
			prNumber:              1,
			content:               "x",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              0,
			content:               "x",
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-content-empty": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			content:               "",
			opts:                  []backlog.RequestOption{o.WithNotifiedUserIDs([]int{0})},
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "content", "ids"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			prNumber:           0,
			content:            "",
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-content": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
			opts:               []backlog.RequestOption{&failingSetOption{key: option.ParamContent.Value()}},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
			opts:               []backlog.RequestOption{o.WithCount(10)},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},

		"error-client-network": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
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

			got, err := c.PullRequest.Comment.Add(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.content, tc.opts...)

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

func TestPullRequestCommentService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1/comments/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(`{"count":7}`), nil
			},
			want: 7,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "0",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              0,
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber"},
		},

		"error-client-network": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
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

			got, err := c.PullRequest.Comment.Count(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber)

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

func TestPullRequestCommentService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		commentID          int
		content            string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.PullRequestComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			commentID:          42,
			content:            "Updated content.",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1/comments/42", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content": {"Updated content."},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequestComment.SingleJSON), nil
			},
			want: fixture.PullRequestComment.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			commentID:             42,
			content:               "x",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			commentID:             42,
			content:               "x",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "",
			prNumber:              1,
			commentID:             42,
			content:               "x",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "0",
			prNumber:              1,
			commentID:             42,
			content:               "x",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              0,
			commentID:             42,
			content:               "x",
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-commentID-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			commentID:             0,
			content:               "x",
			wantValidationTargets: []string{"commentID"},
		},
		"error-validation-content-empty": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			commentID:             42,
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-content-whitespace": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			commentID:             42,
			content:               " \t\n ",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			commentID:             0,
			content:               "",
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "commentID", "content"},
		},

		"error-client-network": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			commentID:          42,
			content:            "x",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			commentID:          42,
			content:            "x",
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			commentID:          42,
			content:            "x",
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

			got, err := c.PullRequest.Comment.Update(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.commentID, tc.content)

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

func TestPullRequestCommentOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.PullRequest.Comment.Option

	cases := map[string]struct {
		option   backlog.RequestOption
		wantType string
		wantKey  string // the request key; empty means the same as wantType
	}{
		"WithCount":           {option: s.WithCount(20), wantType: option.ParamCount.Value()},
		"WithIDBefore":        {option: s.WithIDBefore(100), wantType: option.ParamMaxID.Value()},
		"WithIDAfter":         {option: s.WithIDAfter(1), wantType: option.ParamMinID.Value()},
		"WithNotifiedUserIDs": {option: s.WithNotifiedUserIDs([]int{1}), wantType: option.ParamNotifiedUserIDs.Value()},
		"WithOrder":           {option: s.WithOrder(backlog.OrderAsc), wantType: option.ParamOrder.Value()},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantType, tc.option.Type())
			wantKey := tc.wantKey
			if wantKey == "" {
				wantKey = tc.wantType
			}
			assert.Equal(t, wantKey, tc.option.Key())
		})
	}
}
