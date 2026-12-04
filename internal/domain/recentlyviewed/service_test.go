package recentlyviewed_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/recentlyviewed"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestService_Issues(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		opts      []*option.APIParamOption
		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)
		wantErr   bool
		wantLen   int
		wantIDs   []int
	}{
		"success-no-options": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/myself/recentlyViewedIssues", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`[{"issue":{"id":1},"updated":"2014-07-11T06:21:07Z"},{"issue":{"id":2},"updated":"2014-07-10T03:15:42Z"}]`), nil
			},
			wantLen: 2,
			wantIDs: []int{1, 2},
		},
		"success-with-count": {
			opts: []*option.APIParamOption{o.WithCount(5)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/myself/recentlyViewedIssues", spath)
				assert.Equal(t, url.Values{
					"count": {"5"},
				}, query)
				return mock.NewResponse(`[{"issue":{"id":1},"updated":"2014-07-11T06:21:07Z"}]`), nil
			},
			wantLen: 1,
			wantIDs: []int{1},
		},
		"success-with-offset": {
			opts: []*option.APIParamOption{o.WithOffset(10)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"offset": {"10"},
				}, query)
				return mock.NewResponse(`[]`), nil
			},
			wantLen: 0,
		},
		"error-invalid-option": {
			opts:    []*option.APIParamOption{mock.NewInvalidTypeOption()},
			wantErr: true,
		},
		"error-client-network": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, errors.New("network error")
			},
			wantErr: true,
		},
		"error-json-decode": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			wantErr: true,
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

			s := recentlyviewed.NewService(method)
			got, err := s.Issues(context.Background(), tc.opts...)

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Len(t, got, tc.wantLen)
			for i, wantID := range tc.wantIDs {
				require.NotNil(t, got[i].Issue)
				assert.Equal(t, wantID, got[i].Issue.ID)
				assert.False(t, got[i].Updated.IsZero())
			}
		})
	}
}

func TestService_AddIssue(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string
		mockPostFn   func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)
		wantErr      bool
		wantID       int
	}{
		"success": {
			issueIDOrKey: "1",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "users/myself/recentlyViewedIssues", spath)
				assert.Equal(t, url.Values{"issueIdOrKey": {"1"}}, form)
				return mock.NewResponse(`{"id":1,"summary":"test issue"}`), nil
			},
			wantID: 1,
		},
		"success-key": {
			issueIDOrKey: "TEST-1",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "users/myself/recentlyViewedIssues", spath)
				assert.Equal(t, url.Values{"issueIdOrKey": {"TEST-1"}}, form)
				return mock.NewResponse(`{"id":1,"summary":"test issue"}`), nil
			},
			wantID: 1,
		},
		"error-invalid-issueIDOrKey": {
			issueIDOrKey: "",
			wantErr:      true,
		},
		"error-blank-issueIDOrKey": {
			issueIDOrKey: " \t",
			wantErr:      true,
		},
		"error-zero-issueIDOrKey": {
			issueIDOrKey: "0",
			wantErr:      true,
		},
		"error-client-network": {
			issueIDOrKey: "1",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("network error")
			},
			wantErr: true,
		},
		"error-json-decode": {
			issueIDOrKey: "1",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			wantErr: true,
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

			s := recentlyviewed.NewService(method)
			got, err := s.AddIssue(context.Background(), tc.issueIDOrKey)

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestService_Projects(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		opts      []*option.APIParamOption
		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)
		wantErr   bool
		wantLen   int
		wantIDs   []int
	}{
		"success-no-options": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/myself/recentlyViewedProjects", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`[{"project":{"id":1},"updated":"2014-07-11T06:21:07Z"},{"project":{"id":2},"updated":"2014-07-10T03:15:42Z"}]`), nil
			},
			wantLen: 2,
			wantIDs: []int{1, 2},
		},
		"success-with-count": {
			opts: []*option.APIParamOption{o.WithCount(3)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"3"},
				}, query)
				return mock.NewResponse(`[{"project":{"id":1},"updated":"2014-07-11T06:21:07Z"}]`), nil
			},
			wantLen: 1,
			wantIDs: []int{1},
		},
		"error-invalid-option": {
			opts:    []*option.APIParamOption{mock.NewInvalidTypeOption()},
			wantErr: true,
		},
		"error-client-network": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, errors.New("network error")
			},
			wantErr: true,
		},
		"error-json-decode": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			wantErr: true,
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

			s := recentlyviewed.NewService(method)
			got, err := s.Projects(context.Background(), tc.opts...)

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Len(t, got, tc.wantLen)
			for i, wantID := range tc.wantIDs {
				require.NotNil(t, got[i].Project)
				assert.Equal(t, wantID, got[i].Project.ID)
				assert.False(t, got[i].Updated.IsZero())
			}
		})
	}
}

func TestService_Wikis(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		opts      []*option.APIParamOption
		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)
		wantErr   bool
		wantLen   int
		wantIDs   []int
	}{
		"success-no-options": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/myself/recentlyViewedWikis", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`[{"page":{"id":1},"updated":"2014-07-11T06:21:07Z"},{"page":{"id":2},"updated":"2014-07-10T03:15:42Z"}]`), nil
			},
			wantLen: 2,
			wantIDs: []int{1, 2},
		},
		"success-with-order": {
			opts: []*option.APIParamOption{o.WithOrder("asc")},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"order": {"asc"},
				}, query)
				return mock.NewResponse(`[{"page":{"id":1},"updated":"2014-07-11T06:21:07Z"}]`), nil
			},
			wantLen: 1,
			wantIDs: []int{1},
		},
		"error-invalid-option": {
			opts:    []*option.APIParamOption{mock.NewInvalidTypeOption()},
			wantErr: true,
		},
		"error-client-network": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, errors.New("network error")
			},
			wantErr: true,
		},
		"error-json-decode": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			wantErr: true,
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

			s := recentlyviewed.NewService(method)
			got, err := s.Wikis(context.Background(), tc.opts...)

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Len(t, got, tc.wantLen)
			for i, wantID := range tc.wantIDs {
				require.NotNil(t, got[i].Page)
				assert.Equal(t, wantID, got[i].Page.ID)
				assert.False(t, got[i].Updated.IsZero())
			}
		})
	}
}

func TestService_AddWiki(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		wikiID     int
		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)
		wantErr    bool
		wantID     int
	}{
		"success": {
			wikiID: 10,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "users/myself/recentlyViewedWikis", spath)
				assert.Equal(t, url.Values{"wikiId": {"10"}}, form)
				return mock.NewResponse(`{"id":10,"name":"TestWiki"}`), nil
			},
			wantID: 10,
		},
		"error-invalid-wikiID": {
			wikiID:  0,
			wantErr: true,
		},
		"error-negative-wikiID": {
			wikiID:  -1,
			wantErr: true,
		},
		"error-client-network": {
			wikiID: 10,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("network error")
			},
			wantErr: true,
		},
		"error-json-decode": {
			wikiID: 10,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			wantErr: true,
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

			s := recentlyviewed.NewService(method)
			got, err := s.AddWiki(context.Background(), tc.wikiID)

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}
