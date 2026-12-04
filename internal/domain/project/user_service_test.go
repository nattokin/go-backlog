package project_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestProjectUserService_List(t *testing.T) {
	opt := &option.OptionService{}

	cases := map[string]struct {
		projectKey string
		opts       []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-no-options": {
			projectKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/users", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
		},
		"success-excludeGroupMembers-true": {
			projectKey: "TEST2",
			opts:       []*option.APIParamOption{opt.WithExcludeGroupMembers(true)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"excludeGroupMembers": {"true"},
				}, query)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
		},
		"success-excludeGroupMembers-false": {
			projectKey: "TEST3",
			opts:       []*option.APIParamOption{opt.WithExcludeGroupMembers(false)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"excludeGroupMembers": {"false"},
				}, query)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
		},

		"error-validation-projectKey-empty": {
			projectKey:            "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectKey-zero": {
			projectKey:            "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-opt": {
			projectKey:            "TEST",
			opts:                  []*option.APIParamOption{mock.NewFailingCheckOption(option.ParamExcludeGroupMembers)},
			wantValidationTargets: []string{"test"},
		},
		"error-validation-all": {
			projectKey:            "",
			opts:                  []*option.APIParamOption{mock.NewFailingCheckOption(option.ParamExcludeGroupMembers)},
			wantValidationTargets: []string{"projectIDOrKey", "test"},
		},

		"error-nil-option-with-valid-values": {
			projectKey:             "TEST",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectKey:             "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			projectKey:  "TEST",
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-response-invalid-json": {
			projectKey: "TEST",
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
			s := project.NewUserService(method)
			users, err := s.List(context.Background(), tc.projectKey, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, users)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, users)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, users)
				return
			}

			assert.NoError(t, err)
			require.Len(t, users, 4)
			require.NotNil(t, users[0])
			assert.Equal(t, "admin", users[0].UserID)
			assert.Equal(t, "admin", users[0].Name)
			assert.Equal(t, "eguchi@nulab.example", users[0].MailAddress)
			assert.Equal(t, 1, users[0].RoleType)
		})
	}
}

func TestProjectUserService_Add(t *testing.T) {
	cases := map[string]struct {
		projectKey string
		userID     int

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectKey: "TEST",
			userID:     1,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/users", spath)
				assert.Equal(t, url.Values{
					"userId": {"1"},
				}, form)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
		},

		"error-validation-projectKey-empty": {
			projectKey:            "",
			userID:                1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-userID-zero": {
			projectKey:            "TEST",
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-all": {
			projectKey:            "",
			userID:                0,
			wantValidationTargets: []string{"projectIDOrKey", "userID"},
		},

		"error-response-invalid-json": {
			projectKey: "TEST",
			userID:     1,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				method.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPostFn(t, ctx, spath, form)
				}
			}
			s := project.NewUserService(method)
			u, err := s.Add(context.Background(), tc.projectKey, tc.userID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, u)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, u)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, u)
			assert.Equal(t, "admin", u.UserID)
			assert.Equal(t, "admin", u.Name)
			assert.Equal(t, "eguchi@nulab.example", u.MailAddress)
			assert.Equal(t, 1, u.RoleType)
		})
	}
}

func TestProjectUserService_Remove(t *testing.T) {
	cases := map[string]struct {
		projectKey string
		userID     int

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectKey: "TEST",
			userID:     1,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/users", spath)
				assert.Equal(t, url.Values{
					"userId": {"1"},
				}, form)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
		},
		"success-projectIDOrKey-number": {
			projectKey: "1234",
			userID:     1,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/1234/users", spath)
				assert.Equal(t, url.Values{
					"userId": {"1"},
				}, form)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
		},

		"error-validation-projectKey-empty": {
			projectKey:            "",
			userID:                1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-userID-zero": {
			projectKey:            "TEST",
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-all": {
			projectKey:            "",
			userID:                0,
			wantValidationTargets: []string{"projectIDOrKey", "userID"},
		},

		"error-response-invalid-json": {
			projectKey: "TEST",
			userID:     1,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				method.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockDeleteFn(t, ctx, spath, form)
				}
			}
			s := project.NewUserService(method)
			u, err := s.Remove(context.Background(), tc.projectKey, tc.userID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, u)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, u)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, u)
			assert.Equal(t, "admin", u.UserID)
			assert.Equal(t, "admin", u.Name)
			assert.Equal(t, "eguchi@nulab.example", u.MailAddress)
			assert.Equal(t, 1, u.RoleType)
		})
	}
}

func TestProjectUserService_AddAdmin(t *testing.T) {
	cases := map[string]struct {
		projectKey string
		userID     int

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectKey: "TEST",
			userID:     1,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/administrators", spath)
				assert.Equal(t, url.Values{
					"userId": {"1"},
				}, form)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
		},

		"error-validation-projectKey-empty": {
			projectKey:            "",
			userID:                1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-userID-zero": {
			projectKey:            "TEST",
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-all": {
			projectKey:            "",
			userID:                0,
			wantValidationTargets: []string{"projectIDOrKey", "userID"},
		},

		"error-response-invalid-json": {
			projectKey: "TEST",
			userID:     1,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				method.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPostFn(t, ctx, spath, form)
				}
			}
			s := project.NewUserService(method)
			u, err := s.AddAdmin(context.Background(), tc.projectKey, tc.userID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, u)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, u)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, u)
			assert.Equal(t, "admin", u.UserID)
			assert.Equal(t, "admin", u.Name)
			assert.Equal(t, "eguchi@nulab.example", u.MailAddress)
			assert.Equal(t, 1, u.RoleType)
		})
	}
}

func TestProjectUserService_Admins(t *testing.T) {
	cases := map[string]struct {
		projectKey string

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"error-client-network": {
			projectKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/administrators", spath)
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-validation-projectKey-empty": {
			projectKey:            "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectKey-zero": {
			projectKey:            "0",
			wantValidationTargets: []string{"projectIDOrKey"},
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
			s := project.NewUserService(method)
			users, err := s.Admins(context.Background(), tc.projectKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, users)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			assert.Error(t, err)
			tc.assertError(t, err)
			assert.Nil(t, users)
		})
	}
}

func TestProjectUserService_RemoveAdmin(t *testing.T) {
	cases := map[string]struct {
		projectKey string
		userID     int

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"error-client-network": {
			projectKey: "TEST",
			userID:     1,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/administrators", spath)
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-validation-projectKey-empty": {
			projectKey:            "",
			userID:                1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-userID-zero": {
			projectKey:            "TEST",
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-all": {
			projectKey:            "",
			userID:                0,
			wantValidationTargets: []string{"projectIDOrKey", "userID"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				method.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockDeleteFn(t, ctx, spath, form)
				}
			}
			s := project.NewUserService(method)
			u, err := s.RemoveAdmin(context.Background(), tc.projectKey, tc.userID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, u)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			assert.Error(t, err)
			tc.assertError(t, err)
			assert.Nil(t, u)
		})
	}
}
