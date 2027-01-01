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
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestIssueRelatedIssueService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.RelatedIssue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			issueIDOrKey: "TEST-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/relatedIssues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.RelatedIssue.ListJSON), nil
			},
			want: fixture.RelatedIssue.List,
		},
		"success-id": {
			issueIDOrKey: "1234",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1234/relatedIssues", req.URL.Path)
				return mock.NewResponse(fixture.RelatedIssue.ListJSON), nil
			},
			want: fixture.RelatedIssue.List,
		},
		"success-empty": {
			issueIDOrKey: "TEST-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.RelatedIssue{},
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			wantValidationTargets: []string{"issueIDOrKey"},
		},

		"error-client-network": {
			issueIDOrKey: "TEST-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "TEST-1",
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "TEST-1",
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

			got, err := c.Issue.RelatedIssue.List(ctx, tc.issueIDOrKey)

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

func TestIssueRelatedIssueService_Add(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey  string
		targetIssueID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.RelatedIssue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			issueIDOrKey:  "TEST-1",
			targetIssueID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/relatedIssues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"targetIssueId": {"1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.RelatedIssue.SingleJSON), nil
			},
			want: fixture.RelatedIssue.Single,
		},
		"success-id": {
			issueIDOrKey:  "1234",
			targetIssueID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1234/relatedIssues", req.URL.Path)
				return mock.NewResponse(fixture.RelatedIssue.SingleJSON), nil
			},
			want: fixture.RelatedIssue.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			targetIssueID:         1,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			targetIssueID:         1,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-targetIssueID-zero": {
			issueIDOrKey:          "TEST-1",
			targetIssueID:         0,
			wantValidationTargets: []string{"targetIssueID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			targetIssueID:         0,
			wantValidationTargets: []string{"issueIDOrKey", "targetIssueID"},
		},

		"error-client-network": {
			issueIDOrKey:  "TEST-1",
			targetIssueID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey:  "TEST-1",
			targetIssueID: 1,
			doFunc:        mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:   mock.ErrorAs[*backlog.APIError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey:  "TEST-1",
			targetIssueID: 1,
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

			got, err := c.Issue.RelatedIssue.Add(ctx, tc.issueIDOrKey, tc.targetIssueID)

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

func TestIssueRelatedIssueService_Remove(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey   string
		relatedIssueID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.RelatedIssue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			issueIDOrKey:   "TEST-1",
			relatedIssueID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/relatedIssues/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.RelatedIssue.SingleJSON), nil
			},
			want: fixture.RelatedIssue.Single,
		},
		"success-id": {
			issueIDOrKey:   "1234",
			relatedIssueID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1234/relatedIssues/1", req.URL.Path)
				return mock.NewResponse(fixture.RelatedIssue.SingleJSON), nil
			},
			want: fixture.RelatedIssue.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			relatedIssueID:        1,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			relatedIssueID:        1,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-relatedIssueID-zero": {
			issueIDOrKey:          "TEST-1",
			relatedIssueID:        0,
			wantValidationTargets: []string{"relatedIssueID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			relatedIssueID:        0,
			wantValidationTargets: []string{"issueIDOrKey", "relatedIssueID"},
		},

		"error-client-network": {
			issueIDOrKey:   "TEST-1",
			relatedIssueID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey:   "TEST-1",
			relatedIssueID: 1,
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey:   "TEST-1",
			relatedIssueID: 1,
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

			got, err := c.Issue.RelatedIssue.Remove(ctx, tc.issueIDOrKey, tc.relatedIssueID)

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

func TestRelatedIssue_MarshalJSON(t *testing.T) {
	t.Parallel()

	got, err := json.Marshal(fixture.RelatedIssue.Single)
	require.NoError(t, err)
	assertAPIFormat(t, fixture.RelatedIssue.SingleJSON, string(got))
}
