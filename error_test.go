package backlog_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

// ──────────────────────────────────────────────────────────────
//  APIResponseError
// ──────────────────────────────────────────────────────────────

func TestAPIResponseError_Error(t *testing.T) {
	err := callWikiAllWithStatus(t, 404)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "backlog: 404 Not Found")
	assert.Contains(t, err.Error(), "not found")
}

func TestAPIResponseError_StatusCode(t *testing.T) {
	err := callWikiAllWithStatus(t, 403)

	var target *backlog.APIResponseError
	require.ErrorAs(t, err, &target)
	assert.Equal(t, 403, target.StatusCode())
}

func TestAPIResponseError_Errors(t *testing.T) {
	err := callWikiAllWithStatus(t, 404)

	var target *backlog.APIResponseError
	require.ErrorAs(t, err, &target)

	errs := target.Errors()
	require.Len(t, errs, 1)
	assert.Equal(t, "not found", errs[0].Message)
	assert.Equal(t, 6, errs[0].Code)
}

func TestAPIResponseError_RateLimitStatus(t *testing.T) {
	header := http.Header{}
	header.Set("X-RateLimit-Limit", "150")
	header.Set("X-RateLimit-Remaining", "0")
	header.Set("X-RateLimit-Reset", "1605484860")

	err := callWikiListWithResponse(t, http.StatusTooManyRequests, header)

	var target *backlog.APIResponseError
	require.ErrorAs(t, err, &target)

	rl := target.RateLimitStatus()
	require.NotNil(t, rl)
	assert.Equal(t, 150, rl.Limit)
	assert.Equal(t, 0, rl.Remaining)
	assert.True(t, time.Date(2020, 11, 16, 0, 1, 0, 0, time.UTC).Equal(rl.Reset.Time))
	assert.Equal(t, time.UTC, rl.Reset.Location())
}

func TestAPIResponseError_RateLimitStatus_missingHeaders(t *testing.T) {
	err := callWikiAllWithStatus(t, http.StatusTooManyRequests)

	var target *backlog.APIResponseError
	require.ErrorAs(t, err, &target)
	assert.Nil(t, target.RateLimitStatus())
}

// ──────────────────────────────────────────────────────────────
//  OAuthError
// ──────────────────────────────────────────────────────────────

func TestOAuthError(t *testing.T) {
	const expired = `Bearer error="invalid_token", error_description="The access token expired"`

	err := callWikiListWithOAuthError(t, http.StatusUnauthorized, expired)

	var target *backlog.OAuthError
	require.ErrorAs(t, err, &target)
	assert.Equal(t, "invalid_token", target.Code())
	assert.Equal(t, "The access token expired", target.Description())
	assert.Equal(t, http.StatusUnauthorized, target.StatusCode())
	assert.Equal(t, "backlog: 401 Unauthorized: oauth error invalid_token: The access token expired", target.Error())
}

func TestOAuthError_unwrapsAPIResponseError(t *testing.T) {
	err := callWikiListWithOAuthError(t, http.StatusUnauthorized, `Bearer error="invalid_token"`)

	var apiErr *backlog.APIResponseError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusUnauthorized, apiErr.StatusCode())
	assert.Empty(t, apiErr.Errors())
}

func TestOAuthError_notReturnedWithoutBearerError(t *testing.T) {
	// API key authentication failures carry the details in the JSON body.
	err := callWikiAllWithStatus(t, http.StatusUnauthorized)
	require.Error(t, err)

	var target *backlog.OAuthError
	assert.NotErrorAs(t, err, &target)

	var apiErr *backlog.APIResponseError
	assert.ErrorAs(t, err, &apiErr)
}

func TestOAuthError_rateLimitStatusThroughUnwrap(t *testing.T) {
	header := http.Header{}
	header.Set("WWW-Authenticate", `Bearer error="invalid_token"`)
	header.Set("X-RateLimit-Limit", "600")
	header.Set("X-RateLimit-Remaining", "599")
	header.Set("X-RateLimit-Reset", "1605484860")

	err := callWikiListWithResponse(t, http.StatusUnauthorized, header)

	var oauthErr *backlog.OAuthError
	require.ErrorAs(t, err, &oauthErr)

	var apiErr *backlog.APIResponseError
	require.ErrorAs(t, err, &apiErr)

	rl := apiErr.RateLimitStatus()
	require.NotNil(t, rl)
	assert.Equal(t, 600, rl.Limit)
	assert.Equal(t, 599, rl.Remaining)
}

// ──────────────────────────────────────────────────────────────
//  UnsupportedOptionError
// ──────────────────────────────────────────────────────────────

func TestUnsupportedOptionError_Error(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	cases := map[string]struct {
		opt       backlog.RequestOption
		wantError string
	}{
		"option-of-this-package": {
			opt:       c.Wiki.Option.WithContent("x"),
			wantError: `backlog: WithContent: option is not supported`,
		},
		"custom-option-without-name": {
			opt:       &failingSetOption{key: option.ParamContent.Value()},
			wantError: `backlog: custom option: option of type "content" is not supported`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := c.Wiki.List(t.Context(), "PROJECT", tc.opt)

			var target *backlog.UnsupportedOptionError
			require.ErrorAs(t, err, &target)
			assert.EqualError(t, target, tc.wantError)
		})
	}
}

func TestUnsupportedOptionError_Type(t *testing.T) {
	err := callWikiListWithUnsupportedOption(t)

	var target *backlog.UnsupportedOptionError
	require.ErrorAs(t, err, &target)
	assert.Equal(t, option.ParamContent.Value(), target.Type())
}

func TestUnsupportedOptionError_SupportedTypes(t *testing.T) {
	err := callWikiListWithUnsupportedOption(t)

	var target *backlog.UnsupportedOptionError
	require.ErrorAs(t, err, &target)
	assert.NotEmpty(t, target.SupportedTypes())
	assert.Contains(t, target.SupportedTypes(), option.ParamKeyword.Value())
}

// ──────────────────────────────────────────────────────────────
//  DuplicateOptionError
// ──────────────────────────────────────────────────────────────

func TestDuplicateOptionError_Error(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	custom := &failingSetOption{key: option.ParamKeyword.Value()}

	cases := map[string]struct {
		call func() error
		want string
	}{
		"same-option-twice": {
			call: func() error {
				_, err := c.Wiki.List(t.Context(), "PROJECT", c.Wiki.Option.WithKeyword("a"), c.Wiki.Option.WithKeyword("b"))
				return err
			},
			want: `backlog: WithKeyword: option is specified more than once`,
		},
		"different-options-same-key": {
			call: func() error {
				_, err := c.Issue.Update(t.Context(), "PRJ-1",
					c.Issue.Option.WithCustomFieldText(5, "a"),
					c.Issue.Option.WithCustomFieldDate(5, "2024-01-01"),
				)
				return err
			},
			want: `backlog: WithCustomFieldText, WithCustomFieldDate: option is specified more than once (customField_5)`,
		},
		"custom-field-filters-same-key": {
			call: func() error {
				_, err := c.Issue.List(t.Context(),
					c.Issue.Option.WithCustomFieldFilterNumberMin(5, 1),
					c.Issue.Option.WithCustomFieldFilterDateSince(5, "2024-01-01"),
				)
				return err
			},
			want: `backlog: WithCustomFieldFilterNumberMin, WithCustomFieldFilterDateSince: option is specified more than once (customField_5_min)`,
		},
		"custom-option-and-option-of-this-package": {
			call: func() error {
				_, err := c.Wiki.List(t.Context(), "PROJECT", custom, c.Wiki.Option.WithKeyword("b"))
				return err
			},
			want: `backlog: custom option, WithKeyword: option key "keyword" is specified more than once`,
		},
		"custom-options-without-name": {
			call: func() error {
				_, err := c.Wiki.List(t.Context(), "PROJECT", custom, custom)
				return err
			},
			want: `backlog: custom option: option key "keyword" is specified more than once`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var target *backlog.DuplicateOptionError
			require.ErrorAs(t, tc.call(), &target)
			assert.Equal(t, tc.want, target.Error())
		})
	}
}

func TestDuplicateOptionError_Key(t *testing.T) {
	err := callWikiListWithDuplicateOption(t)

	var target *backlog.DuplicateOptionError
	require.ErrorAs(t, err, &target)
	assert.Equal(t, option.ParamKeyword.Value(), target.Key())
}

// ──────────────────────────────────────────────────────────────
//  InvalidOptionError
// ──────────────────────────────────────────────────────────────

func TestInvalidOptionError_Error(t *testing.T) {
	err := callIssueCommentListWithNilOption(t)

	var target *backlog.InvalidOptionError
	require.ErrorAs(t, err, &target)
	assert.Equal(t, "backlog: nil option is not allowed", target.Error())
}

// ──────────────────────────────────────────────────────────────
//  ValidationError
// ──────────────────────────────────────────────────────────────

func TestValidationError_Error(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	// wikiID=0 is invalid and triggers a ValidationError in the internal layer.
	_, err = c.Wiki.One(t.Context(), 0)

	var target *backlog.ValidationError
	require.ErrorAs(t, err, &target)
	assert.NotEmpty(t, target.Message())
	assert.Equal(t, "backlog: "+target.Message(), target.Error())
}

func TestNewValidationError_Error(t *testing.T) {
	ve := backlog.NewValidationError("count", "must be between 1 and 100")

	assert.Equal(t, "backlog: must be between 1 and 100", ve.Error())
	assert.Equal(t, "must be between 1 and 100", ve.Message())
}

func TestValidationErrors_Error(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	// issueIDOrKey="" and WithCount(0) each produce a ValidationError,
	// so convertError receives a ValidationErrors (2 elements) and joins them.
	_, err = c.Issue.Comment.List(t.Context(), "", c.Issue.Comment.Option.WithCount(0))

	// Each element is reachable via errors.As and Unwrap() []error.
	var ve *backlog.ValidationError
	require.ErrorAs(t, err, &ve)

	joined, ok := err.(interface{ Unwrap() []error })
	require.True(t, ok, "error must implement Unwrap() []error")
	errs := joined.Unwrap()
	require.Len(t, errs, 2)

	msgs := make([]string, len(errs))
	for i, e := range errs {
		var each *backlog.ValidationError
		require.ErrorAs(t, e, &each)
		msgs[i] = each.Message()
	}

	// errors.Join puts each error on its own line, each with the prefix.
	assert.Equal(t, "backlog: "+msgs[0]+"\nbacklog: "+msgs[1], err.Error())
}

// ──────────────────────────────────────────────────────────────
//  ConfigError
// ──────────────────────────────────────────────────────────────

func TestConfigError_Error(t *testing.T) {
	// An empty baseURL triggers ConfigError from NewClient.
	_, err := backlog.NewClient("", "apiKey")

	var target *backlog.ConfigError
	require.ErrorAs(t, err, &target)
	assert.Equal(t, "backlog: missing baseURL", target.Error())
}

// ──────────────────────────────────────────────────────────────
//  ErrNoContent
// ──────────────────────────────────────────────────────────────

func TestErrNoContent(t *testing.T) {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
		backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
		})),
	)
	require.NoError(t, err)

	got, err := c.Wiki.Attachment.Download(t.Context(), 1, 2)

	assert.Nil(t, got)
	require.ErrorIs(t, err, backlog.ErrNoContent)
	assert.EqualError(t, err, "backlog: no content to download")
}

// ──────────────────────────────────────────────────────────────
//  convertError (indirect via service methods)
// ──────────────────────────────────────────────────────────────

func Test_convertError_default_passthroughsUnknownError(t *testing.T) {
	sentinel := errors.New("network error")
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
		backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
			return nil, sentinel
		})),
	)
	require.NoError(t, err)
	_, err = c.Wiki.List(t.Context(), "PROJECT")
	assert.ErrorIs(t, err, sentinel)
}

func Test_convertError_accessTokenError(t *testing.T) {
	errSource := errors.New("refresh failed")

	cases := map[string]struct {
		token   string
		err     error
		wantErr string
	}{
		"function-error": {
			err:     errSource,
			wantErr: "backlog: failed to get the access token: refresh failed",
		},
		"invalid-token": {
			token:   "",
			wantErr: "backlog: failed to get the access token: the token is empty",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := backlog.NewOAuthClient(
				"https://example.backlog.com",
				func(context.Context) (string, error) { return tc.token, tc.err },
				backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
					t.Errorf("unexpected request to %s", req.URL)
					return nil, errors.New("unexpected request")
				})),
			)
			require.NoError(t, err)

			_, err = c.Wiki.List(t.Context(), "PROJECT")
			require.EqualError(t, err, tc.wantErr)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			}

			_, err = c.Space.Attachment.Upload(t.Context(), "a.txt", strings.NewReader("content"))
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}

func Test_convertError_decodeError(t *testing.T) {
	const wantMsg = "backlog: failed to decode the response of GET /api/v2/issues/A-1 (200 OK, text/html): " +
		"invalid character '<' looking for beginning of value"

	redirected, err := http.NewRequest(http.MethodGet, "https://login.example.com/form", nil)
	require.NoError(t, err)

	cases := map[string]struct {
		request *http.Request
	}{
		"doer-without-request": {},
		"doer-that-followed-a-redirect": {
			request: redirected,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := backlog.NewClient(
				"https://example.backlog.com",
				"apiKey",
				backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": {"text/html; charset=utf-8"}},
						Body:       io.NopCloser(strings.NewReader("<html>login</html>")),
						Request:    tc.request,
					}, nil
				})),
			)
			require.NoError(t, err)

			_, err = c.Issue.One(t.Context(), "A-1")

			require.EqualError(t, err, wantMsg)
			var target *json.SyntaxError
			assert.ErrorAs(t, err, &target)
		})
	}
}

func Test_convertError_InvalidOptionError(t *testing.T) {
	err := callIssueCommentListWithNilOption(t)

	var target *backlog.InvalidOptionError
	assert.ErrorAs(t, err, &target)
}

// ──────────────────────────────────────────────────────────────
//  Test helpers
// ──────────────────────────────────────────────────────────────

// convertError is unexported, so tests drive it indirectly via service methods
// which call convertError on every error path. errors.As is used to extract
// the typed wrapper value for assertion.

// callWikiAllWithStatus runs Wiki.All with a doer that returns the given HTTP
// status code and a single-element errors array, then returns the error.
func callWikiAllWithStatus(t *testing.T, statusCode int) error {
	t.Helper()
	body := `{"errors":[{"message":"not found","code":6,"moreInfo":""}]}`
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
		backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: statusCode,
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		})),
	)
	require.NoError(t, err)
	_, err = c.Wiki.List(t.Context(), "PROJECT")
	return err
}

// callWikiListWithOAuthError runs Wiki.List with a client created by
// NewOAuthClient and a doer that returns the given status code with the
// given WWW-Authenticate header and no body, then returns the error.
func callWikiListWithOAuthError(t *testing.T, statusCode int, wwwAuthenticate string) error {
	t.Helper()
	c, err := backlog.NewOAuthClient(
		"https://example.backlog.com",
		func(context.Context) (string, error) { return "accessToken", nil },
		backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
			header := http.Header{}
			header.Set("WWW-Authenticate", wwwAuthenticate)
			return &http.Response{
				StatusCode: statusCode,
				Header:     header,
				Body:       http.NoBody,
			}, nil
		})),
	)
	require.NoError(t, err)
	_, err = c.Wiki.List(t.Context(), "PROJECT")
	return err
}

// callWikiListWithResponse runs Wiki.List with a doer that returns the given
// status code and header with no body, then returns the error.
func callWikiListWithResponse(t *testing.T, statusCode int, header http.Header) error {
	t.Helper()
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
		backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: statusCode,
				Header:     header,
				Body:       http.NoBody,
			}, nil
		})),
	)
	require.NoError(t, err)
	_, err = c.Wiki.List(t.Context(), "PROJECT")
	return err
}

// callWikiListWithUnsupportedOption drives convertError via an unsupported option.
// WithContent is not supported by Wiki.List, triggering UnsupportedOptionError.
func callWikiListWithUnsupportedOption(t *testing.T) error {
	t.Helper()
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	_, err = c.Wiki.List(t.Context(), "PROJECT", c.Wiki.Option.WithContent("x"))
	return err
}

// callWikiListWithDuplicateOption passes the same option twice to trigger DuplicateOptionError.
func callWikiListWithDuplicateOption(t *testing.T) error {
	t.Helper()
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	_, err = c.Wiki.List(t.Context(), "PROJECT", c.Wiki.Option.WithKeyword("a"), c.Wiki.Option.WithKeyword("b"))
	return err
}

// callIssueCommentListWithNilOption passes a nil RequestOption to trigger InvalidOptionError.
func callIssueCommentListWithNilOption(t *testing.T) error {
	t.Helper()
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	_, err = c.Issue.Comment.List(t.Context(), "PRJ-1", nil)
	return err
}
