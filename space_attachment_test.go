package backlog_test

import (
	"io"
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

func TestSpaceAttachmentService(t *testing.T) {
	ctx := t.Context()

	t.Run("Upload", func(t *testing.T) {
		doFunc := func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/api/v2/space/attachment", req.URL.Path)
			require.NoError(t, req.ParseForm())
			assert.Empty(t, req.PostForm)
			assert.True(t, strings.HasPrefix(req.Header.Get("Content-Type"), "multipart/form-data"))
			// Read the streamed body to the end, as a transport does.
			_, err := io.Copy(io.Discard, req.Body)
			require.NoError(t, err)
			return mock.NewResponse(fixture.Attachment.UploadJSON), nil
		}

		c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
		require.NoError(t, err)

		f, err := os.Open("testdata/testfile")
		require.NoError(t, err)
		defer f.Close()

		got, err := c.Space.Attachment.Upload(ctx, "testfile", f)
		require.NoError(t, err)
		assert.Equal(t, fixture.Attachment.Upload, got)
	})

	t.Run("Upload/error", func(t *testing.T) {
		doFunc := mock.NewUnauthorizedDoFunc()

		c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
		require.NoError(t, err)

		_, err = c.Space.Attachment.Upload(ctx, "testfile", strings.NewReader("data"))
		var target *backlog.APIResponseError
		assert.ErrorAs(t, err, &target)
	})
}
