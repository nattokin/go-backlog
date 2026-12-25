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

func TestProjectIssueTypeService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.IssueType
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/issueTypes", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.IssueType.ListJSON), nil
			},
			want: fixture.IssueType.List,
		},
		"success-id": {
			projectIDOrKey: "6",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/6/issueTypes", req.URL.Path)
				return mock.NewResponse(fixture.IssueType.ListJSON), nil
			},
			want: fixture.IssueType.List,
		},
		"success-empty": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.IssueType{},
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

			got, err := c.Project.IssueType.List(ctx, tc.projectIDOrKey)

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

func TestProjectIssueTypeService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.IssueType.Option

	cases := map[string]struct {
		projectIDOrKey string
		name           string
		color          string
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.IssueType
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-minimum": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/issueTypes", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":  {"Bug"},
					"color": {"#e30000"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			want: fixture.IssueType.Single,
		},
		"success-with-opts": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts: []backlog.RequestOption{
				o.WithTemplateSummary("default summary"),
				o.WithTemplateDescription("default description"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":                {"Bug"},
					"color":               {"#e30000"},
					"templateSummary":     {"default summary"},
					"templateDescription": {"default description"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			want: fixture.IssueType.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			name:                  "Bug",
			color:                 "#e30000",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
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
		"error-validation-templates-empty": {
			projectIDOrKey:        "TEST",
			name:                  "Bug",
			color:                 "#e30000",
			opts:                  []backlog.RequestOption{o.WithTemplateSummary(""), o.WithTemplateDescription("")},
			wantValidationTargets: []string{"summary", "description"},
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
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []backlog.RequestOption{o.WithTemplateSummary("summary"), nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			color:          "",
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-name": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []backlog.RequestOption{o.WithName("other")},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-color": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []backlog.RequestOption{o.WithColor("#ffffff")},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-clear-template-summary": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []backlog.RequestOption{o.WithoutTemplateSummary()},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-clear-template-description": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []backlog.RequestOption{o.WithoutTemplateDescription()},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []backlog.RequestOption{&failingSetOption{key: "invalid"}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			color:          "",
			opts:           []backlog.RequestOption{&failingSetOption{key: "invalid"}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamTemplateSummary.Value()}},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			name:           "Bug",
			color:          "#e30000",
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

			got, err := c.Project.IssueType.Create(ctx, tc.projectIDOrKey, tc.name, tc.color, tc.opts...)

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

func TestProjectIssueTypeService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.IssueType.Option

	cases := map[string]struct {
		projectIDOrKey string
		issueTypeID    int
		opt            backlog.RequestOption
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.IssueType
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            o.WithName("Bug Updated"),
			opts:           []backlog.RequestOption{o.WithColor("#990000")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/issueTypes/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":  {"Bug Updated"},
					"color": {"#990000"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			want: fixture.IssueType.Single,
		},
		"success-multiple-options": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            o.WithName("Bug Updated"),
			opts: []backlog.RequestOption{
				o.WithColor("#990000"),
				o.WithTemplateSummary("new summary"),
				o.WithTemplateDescription("new description"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":                {"Bug Updated"},
					"color":               {"#990000"},
					"templateSummary":     {"new summary"},
					"templateDescription": {"new description"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			want: fixture.IssueType.Single,
		},

		"success-clear-templates": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            o.WithoutTemplateSummary(),
			opts:           []backlog.RequestOption{o.WithoutTemplateDescription()},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"templateSummary":     {""},
					"templateDescription": {""},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			want: fixture.IssueType.Single,
		},

		"error-validation-templates-empty": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			opt:                   o.WithTemplateSummary(""),
			opts:                  []backlog.RequestOption{o.WithTemplateDescription("")},
			wantValidationTargets: []string{"summary", "description"},
		},
		"error-validation-opt-no-parameter": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-and-projectIDOrKey": {
			projectIDOrKey:        "",
			issueTypeID:           1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"projectIDOrKey", "opt"},
		},
		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			issueTypeID:           1,
			opt:                   o.WithName("Bug Updated"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-issueTypeID-zero": {
			projectIDOrKey:        "TEST",
			issueTypeID:           0,
			opt:                   o.WithName("Bug Updated"),
			wantValidationTargets: []string{"issueTypeID"},
		},
		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			opt:                   o.WithName(""),
			wantValidationTargets: []string{"name"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			opt:                   o.WithName("Bug"),
			opts:                  []backlog.RequestOption{o.WithColor("")},
			wantValidationTargets: []string{"color"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			issueTypeID:           0,
			opt:                   o.WithName(""),
			opts:                  []backlog.RequestOption{o.WithColor("")},
			wantValidationTargets: []string{"projectIDOrKey", "issueTypeID", "name", "color"},
		},

		"error-nil-fixed-option": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            nil,
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            o.WithName("Bug Updated"),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			issueTypeID:    0,
			opt:            o.WithName(""),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			issueTypeID:    0,
			opt:            &failingSetOption{key: "invalid"},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            &failingSetOption{key: option.ParamName.Value()},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            o.WithName("Bug Updated"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            o.WithName("Bug Updated"),
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			issueTypeID:    1,
			opt:            o.WithName("Bug Updated"),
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

			got, err := c.Project.IssueType.Update(ctx, tc.projectIDOrKey, tc.issueTypeID, tc.opt, tc.opts...)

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

func TestProjectIssueTypeService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey        string
		issueTypeID           int
		substituteIssueTypeID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.IssueType
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 2,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/issueTypes/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{
					"substituteIssueTypeId": {"2"},
				}, form)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			want: fixture.IssueType.Single,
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
			wantValidationTargets: []string{"issueTypeID"},
		},
		"error-validation-substituteIssueTypeID-zero": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 0,
			wantValidationTargets: []string{"substituteIssueTypeID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			issueTypeID:           0,
			substituteIssueTypeID: 0,
			wantValidationTargets: []string{"projectIDOrKey", "issueTypeID", "substituteIssueTypeID"},
		},

		"error-client-network": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 2,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 2,
			doFunc:                mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:           mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:        "TEST",
			issueTypeID:           1,
			substituteIssueTypeID: 2,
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

			got, err := c.Project.IssueType.Delete(ctx, tc.projectIDOrKey, tc.issueTypeID, tc.substituteIssueTypeID)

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
