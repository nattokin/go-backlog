package repository_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/repository"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

const (
	testProject = "PRJ"
	testRepo    = "repo1"
)

func TestService_List(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string

		mockGetFn func(ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantIDs               []int
	}{
		"success": {
			projectIDOrKey: testProject,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Repository.ListJSON), nil
			},
			wantIDs: []int{5, 6},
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
			projectIDOrKey: testProject,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: testProject,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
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
				method.Get = tc.mockGetFn
			}
			s := repository.NewService(method)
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
			require.NotNil(t, got)
			assert.Len(t, got, len(tc.wantIDs))
			for i := range got {
				assert.Equal(t, tc.wantIDs[i], got[i].ID)
			}
		})
	}
}

func TestService_One(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string

		mockGetFn func(ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
		wantName              string
	}{
		"success": {
			projectIDOrKey:     testProject,
			repositoryIDOrName: testRepo,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo1", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Repository.SingleJSON), nil
			},
			wantID:   5,
			wantName: "foo",
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    testRepo,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    testRepo,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        testProject,
			repositoryIDOrName:    "",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        testProject,
			repositoryIDOrName:    "0",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName"},
		},

		"error-client-network": {
			projectIDOrKey:     testProject,
			repositoryIDOrName: testRepo,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     testProject,
			repositoryIDOrName: testRepo,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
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
				method.Get = tc.mockGetFn
			}
			s := repository.NewService(method)
			got, err := s.One(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName)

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
			assert.Equal(t, tc.wantName, got.Name)
		})
	}
}

func TestService_contextPropagation(t *testing.T) {
	type ctxKey struct{}
	sentinel := &struct{}{}
	ctx := context.WithValue(context.Background(), ctxKey{}, sentinel)

	makeMockFn := func(t *testing.T) func(context.Context, string, url.Values) (*http.Response, error) {
		return func(got context.Context, _ string, _ url.Values) (*http.Response, error) {
			assert.Same(t, sentinel, got.Value(ctxKey{}))
			return nil, errors.New("stop")
		}
	}

	cases := []struct {
		name string
		call func(t *testing.T, m *client.Method)
	}{
		{"List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := repository.NewService(m)
			s.List(ctx, testProject) //nolint:errcheck
		}},
		{"One", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := repository.NewService(m)
			s.One(ctx, testProject, testRepo) //nolint:errcheck
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.call(t, &client.Method{})
		})
	}
}
