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

func TestIssueSharedFileService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.SharedFile
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/sharedFiles", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-numeric-id": {
			issueIDOrKey: "1234",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1234/sharedFiles", req.URL.Path)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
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
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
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

			got, err := c.Issue.SharedFile.List(ctx, tc.issueIDOrKey)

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

func TestIssueSharedFileService_Link(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey  string
		sharedFileIDs []int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.SharedFile
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/sharedFiles", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"fileId[]": {"454403"},
				}, req.PostForm)
				return mock.NewResponse(fixture.SharedFile.SingleListJSON), nil
			},
			want: fixture.SharedFile.SingleList,
		},
		"success-multiple": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403, 454404},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"fileId[]": {"454403", "454404"},
				}, req.PostForm)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			sharedFileIDs:         []int{454403},
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-sharedFileIDs-empty": {
			issueIDOrKey:          "TEST-1",
			sharedFileIDs:         []int{},
			wantValidationTargets: []string{"sharedFileIDs"},
		},
		"error-validation-sharedFileIDs-invalid": {
			issueIDOrKey:          "TEST-1",
			sharedFileIDs:         []int{0, 1},
			wantValidationTargets: []string{"sharedFileID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			sharedFileIDs:         []int{},
			wantValidationTargets: []string{"issueIDOrKey", "sharedFileIDs"},
		},

		"error-client-network": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			doFunc:        mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:   mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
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

			got, err := c.Issue.SharedFile.Link(ctx, tc.issueIDOrKey, tc.sharedFileIDs)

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

func TestIssueSharedFileService_Unlink(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string
		sharedFileID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.SharedFile
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/sharedFiles/454403", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.SharedFile.SingleJSON), nil
			},
			want: fixture.SharedFile.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			sharedFileID:          454403,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			sharedFileID:          454403,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-sharedFileID-zero": {
			issueIDOrKey:          "TEST-1",
			sharedFileID:          0,
			wantValidationTargets: []string{"sharedFileID"},
		},
		"error-validation-sharedFileID-negative": {
			issueIDOrKey:          "TEST-1",
			sharedFileID:          -1,
			wantValidationTargets: []string{"sharedFileID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			sharedFileID:          0,
			wantValidationTargets: []string{"issueIDOrKey", "sharedFileID"},
		},

		"error-client-network": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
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

			got, err := c.Issue.SharedFile.Unlink(ctx, tc.issueIDOrKey, tc.sharedFileID)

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
