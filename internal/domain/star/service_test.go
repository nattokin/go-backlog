package star_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/star"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func newNoContentResponse() *http.Response {
	return &http.Response{
		StatusCode: http.StatusNoContent,
		Body:       http.NoBody,
	}
}

func TestStarService_Add(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		option     *option.APIParamOption
		mockPostFn func(ctx context.Context, spath string, form url.Values) (*http.Response, error)
		wantErr    bool
	}{
		"success-with-issueID": {
			option: o.WithIssueID(1),
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"issueId": {"1"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"success-with-commentID": {
			option: o.WithCommentID(5),
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"commentId": {"5"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"success-with-wikiID": {
			option: o.WithWikiID(10),
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"wikiId": {"10"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"success-with-pullRequestID": {
			option: o.WithPullRequestID(3),
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"pullRequestId": {"3"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"success-with-pullRequestCommentID": {
			option: o.WithPullRequestCommentID(7),
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"pullRequestCommentId": {"7"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"error-invalid-option-type": {
			option:  mock.NewInvalidTypeOption(),
			wantErr: true,
		},
		"error-invalid-option-value": {
			option:  o.WithIssueID(0),
			wantErr: true,
		},
		"error-client-network": {
			option: o.WithIssueID(1),
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("network error")
			},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				method.Post = tc.mockPostFn
			}

			s := star.NewService(method)

			err := s.Add(context.Background(), tc.option)

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestStarService_Remove(t *testing.T) {
	cases := map[string]struct {
		id                    int
		mockDeleteFn          func(ctx context.Context, spath string, form url.Values) (*http.Response, error)
		wantErr               bool
		wantValidationTargets []string
	}{
		"success-valid-id": {
			id: 42,
			mockDeleteFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars/42", spath)
				assert.Empty(t, form)
				return newNoContentResponse(), nil
			},
		},
		"error-invalid-id": {
			id:                    0,
			wantValidationTargets: []string{"starID"},
		},
		"error-client-network": {
			id: 1,
			mockDeleteFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("network error")
			},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				method.Delete = tc.mockDeleteFn
			}

			s := star.NewService(method)

			err := s.Remove(context.Background(), tc.id)

			if len(tc.wantValidationTargets) > 0 {
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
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
		{"Add", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			o := &option.OptionService{}
			s := star.NewService(m)
			s.Add(ctx, o.WithIssueID(1)) //nolint:errcheck
		}},
		{"Remove", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := star.NewService(m)
			s.Remove(ctx, 1) //nolint:errcheck
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.call(t, &client.Method{})
		})
	}
}
