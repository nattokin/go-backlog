package notification_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/notification"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func newNoContentResponse() *http.Response {
	return &http.Response{
		StatusCode: http.StatusNoContent,
		Body:       http.NoBody,
	}
}

func TestService_List(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		opts []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantLen                int
	}{
		"success-no-options": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "notifications", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Notification.ListJSON), nil
			},
			wantLen: 1,
		},
		"success-with-options": {
			opts: []*option.APIParamOption{
				o.WithMinID(10),
				o.WithMaxID(20),
				o.WithCount(5),
				o.WithOrder("asc"),
				o.WithSenderID(2),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "notifications", spath)
				assert.Equal(t, url.Values{
					"minId":    {"10"},
					"maxId":    {"20"},
					"count":    {"5"},
					"order":    {"asc"},
					"senderId": {"2"},
				}, query)
				return mock.NewResponse(fixture.Notification.ListJSON), nil
			},
			wantLen: 1,
		},
		"success-empty": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Empty(t, query)
				return mock.NewResponse(`[]`), nil
			},
			wantLen: 0,
		},

		"error-validation-opt-single": {
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-opt-all": {
			opts:                  []*option.APIParamOption{o.WithCount(0), o.WithSenderID(0)},
			wantValidationTargets: []string{"count", "senderId"},
		},
		"error-nil-option": {
			opts:                   []*option.APIParamOption{o.WithCount(5), nil},
			wantInvalidOptionError: true,
		},
		"error-option-invalid-type": {
			opts:        []*option.APIParamOption{o.WithAlreadyRead(true)},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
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
			s := notification.NewService(method)
			got, err := s.List(context.Background(), tc.opts...)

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
			assert.Len(t, got, tc.wantLen)
		})
	}
}

func TestService_List_decode(t *testing.T) {
	method := mock.NewMethod(t)
	method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
		return mock.NewResponse(fixture.Notification.ListJSON), nil
	}
	s := notification.NewService(method)

	got, err := s.List(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)

	n := got[0]
	assert.Equal(t, 299, n.ID)
	assert.True(t, n.AlreadyRead)
	assert.Equal(t, 2, n.Reason)
	assert.True(t, n.ResourceAlreadyRead)
	require.NotNil(t, n.Project)
	assert.Equal(t, "TEST2", n.Project.ProjectKey)
	require.NotNil(t, n.Issue)
	assert.Equal(t, "TEST2-17", n.Issue.IssueKey)
	require.NotNil(t, n.Comment)
	assert.Equal(t, 7007, n.Comment.ID)
	assert.Nil(t, n.PullRequest)
	assert.Nil(t, n.PullRequestComment)
	require.NotNil(t, n.Sender)
	assert.Equal(t, "eguchi", n.Sender.UserID)
}

func TestService_Count(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		opts []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantInvalidOptionError bool
		wantCount              int
	}{
		"success-no-options": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "notifications/count", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Notification.CountJSON), nil
			},
			wantCount: 138,
		},
		"success-with-options": {
			opts: []*option.APIParamOption{
				o.WithAlreadyRead(false),
				o.WithResourceAlreadyRead(true),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "notifications/count", spath)
				assert.Equal(t, url.Values{
					"alreadyRead":         {"false"},
					"resourceAlreadyRead": {"true"},
				}, query)
				return mock.NewResponse(fixture.Notification.CountJSON), nil
			},
			wantCount: 138,
		},

		"error-nil-option": {
			opts:                   []*option.APIParamOption{o.WithAlreadyRead(false), nil},
			wantInvalidOptionError: true,
		},
		"error-option-invalid-type": {
			opts:        []*option.APIParamOption{o.WithCount(5)},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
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
			s := notification.NewService(method)
			got, err := s.Count(context.Background(), tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Equal(t, 0, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Equal(t, 0, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantCount, got)
		})
	}
}

func TestService_ResetUnreadCount(t *testing.T) {
	cases := map[string]struct {
		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError assert.ErrorAssertionFunc
		wantCount   int
	}{
		"success": {
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "notifications/markAsRead", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Notification.ResetUnreadCountJSON), nil
			},
			wantCount: 4,
		},
		"error-client-network": {
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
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
			method.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return tc.mockPostFn(t, ctx, spath, form)
			}
			s := notification.NewService(method)
			got, err := s.ResetUnreadCount(context.Background())

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Equal(t, 0, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantCount, got)
		})
	}
}

func TestService_MarkAsRead(t *testing.T) {
	cases := map[string]struct {
		id         int
		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		wantErr               bool
		wantValidationTargets []string
	}{
		"success": {
			id: 299,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "notifications/299/markAsRead", spath)
				assert.Empty(t, form)
				return newNoContentResponse(), nil
			},
		},
		"error-validation-id-zero": {
			id:                    0,
			wantValidationTargets: []string{"notificationID"},
		},
		"error-validation-id-negative": {
			id:                    -1,
			wantValidationTargets: []string{"notificationID"},
		},
		"error-client-network": {
			id: 1,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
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
			s := notification.NewService(method)
			err := s.MarkAsRead(context.Background(), tc.id)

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
