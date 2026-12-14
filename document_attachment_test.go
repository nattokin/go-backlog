package backlog_test

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestDocumentAttachmentService_Add(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		documentID string
		fileName   string
		nilR       bool

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Attachment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			fileName:   "test.png",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/documents/0193b335c62173de9547bab5dd0b5324/attachments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)

				mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
				require.NoError(t, err)
				assert.Equal(t, "multipart/form-data", mediaType)

				// Read the streamed body to the end, as a transport does.
				part, err := multipart.NewReader(req.Body, params["boundary"]).NextPart()
				require.NoError(t, err)
				assert.Equal(t, "file", part.FormName())
				assert.Equal(t, "test.png", part.FileName())
				got, err := io.ReadAll(part)
				require.NoError(t, err)
				assert.Equal(t, "PNG", string(got))
				_, err = io.Copy(io.Discard, req.Body)
				require.NoError(t, err)

				return mock.NewResponse(fixture.Document.AttachmentJSON), nil
			},
			want: fixture.Document.Attachment,
		},

		"error-validation-documentID-empty": {
			documentID:            "",
			fileName:              "test.png",
			wantValidationTargets: []string{"documentID"},
		},
		"error-validation-fileName-blank": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			fileName:              "  ",
			wantValidationTargets: []string{"fileName"},
		},
		"error-validation-r-nil": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			fileName:              "test.png",
			nilR:                  true,
			wantValidationTargets: []string{"r"},
		},
		"error-validation-all": {
			documentID:            "",
			fileName:              "",
			nilR:                  true,
			wantValidationTargets: []string{"documentID", "fileName", "r"},
		},

		"error-client-network": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			fileName:   "test.png",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			documentID:  "0193b335c62173de9547bab5dd0b5324",
			fileName:    "test.png",
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			fileName:   "test.png",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				_, err := io.Copy(io.Discard, req.Body)
				require.NoError(t, err)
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

			var r io.Reader = strings.NewReader("PNG")
			if tc.nilR {
				r = nil
			}
			got, err := c.Document.Attachment.Add(ctx, tc.documentID, tc.fileName, r)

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

func TestDocumentAttachmentService_Download(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		documentID   string
		attachmentID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		wantFilename          string
		wantContentType       string
		wantBody              []byte
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			documentID:   "0193b335c62173de9547bab5dd0b5324",
			attachmentID: 22067,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/documents/0193b335c62173de9547bab5dd0b5324/attachments/22067", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("test.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "test.png",
			wantContentType: "image/png",
			wantBody:        []byte("PNG"),
		},

		"error-validation-documentID-empty": {
			documentID:            "",
			attachmentID:          22067,
			wantValidationTargets: []string{"documentID"},
		},
		"error-validation-attachmentID-zero": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			documentID:            "",
			attachmentID:          0,
			wantValidationTargets: []string{"documentID", "attachmentID"},
		},

		"error-client-network": {
			documentID:   "0193b335c62173de9547bab5dd0b5324",
			attachmentID: 22067,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			documentID:   "0193b335c62173de9547bab5dd0b5324",
			attachmentID: 22067,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-no-content": {
			documentID:   "0193b335c62173de9547bab5dd0b5324",
			attachmentID: 22067,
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

			got, err := c.Document.Attachment.Download(ctx, tc.documentID, tc.attachmentID)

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
