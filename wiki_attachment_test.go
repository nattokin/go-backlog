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

func TestWikiAttachmentService_Attach(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		wikiID        int
		attachmentIDs []int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Attachment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single": {
			wikiID:        1234,
			attachmentIDs: []int{2},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/wikis/1234/attachments", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"attachmentId[]": {"2"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Attachment.SingleListJSON), nil
			},
			want: fixture.Attachment.SingleList,
		},
		"success-multiple": {
			wikiID:        34,
			attachmentIDs: []int{2, 5},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/wikis/34/attachments", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"attachmentId[]": {"2", "5"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			want: fixture.Attachment.List,
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			attachmentIDs:         []int{1, 2},
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-attachmentIDs-invalid": {
			wikiID:                1,
			attachmentIDs:         []int{0, 1, 2},
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-attachmentIDs-empty": {
			wikiID:                1,
			attachmentIDs:         []int{},
			wantValidationTargets: []string{"attachmentIDs"},
		},
		"error-validation-all": {
			wikiID:                0,
			attachmentIDs:         []int{},
			wantValidationTargets: []string{"wikiID", "attachmentIDs"},
		},

		"error-client-network": {
			wikiID:        34,
			attachmentIDs: []int{2},
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:        34,
			attachmentIDs: []int{2},
			doFunc:        mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:   mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			wikiID:        34,
			attachmentIDs: []int{2},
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

			got, err := c.Wiki.Attachment.Attach(ctx, tc.wikiID, tc.attachmentIDs)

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

func TestWikiAttachmentService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		wikiID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Attachment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			wikiID: 34,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/34/attachments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			want: fixture.Attachment.List,
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-client-network": {
			wikiID: 34,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:      34,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			wikiID: 34,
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

			got, err := c.Wiki.Attachment.List(ctx, tc.wikiID)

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

func TestWikiAttachmentService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		wikiID       int
		attachmentID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Attachment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			wikiID:       34,
			attachmentID: 8,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/wikis/34/attachments/8", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Attachment.SingleJSON), nil
			},
			want: fixture.Attachment.Single,
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			attachmentID:          8,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			attachmentID:          8,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-attachmentID-zero": {
			wikiID:                34,
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-attachmentID-negative": {
			wikiID:                34,
			attachmentID:          -1,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			wikiID:                0,
			attachmentID:          0,
			wantValidationTargets: []string{"wikiID", "attachmentID"},
		},

		"error-client-network": {
			wikiID:       34,
			attachmentID: 8,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:       34,
			attachmentID: 8,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			wikiID:       34,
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

			got, err := c.Wiki.Attachment.Delete(ctx, tc.wikiID, tc.attachmentID)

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

func TestWikiAttachmentService_Download(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		wikiID       int
		attachmentID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		wantFilename          string
		wantContentType       string
		wantBody              []byte
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			wikiID:       1,
			attachmentID: 20,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/1/attachments/20", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("doc.pdf", "application/pdf", []byte("PDF")), nil
			},
			wantFilename:    "doc.pdf",
			wantContentType: "application/pdf",
			wantBody:        []byte("PDF"),
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			attachmentID:          20,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-attachmentID-zero": {
			wikiID:                1,
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			wikiID:                0,
			attachmentID:          0,
			wantValidationTargets: []string{"wikiID", "attachmentID"},
		},

		"error-client-network": {
			wikiID:       1,
			attachmentID: 20,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:       1,
			attachmentID: 20,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-no-content": {
			wikiID:       1,
			attachmentID: 20,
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

			got, err := c.Wiki.Attachment.Download(ctx, tc.wikiID, tc.attachmentID)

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
