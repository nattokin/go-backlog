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

func TestCustomFieldService_List(t *testing.T) {
	t.Parallel()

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
				assert.Equal(t, "projects/TEST/customFields", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.CustomField.ListJSON), nil
			},
			wantLen: 2,
		},
		"success-id": {
			projectIDOrKey: "6",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/6/customFields", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.CustomField.ListJSON), nil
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
			s := project.NewCustomFieldService(method)
			fields, err := s.List(context.Background(), tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, fields)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, fields)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, fields)
			assert.Len(t, fields, tc.wantLen)
		})
	}
}

func TestCustomFieldService_Create(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		fieldType      int
		name           string
		opts           []*option.APIParamOption

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success": {
			projectIDOrKey: "TEST",
			fieldType:      1,
			name:           "Sprint",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/customFields", spath)
				assert.Equal(t, url.Values{
					"name":   {"Sprint"},
					"typeId": {"1"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-with-opts": {
			projectIDOrKey: "TEST",
			fieldType:      1,
			name:           "Sprint",
			opts:           []*option.APIParamOption{o.WithDescription("sprint number"), o.WithRequired(true)},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"name":        {"Sprint"},
					"typeId":      {"1"},
					"description": {"sprint number"},
					"required":    {"true"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-numeric-opts": {
			projectIDOrKey: "TEST",
			fieldType:      3,
			name:           "Points",
			opts: []*option.APIParamOption{
				o.WithApplicableIssueTypeIDs([]int{1, 2}),
				o.WithMin(1),
				o.WithMax(10),
				o.WithInitialValue(5),
				o.WithUnit("pt"),
			},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"name":                   {"Points"},
					"typeId":                 {"3"},
					"applicableIssueTypes[]": {"1", "2"},
					"min":                    {"1"},
					"max":                    {"10"},
					"initialValue":           {"5"},
					"unit":                   {"pt"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-date-opts": {
			projectIDOrKey: "TEST",
			fieldType:      4,
			name:           "Deadline",
			opts: []*option.APIParamOption{
				o.WithInitialValueType(3),
				o.WithInitialDate("2025-01-01"),
				o.WithInitialShift(7),
			},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"name":             {"Deadline"},
					"typeId":           {"4"},
					"initialValueType": {"3"},
					"initialDate":      {"2025-01-01"},
					"initialShift":     {"7"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-date-range-opts": {
			projectIDOrKey: "TEST",
			fieldType:      4,
			name:           "Deadline",
			opts: []*option.APIParamOption{
				o.WithMinDate("2025-01-01"),
				o.WithMaxDate("2025-12-31"),
			},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"name":   {"Deadline"},
					"typeId": {"4"},
					"min":    {"2025-01-01"},
					"max":    {"2025-12-31"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-list-opts": {
			projectIDOrKey: "TEST",
			fieldType:      5,
			name:           "Priority",
			opts: []*option.APIParamOption{
				o.WithItems([]string{"High", "Low"}),
				o.WithAllowInput(true),
				o.WithAllowAddItem(false),
			},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"name":         {"Priority"},
					"typeId":       {"5"},
					"items[]":      {"High", "Low"},
					"allowInput":   {"true"},
					"allowAddItem": {"false"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			fieldType:             1,
			name:                  "Sprint",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-validation-fieldType-zero": {
			projectIDOrKey:        "TEST",
			fieldType:             0,
			name:                  "Sprint",
			wantValidationTargets: []string{"typeId"},
		},
		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			fieldType:             1,
			name:                  "",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-fieldType-and-name": {
			projectIDOrKey:        "TEST",
			fieldType:             0,
			name:                  "",
			wantValidationTargets: []string{"typeId", "name"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			fieldType:             0,
			name:                  "",
			wantValidationTargets: []string{"projectIDOrKey", "typeId", "name"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			fieldType:              1,
			name:                   "Sprint",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			fieldType:              0,
			name:                   "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			fieldType:      1,
			name:           "Sprint",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			fieldType:      0,
			name:           "",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			fieldType:      1,
			name:           "Sprint",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			fieldType:      1,
			name:           "Sprint",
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
			s := project.NewCustomFieldService(method)
			field, err := s.Create(context.Background(), tc.projectIDOrKey, tc.fieldType, tc.name, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, field)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, field)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, field)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, field)
			assert.Equal(t, 1, field.ID)
			assert.Equal(t, "Sprint", field.Name)
		})
	}
}

func TestCustomFieldService_Update(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int
		option         *option.APIParamOption
		opts           []*option.APIParamOption

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithName("Sprint Updated"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/customFields/1", spath)
				assert.Equal(t, url.Values{
					"name": {"Sprint Updated"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-with-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithName("Sprint Updated"),
			opts:           []*option.APIParamOption{o.WithRequired(true)},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"name":     {"Sprint Updated"},
					"required": {"true"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-applicable-issue-types": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithApplicableIssueTypeIDs([]int{1, 2}),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"applicableIssueTypes[]": {"1", "2"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-numeric-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithMin(1),
			opts: []*option.APIParamOption{
				o.WithMax(10),
				o.WithInitialValue(5),
				o.WithUnit("pt"),
			},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"min":          {"1"},
					"max":          {"10"},
					"initialValue": {"5"},
					"unit":         {"pt"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-date-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithInitialValueType(3),
			opts: []*option.APIParamOption{
				o.WithInitialDate("2025-01-01"),
				o.WithInitialShift(7),
			},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"initialValueType": {"3"},
					"initialDate":      {"2025-01-01"},
					"initialShift":     {"7"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-date-range-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithMinDate("2025-01-01"),
			opts:           []*option.APIParamOption{o.WithMaxDate("2025-12-31")},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"min": {"2025-01-01"},
					"max": {"2025-12-31"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},
		"success-list-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithItems([]string{"High", "Low"}),
			opts: []*option.APIParamOption{
				o.WithAllowInput(true),
				o.WithAllowAddItem(false),
			},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"items[]":      {"High", "Low"},
					"allowInput":   {"true"},
					"allowAddItem": {"false"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			customFieldID:         1,
			option:                o.WithName("Sprint Updated"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-customFieldID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         0,
			option:                o.WithName("Sprint Updated"),
			wantValidationTargets: []string{"customFieldId"},
		},

		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			option:                o.WithName(""),
			wantValidationTargets: []string{"name"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			customFieldID:         0,
			option:                o.WithName(""),
			wantValidationTargets: []string{"projectIDOrKey", "customFieldId", "name"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			customFieldID:          1,
			option:                 o.WithName("Sprint"),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			customFieldID:          0,
			option:                 o.WithName(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			customFieldID:  0,
			option:         mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithName("Sprint Updated"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			option:         o.WithName("Sprint Updated"),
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
			s := project.NewCustomFieldService(method)
			field, err := s.Update(context.Background(), tc.projectIDOrKey, tc.customFieldID, tc.option, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, field)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, field)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, field)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, field)
			assert.Equal(t, 1, field.ID)
		})
	}
}

func TestCustomFieldService_Delete(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/customFields/1", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			customFieldID:         1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-customFieldID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         0,
			wantValidationTargets: []string{"customFieldId"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			customFieldID:         0,
			wantValidationTargets: []string{"projectIDOrKey", "customFieldId"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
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
			s := project.NewCustomFieldService(method)
			field, err := s.Delete(context.Background(), tc.projectIDOrKey, tc.customFieldID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, field)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, field)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, field)
			assert.Equal(t, 1, field.ID)
			assert.Equal(t, "Sprint", field.Name)
		})
	}
}

func TestCustomFieldService_AddListItem(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int
		name           string

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			name:           "Item1",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/customFields/1/items", spath)
				assert.Equal(t, url.Values{
					"name": {"Item1"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			customFieldID:         1,
			name:                  "Item1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-customFieldID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         0,
			name:                  "Item1",
			wantValidationTargets: []string{"customFieldId"},
		},
		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			name:                  "",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			customFieldID:         0,
			name:                  "",
			wantValidationTargets: []string{"name", "projectIDOrKey", "customFieldId"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			name:           "Item1",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			name:           "Item1",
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
			s := project.NewCustomFieldService(method)
			field, err := s.AddListItem(context.Background(), tc.projectIDOrKey, tc.customFieldID, tc.name)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, field)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, field)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, field)
			assert.Equal(t, 1, field.ID)
		})
	}
}

func TestCustomFieldService_UpdateListItem(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int
		itemID         int
		name           string

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			name:           "Item1 Updated",
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/customFields/1/items/10", spath)
				assert.Equal(t, url.Values{
					"name": {"Item1 Updated"},
				}, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			customFieldID:         1,
			itemID:                10,
			name:                  "Item1 Updated",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-customFieldID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         0,
			itemID:                10,
			name:                  "Item1 Updated",
			wantValidationTargets: []string{"customFieldId"},
		},
		"error-validation-itemID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			itemID:                0,
			name:                  "Item1 Updated",
			wantValidationTargets: []string{"itemId"},
		},
		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			itemID:                10,
			name:                  "",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			customFieldID:         0,
			itemID:                0,
			name:                  "",
			wantValidationTargets: []string{"name", "projectIDOrKey", "customFieldId", "itemId"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			name:           "Item1 Updated",
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			name:           "Item1 Updated",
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
			s := project.NewCustomFieldService(method)
			field, err := s.UpdateListItem(context.Background(), tc.projectIDOrKey, tc.customFieldID, tc.itemID, tc.name)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, field)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, field)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, field)
			assert.Equal(t, 1, field.ID)
		})
	}
}

func TestCustomFieldService_DeleteListItem(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int
		itemID         int

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/customFields/1/items/10", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			customFieldID:         1,
			itemID:                10,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-customFieldID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         0,
			itemID:                10,
			wantValidationTargets: []string{"customFieldId"},
		},
		"error-validation-itemID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			itemID:                0,
			wantValidationTargets: []string{"itemId"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			customFieldID:         0,
			itemID:                0,
			wantValidationTargets: []string{"projectIDOrKey", "customFieldId", "itemId"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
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
			s := project.NewCustomFieldService(method)
			field, err := s.DeleteListItem(context.Background(), tc.projectIDOrKey, tc.customFieldID, tc.itemID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, field)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, field)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, field)
			assert.Equal(t, 1, field.ID)
		})
	}
}
