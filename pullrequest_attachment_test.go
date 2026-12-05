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

func TestPullRequestAttachmentService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Attachment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1/attachments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			want: fixture.Attachment.List,
		},

		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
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

			got, err := c.PullRequest.Attachment.List(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber)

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

func TestPullRequestAttachmentService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		attachmentID       int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Attachment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			attachmentID:       8,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1/attachments/8", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Attachment.SingleJSON), nil
			},
			want: fixture.Attachment.Single,
		},

		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			attachmentID:          8,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "0",
			prNumber:              1,
			attachmentID:          8,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              0,
			attachmentID:          8,
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-attachmentID-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			attachmentID:          0,
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "attachmentID"},
		},

		"error-client-network": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			attachmentID:       8,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			attachmentID:       8,
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo",
			prNumber:           1,
			attachmentID:       8,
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

			got, err := c.PullRequest.Attachment.Delete(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.attachmentID)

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

func TestPullRequestAttachmentService_Download(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		attachmentID       int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		wantFilename          string
		wantContentType       string
		wantBody              []byte
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo1",
			prNumber:           5,
			attachmentID:       30,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo1/pullRequests/5/attachments/30", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("patch.diff", "text/plain", []byte("DIFF")), nil
			},
			wantFilename:    "patch.diff",
			wantContentType: "text/plain",
			wantBody:        []byte("DIFF"),
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			prNumber:              5,
			attachmentID:          30,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "",
			prNumber:              5,
			attachmentID:          30,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo1",
			prNumber:              0,
			attachmentID:          30,
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-attachmentID-zero": {
			projectIDOrKey:        "TEST",
			repositoryIDOrName:    "repo1",
			prNumber:              5,
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			attachmentID:          0,
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "attachmentID"},
		},

		"error-client-network": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo1",
			prNumber:           5,
			attachmentID:       30,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo1",
			prNumber:           5,
			attachmentID:       30,
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-no-content": {
			projectIDOrKey:     "TEST",
			repositoryIDOrName: "repo1",
			prNumber:           5,
			attachmentID:       30,
			doFunc:             mock.IgnoreT(mock.NewNoContentDoFunc()),
			assertError:        mock.ErrorIs(backlog.ErrNoContent),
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

			got, err := c.PullRequest.Attachment.Download(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.attachmentID)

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
			require.NotNil(t, got)
			defer got.Body.Close()
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
			body, err := io.ReadAll(got.Body)
			require.NoError(t, err)
			assert.Equal(t, tc.wantBody, body)
		})
	}
}
