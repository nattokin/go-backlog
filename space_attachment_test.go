package backlog_test

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestSpaceAttachmentService_Upload(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	content, err := os.ReadFile("testdata/testfile")
	require.NoError(t, err)

	cases := map[string]struct {
		fileName string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want        *backlog.Attachment
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			fileName: "testfile",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/space/attachment", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)

				mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
				require.NoError(t, err)
				assert.Equal(t, "multipart/form-data", mediaType)

				// Read the streamed body to the end, as a transport does.
				part, err := multipart.NewReader(req.Body, params["boundary"]).NextPart()
				require.NoError(t, err)
				assert.Equal(t, "file", part.FormName())
				assert.Equal(t, "testfile", part.FileName())
				got, err := io.ReadAll(part)
				require.NoError(t, err)
				assert.Equal(t, content, got)
				_, err = io.Copy(io.Discard, req.Body)
				require.NoError(t, err)

				return mock.NewResponse(fixture.Attachment.UploadJSON), nil
			},
			want: fixture.Attachment.Upload,
		},

		"error-fileName-empty": {
			fileName:    "",
			assertError: mock.ErrorAs[*backlog.InternalClientError](),
		},

		"error-client-network": {
			fileName: "testfile",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			fileName:    "testfile",
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			fileName: "testfile",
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

			got, err := c.Space.Attachment.Upload(ctx, tc.fileName, strings.NewReader(string(content)))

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
