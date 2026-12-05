package project_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestService_List(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		opts []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		wantIDs                []int
		wantNames              []string
		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-without-option": {
			opts: []*option.APIParamOption{},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Project.ListJSON), nil
			},
			wantIDs:   []int{1, 2, 3},
			wantNames: []string{"test", "test2", "test3"},
		},
		"success-with-option": {
			opts: []*option.APIParamOption{o.WithAll(false), o.WithArchived(true)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"all":      {"false"},
					"archived": {"true"},
				}, query)
				return mock.NewResponse(fixture.Project.ListJSON), nil
			},
			wantIDs:   []int{1, 2, 3},
			wantNames: []string{"test", "test2", "test3"},
		},

		// WithTextFormattingRule is not in List's valid types (all, archived only)
		// → InvalidOptionKeyError, not ValidationErrors
		"error-validation-opt-single": {
			opts:        []*option.APIParamOption{o.WithTextFormattingRule("")},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-nil-option-with-valid-values": {
			opts:                   []*option.APIParamOption{o.WithAll(true), nil},
			wantInvalidOptionError: true,
		},
		// WithTextFormattingRule hits invalid key before nil is checked
		// → InvalidOptionKeyError
		"error-nil-option-with-invalid-values": {
			opts:        []*option.APIParamOption{o.WithTextFormattingRule(""), nil},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-invalid-type-with-valid-values": {
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			opts:        []*option.APIParamOption{o.WithTextFormattingRule(""), mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			opts:        []*option.APIParamOption{mock.NewFailingSetOption(option.ParamAll)},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			opts: []*option.APIParamOption{},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			opts: []*option.APIParamOption{},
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
			s := project.NewService(method)
			projects, err := s.List(context.Background(), tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, projects)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, projects)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, projects)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, projects)
			assert.Len(t, projects, len(tc.wantIDs))
			for i := range projects {
				assert.Equal(t, tc.wantIDs[i], projects[i].ID)
				assert.Equal(t, tc.wantNames[i], projects[i].Name)
			}
		})
	}
}

func TestService_One(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},
		"success-id": {
			projectIDOrKey: strconv.Itoa(6),
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/6", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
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
			s := project.NewService(method)
			p, err := s.One(context.Background(), tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, p)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, p)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, p)
			assert.Equal(t, 6, p.ID)
			assert.Equal(t, "TEST", p.ProjectKey)
			assert.Equal(t, "test", p.Name)
		})
	}
}

func TestService_Create(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		key  string
		name string
		opts []*option.APIParamOption

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-minimum": {
			key:  "TEST",
			name: "test",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects", spath)
				assert.Equal(t, url.Values{
					"key":  {"TEST"},
					"name": {"test"},
				}, form)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},
		"success-without-option": {
			key:  "TEST",
			name: "test",
			opts: []*option.APIParamOption{},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"key":  {"TEST"},
					"name": {"test"},
				}, form)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},
		"success-with-options": {
			key:  "TEST",
			name: "test",
			opts: []*option.APIParamOption{
				o.WithChartEnabled(true),
				o.WithSubtaskingEnabled(true),
				o.WithGrandchildIssueEnabled(true),
				o.WithProjectLeaderCanEditProjectLeader(true),
				o.WithTextFormattingRule("backlog"),
			},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"key":                               {"TEST"},
					"name":                              {"test"},
					"chartEnabled":                      {"true"},
					"subtaskingEnabled":                 {"true"},
					"grandchildIssueEnabled":            {"true"},
					"projectLeaderCanEditProjectLeader": {"true"},
					"textFormattingRule":                {"backlog"},
				}, form)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},

		"error-validation-key-empty": {
			key:                   "",
			name:                  "test",
			wantValidationTargets: []string{"key"},
		},
		"error-validation-name-empty": {
			key:                   "TEST",
			name:                  "",
			wantValidationTargets: []string{"name"},
		},

		"error-validation-opt-single": {
			key:                   "TEST",
			name:                  "test",
			opts:                  []*option.APIParamOption{o.WithTextFormattingRule("")},
			wantValidationTargets: []string{"textFormattingRule"},
		},

		"error-validation-all": {
			key:                   "",
			name:                  "",
			opts:                  []*option.APIParamOption{o.WithTextFormattingRule("")},
			wantValidationTargets: []string{"key", "name", "textFormattingRule"},
		},

		// WithAll is not in Create's valid types → InvalidOptionKeyError (not InvalidOptionError)
		"error-nil-option-with-valid-values": {
			key:         "TEST",
			name:        "test",
			opts:        []*option.APIParamOption{o.WithAll(true), nil},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-nil-option-with-invalid-values": {
			key:                    "",
			name:                   "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			key:         "TEST",
			name:        "test",
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			key:         "",
			name:        "",
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			key:  "TEST",
			name: "test",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			key:  "TEST",
			name: "test",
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
			s := project.NewService(method)
			p, err := s.Create(context.Background(), tc.key, tc.name, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, p)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, p)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, p)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, p)
			assert.Equal(t, tc.key, p.ProjectKey)
			assert.Equal(t, tc.name, p.Name)
		})
	}
}

func TestService_Update(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		option         *option.APIParamOption
		opts           []*option.APIParamOption

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			option:         o.WithName("test"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST", spath)
				assert.Equal(t, url.Values{
					"name": {"test"},
				}, form)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},
		"success-id": {
			projectIDOrKey: "1234",
			option:         o.WithName("test"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/1234", spath)
				assert.Equal(t, url.Values{
					"name": {"test"},
				}, form)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},
		"success-full-options": {
			projectIDOrKey: "TEST",
			option:         o.WithKey("TEST1"),
			opts: []*option.APIParamOption{
				o.WithName("test1"),
				o.WithChartEnabled(true),
				o.WithSubtaskingEnabled(true),
				o.WithProjectLeaderCanEditProjectLeader(true),
				o.WithTextFormattingRule("backlog"),
				o.WithArchived(true),
				o.WithGrandchildIssueEnabled(true),
			},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"key":                               {"TEST1"},
					"name":                              {"test1"},
					"chartEnabled":                      {"true"},
					"subtaskingEnabled":                 {"true"},
					"projectLeaderCanEditProjectLeader": {"true"},
					"textFormattingRule":                {"backlog"},
					"archived":                          {"true"},
					"grandchildIssueEnabled":            {"true"},
				}, form)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			option:                o.WithName("test"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			option:                o.WithName("test"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			option:                o.WithTextFormattingRule(""),
			wantValidationTargets: []string{"textFormattingRule"},
		},

		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			option:                o.WithName("test"),
			opts:                  []*option.APIParamOption{o.WithTextFormattingRule("")},
			wantValidationTargets: []string{"textFormattingRule"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			option:                o.WithTextFormattingRule(""),
			opts:                  []*option.APIParamOption{o.WithKey("")},
			wantValidationTargets: []string{"projectIDOrKey", "textFormattingRule", "key"},
		},

		// WithAll is not in Update's valid types → InvalidOptionKeyError (not InvalidOptionError)
		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			option:         o.WithName("test"),
			opts:           []*option.APIParamOption{o.WithAll(true), nil},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			option:                 o.WithTextFormattingRule(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			option:         o.WithName("test"),
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			option:         o.WithTextFormattingRule(""),
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			option:         o.WithName("test"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			option:         o.WithName("test"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPatchFn != nil {
				method.Patch = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPatchFn(t, ctx, spath, form)
				}
			}
			s := project.NewService(method)
			p, err := s.Update(context.Background(), tc.projectIDOrKey, tc.option, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, p)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, p)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, p)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, p)
		})
	}
}

func TestService_Delete(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},
		"success-id": {
			projectIDOrKey: "1234",
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/1234", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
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
			s := project.NewService(method)
			p, err := s.Delete(context.Background(), tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, p)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, p)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, p)
			assert.Equal(t, "TEST", p.ProjectKey)
		})
	}
}

func TestService_DiskUsage(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantProjectID         int
		wantIssue             int
	}{
		"success": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/diskUsage", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Project.DiskUsageJSON), nil
			},
			wantProjectID: 1,
			wantIssue:     11931,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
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
			s := project.NewService(method)
			got, err := s.DiskUsage(context.Background(), tc.projectIDOrKey)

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
			assert.Equal(t, tc.wantProjectID, got.ProjectID)
			assert.Equal(t, tc.wantIssue, got.Issue)
		})
	}
}

func TestService_Icon(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string

		mockDownloadFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantFilename          string
		wantContentType       string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/image", spath)
				assert.Empty(t, query)
				return mock.NewBinaryResponse("icon.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "icon.png",
			wantContentType: "image/png",
		},
		"success-id": {
			projectIDOrKey: "123",
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/123/image", spath)
				assert.Empty(t, query)
				return mock.NewBinaryResponse("icon.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "icon.png",
			wantContentType: "image/png",
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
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
			s := project.NewService(method)
			got, err := s.Icon(context.Background(), tc.projectIDOrKey)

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
