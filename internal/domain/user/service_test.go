package user_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/user"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestUserService_List(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn   func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)
		wantLen     int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
			wantLen: 4,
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
			s := user.NewService(method)
			users, err := s.List(context.Background())

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, users)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.Len(t, users, tc.wantLen)
			require.NotNil(t, users[0])
			assert.Equal(t, "admin", users[0].UserID)
			assert.Equal(t, "admin", users[0].Name)
			assert.Equal(t, "eguchi@nulab.example", users[0].MailAddress)
			assert.Equal(t, 1, users[0].RoleType)
		})
	}
}

func TestUserService_One(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		id int

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-id-1": {
			id: 1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "users/1", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
		},
		"success-id-100": {
			id: 100,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "users/100", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
		},

		"error-validation-id-zero": {
			id:                    0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-id-negative": {
			id:                    -1,
			wantValidationTargets: []string{"userID"},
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
			s := user.NewService(method)
			got, err := s.One(context.Background(), tc.id)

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
			assert.Equal(t, "admin", got.UserID)
			assert.Equal(t, "admin", got.Name)
			assert.Equal(t, "eguchi@nulab.example", got.MailAddress)
			assert.Equal(t, 1, got.RoleType)
		})
	}
}

func TestUserService_Me(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn   func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/myself", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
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
			s := user.NewService(method)
			got, err := s.Me(context.Background())

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, "admin", got.UserID)
			assert.Equal(t, "admin", got.Name)
			assert.Equal(t, "eguchi@nulab.example", got.MailAddress)
			assert.Equal(t, 1, got.RoleType)
		})
	}
}

func TestUserService_Icon(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		id int

		mockDownloadFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantFilename          string
		wantContentType       string
	}{
		"success-id-1": {
			id: 1,
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/1/icon", spath)
				assert.Empty(t, query)
				return mock.NewBinaryResponse("avatar.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "avatar.png",
			wantContentType: "image/png",
		},
		"success-id-100": {
			id: 100,
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/100/icon", spath)
				assert.Empty(t, query)
				return mock.NewBinaryResponse("avatar.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "avatar.png",
			wantContentType: "image/png",
		},

		"error-validation-id-zero": {
			id:                    0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-id-negative": {
			id:                    -1,
			wantValidationTargets: []string{"userID"},
		},

		"error-client-network": {
			id: 1,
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
			s := user.NewService(method)
			got, err := s.Icon(context.Background(), tc.id)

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
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
			require.NotNil(t, got.Body)
			got.Body.Close()
		})
	}
}
