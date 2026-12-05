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

func TestIssueAttachmentService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Attachment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/attachments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			want: fixture.Attachment.List,
		},
		"success-issue-id": {
			issueIDOrKey: "1234",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1234/attachments", req.URL.Path)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			want: fixture.Attachment.List,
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

			got, err := c.Issue.Attachment.List(ctx, tc.issueIDOrKey)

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

func TestIssueAttachmentService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string
		attachmentID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Attachment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			attachmentID: 8,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/attachments/8", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Attachment.SingleJSON), nil
			},
			want: fixture.Attachment.Single,
		},
		"success-issue-id": {
			issueIDOrKey: "1234",
			attachmentID: 8,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1234/attachments/8", req.URL.Path)
				return mock.NewResponse(fixture.Attachment.SingleJSON), nil
			},
			want: fixture.Attachment.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			attachmentID:          8,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-attachmentID-zero": {
			issueIDOrKey:          "TEST-1",
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			attachmentID:          0,
			wantValidationTargets: []string{"issueIDOrKey", "attachmentID"},
		},

		"error-client-network": {
			issueIDOrKey: "TEST-1",
			attachmentID: 8,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "TEST-1",
			attachmentID: 8,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "TEST-1",
			attachmentID: 8,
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

			got, err := c.Issue.Attachment.Delete(ctx, tc.issueIDOrKey, tc.attachmentID)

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

func TestIssueAttachmentService_Download(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string
		attachmentID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		wantFilename          string
		wantContentType       string
		wantBody              []byte
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			attachmentID: 10,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/TEST-1/attachments/10", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("file.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "file.png",
			wantContentType: "image/png",
			wantBody:        []byte("PNG"),
		},
		"success-issue-id": {
			issueIDOrKey: "123",
			attachmentID: 5,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/123/attachments/5", req.URL.Path)
				return mock.NewBinaryResponse("doc.pdf", "application/pdf", []byte("PDF")), nil
			},
			wantFilename:    "doc.pdf",
			wantContentType: "application/pdf",
			wantBody:        []byte("PDF"),
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			attachmentID:          10,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-attachmentID-zero": {
			issueIDOrKey:          "TEST-1",
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			attachmentID:          0,
			wantValidationTargets: []string{"issueIDOrKey", "attachmentID"},
		},

		"error-client-network": {
			issueIDOrKey: "TEST-1",
			attachmentID: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "TEST-1",
			attachmentID: 10,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-no-content": {
			issueIDOrKey: "TEST-1",
			attachmentID: 10,
			doFunc:       mock.IgnoreT(mock.NewNoContentDoFunc()),
			assertError:  mock.ErrorIs(backlog.ErrNoContent),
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

			got, err := c.Issue.Attachment.Download(ctx, tc.issueIDOrKey, tc.attachmentID)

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
