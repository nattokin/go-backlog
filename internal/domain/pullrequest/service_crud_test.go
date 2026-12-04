package pullrequest_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/pullrequest"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestService_One(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantNumber            int
	}{
		"success": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo1/pullRequests/1", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			wantNumber: 1,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			prNumber:              0,
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber"},
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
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
			s := pullrequest.NewService(method)
			got, err := s.One(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber)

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
			assert.Equal(t, tc.wantNumber, got.Number)
		})
	}
}

func TestService_Create(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		summary            string
		description        string
		base               string
		branch             string
		opts               []*option.APIParamOption

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantNumber             int
	}{
		"success-required-only": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo1/pullRequests", spath)
				assert.Equal(t, url.Values{
					"base":        {"main"},
					"branch":      {"feature/foo"},
					"description": {"test description"},
					"summary":     {"test PR"},
				}, form)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			wantNumber: 1,
		},
		"success-with-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "desc",
			base:               "main",
			branch:             "feature/foo",
			opts: []*option.APIParamOption{
				o.WithAssigneeID(5),
				o.WithIssueID(10),
			},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"base":        {"main"},
					"branch":      {"feature/foo"},
					"description": {"desc"},
					"summary":     {"test PR"},
					"assigneeId":  {"5"},
					"issueId":     {"10"},
				}, form)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			wantNumber: 1,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			summary:               "test PR",
			description:           "desc",
			base:                  "main",
			branch:                "feature/foo",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			summary:               "test PR",
			description:           "desc",
			base:                  "main",
			branch:                "feature/foo",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-summary-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			summary:               "",
			description:           "desc",
			base:                  "main",
			branch:                "feature/foo",
			wantValidationTargets: []string{"summary"},
		},
		"error-validation-base-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			summary:               "test PR",
			description:           "desc",
			base:                  "",
			branch:                "feature/foo",
			wantValidationTargets: []string{"base"},
		},
		"error-validation-branch-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			summary:               "test PR",
			description:           "desc",
			base:                  "main",
			branch:                "",
			wantValidationTargets: []string{"branch"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			summary:               "test PR",
			description:           "desc",
			base:                  "main",
			branch:                "feature/foo",
			opts:                  []*option.APIParamOption{o.WithAssigneeID(0)},
			wantValidationTargets: []string{"assigneeId"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			summary:               "",
			description:           "",
			base:                  "",
			branch:                "",
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "summary", "base", "branch"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "PRJ",
			repositoryIDOrName:     "repo1",
			summary:                "test PR",
			description:            "desc",
			base:                   "main",
			branch:                 "feature/foo",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			repositoryIDOrName:     "",
			summary:                "",
			description:            "",
			base:                   "",
			branch:                 "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "desc",
			base:               "main",
			branch:             "feature/foo",
			opts:               []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:        mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "desc",
			base:               "main",
			branch:             "feature/foo",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "desc",
			base:               "main",
			branch:             "feature/foo",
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
			s := pullrequest.NewService(method)
			got, err := s.Create(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.summary, tc.description, tc.base, tc.branch, tc.opts...)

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
			assert.Equal(t, tc.wantNumber, got.Number)
		})
	}
}

func TestService_Update(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		option             *option.APIParamOption
		opts               []*option.APIParamOption

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantNumber             int
	}{
		"success-summary": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			option:             o.WithSummary("Updated PR"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo1/pullRequests/1", spath)
				assert.Equal(t, url.Values{
					"summary": {"Updated PR"},
				}, form)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			wantNumber: 1,
		},
		"success-with-comment": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			option:             o.WithSummary("Updated PR"),
			opts:               []*option.APIParamOption{o.WithComment("looks good")},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"summary": {"Updated PR"},
					"comment": {"looks good"},
				}, form)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			wantNumber: 1,
		},
		"success-with-issueID": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			option:             o.WithIssueID(42),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"issueId": {"42"},
				}, form)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			wantNumber: 1,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			option:                o.WithSummary("x"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			prNumber:              1,
			option:                o.WithSummary("x"),
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			prNumber:              0,
			option:                o.WithSummary("x"),
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-fixed-option": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			option:                o.WithAssigneeID(0),
			wantValidationTargets: []string{"assigneeId"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			option:                o.WithSummary(""),
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "summary"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "PRJ",
			repositoryIDOrName:     "repo1",
			prNumber:               1,
			option:                 o.WithSummary("x"),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			repositoryIDOrName:     "",
			prNumber:               0,
			option:                 o.WithSummary(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			option:             mock.NewInvalidTypeOption(),
			assertError:        mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			option:             o.WithSummary("x"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			option:             o.WithSummary("x"),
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
			s := pullrequest.NewService(method)
			got, err := s.Update(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.option, tc.opts...)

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
			assert.Equal(t, tc.wantNumber, got.Number)
		})
	}
}
