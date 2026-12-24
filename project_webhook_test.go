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

func TestProjectWebhookService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Webhook
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Webhook.ListJSON), nil
			},
			want: fixture.Webhook.List,
		},
		"success-id": {
			projectIDOrKey: "6",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/6/webhooks", req.URL.Path)
				return mock.NewResponse(fixture.Webhook.ListJSON), nil
			},
			want: fixture.Webhook.List,
		},
		"success-empty": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Webhook{},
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

			got, err := c.Project.Webhook.List(ctx, tc.projectIDOrKey)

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

func TestProjectWebhookService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Webhook.Option

	cases := map[string]struct {
		projectIDOrKey string
		name           string
		hookURL        string
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Webhook
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-options": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":    {"webhook"},
					"hookUrl": {"https://example.com/webhook"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
		},
		"success-all-event-true": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{o.WithAllEvent(true)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":     {"webhook"},
					"hookUrl":  {"https://example.com/webhook"},
					"allEvent": {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
		},
		"success-all-event-false-without-activity-types": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{o.WithAllEvent(false)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":     {"webhook"},
					"hookUrl":  {"https://example.com/webhook"},
					"allEvent": {"false"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
		},
		"success-activity-types-only": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{o.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated})},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":              {"webhook"},
					"hookUrl":           {"https://example.com/webhook"},
					"activityTypeIds[]": {"1", "2"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.ActivityTypesJSON), nil
			},
			want: fixture.Webhook.ActivityTypes,
		},
		"success-all-event-false-with-activity-types": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{o.WithAllEvent(false), o.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}), o.WithDescription("desc")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":              {"webhook"},
					"hookUrl":           {"https://example.com/webhook"},
					"allEvent":          {"false"},
					"activityTypeIds[]": {"1", "2"},
					"description":       {"desc"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.ActivityTypesJSON), nil
			},
			want: fixture.Webhook.ActivityTypes,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			name:                  "webhook",
			hookURL:               "https://example.com/webhook",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			name:                  "webhook",
			hookURL:               "https://example.com/webhook",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			hookURL:               "https://example.com/webhook",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-hookURL-empty": {
			projectIDOrKey:        "TEST",
			name:                  "webhook",
			hookURL:               "",
			wantValidationTargets: []string{"hookURL"},
		},
		"error-validation-name-and-hookURL-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			hookURL:               "",
			wantValidationTargets: []string{"name", "hookURL"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			name:                  "",
			hookURL:               "",
			wantValidationTargets: []string{"projectIDOrKey", "name", "hookURL"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{o.WithAllEvent(true), nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			hookURL:        "",
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-name": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{o.WithName("other")},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-hookUrl": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{o.WithHookURL("https://example.com/other")},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{&failingSetOption{key: "invalid"}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			hookURL:        "",
			opts:           []backlog.RequestOption{&failingSetOption{key: "invalid"}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-activity-list-key-rejected": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamActivityTypeIDs.Value()}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamAllEvent.Value()}},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			name:           "webhook",
			hookURL:        "https://example.com/webhook",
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

			got, err := c.Project.Webhook.Create(ctx, tc.projectIDOrKey, tc.name, tc.hookURL, tc.opts...)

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

func TestProjectWebhookService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		webhookID      int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Webhook
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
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
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			webhookID:      1,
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

			got, err := c.Project.Webhook.One(ctx, tc.projectIDOrKey, tc.webhookID)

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

func TestProjectWebhookService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Webhook.Option

	cases := map[string]struct {
		projectIDOrKey string
		webhookID      int
		opt            backlog.RequestOption
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Webhook
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-activity-types-only": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"activityTypeIds[]": {"1", "2"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.ActivityTypesJSON), nil
			},
			want: fixture.Webhook.ActivityTypes,
		},
		"success-all-event-true": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"allEvent": {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
		},
		"success-all-event-true-with-activity-types": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			opts:           []backlog.RequestOption{o.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated})},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"allEvent":          {"true"},
					"activityTypeIds[]": {"1", "2"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
		},
		"success-all-event-false-without-activity-types": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(false),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"allEvent": {"false"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
		},
		"success-name-and-hookURL": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithName("updated"),
			opts:           []backlog.RequestOption{o.WithHookURL("https://example.com/new"), o.WithDescription("desc")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":        {"updated"},
					"hookUrl":     {"https://example.com/new"},
					"description": {"desc"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
		},

		"error-validation-opt-no-parameter": {
			projectIDOrKey:        "TEST",
			webhookID:             1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-and-projectIDOrKey": {
			projectIDOrKey:        "",
			webhookID:             1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"projectIDOrKey", "opt"},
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
			opts:                  []backlog.RequestOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"hookURL"},
		},
		"error-validation-fixed-option-name-empty": {
			projectIDOrKey:        "TEST",
			webhookID:             1,
			opt:                   o.WithName(""),
			opts:                  []backlog.RequestOption{o.WithAllEvent(true)},
			wantValidationTargets: []string{"name"},
		},
		"error-validation-fixed-option-activityTypes-empty": {
			projectIDOrKey:        "TEST",
			webhookID:             1,
			opt:                   o.WithActivityTypeIDs(nil),
			wantValidationTargets: []string{"activityTypes"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			webhookID:             0,
			opt:                   o.WithName(""),
			opts:                  []backlog.RequestOption{o.WithHookURL("")},
			wantValidationTargets: []string{"projectIDOrKey", "webhookID", "name", "hookURL"},
		},

		"error-nil-fixed-option": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            nil,
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			webhookID:      0,
			opt:            o.WithName(""),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			webhookID:      0,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-activity-list-key-rejected": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            &failingSetOption{key: option.ParamActivityTypeIDs.Value()},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            &failingSetOption{key: option.ParamAllEvent.Value()},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			opt:            o.WithAllEvent(true),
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

			got, err := c.Project.Webhook.Update(ctx, tc.projectIDOrKey, tc.webhookID, tc.opt, tc.opts...)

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

func TestProjectWebhookService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		webhookID      int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Webhook
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			want: fixture.Webhook.AllEvent,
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
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			webhookID:      1,
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			webhookID:      1,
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

			got, err := c.Project.Webhook.Delete(ctx, tc.projectIDOrKey, tc.webhookID)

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

func TestProjectWebhookOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	s := c.Project.Webhook.Option

	cases := map[string]struct {
		option   backlog.RequestOption
		wantType string
		wantKey  string // the request key; empty means the same as wantType
	}{
		"WithAllEvent": {
			option:   s.WithAllEvent(true),
			wantType: option.ParamAllEvent.Value(),
		},
		"WithActivityTypeIDs": {
			option:   s.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}),
			wantType: "activityTypeIds[]",
		},
		"WithHookURL": {
			option:   s.WithHookURL("https://example.com/webhook"),
			wantType: option.ParamHookURL.Value(),
		},
		"WithName": {
			option:   s.WithName("notify"),
			wantType: option.ParamName.Value(),
		},
		"WithDescription": {
			option:   s.WithDescription("desc"),
			wantType: option.ParamDescription.Value(),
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
