package backlog_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestWikiHistoryService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Wiki.History.Option

	cases := map[string]struct {
		wikiID int
		opts   []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.WikiHistory
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			wikiID: 34,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/34/history", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.WikiHistory.ListJSON), nil
			},
			want: fixture.WikiHistory.List,
		},
		"success-multiple-options": {
			wikiID: 34,
			opts: []backlog.RequestOption{
				o.WithCount(5),
				o.WithMinID(100),
				o.WithMaxID(200),
				o.WithOrder(backlog.OrderAsc),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"5"},
					"minId": {"100"},
					"maxId": {"200"},
					"order": {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.WikiHistory.ListJSON), nil
			},
			want: fixture.WikiHistory.List,
		},
		"success-empty": {
			wikiID: 34,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.WikiHistory{},
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-opt-single": {
			wikiID:                34,
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			wikiID:                0,
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"wikiID", "count"},
		},

		"error-nil-option-with-valid-values": {
			wikiID:      34,
			opts:        []backlog.RequestOption{o.WithCount(5), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			wikiID:      0,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			wikiID:      34,
			opts:        []backlog.RequestOption{oc.Wiki.Option.WithKeyword("test")},
			assertError: mock.ErrorAs[*backlog.InvalidOptionKeyError](),
		},
		"error-option-set-failed": {
			wikiID:      34,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamCount.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			wikiID: 34,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:      34,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			wikiID: 34,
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

			got, err := c.Wiki.History.List(ctx, tc.wikiID, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				// wikiHistoriesFromModel returns an empty slice for nil, so an
				// error from the request comes with an empty, non-nil result.
				assert.Empty(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWikiHistoryOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := c.Wiki.History.Option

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
			"with-min-id": {
				option:    o.WithMinID(10),
				key:       option.ParamMinID.Value(),
				wantValue: 10,
			},
			"with-max-id": {
				option:    o.WithMaxID(99),
				key:       option.ParamMaxID.Value(),
				wantValue: 99,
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
