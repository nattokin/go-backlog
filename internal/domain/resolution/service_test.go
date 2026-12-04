package resolution_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/resolution"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestService_List(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError assert.ErrorAssertionFunc
		want        []*model.Resolution
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "resolutions", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Resolution.ListJSON), nil
			},
			want: []*model.Resolution{
				{ID: 0, Name: "Fixed"},
				{ID: 1, Name: "Won't Fix"},
				{ID: 2, Name: "Invalid"},
				{ID: 3, Name: "Duplication"},
				{ID: 4, Name: "Cannot Reproduce"},
			},
		},
		"success-empty": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Empty(t, query)
				return mock.NewResponse(`[]`), nil
			},
			want: []*model.Resolution{},
		},
		"error-client-network": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return tc.mockGetFn(t, ctx, spath, query)
			}
			s := resolution.NewService(method)
			got, err := s.List(context.Background())

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
