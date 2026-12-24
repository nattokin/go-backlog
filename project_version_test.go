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

func TestProjectVersionService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Version
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Version.ListJSON), nil
			},
			want: fixture.Version.List,
		},
		"success-id": {
			projectIDOrKey: "6",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/6/versions", req.URL.Path)
				return mock.NewResponse(fixture.Version.ListJSON), nil
			},
			want: fixture.Version.List,
		},
		"success-empty": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Version{},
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

			got, err := c.Project.Version.List(ctx, tc.projectIDOrKey)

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

func TestProjectVersionService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Version.Option

	cases := map[string]struct {
		projectIDOrKey string
		name           string
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Version
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-minimum": {
			projectIDOrKey: "TEST",
			name:           "v1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"v1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			want: fixture.Version.Single,
		},
		"success-with-opts": {
			projectIDOrKey: "TEST",
			name:           "v1",
			opts: []backlog.RequestOption{
				o.WithDescription("desc"),
				o.WithStartDate("2025-01-01"),
				o.WithReleaseDueDate("2025-01-31"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":           {"v1"},
					"description":    {"desc"},
					"startDate":      {"2025-01-01"},
					"releaseDueDate": {"2025-01-31"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			want: fixture.Version.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			name:                  "v1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			name:                  "v1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			name:                  "v1",
			opts:                  []backlog.RequestOption{o.WithStartDate("2025/01/01")},
			wantValidationTargets: []string{"date"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			name:                  "",
			wantValidationTargets: []string{"projectIDOrKey", "name"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			name:           "v1",
			opts:           []backlog.RequestOption{o.WithDescription("desc"), nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-name": {
			projectIDOrKey: "TEST",
			name:           "v1",
			opts:           []backlog.RequestOption{o.WithName("other")},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			name:           "v1",
			opts:           []backlog.RequestOption{o.WithArchived(true)},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			opts:           []backlog.RequestOption{o.WithArchived(true)},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			name:           "v1",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamDescription.Value()}},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			name:           "v1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			name:           "v1",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			name:           "v1",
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

			got, err := c.Project.Version.Create(ctx, tc.projectIDOrKey, tc.name, tc.opts...)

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

func TestProjectVersionService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Version.Option

	cases := map[string]struct {
		projectIDOrKey string
		versionID      int
		opt            backlog.RequestOption
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Version
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            o.WithName("name"),
			opts:           []backlog.RequestOption{o.WithReleaseDueDate("2025-01-01")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":           {"name"},
					"releaseDueDate": {"2025-01-01"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			want: fixture.Version.Single,
		},
		"success-all-options": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            o.WithName("v1.0.0"),
			opts: []backlog.RequestOption{
				o.WithDescription("desc"),
				o.WithStartDate("2025-01-01"),
				o.WithReleaseDueDate("2025-01-31"),
				o.WithArchived(true),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":           {"v1.0.0"},
					"description":    {"desc"},
					"startDate":      {"2025-01-01"},
					"releaseDueDate": {"2025-01-31"},
					"archived":       {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			want: fixture.Version.Single,
		},
		"success-clear-dates": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            o.WithName("name"),
			opts:           []backlog.RequestOption{o.WithoutStartDate(), o.WithoutReleaseDueDate()},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":           {"name"},
					"startDate":      {""},
					"releaseDueDate": {""},
				}, req.PostForm)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			want: fixture.Version.Single,
		},

		"error-validation-opt-no-parameter": {
			projectIDOrKey:        "TEST",
			versionID:             1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-and-projectIDOrKey": {
			projectIDOrKey:        "",
			versionID:             1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"projectIDOrKey", "opt"},
		},
		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			versionID:             1,
			opt:                   o.WithName("name"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-versionID-zero": {
			projectIDOrKey:        "TEST",
			versionID:             0,
			opt:                   o.WithName("name"),
			wantValidationTargets: []string{"versionID"},
		},
		"error-validation-versionID-negative": {
			projectIDOrKey:        "TEST",
			versionID:             -1,
			opt:                   o.WithName("name"),
			wantValidationTargets: []string{"versionID"},
		},
		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			versionID:             1,
			opt:                   o.WithName(""),
			wantValidationTargets: []string{"name"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			versionID:             0,
			opt:                   o.WithName(""),
			wantValidationTargets: []string{"projectIDOrKey", "versionID", "name"},
		},

		"error-nil-fixed-option": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            nil,
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            o.WithName("name"),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			versionID:      0,
			opt:            o.WithName(""),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			versionID:      0,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            &failingSetOption{key: option.ParamArchived.Value()},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            o.WithName("name"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            o.WithName("name"),
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			versionID:      1,
			opt:            o.WithName("name"),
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

			got, err := c.Project.Version.Update(ctx, tc.projectIDOrKey, tc.versionID, tc.opt, tc.opts...)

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

func TestProjectVersionService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		versionID      int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Version
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			versionID:      1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			want: fixture.Version.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			versionID:             1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-versionID-zero": {
			projectIDOrKey:        "TEST",
			versionID:             0,
			wantValidationTargets: []string{"versionID"},
		},
		"error-validation-versionID-negative": {
			projectIDOrKey:        "TEST",
			versionID:             -1,
			wantValidationTargets: []string{"versionID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			versionID:             0,
			wantValidationTargets: []string{"projectIDOrKey", "versionID"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			versionID:      1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			versionID:      1,
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			versionID:      1,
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

			got, err := c.Project.Version.Delete(ctx, tc.projectIDOrKey, tc.versionID)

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

func TestProjectVersionOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	s := c.Project.Version.Option

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithArchived": {
			option:  s.WithArchived(true),
			wantKey: option.ParamArchived.Value(),
		},
		"WithDescription": {
			option:  s.WithDescription("desc"),
			wantKey: option.ParamDescription.Value(),
		},
		"WithName": {
			option:  s.WithName("v1.0.0"),
			wantKey: option.ParamName.Value(),
		},
		"WithReleaseDueDate": {
			option:  s.WithReleaseDueDate("2024-03-15"),
			wantKey: option.ParamReleaseDueDate.Value(),
		},
		"WithStartDate": {
			option:  s.WithStartDate("2024-03-15"),
			wantKey: option.ParamStartDate.Value(),
		},
		"WithoutReleaseDueDate": {
			option:  s.WithoutReleaseDueDate(),
			wantKey: option.ParamReleaseDueDate.Value(),
		},
		"WithoutStartDate": {
			option:  s.WithoutStartDate(),
			wantKey: option.ParamStartDate.Value(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}
