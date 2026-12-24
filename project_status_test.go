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

func TestProjectStatusService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Status
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Status.ListJSON), nil
			},
			want: fixture.Status.List,
		},
		"success-id": {
			projectIDOrKey: "6",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/6/statuses", req.URL.Path)
				return mock.NewResponse(fixture.Status.ListJSON), nil
			},
			want: fixture.Status.List,
		},
		"success-empty": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Status{},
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

			got, err := c.Project.Status.List(ctx, tc.projectIDOrKey)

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

func TestProjectStatusService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		name           string
		color          string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Status
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			name:           "In Review",
			color:          "#3b9dbd",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":  {"In Review"},
					"color": {"#3b9dbd"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
			want: fixture.Status.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			name:                  "Open",
			color:                 "#ed8077",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			name:                  "Open",
			color:                 "#ed8077",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			color:                 "#ed8077",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-color-empty": {
			projectIDOrKey:        "TEST",
			name:                  "Open",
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

		"error-client-network": {
			projectIDOrKey: "TEST",
			name:           "Open",
			color:          "#ed8077",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			name:           "Open",
			color:          "#ed8077",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			name:           "Open",
			color:          "#ed8077",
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

			got, err := c.Project.Status.Create(ctx, tc.projectIDOrKey, tc.name, tc.color)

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

func TestProjectStatusService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Status.Option

	cases := map[string]struct {
		projectIDOrKey string
		statusID       int
		opt            backlog.RequestOption
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Status
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			statusID:       101,
			opt:            o.WithName("In Review"),
			opts:           []backlog.RequestOption{o.WithColor("#3b9dbd")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses/101", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":  {"In Review"},
					"color": {"#3b9dbd"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
			want: fixture.Status.Single,
		},

		"error-validation-opt-no-parameter": {
			projectIDOrKey:        "TEST",
			statusID:              1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-and-projectIDOrKey": {
			projectIDOrKey:        "",
			statusID:              1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"projectIDOrKey", "opt"},
		},
		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			statusID:              1,
			opt:                   o.WithName("Open"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-statusID-zero": {
			projectIDOrKey:        "TEST",
			statusID:              0,
			opt:                   o.WithName("Open"),
			wantValidationTargets: []string{"statusID"},
		},
		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			statusID:              1,
			opt:                   o.WithName(""),
			wantValidationTargets: []string{"name"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			statusID:              1,
			opt:                   o.WithName("Open"),
			opts:                  []backlog.RequestOption{o.WithColor("")},
			wantValidationTargets: []string{"color"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			statusID:              0,
			opt:                   o.WithName(""),
			opts:                  []backlog.RequestOption{o.WithColor("")},
			wantValidationTargets: []string{"projectIDOrKey", "statusID", "name", "color"},
		},

		"error-nil-fixed-option": {
			projectIDOrKey: "TEST",
			statusID:       1,
			opt:            nil,
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			statusID:       1,
			opt:            o.WithName("Open"),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			statusID:       0,
			opt:            o.WithName(""),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			statusID:       1,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			statusID:       0,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			statusID:       1,
			opt:            &failingSetOption{key: option.ParamName.Value()},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			statusID:       1,
			opt:            o.WithName("Open"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			statusID:       1,
			opt:            o.WithName("Open"),
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			statusID:       1,
			opt:            o.WithName("Open"),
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

			got, err := c.Project.Status.Update(ctx, tc.projectIDOrKey, tc.statusID, tc.opt, tc.opts...)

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

func TestProjectStatusService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey     string
		statusID           int
		substituteStatusID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Status
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:     "TEST",
			statusID:           101,
			substituteStatusID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses/101", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{
					"substituteStatusId": {"1"},
				}, form)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
			want: fixture.Status.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			statusID:              1,
			substituteStatusID:    2,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-statusID-zero": {
			projectIDOrKey:        "TEST",
			statusID:              0,
			substituteStatusID:    2,
			wantValidationTargets: []string{"statusID"},
		},
		"error-validation-substituteStatusID-zero": {
			projectIDOrKey:        "TEST",
			statusID:              1,
			substituteStatusID:    0,
			wantValidationTargets: []string{"substituteStatusID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			statusID:              0,
			substituteStatusID:    0,
			wantValidationTargets: []string{"projectIDOrKey", "statusID", "substituteStatusID"},
		},

		"error-client-network": {
			projectIDOrKey:     "TEST",
			statusID:           1,
			substituteStatusID: 2,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "TEST",
			statusID:           1,
			substituteStatusID: 2,
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "TEST",
			statusID:           1,
			substituteStatusID: 2,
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

			got, err := c.Project.Status.Delete(ctx, tc.projectIDOrKey, tc.statusID, tc.substituteStatusID)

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

func TestProjectStatusService_UpdateOrder(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		statusIDs      []int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Status
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			statusIDs:      []int{2, 1},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses/updateDisplayOrder", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"statusId[]": {"2", "1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Status.ListJSON), nil
			},
			want: fixture.Status.List,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			statusIDs:             []int{1, 2},
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			statusIDs:             []int{1, 2},
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-statusIDs-empty": {
			projectIDOrKey:        "TEST",
			statusIDs:             []int{},
			wantValidationTargets: []string{"statusIDs"},
		},
		"error-validation-statusID-zero": {
			projectIDOrKey:        "TEST",
			statusIDs:             []int{1, 0},
			wantValidationTargets: []string{"statusID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			statusIDs:             []int{0},
			wantValidationTargets: []string{"projectIDOrKey", "statusID"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			statusIDs:      []int{2, 1},
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			statusIDs:      []int{2, 1},
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			statusIDs:      []int{2, 1},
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

			got, err := c.Project.Status.UpdateOrder(ctx, tc.projectIDOrKey, tc.statusIDs)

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

func TestProjectStatusOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	s := c.Project.Status.Option

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithColor": {
			option:  s.WithColor("#ed8077"),
			wantKey: option.ParamColor.Value(),
		},
		"WithName": {
			option:  s.WithName("Open"),
			wantKey: option.ParamName.Value(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}
