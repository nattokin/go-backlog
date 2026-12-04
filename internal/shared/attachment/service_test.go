package attachment_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/shared/attachment"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestService_List(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantIDs     []int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/attachments", spath)
				assert.Nil(t, query)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			wantIDs: []int{2, 5},
		},
		"error-client-network": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return tc.mockGetFn(t, ctx, spath, query)
			}
			s := attachment.NewService(m)
			got, err := s.List(context.Background(), "issues/TEST-1/attachments")

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.Len(t, got, len(tc.wantIDs))
			for i, id := range tc.wantIDs {
				assert.Equal(t, id, got[i].ID)
			}
		})
	}
}

func TestService_Delete(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockDeleteFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID      int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/attachments/8", spath)
				assert.Nil(t, form)
				return mock.NewResponse(fixture.Attachment.SingleJSON), nil
			},
			wantID: 8,
		},
		"error-client-network": {
			mockDeleteFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockDeleteFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockDeleteFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return tc.mockDeleteFn(t, ctx, spath, form)
			}
			s := attachment.NewService(m)
			got, err := s.Delete(context.Background(), "issues/TEST-1/attachments/8")

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestService_Download(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockDownloadFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantFilename    string
		wantContentType string
		assertError     assert.ErrorAssertionFunc
	}{
		"success": {
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/attachments/8", spath)
				assert.Nil(t, query)
				return mock.NewBinaryResponse("file.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "file.png",
			wantContentType: "image/png",
		},
		"error-client-network": {
			mockDownloadFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockDownloadFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Download = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return tc.mockDownloadFn(t, ctx, spath, query)
			}
			s := attachment.NewService(m)
			got, err := s.Download(context.Background(), "issues/TEST-1/attachments/8")

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
			require.NotNil(t, got.Body)
			got.Body.Close()
		})
	}
}
