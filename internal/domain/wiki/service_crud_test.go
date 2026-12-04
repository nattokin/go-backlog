package wiki_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/wiki"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestService_One(t *testing.T) {
	cases := map[string]struct {
		wikiID int

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			wikiID: 112,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/112", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Wiki.MinimumJSON), nil
			},
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-client-network": {
			wikiID: 112,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			wikiID: 112,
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

			s := wiki.NewService(method)
			w, err := s.One(context.Background(), tc.wikiID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, w)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, w)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, w)
			assert.Equal(t, 34, w.ID)
			assert.Equal(t, "Minimum Wiki Page", w.Name)
		})
	}
}

func TestService_Create(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectID int
		name      string
		content   string
		opts      []*option.APIParamOption

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-minimum": {
			projectID: 1,
			name:      "Minimum Wiki Page",
			content:   "This is a minimal wiki page.",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis", spath)
				assert.Equal(t, url.Values{
					"projectId": {"1"},
					"name":      {"Minimum Wiki Page"},
					"content":   {"This is a minimal wiki page."},
				}, form)
				return mock.NewResponse(fixture.Wiki.MinimumJSON), nil
			},
		},
		"success-with-options": {
			projectID: 1,
			name:      "Wiki with options",
			content:   "content",
			opts:      []*option.APIParamOption{o.WithMailNotify(true)},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis", spath)
				assert.Equal(t, url.Values{
					"content":    {"content"},
					"name":       {"Wiki with options"},
					"projectId":  {"1"},
					"mailNotify": {"true"},
				}, form)
				return mock.NewResponse(fixture.Wiki.MinimumJSON), nil
			},
		},

		"error-validation-name-empty": {
			projectID:             1,
			name:                  "",
			content:               "content",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-content-empty": {
			projectID:             1,
			name:                  "Test",
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-fixed-options-both-empty": {
			projectID:             1,
			name:                  "",
			content:               "",
			wantValidationTargets: []string{"name", "content"},
		},

		"error-validation-projectID-zero": {
			projectID:             0,
			name:                  "Test",
			content:               "content",
			wantValidationTargets: []string{"projectID"},
		},

		"error-validation-all": {
			projectID:             0,
			name:                  "",
			content:               "",
			wantValidationTargets: []string{"projectID", "name", "content"},
		},

		"error-nil-option-with-valid-values": {
			projectID:              1,
			name:                   "Test",
			content:                "content",
			opts:                   []*option.APIParamOption{o.WithMailNotify(true), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectID:              0,
			name:                   "",
			content:                "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectID:   1,
			name:        "Test",
			content:     "content",
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectID:   0,
			name:        "",
			content:     "",
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			projectID:   1,
			name:        "Test",
			content:     "content",
			opts:        []*option.APIParamOption{mock.NewFailingSetOption(option.ParamMailNotify)},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			projectID: 1,
			name:      "Test",
			content:   "content",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectID: 1,
			name:      "Test",
			content:   "content",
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

			s := wiki.NewService(method)
			w, err := s.Create(context.Background(), tc.projectID, tc.name, tc.content, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, w)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, w)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, w)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, w)
			assert.Equal(t, 34, w.ID)
			assert.Equal(t, "Minimum Wiki Page", w.Name)
			assert.Equal(t, "This is a minimal wiki page.", w.Content)
		})
	}
}

func TestService_Update(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		wikiID int
		option *option.APIParamOption
		opts   []*option.APIParamOption

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-name-only": {
			wikiID: 34,
			option: o.WithName("New Page Name"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/34", spath)
				assert.Equal(t, url.Values{
					"name": {"New Page Name"},
				}, form)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
		},
		"success-content-only": {
			wikiID: 34,
			option: o.WithContent("Updated content."),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/34", spath)
				assert.Equal(t, url.Values{
					"content": {"Updated content."},
				}, form)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
		},
		"success-wikiID-mailNotify-name": {
			wikiID: 34,
			option: o.WithMailNotify(true),
			opts: []*option.APIParamOption{
				o.WithName("Full Options Name"),
			},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/34", spath)
				assert.Equal(t, url.Values{
					"name":       {"Full Options Name"},
					"mailNotify": {"true"},
				}, form)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
		},
		"success-full-options": {
			wikiID: 34,
			option: o.WithName("Full Options Name"),
			opts: []*option.APIParamOption{
				o.WithContent("Full Options Content"),
				o.WithMailNotify(true),
			},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/34", spath)
				assert.Equal(t, url.Values{
					"name":       {"Full Options Name"},
					"content":    {"Full Options Content"},
					"mailNotify": {"true"},
				}, form)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			option:                o.WithName("x"),
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			option:                o.WithName("x"),
			wantValidationTargets: []string{"wikiID"},
		},

		"error-validation-opt-single": {
			wikiID:                34,
			option:                o.WithMailNotify(true),
			opts:                  []*option.APIParamOption{o.WithContent("")},
			wantValidationTargets: []string{"content"},
		},
		"error-validation-fixed-option-empty-name": {
			wikiID:                34,
			option:                o.WithName(""),
			wantValidationTargets: []string{"name"},
		},

		"error-validation-opt-multiple": {
			wikiID:                34,
			option:                o.WithMailNotify(true),
			opts:                  []*option.APIParamOption{o.WithName(""), o.WithContent("")},
			wantValidationTargets: []string{"name", "content"},
		},

		"error-validation-all": {
			wikiID:                0,
			option:                o.WithName(""),
			opts:                  []*option.APIParamOption{o.WithContent("")},
			wantValidationTargets: []string{"wikiID", "name", "content"},
		},

		"error-validation-no-name-or-content": {
			wikiID:                34,
			option:                o.WithMailNotify(true),
			wantValidationTargets: []string{""},
		},

		"error-nil-option-with-valid-values": {
			wikiID:                 34,
			option:                 o.WithName("x"),
			opts:                   []*option.APIParamOption{o.WithMailNotify(true), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			wikiID:                 0,
			option:                 o.WithName(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			wikiID:      34,
			option:      o.WithName("x"),
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			wikiID:      0,
			option:      o.WithName(""),
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			wikiID:      34,
			option:      o.WithName("x"),
			opts:        []*option.APIParamOption{mock.NewFailingSetOption(option.ParamMailNotify)},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			wikiID: 34,
			option: o.WithName("Updated Name"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			wikiID: 34,
			option: o.WithName("Updated Name"),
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

			s := wiki.NewService(method)
			w, err := s.Update(context.Background(), tc.wikiID, tc.option, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, w)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, w)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, w)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, w)
			assert.Equal(t, 34, w.ID)
			assert.Equal(t, "Maximum Wiki Page", w.Name)
		})
	}
}

func TestService_Delete(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		wikiID int
		opts   []*option.APIParamOption

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-no-option": {
			wikiID: 1,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
		},
		"success-with-option": {
			wikiID: 34,
			opts:   []*option.APIParamOption{o.WithMailNotify(true)},
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/34", spath)
				assert.Equal(t, url.Values{
					"mailNotify": {"true"},
				}, form)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-option-validation-with-valid-arg": {
			wikiID:                1,
			opts:                  []*option.APIParamOption{mock.NewFailingCheckOption(option.ParamMailNotify)},
			wantValidationTargets: []string{"test"},
		},

		"error-validation-all": {
			wikiID:                0,
			opts:                  []*option.APIParamOption{mock.NewFailingCheckOption(option.ParamMailNotify)},
			wantValidationTargets: []string{"wikiID", "test"},
		},

		"error-nil-option-with-valid-values": {
			wikiID:                 1,
			opts:                   []*option.APIParamOption{o.WithMailNotify(true), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			wikiID:                 0,
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			wikiID:      1,
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			wikiID:      0,
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			wikiID:      1,
			opts:        []*option.APIParamOption{mock.NewFailingSetOption(option.ParamMailNotify)},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			wikiID: 34,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			wikiID: 34,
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

			s := wiki.NewService(method)
			w, err := s.Delete(context.Background(), tc.wikiID, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, w)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, w)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, w)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, w)
			assert.Equal(t, 34, w.ID)
		})
	}
}
