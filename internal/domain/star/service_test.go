package star_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		option     *option.APIParamOption
		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)
		wantErr    bool
	}{
		"success-with-issueID": {
			option: o.WithIssueID(1),
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"issueId": {"1"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"success-with-commentID": {
			option: o.WithCommentID(5),
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"commentId": {"5"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"success-with-wikiID": {
			option: o.WithWikiID(10),
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"wikiId": {"10"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"success-with-pullRequestID": {
			option: o.WithPullRequestID(3),
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "stars", spath)
				assert.Equal(t, url.Values{
					"pullRequestId": {"3"},
				}, form)
				return newNoContentResponse(), nil
			},
		},
		"success-with-pullRequestCommentID": {
			option: o.WithPullRequestCommentID(7),
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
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
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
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
				method.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPostFn(t, ctx, spath, form)
				}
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
	t.Parallel()

	cases := map[string]struct {
		id                    int
		mockDeleteFn          func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)
		wantErr               bool
		wantValidationTargets []string
	}{
		"success-valid-id": {
			id: 42,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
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
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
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
				method.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockDeleteFn(t, ctx, spath, form)
				}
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
