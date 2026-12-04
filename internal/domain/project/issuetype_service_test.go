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

func TestIssueTypeService_List(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		wantLen               int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/issueTypes", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.IssueType.ListJSON), nil
			},
			wantLen: 2,
		},
		"success-id": {
			projectIDOrKey: "6",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/6/issueTypes", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.IssueType.ListJSON), nil
			},
			wantLen: 2,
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
			s := project.NewIssueTypeService(method)
			issueTypes, err := s.List(context.Background(), tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, issueTypes)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, issueTypes)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, issueTypes)
			assert.Len(t, issueTypes, tc.wantLen)
		})
	}
}

func TestIssueTypeService_Create(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		name           string
		color          string
		opts           []*option.APIParamOption

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-minimum": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/issueTypes", spath)
				assert.Equal(t, url.Values{
					"name":  {"Bug"},
					"color": {"#e30000"},
				}, form)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
		},
		"success-with-opts": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []*option.APIParamOption{o.WithTemplateSummary("summary")},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"color":           {"#e30000"},
					"name":            {"Bug"},
					"templateSummary": {"summary"},
				}, form)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			name:                  "Bug",
			color:                 "#e30000",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			color:                 "#e30000",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-color-empty": {
			projectIDOrKey:        "TEST",
			name:                  "Bug",
			color:                 "",
			wantValidationTargets: []string{"color"},
		},
		"error-validation-name-and-color-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			color:                 "",
			wantValidationTargets: []string{"name", "color"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			name:                  "",
			color:                 "",
			wantValidationTargets: []string{"projectIDOrKey", "name", "color"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			name:                   "Bug",
			color:                  "#e30000",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			name:                   "",
			color:                  "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			color:          "",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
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
			s := project.NewIssueTypeService(method)
			issueType, err := s.Create(context.Background(), tc.projectIDOrKey, tc.name, tc.color, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, issueType)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, issueType)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, issueType)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, issueType)
			assert.Equal(t, 1, issueType.ID)
			assert.Equal(t, "Bug", issueType.Name)
			assert.Equal(t, "#e30000", issueType.Color)
		})
	}
}

func TestIssueTypeService_Update(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		issueTypeID    int
		option         *option.APIParamOption
		opts           []*option.APIParamOption

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			option:         o.WithName("Bug Updated"),
			opts:           []*option.APIParamOption{o.WithColor("#990000")},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/issueTypes/1", spath)
				assert.Equal(t, url.Values{
					"name":  {"Bug Updated"},
					"color": {"#990000"},
				}, form)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			issueTypeID:           1,
			option:                o.WithName("Bug Updated"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-issueTypeID-zero": {
			projectIDOrKey:        "TEST",
			issueTypeID:           0,
			option:                o.WithName("Bug Updated"),
			wantValidationTargets: []string{"issueTypeId"},
		},

		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			option:                o.WithName(""),
			wantValidationTargets: []string{"name"},
		},

		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			option:                o.WithName("Bug"),
			opts:                  []*option.APIParamOption{o.WithColor("")},
			wantValidationTargets: []string{"color"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			issueTypeID:           0,
			option:                o.WithName(""),
			opts:                  []*option.APIParamOption{o.WithColor("")},
			wantValidationTargets: []string{"projectIDOrKey", "issueTypeId", "name", "color"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			issueTypeID:            1,
			option:                 o.WithName("Bug"),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			issueTypeID:            0,
			option:                 o.WithName(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			option:         mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			issueTypeID:    0,
			option:         mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			option:         o.WithName("Bug Updated"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			option:         o.WithName("Bug Updated"),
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
			s := project.NewIssueTypeService(method)
			issueType, err := s.Update(context.Background(), tc.projectIDOrKey, tc.issueTypeID, tc.option, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, issueType)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, issueType)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, issueType)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, issueType)
			assert.Equal(t, 1, issueType.ID)
		})
	}
}

func TestIssueTypeService_Delete(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey        string
		issueTypeID           int
		substituteIssueTypeID int

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 2,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/issueTypes/1", spath)
				assert.Equal(t, url.Values{
					"substituteIssueTypeId": {"2"},
				}, form)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			issueTypeID:           1,
			substituteIssueTypeID: 2,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-issueTypeID-zero": {
			projectIDOrKey:        "TEST",
			issueTypeID:           0,
			substituteIssueTypeID: 2,
			wantValidationTargets: []string{"issueTypeId"},
		},
		"error-validation-substituteIssueTypeID-zero": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 0,
			wantValidationTargets: []string{"substituteIssueTypeId"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			issueTypeID:           0,
			substituteIssueTypeID: 0,
			wantValidationTargets: []string{"projectIDOrKey", "issueTypeId", "substituteIssueTypeId"},
		},

		"error-client-network": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 2,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 2,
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
			s := project.NewIssueTypeService(method)
			issueType, err := s.Delete(context.Background(), tc.projectIDOrKey, tc.issueTypeID, tc.substituteIssueTypeID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, issueType)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, issueType)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, issueType)
			assert.Equal(t, 1, issueType.ID)
		})
	}
}
