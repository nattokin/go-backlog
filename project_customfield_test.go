package backlog_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestProjectCustomFieldService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.CustomField
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/customFields", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.CustomField.ListJSON), nil
			},
			want: fixture.CustomField.List,
		},
		"success-id": {
			projectIDOrKey: "6",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/6/customFields", req.URL.Path)
				return mock.NewResponse(fixture.CustomField.ListJSON), nil
			},
			want: fixture.CustomField.List,
		},
		"success-empty": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.CustomField{},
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
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.CustomField.List(ctx, tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectCustomFieldService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.CustomField.Option

	cases := map[string]struct {
		projectIDOrKey string
		fieldType      backlog.CustomFieldType
		name           string
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.CustomField
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/customFields", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":   {"Sprint"},
					"typeId": {"1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-with-opts": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			opts: []backlog.RequestOption{
				o.WithDescription("sprint number"),
				o.WithRequired(true),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":        {"Sprint"},
					"typeId":      {"1"},
					"description": {"sprint number"},
					"required":    {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-numeric-opts": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeNumber,
			name:           "Points",
			opts: []backlog.RequestOption{
				o.WithApplicableIssueTypeIDs([]int{1, 2}),
				o.WithMin(1),
				o.WithMax(10),
				o.WithInitialValue(5),
				o.WithUnit("pt"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":                   {"Points"},
					"typeId":                 {"3"},
					"applicableIssueTypes[]": {"1", "2"},
					"min":                    {"1"},
					"max":                    {"10"},
					"initialValue":           {"5"},
					"unit":                   {"pt"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-date-opts": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeDate,
			name:           "Deadline",
			opts: []backlog.RequestOption{
				o.WithInitialValueType(backlog.CustomFieldInitialValueTypeDate),
				o.WithInitialDate("2025-01-01"),
				o.WithInitialShift(7),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":             {"Deadline"},
					"typeId":           {"4"},
					"initialValueType": {"3"},
					"initialDate":      {"2025-01-01"},
					"initialShift":     {"7"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-date-range-opts": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeDate,
			name:           "Deadline",
			opts: []backlog.RequestOption{
				o.WithMinDate("2025-01-01"),
				o.WithMaxDate("2025-12-31"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":   {"Deadline"},
					"typeId": {"4"},
					"min":    {"2025-01-01"},
					"max":    {"2025-12-31"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-list-opts": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeSingleList,
			name:           "Priority",
			opts: []backlog.RequestOption{
				o.WithItems([]string{"High", "Low"}),
				o.WithAllowInput(true),
				o.WithAllowAddItem(false),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":         {"Priority"},
					"typeId":       {"5"},
					"items[]":      {"High", "Low"},
					"allowInput":   {"true"},
					"allowAddItem": {"false"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			fieldType:             backlog.CustomFieldTypeText,
			name:                  "Sprint",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-fieldType-zero": {
			projectIDOrKey:        "TEST",
			fieldType:             0,
			name:                  "Sprint",
			wantValidationTargets: []string{"fieldType"},
		},
		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			fieldType:             backlog.CustomFieldTypeText,
			name:                  "",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-applicable-issue-types-empty": {
			projectIDOrKey:        "TEST",
			fieldType:             backlog.CustomFieldTypeText,
			name:                  "Sprint",
			opts:                  []backlog.RequestOption{o.WithApplicableIssueTypeIDs(nil)},
			wantValidationTargets: []string{"ids"},
		},
		"error-validation-items-empty": {
			projectIDOrKey:        "TEST",
			fieldType:             backlog.CustomFieldTypeSingleList,
			name:                  "Priority",
			opts:                  []backlog.RequestOption{o.WithItems(nil)},
			wantValidationTargets: []string{"items"},
		},
		"error-validation-fieldType-and-name": {
			projectIDOrKey:        "TEST",
			fieldType:             0,
			name:                  "",
			wantValidationTargets: []string{"fieldType", "name"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			fieldType:             0,
			name:                  "",
			wantValidationTargets: []string{"projectIDOrKey", "fieldType", "name"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			opts:           []backlog.RequestOption{o.WithRequired(true), nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			fieldType:      0,
			name:           "",
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-without-applicable-issue-types": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			opts:           []backlog.RequestOption{o.WithoutApplicableIssueTypes()},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-without-items": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeSingleList,
			name:           "Priority",
			opts:           []backlog.RequestOption{o.WithoutItems()},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-typeId": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamTypeID.Value()}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-name": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			opts:           []backlog.RequestOption{o.WithName("other")},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			opts:           []backlog.RequestOption{&failingSetOption{key: "invalid"}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			fieldType:      0,
			name:           "",
			opts:           []backlog.RequestOption{&failingSetOption{key: "invalid"}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamRequired.Value()}},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			fieldType:      backlog.CustomFieldTypeText,
			name:           "Sprint",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.CustomField.Create(ctx, tc.projectIDOrKey, tc.fieldType, tc.name, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectCustomFieldService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.CustomField.Option

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int
		opt            backlog.RequestOption
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.CustomField
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithName("Sprint Updated"),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/customFields/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"Sprint Updated"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-with-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithName("Sprint Updated"),
			opts: []backlog.RequestOption{
				o.WithRequired(true),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":     {"Sprint Updated"},
					"required": {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-applicable-issue-types": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithApplicableIssueTypeIDs([]int{1, 2}),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"applicableIssueTypes[]": {"1", "2"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-all-issue-types": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithoutApplicableIssueTypes(),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"applicableIssueTypes[]": {""},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-remove-items": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithoutItems(),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"items[]": {""}}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-numeric-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithMin(1),
			opts: []backlog.RequestOption{
				o.WithMax(10),
				o.WithInitialValue(5),
				o.WithUnit("pt"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"min":          {"1"},
					"max":          {"10"},
					"initialValue": {"5"},
					"unit":         {"pt"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-date-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithInitialValueType(backlog.CustomFieldInitialValueTypeDate),
			opts: []backlog.RequestOption{
				o.WithInitialDate("2025-01-01"),
				o.WithInitialShift(7),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"initialValueType": {"3"},
					"initialDate":      {"2025-01-01"},
					"initialShift":     {"7"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-date-range-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithMinDate("2025-01-01"),
			opts: []backlog.RequestOption{
				o.WithMaxDate("2025-12-31"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"min": {"2025-01-01"},
					"max": {"2025-12-31"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},
		"success-list-opts": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithItems([]string{"High", "Low"}),
			opts: []backlog.RequestOption{
				o.WithAllowInput(true),
				o.WithAllowAddItem(false),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"items[]":      {"High", "Low"},
					"allowInput":   {"true"},
					"allowAddItem": {"false"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},

		"error-validation-opt-no-parameter": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-and-projectIDOrKey": {
			projectIDOrKey:        "",
			customFieldID:         1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"projectIDOrKey", "opt"},
		},
		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			customFieldID:         1,
			opt:                   o.WithName("Sprint Updated"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-customFieldID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         0,
			opt:                   o.WithName("Sprint Updated"),
			wantValidationTargets: []string{"customFieldID"},
		},
		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			opt:                   o.WithName(""),
			wantValidationTargets: []string{"name"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			opt:                   o.WithName("Sprint Updated"),
			opts:                  []backlog.RequestOption{o.WithInitialDate("2025/01/01")},
			wantValidationTargets: []string{"date"},
		},
		"error-validation-applicable-issue-types-empty": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			opt:                   o.WithApplicableIssueTypeIDs([]int{}),
			wantValidationTargets: []string{"ids"},
		},
		"error-validation-items-empty": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			opt:                   o.WithItems([]string{}),
			wantValidationTargets: []string{"items"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			customFieldID:         0,
			opt:                   o.WithName(""),
			wantValidationTargets: []string{"projectIDOrKey", "customFieldID", "name"},
		},

		"error-nil-fixed-option": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            nil,
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithName("Sprint Updated"),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			customFieldID:  0,
			opt:            o.WithName(""),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-duplicate-applicable-issue-types": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithApplicableIssueTypeIDs([]int{1}),
			opts:           []backlog.RequestOption{o.WithoutApplicableIssueTypes()},
			assertError:    mock.ErrorAs[*backlog.DuplicateOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			customFieldID:  0,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            &failingSetOption{key: option.ParamName.Value()},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithName("Sprint Updated"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithName("Sprint Updated"),
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			opt:            o.WithName("Sprint Updated"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.CustomField.Update(ctx, tc.projectIDOrKey, tc.customFieldID, tc.opt, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// TestProjectCustomFieldService_Create_readBack verifies that the type-specific settings
// sent through options can be read back from the decoded response.
func TestProjectCustomFieldService_Create_readBack(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		fieldType backlog.CustomFieldType
		opts      func(o *backlog.ProjectCustomFieldOptionService) []backlog.RequestOption
		wantForm  map[string]string
		respJSON  string
		want      *backlog.CustomField
	}{
		"number": {
			fieldType: backlog.CustomFieldTypeNumber,
			opts: func(o *backlog.ProjectCustomFieldOptionService) []backlog.RequestOption {
				return []backlog.RequestOption{o.WithMin(0), o.WithMax(100), o.WithInitialValue(8), o.WithUnit("h")}
			},
			wantForm: map[string]string{"min": "0", "max": "100", "initialValue": "8", "unit": "h"},
			respJSON: fixture.CustomField.NumberJSON,
			want:     fixture.CustomField.Number,
		},
		"date": {
			fieldType: backlog.CustomFieldTypeDate,
			opts: func(o *backlog.ProjectCustomFieldOptionService) []backlog.RequestOption {
				return []backlog.RequestOption{
					o.WithMinDate("2024-01-15"), o.WithMaxDate("2024-12-31"), o.WithInitialValueType(backlog.CustomFieldInitialValueTypeShift), o.WithInitialShift(7),
				}
			},
			wantForm: map[string]string{"min": "2024-01-15", "max": "2024-12-31", "initialValueType": "2", "initialShift": "7"},
			respJSON: fixture.CustomField.DateJSON,
			want:     fixture.CustomField.Date,
		},
		"checkbox": {
			fieldType: backlog.CustomFieldTypeCheckbox,
			opts: func(o *backlog.ProjectCustomFieldOptionService) []backlog.RequestOption {
				return []backlog.RequestOption{o.WithItems([]string{"Windows"}), o.WithAllowInput(true), o.WithAllowAddItem(true)}
			},
			wantForm: map[string]string{"items[]": "Windows", "allowInput": "true", "allowAddItem": "true"},
			respJSON: fixture.CustomField.CheckBoxJSON,
			want:     fixture.CustomField.CheckBox,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			doFunc := func(r *http.Request) (*http.Response, error) {
				require.NoError(t, r.ParseForm())
				for k, v := range tc.wantForm {
					assert.Equal(t, v, r.PostForm.Get(k), k)
				}
				return mock.NewResponse(tc.respJSON), nil
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.CustomField.Create(t.Context(), "TEST", tc.fieldType, tc.want.Name, tc.opts(c.Project.CustomField.Option)...)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectCustomFieldService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.CustomField
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/customFields/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			customFieldID:         1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-customFieldID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         0,
			wantValidationTargets: []string{"customFieldID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			customFieldID:         0,
			wantValidationTargets: []string{"projectIDOrKey", "customFieldID"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.CustomField.Delete(ctx, tc.projectIDOrKey, tc.customFieldID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectCustomFieldService_AddListItem(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int
		name           string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.CustomField
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			name:           "Item1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/customFields/1/items", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"Item1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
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
			wantValidationTargets: []string{"customFieldID"},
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
			wantValidationTargets: []string{"projectIDOrKey", "customFieldID", "name"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			name:           "Item1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			name:           "Item1",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			name:           "Item1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.CustomField.AddListItem(ctx, tc.projectIDOrKey, tc.customFieldID, tc.name)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectCustomFieldService_UpdateListItem(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int
		itemID         int
		name           string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.CustomField
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			name:           "Item1 Updated",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/customFields/1/items/10", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"Item1 Updated"},
				}, req.PostForm)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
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
			wantValidationTargets: []string{"customFieldID"},
		},
		"error-validation-itemID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			itemID:                0,
			name:                  "Item1 Updated",
			wantValidationTargets: []string{"itemID"},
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
			wantValidationTargets: []string{"projectIDOrKey", "customFieldID", "itemID", "name"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			name:           "Item1 Updated",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			name:           "Item1 Updated",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			name:           "Item1 Updated",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.CustomField.UpdateListItem(ctx, tc.projectIDOrKey, tc.customFieldID, tc.itemID, tc.name)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectCustomFieldService_DeleteListItem(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		customFieldID  int
		itemID         int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.CustomField
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/customFields/1/items/10", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.CustomField.SingleJSON), nil
			},
			want: fixture.CustomField.Single,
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
			wantValidationTargets: []string{"customFieldID"},
		},
		"error-validation-itemID-zero": {
			projectIDOrKey:        "TEST",
			customFieldID:         1,
			itemID:                0,
			wantValidationTargets: []string{"itemID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			customFieldID:         0,
			itemID:                0,
			wantValidationTargets: []string{"projectIDOrKey", "customFieldID", "itemID"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			customFieldID:  1,
			itemID:         10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.CustomField.DeleteListItem(ctx, tc.projectIDOrKey, tc.customFieldID, tc.itemID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectCustomFieldOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	s := c.Project.CustomField.Option

	cases := map[string]struct {
		option   backlog.RequestOption
		wantType string
		wantKey  string // the request key; empty means the same as wantType
	}{
		"WithName": {
			option:   s.WithName("Sprint"),
			wantType: option.ParamName.Value(),
		},
		"WithDescription": {
			option:   s.WithDescription("sprint number"),
			wantType: option.ParamDescription.Value(),
		},
		"WithRequired": {
			option:   s.WithRequired(true),
			wantType: option.ParamRequired.Value(),
		},
		"WithApplicableIssueTypeIDs": {
			option:   s.WithApplicableIssueTypeIDs([]int{1, 2}),
			wantType: option.ParamApplicableIssueTypeIDs.Value(),
		},
		"WithoutApplicableIssueTypes": {
			option:   s.WithoutApplicableIssueTypes(),
			wantType: option.ClearApplicableIssueTypeIDs.Value(),
			wantKey:  "applicableIssueTypes[]",
		},
		"WithoutItems": {
			option:   s.WithoutItems(),
			wantType: option.ClearItems.Value(),
			wantKey:  "items[]",
		},
		"WithMin": {
			option:   s.WithMin(0.5),
			wantType: option.ParamMin.Value(),
		},
		"WithMax": {
			option:   s.WithMax(100.0),
			wantType: option.ParamMax.Value(),
		},
		"WithInitialValue": {
			option:   s.WithInitialValue(1.0),
			wantType: option.ParamInitialValue.Value(),
		},
		"WithUnit": {
			option:   s.WithUnit("pt"),
			wantType: option.ParamUnit.Value(),
		},
		"WithInitialValueType": {
			option:   s.WithInitialValueType(backlog.CustomFieldInitialValueTypeToday),
			wantType: option.ParamInitialValueType.Value(),
		},
		"WithInitialDate": {
			option:   s.WithInitialDate("2024-03-15"),
			wantType: option.ParamInitialDate.Value(),
		},
		"WithInitialShift": {
			option:   s.WithInitialShift(7),
			wantType: option.ParamInitialShift.Value(),
		},
		"WithMinDate": {
			option:   s.WithMinDate("2024-01-01"),
			wantType: option.ParamMin.Value(),
		},
		"WithMaxDate": {
			option:   s.WithMaxDate("2024-12-31"),
			wantType: option.ParamMax.Value(),
		},
		"WithItems": {
			option:   s.WithItems([]string{"High", "Low"}),
			wantType: option.ParamItems.Value(),
		},
		"WithAllowInput": {
			option:   s.WithAllowInput(true),
			wantType: option.ParamAllowInput.Value(),
		},
		"WithAllowAddItem": {
			option:   s.WithAllowAddItem(true),
			wantType: option.ParamAllowAddItem.Value(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantType, tc.option.Type())
			wantKey := tc.wantKey
			if wantKey == "" {
				wantKey = tc.wantType
			}
			assert.Equal(t, wantKey, tc.option.Key())
		})
	}
}
