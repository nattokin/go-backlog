package sharedfile_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/shared/sharedfile"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestService_List(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantFirstID int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/sharedFiles", spath)
				assert.Nil(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			wantFirstID: 454403,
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
			s := sharedfile.NewService(m)
			got, err := s.List(context.Background(), "issues/TEST-1/sharedFiles")

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotEmpty(t, got)
			assert.Equal(t, tc.wantFirstID, got[0].ID)
		})
	}
}

func TestService_Link(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		sharedFileIDs []int

		mockPostFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantFirstID int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			sharedFileIDs: []int{454403, 54},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/sharedFiles", spath)
				assert.Equal(t, url.Values{
					"fileId[]": {"454403", "54"},
				}, form)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			wantFirstID: 454403,
		},
		"error-client-network": {
			sharedFileIDs: []int{1},
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			sharedFileIDs: []int{1},
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			sharedFileIDs: []int{1},
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return tc.mockPostFn(t, ctx, spath, form)
			}
			s := sharedfile.NewService(m)
			got, err := s.Link(context.Background(), "issues/TEST-1/sharedFiles", tc.sharedFileIDs)

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotEmpty(t, got)
			assert.Equal(t, tc.wantFirstID, got[0].ID)
		})
	}
}

func TestService_Unlink(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockDeleteFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID      int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/sharedFiles/454403", spath)
				assert.Nil(t, form)
				return mock.NewResponse(fixture.SharedFile.SingleJSON), nil
			},
			wantID: 454403,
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
			s := sharedfile.NewService(m)
			got, err := s.Unlink(context.Background(), "issues/TEST-1/sharedFiles/454403")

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
