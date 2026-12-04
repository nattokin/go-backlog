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

func TestWebhookService_List(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string

		mockGetFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/webhooks", spath)
				assert.Empty(t, query)
				return mock.NewResponse("[" + fixture.Webhook.AllEventJSON + "," + fixture.Webhook.ActivityTypesJSON + "]"), nil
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
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				m.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := project.NewWebhookService(m)
			got, err := s.List(context.Background(), tc.projectIDOrKey)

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
			require.Len(t, got, 2)
			assert.Equal(t, fixture.Webhook.AllEvent.ID, got[0].ID)
		})
	}
}

func TestWebhookService_Add(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		name           string
		hookURL        string
		opts           []*option.APIParamOption

		mockPostFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID                 int
		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-all-event-false-with-activity-types": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{o.WithAllEvent(false), o.WithWebhookActivityTypeIDs([]int{1, 2})},
			wantID:         fixture.Webhook.ActivityTypes.ID,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"hookUrl":           {"https://example.com/webhook"},
					"name":              {"webhook"},
					"allEvent":          {"false"},
					"activityTypeIds[]": {"1", "2"},
				}, form)
				return mock.NewResponse(fixture.Webhook.ActivityTypesJSON), nil
			},
		},
		"success-all-event-true": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{o.WithAllEvent(true)},
			wantID:         fixture.Webhook.AllEvent.ID,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"hookUrl":  {"https://example.com/webhook"},
					"name":     {"webhook"},
					"allEvent": {"true"},
				}, form)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
		},
		"success-activity-types-only": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{o.WithWebhookActivityTypeIDs([]int{1, 2})},
			wantID:         fixture.Webhook.ActivityTypes.ID,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"hookUrl":           {"https://example.com/webhook"},
					"name":              {"webhook"},
					"activityTypeIds[]": {"1", "2"},
				}, form)
				return mock.NewResponse(fixture.Webhook.ActivityTypesJSON), nil
			},
		},
		"success-all-event-false-without-activity-types": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{o.WithAllEvent(false)},
			wantID:         fixture.Webhook.AllEvent.ID,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"hookUrl":  {"https://example.com/webhook"},
					"name":     {"webhook"},
					"allEvent": {"false"},
				}, form)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
		},
		"success-no-options": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{},
			wantID:         fixture.Webhook.AllEvent.ID,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"name":    {"webhook"},
					"hookUrl": {"https://example.com/webhook"},
				}, form)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			name:                  "webhook",
			hookURL:               "https://example.com/webhook",
			opts:                  []*option.APIParamOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			hookURL:               "https://example.com/webhook",
			opts:                  []*option.APIParamOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"name"},
		},
		"error-validation-hookURL-empty": {
			projectIDOrKey:        "TEST",
			name:                  "webhook",
			hookURL:               "",
			opts:                  []*option.APIParamOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"hookUrl"},
		},
		"error-validation-name-and-hookURL-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			hookURL:               "",
			opts:                  []*option.APIParamOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"name", "hookUrl"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			name:                  "",
			hookURL:               "",
			opts:                  []*option.APIParamOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"projectIDOrKey", "name", "hookUrl"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			name:                   "webhook",
			hookURL:                "https://example.com/webhook",
			opts:                   []*option.APIParamOption{o.WithAllEvent(true), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			name:                   "",
			hookURL:                "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-activity-list-key-rejected": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{o.WithActivityTypeIDs([]int{1, 2})},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			hookURL:        "",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{mock.NewFailingSetOption(option.ParamAllEvent)},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{o.WithAllEvent(true)},
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []*option.APIParamOption{o.WithAllEvent(true)},
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				m.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPostFn(t, ctx, spath, form)
				}
			}
			s := project.NewWebhookService(m)
			got, err := s.Add(context.Background(), tc.projectIDOrKey, tc.name, tc.hookURL, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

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
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestWebhookService_One(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string
		webhookID      int

		mockGetFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID                int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			wantID:         fixture.Webhook.AllEvent.ID,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/webhooks/1", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			webhookID:             1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-webhookID-zero": {
			projectIDOrKey:        "TEST",
			webhookID:             0,
			wantValidationTargets: []string{"webhookID"},
		},
		"error-validation-webhookID-negative": {
			projectIDOrKey:        "TEST",
			webhookID:             -1,
			wantValidationTargets: []string{"webhookID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			webhookID:             0,
			wantValidationTargets: []string{"projectIDOrKey", "webhookID"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				m.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := project.NewWebhookService(m)
			got, err := s.One(context.Background(), tc.projectIDOrKey, tc.webhookID)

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
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestWebhookService_Update(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		webhookID      int
		opt            *option.APIParamOption
		opts           []*option.APIParamOption

		mockPatchFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID                 int
		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-activity-types-only": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithWebhookActivityTypeIDs([]int{1, 2}),
			wantID:         fixture.Webhook.ActivityTypes.ID,
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/webhooks/1", spath)
				assert.Equal(t, url.Values{
					"activityTypeIds[]": {"1", "2"},
				}, form)
				return mock.NewResponse(fixture.Webhook.ActivityTypesJSON), nil
			},
		},
		"success-all-event-true": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			wantID:         fixture.Webhook.AllEvent.ID,
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"allEvent": {"true"},
				}, form)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
		},
		"success-all-event-true-with-activity-types": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			opts:           []*option.APIParamOption{o.WithWebhookActivityTypeIDs([]int{1, 2})},
			wantID:         fixture.Webhook.AllEvent.ID,
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"allEvent":          {"true"},
					"activityTypeIds[]": {"1", "2"},
				}, form)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
		},
		"success-all-event-false-without-activity-types": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(false),
			wantID:         fixture.Webhook.AllEvent.ID,
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"allEvent": {"false"},
				}, form)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			webhookID:             1,
			opt:                   o.WithAllEvent(true),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-webhookID-zero": {
			projectIDOrKey:        "TEST",
			webhookID:             0,
			opt:                   o.WithAllEvent(true),
			wantValidationTargets: []string{"webhookID"},
		},
		"error-validation-webhookID-negative": {
			projectIDOrKey:        "TEST",
			webhookID:             -1,
			opt:                   o.WithAllEvent(true),
			wantValidationTargets: []string{"webhookID"},
		},

		"error-validation-fixed-option-hookURL-empty": {
			projectIDOrKey:        "TEST",
			webhookID:             1,
			opt:                   o.WithHookURL(""),
			opts:                  []*option.APIParamOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"hookUrl"},
		},
		"error-validation-fixed-option-name-empty": {
			projectIDOrKey:        "TEST",
			webhookID:             1,
			opt:                   o.WithName(""),
			opts:                  []*option.APIParamOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"name"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			webhookID:             0,
			opt:                   o.WithName(""),
			opts:                  []*option.APIParamOption{o.WithHookURL("")},
			wantValidationTargets: []string{"projectIDOrKey", "webhookID", "name", "hookUrl"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			webhookID:              1,
			opt:                    o.WithAllEvent(true),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			webhookID:              0,
			opt:                    o.WithName(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-activity-list-key-rejected": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithActivityTypeIDs([]int{1, 2}),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			webhookID:      0,
			opt:            mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            mock.NewFailingSetOption(option.ParamAllEvent),
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockPatchFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockPatchFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockPatchFn != nil {
				m.Patch = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPatchFn(t, ctx, spath, form)
				}
			}
			s := project.NewWebhookService(m)
			got, err := s.Update(context.Background(), tc.projectIDOrKey, tc.webhookID, tc.opt, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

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
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestWebhookService_Delete(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string
		webhookID      int

		mockDeleteFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID                int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			wantID:         fixture.Webhook.AllEvent.ID,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, _ url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/webhooks/1", spath)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			webhookID:             1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-webhookID-zero": {
			projectIDOrKey:        "TEST",
			webhookID:             0,
			wantValidationTargets: []string{"webhookID"},
		},
		"error-validation-webhookID-negative": {
			projectIDOrKey:        "TEST",
			webhookID:             -1,
			wantValidationTargets: []string{"webhookID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			webhookID:             0,
			wantValidationTargets: []string{"projectIDOrKey", "webhookID"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockDeleteFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockDeleteFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				m.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockDeleteFn(t, ctx, spath, form)
				}
			}
			s := project.NewWebhookService(m)
			got, err := s.Delete(context.Background(), tc.projectIDOrKey, tc.webhookID)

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
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}
