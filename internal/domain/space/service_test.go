package space_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/space"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestService_Info(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError  assert.ErrorAssertionFunc
		wantSpaceKey string
		wantName     string
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "space", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Space.SpaceJSON), nil
			},
			wantSpaceKey: "nulab",
			wantName:     "Nulab Inc.",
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
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := space.NewService(method)
			got, err := s.Info(context.Background())

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantSpaceKey, got.SpaceKey)
			assert.Equal(t, tc.wantName, got.Name)
		})
	}
}

func TestService_DiskUsage(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError   assert.ErrorAssertionFunc
		wantCapacity  int
		wantIssue     int
		wantDetailLen int
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "space/diskUsage", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Space.DiskUsageJSON), nil
			},
			wantCapacity:  1073741824,
			wantIssue:     119511,
			wantDetailLen: 1,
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
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := space.NewService(method)
			got, err := s.DiskUsage(context.Background())

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantCapacity, got.Capacity)
			assert.Equal(t, tc.wantIssue, got.Issue)
			assert.Len(t, got.Details, tc.wantDetailLen)
		})
	}
}

func TestService_Notification(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError assert.ErrorAssertionFunc
		wantContent string
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "space/notification", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Space.NotificationJSON), nil
			},
			wantContent: "Backlog is a project management tool.",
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
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := space.NewService(method)
			got, err := s.Notification(context.Background())

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantContent, got.Content)
		})
	}
}

func TestService_UpdateNotification(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		content string

		mockPutFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantContent           string
	}{
		"success": {
			content: "Backlog is a project management tool.",
			mockPutFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "space/notification", spath)
				assert.Equal(t, url.Values{
					"content": {"Backlog is a project management tool."},
				}, form)
				return mock.NewResponse(fixture.Space.NotificationJSON), nil
			},
			wantContent: "Backlog is a project management tool.",
		},

		"error-validation-content-empty": {
			content:               "",
			wantValidationTargets: []string{"content"},
		},

		"error-client-network": {
			content: "some content",
			mockPutFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			content: "some content",
			mockPutFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPutFn != nil {
				method.Put = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPutFn(t, ctx, spath, form)
				}
			}
			s := space.NewService(method)
			got, err := s.UpdateNotification(context.Background(), tc.content)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantContent, got.Content)
		})
	}
}

func TestService_Icon(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockDownloadFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError     assert.ErrorAssertionFunc
		wantFilename    string
		wantContentType string
	}{
		"success": {
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "space/image", spath)
				assert.Empty(t, query)
				return mock.NewBinaryResponse("space.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "space.png",
			wantContentType: "image/png",
		},
		"error-client-network": {
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDownloadFn != nil {
				method.Download = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockDownloadFn(t, ctx, spath, query)
				}
			}
			s := space.NewService(method)
			got, err := s.Icon(context.Background())

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
		})
	}
}
