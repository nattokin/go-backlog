package user_test

import (
	"context"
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

func TestUserService_One(t *testing.T) {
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
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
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
