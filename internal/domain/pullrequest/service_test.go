package pullrequest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/pullrequest"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestService_List(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		opts               []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantNumbers            []int
	}{
		"success-no-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo1/pullRequests", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			wantNumbers: []int{1, 2},
		},
		"success-with-all-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts: []*option.APIParamOption{
				o.WithStatusIDs([]int{1, 2}),
				o.WithAssigneeIDs([]int{10}),
				o.WithIssueIDs([]int{100}),
				o.WithCreatedUserIDs([]int{11}),
				o.WithOffset(5),
				o.WithCount(50),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"statusId[]":      {"1", "2"},
					"assigneeId[]":    {"10"},
					"issueId[]":       {"100"},
					"createdUserId[]": {"11"},
					"offset":          {"5"},
					"count":           {"50"},
				}, query)
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			wantNumbers: []int{1, 2},
		},
		"success-with-statusIDs": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []*option.APIParamOption{o.WithStatusIDs([]int{1, 2})},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"statusId[]": {"1", "2"},
				}, query)
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			wantNumbers: []int{1, 2},
		},
		"success-with-count-and-offset": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts: []*option.APIParamOption{
				o.WithCount(50),
				o.WithOffset(10),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count":  {"50"},
					"offset": {"10"},
				}, query)
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			wantNumbers: []int{1, 2},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "0",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-opt-invalid-statusID": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			opts:                  []*option.APIParamOption{o.WithStatusIDs([]int{0})},
			wantValidationTargets: []string{"statusId"},
		},
		"error-validation-opt-invalid-count": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "count"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "PRJ",
			repositoryIDOrName:     "repo1",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			repositoryIDOrName:     "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:        mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []*option.APIParamOption{mock.NewFailingSetOption(option.ParamOffset)},
			assertError:        mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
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
			prs, err := s.List(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, prs)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, prs)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, prs)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, prs)
			assert.Len(t, prs, len(tc.wantNumbers))
			for i := range prs {
				assert.Equal(t, tc.wantNumbers[i], prs[i].Number)
			}
		})
	}
}

func TestService_All(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("multi-page", func(t *testing.T) {
		t.Parallel()

		var callCount atomic.Int32
		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, query url.Values) (*http.Response, error) {
			n := callCount.Add(1)
			switch n {
			case 1:
				assert.Equal(t, url.Values{
					"offset": {"0"},
					"count":  {"2"},
				}, query)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(fixture.PullRequest.ListJSON)),
				}, nil
			case 2:
				assert.Equal(t, url.Values{
					"offset": {"2"},
					"count":  {"2"},
				}, query)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(fixture.PullRequest.LastPageJSON)),
				}, nil
			default:
				t.Errorf("unexpected request #%d", n)
				return nil, nil
			}
		}

		s := pullrequest.NewService(method)
		seq, err := s.All(ctx, "PRJ", "repo1", 2)
		require.NoError(t, err)
		var got []int
		for pr, err := range seq {
			require.NoError(t, err)
			got = append(got, pr.Number)
		}

		assert.Equal(t, int32(2), callCount.Load())
		assert.Equal(t, []int{1, 2, 3}, got)
	})

	t.Run("exact-multiple-of-perPage", func(t *testing.T) {
		t.Parallel()

		var callCount atomic.Int32
		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, query url.Values) (*http.Response, error) {
			n := callCount.Add(1)
			switch n {
			case 1:
				assert.Equal(t, url.Values{
					"offset": {"0"},
					"count":  {"2"},
				}, query)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(fixture.PullRequest.ListJSON)),
				}, nil
			case 2:
				assert.Equal(t, url.Values{
					"offset": {"2"},
					"count":  {"2"},
				}, query)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(`[]`)),
				}, nil
			default:
				t.Errorf("unexpected request #%d", n)
				return nil, nil
			}
		}

		s := pullrequest.NewService(method)
		seq, err := s.All(ctx, "PRJ", "repo1", 2)
		require.NoError(t, err)
		var got []int
		for pr, err := range seq {
			require.NoError(t, err)
			got = append(got, pr.Number)
		}

		assert.Equal(t, int32(2), callCount.Load())
		assert.Equal(t, []int{1, 2}, got)
	})

	t.Run("break", func(t *testing.T) {
		t.Parallel()

		var callCount atomic.Int32
		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, _ url.Values) (*http.Response, error) {
			n := callCount.Add(1)
			if n > 1 {
				t.Errorf("unexpected request #%d after break", n)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(fixture.PullRequest.ListJSON)),
			}, nil
		}

		s := pullrequest.NewService(method)
		seq, err := s.All(ctx, "PRJ", "repo1", 2)
		require.NoError(t, err)
		var got []int
		for pr, err := range seq {
			require.NoError(t, err)
			got = append(got, pr.Number)
			break
		}

		assert.Equal(t, int32(1), callCount.Load())
		assert.Len(t, got, 1)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, _ url.Values) (*http.Response, error) {
			return nil, mock.ErrNetwork
		}

		s := pullrequest.NewService(method)
		seq, err := s.All(ctx, "PRJ", "repo1", 10)
		require.NoError(t, err)
		for pr, err := range seq {
			assert.Nil(t, pr)
			require.Error(t, err)
			break
		}
	})

	t.Run("error-invalid-project", func(t *testing.T) {
		t.Parallel()

		s := pullrequest.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, "", "repo1", 10)
		var ves validation.Errors
		if assert.ErrorAs(t, err, &ves) {
			assert.Equal(t, []string{"projectIDOrKey"}, mock.ValidationTargets(ves))
		}
	})

	t.Run("error-invalid-repo", func(t *testing.T) {
		t.Parallel()

		s := pullrequest.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, "PRJ", "", 10)
		var ves validation.Errors
		if assert.ErrorAs(t, err, &ves) {
			assert.Equal(t, []string{"repositoryIDOrName"}, mock.ValidationTargets(ves))
		}
	})

	t.Run("error-invalid-count", func(t *testing.T) {
		t.Parallel()

		s := pullrequest.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, "PRJ", "repo1", 0)
		var ves validation.Errors
		if assert.ErrorAs(t, err, &ves) {
			assert.Equal(t, []string{"count"}, mock.ValidationTargets(ves))
		}
	})

	t.Run("error-validation-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := pullrequest.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, "", "", 0, o.WithStatusIDs([]int{0}))
		var ves validation.Errors
		require.ErrorAs(t, err, &ves)
		assert.Equal(t, []string{"projectIDOrKey", "repositoryIDOrName", "count", "statusId"}, mock.ValidationTargets(ves))
	})

	t.Run("error-invalid-option", func(t *testing.T) {
		t.Parallel()

		s := pullrequest.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, "PRJ", "repo1", 10, mock.NewInvalidTypeOption())
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})

	t.Run("error-offset-passed-to-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := pullrequest.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, "PRJ", "repo1", 10, o.WithOffset(5))
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})

	t.Run("error-count-passed-to-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := pullrequest.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, "PRJ", "repo1", 10, o.WithCount(50))
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})
}

func TestService_Count(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		opts               []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantCount              int
	}{
		"success-no-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo1/pullRequests/count", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`{"count":5}`), nil
			},
			wantCount: 5,
		},
		"success-with-assigneeIDs": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []*option.APIParamOption{o.WithAssigneeIDs([]int{10, 20})},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"assigneeId[]": {"10", "20"},
				}, query)
				return mock.NewResponse(`{"count":2}`), nil
			},
			wantCount: 2,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},

		"error-option-validation-with-valid-args": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			opts:                  []*option.APIParamOption{mock.NewFailingCheckOption(option.ParamStatusIDs)},
			wantValidationTargets: []string{"test"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			opts:                  []*option.APIParamOption{mock.NewFailingCheckOption(option.ParamStatusIDs)},
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "test"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "PRJ",
			repositoryIDOrName:     "repo1",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			repositoryIDOrName:     "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:        mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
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
			count, err := s.Count(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Zero(t, count)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Zero(t, count)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Zero(t, count)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantCount, count)
		})
	}
}

func TestService_One(t *testing.T) {
	t.Parallel()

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
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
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
	t.Parallel()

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
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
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
	t.Parallel()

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
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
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
