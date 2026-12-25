package backlog_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestNotificationService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Notification.Option

	cases := map[string]struct {
		opts []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Notification
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/notifications", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Notification.ListJSON), nil
			},
			want: fixture.Notification.List,
		},
		"success-multiple-options": {
			opts: []backlog.RequestOption{
				o.WithIDAfter(10),
				o.WithIDBefore(20),
				o.WithCount(5),
				o.WithOrder(backlog.OrderAsc),
				o.WithSenderID(2),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"minId":    {"10"},
					"maxId":    {"20"},
					"count":    {"5"},
					"order":    {"asc"},
					"senderId": {"2"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Notification.ListJSON), nil
			},
			want: fixture.Notification.List,
		},
		"success-pull-request": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.Notification.PullRequestListJSON), nil
			},
			want: fixture.Notification.PullRequestList,
		},
		"success-document": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.Notification.DocumentListJSON), nil
			},
			want: fixture.Notification.DocumentList,
		},
		"success-empty": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Notification{},
		},

		"error-validation-opt-single": {
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-opt-all": {
			opts:                  []backlog.RequestOption{o.WithCount(0), o.WithSenderID(0)},
			wantValidationTargets: []string{"count", "id"},
		},

		"error-nil-option": {
			opts:        []backlog.RequestOption{o.WithCount(5), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			opts:        []backlog.RequestOption{o.WithAlreadyRead(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamCount.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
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

			got, err := c.Notification.List(ctx, tc.opts...)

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

func TestNotificationService_All(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Notification.Option

	type page struct {
		query url.Values
		body  string
	}

	// pages returns a doFunc that serves the pages in order and checks the
	// query of each request. It fails on an extra request.
	pages := func(pages ...page) func(*testing.T, *http.Request) (*http.Response, error) {
		var calls atomic.Int32
		return func(t *testing.T, req *http.Request) (*http.Response, error) {
			n := int(calls.Add(1))
			if n > len(pages) {
				t.Errorf("unexpected request #%d", n)
				return nil, mock.ErrNetwork
			}
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/api/v2/notifications", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	cases := map[string]struct {
		perPage int
		opts    []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many notifications when it is not 0.
		limit int

		want                  []*backlog.Notification
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			perPage: 100,
			doFunc:  pages(page{url.Values{"count": {"100"}}, fixture.Notification.ListJSON}),
			want:    fixture.Notification.List,
		},
		"success-multi-page": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}}, `[{"id":5},{"id":4}]`},
				page{url.Values{"count": {"2"}, "maxId": {"4"}}, `[{"id":3},{"id":2}]`},
				page{url.Values{"count": {"2"}, "maxId": {"2"}}, `[{"id":1}]`},
			),
			wantIDs: []int{5, 4, 3, 2, 1},
		},
		"success-multi-page-asc": {
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"count": {"2"}, "order": {"asc"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"count": {"2"}, "order": {"asc"}, "minId": {"2"}}, `[{"id":3}]`},
			),
			wantIDs: []int{1, 2, 3},
		},
		"success-exact-multiple-of-perPage": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}}, `[{"id":2},{"id":1}]`},
				page{url.Values{"count": {"2"}, "maxId": {"1"}}, `[]`},
			),
			wantIDs: []int{2, 1},
		},
		"success-with-all-options": {
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithSenderID(3), o.WithIDAfter(10), o.WithIDBefore(20), o.WithOrder(backlog.OrderDesc)},
			doFunc: pages(
				page{url.Values{"senderId": {"3"}, "count": {"2"}, "minId": {"10"}, "maxId": {"20"}, "order": {"desc"}}, `[{"id":19},{"id":15}]`},
				page{url.Values{"senderId": {"3"}, "count": {"2"}, "minId": {"10"}, "maxId": {"15"}, "order": {"desc"}}, `[{"id":11}]`},
			),
			wantIDs: []int{19, 15, 11},
		},
		"success-break": {
			perPage: 2,
			doFunc:  pages(page{url.Values{"count": {"2"}}, `[{"id":5},{"id":4}]`}),
			limit:   1,
			wantIDs: []int{5},
		},

		"error-validation-perPage-zero": {
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithIDAfter(0)},
			wantValidationTargets: []string{"perPage", "id"},
		},

		"error-nil-option": {
			perPage:     10,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			perPage:     10,
			opts:        []backlog.RequestOption{oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1})},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithCount(50)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			perPage:     10,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamOrder.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			perPage: 2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages(page{url.Values{"count": {"2"}}, `[{"id":5},{"id":4}]`})
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantIDs:         []int{5, 4},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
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

			seq, err := c.Notification.All(ctx, tc.perPage, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, seq)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, seq)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)

			var got []*backlog.Notification
			var gotIDs []int
			var iterErr error
			for v, err := range seq {
				if err != nil {
					assert.Nil(t, v)
					iterErr = err
					break
				}
				got = append(got, v)
				gotIDs = append(gotIDs, v.ID)
				if tc.limit > 0 && len(got) == tc.limit {
					break
				}
			}

			if tc.assertIterError != nil {
				tc.assertIterError(t, iterErr)
			} else {
				require.NoError(t, iterErr)
			}

			if tc.want != nil {
				assert.Equal(t, tc.want, got)
				return
			}
			assert.Equal(t, tc.wantIDs, gotIDs)
		})
	}
}

func TestNotificationService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Notification.Option

	cases := map[string]struct {
		opts []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want        int
		assertError assert.ErrorAssertionFunc
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/notifications/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Notification.CountJSON), nil
			},
			want: 138,
		},
		"success-multiple-options": {
			opts: []backlog.RequestOption{
				o.WithAlreadyRead(false),
				o.WithResourceAlreadyRead(true),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"alreadyRead":         {"false"},
					"resourceAlreadyRead": {"true"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Notification.CountJSON), nil
			},
			want: 138,
		},

		"error-nil-option": {
			opts:        []backlog.RequestOption{o.WithAlreadyRead(false), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			opts:        []backlog.RequestOption{o.WithCount(5)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamAlreadyRead.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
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

			got, err := c.Notification.Count(ctx, tc.opts...)

			if tc.assertError != nil {
				assert.Zero(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNotificationService_ResetUnreadCount(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want        int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/notifications/markAsRead", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Empty(t, req.PostForm)
				return mock.NewResponse(fixture.Notification.ResetUnreadCountJSON), nil
			},
			want: 4,
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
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
			doFunc := func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, name, req.Context().Value(ctxKey{}))
				return tc.doFunc(t, req)
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Notification.ResetUnreadCount(ctx)

			if tc.assertError != nil {
				assert.Zero(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNotificationService_MarkAsRead(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		notificationID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			notificationID: 299,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/notifications/299/markAsRead", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Empty(t, req.PostForm)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-ok-with-body": {
			notificationID: 299,
			doFunc: func(t *testing.T, _ *http.Request) (*http.Response, error) {
				return mock.NewMustCloseResponse(t, `{}`), nil
			},
		},

		"error-validation-notificationID-zero": {
			notificationID:        0,
			wantValidationTargets: []string{"notificationID"},
		},
		"error-validation-notificationID-negative": {
			notificationID:        -1,
			wantValidationTargets: []string{"notificationID"},
		},

		"error-client-network": {
			notificationID: 299,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			notificationID: 299,
			doFunc:         mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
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

			err = c.Notification.MarkAsRead(ctx, tc.notificationID)

			if len(tc.wantValidationTargets) > 0 {
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestNotificationOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := c.Notification.Option

	// --- Boolean options ------------------------------------------------------------
	t.Run("boolean-options", func(t *testing.T) {
		cases := map[string]struct {
			option    backlog.RequestOption
			key       string
			wantValue bool
		}{
			"with-already-read": {
				option:    o.WithAlreadyRead(true),
				key:       option.ParamAlreadyRead.Value(),
				wantValue: true,
			},
			"with-resource-already-read": {
				option:    o.WithResourceAlreadyRead(false),
				key:       option.ParamResourceAlreadyRead.Value(),
				wantValue: false,
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				form := url.Values{}
				err := tc.option.Set(form)
				require.NoError(t, err)
				assert.Equal(t, strconv.FormatBool(tc.wantValue), form.Get(tc.key))
			})
		}
	})

	// --- Integer options ------------------------------------------------------------
	t.Run("integer-options", func(t *testing.T) {
		cases := map[string]struct {
			option    backlog.RequestOption
			key       string
			wantValue int
		}{
			"with-count": {
				option:    o.WithCount(20),
				key:       option.ParamCount.Value(),
				wantValue: 20,
			},
			"with-max-id": {
				option:    o.WithIDBefore(100),
				key:       option.ParamMaxID.Value(),
				wantValue: 100,
			},
			"with-min-id": {
				option:    o.WithIDAfter(10),
				key:       option.ParamMinID.Value(),
				wantValue: 10,
			},
			"with-sender-id": {
				option:    o.WithSenderID(2),
				key:       option.ParamSenderID.Value(),
				wantValue: 2,
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				form := url.Values{}
				err := tc.option.Set(form)
				require.NoError(t, err)
				assert.Equal(t, strconv.Itoa(tc.wantValue), form.Get(tc.key))
			})
		}
	})

	// --- String options -------------------------------------------------------------
	t.Run("string-options", func(t *testing.T) {
		cases := map[string]struct {
			option    backlog.RequestOption
			key       string
			wantValue string
		}{
			"with-order-asc": {
				option:    o.WithOrder(backlog.OrderAsc),
				key:       option.ParamOrder.Value(),
				wantValue: "asc",
			},
			"with-order-desc": {
				option:    o.WithOrder(backlog.OrderDesc),
				key:       option.ParamOrder.Value(),
				wantValue: "desc",
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				form := url.Values{}
				err := tc.option.Set(form)
				require.NoError(t, err)
				assert.Equal(t, tc.wantValue, form.Get(tc.key))
			})
		}
	})
}
