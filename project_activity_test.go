package backlog_test

import (
	"context"
	"encoding/json"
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

func TestProjectActivityService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Activity.Option

	cases := map[string]struct {
		projectIDOrKey string
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Activity
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/activities", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			want: fixture.Activity.List,
		},
		"success-withActivityTypeIDs": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithActivityTypeIDs([]backlog.ActivityType{1})},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"activityTypeId[]": {"1"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			want: fixture.Activity.List,
		},
		"success-withMinID": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithMinID(1)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"minId": {"1"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			want: fixture.Activity.List,
		},
		"success-withMaxID": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithMaxID(1)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"maxId": {"1"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			want: fixture.Activity.List,
		},
		"success-withCount": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithCount(10)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"10"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			want: fixture.Activity.List,
		},
		"success-withOrder": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"order": {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			want: fixture.Activity.List,
		},
		"success-multiple-options": {
			projectIDOrKey: "TEST",
			opts: []backlog.RequestOption{
				o.WithActivityTypeIDs([]backlog.ActivityType{1, 2}),
				o.WithMinID(1),
				o.WithMaxID(26),
				o.WithCount(20),
				o.WithOrder(backlog.OrderAsc),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"activityTypeId[]": {"1", "2"},
					"minId":            {"1"},
					"maxId":            {"26"},
					"count":            {"20"},
					"order":            {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			want: fixture.Activity.List,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"projectIDOrKey", "count"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithCount(10), nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1})},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionKeyError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			opts:           []backlog.RequestOption{oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1})},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionKeyError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamCount.Value()}},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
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

			got, err := c.Project.Activity.List(ctx, tc.projectIDOrKey, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				// activitiesFromModel returns an empty slice for nil, so an error
				// from the request comes with an empty, non-nil result.
				assert.Empty(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
