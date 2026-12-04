package client_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestNewClient_validation(t *testing.T) {
	cases := map[string]struct {
		baseURL   string
		apiKey    string
		wantError bool
		errMsg    string
	}{
		"missing-apiKey": {
			baseURL:   "https://example.com",
			apiKey:    "",
			wantError: true,
			errMsg:    "missing API key",
		},
		"apiKey-with-trailing-newline": {
			baseURL:   "https://example.com",
			apiKey:    "apiKey\n",
			wantError: true,
			errMsg:    "invalid API key: must not contain control characters",
		},
		"apiKey-with-carriage-return": {
			baseURL:   "https://example.com",
			apiKey:    "apiKey\r\n",
			wantError: true,
			errMsg:    "invalid API key: must not contain control characters",
		},
		"apiKey-with-tab": {
			baseURL:   "https://example.com",
			apiKey:    "api\tKey",
			wantError: true,
			errMsg:    "invalid API key: must not contain control characters",
		},
		"apiKey-with-injected-header": {
			baseURL:   "https://example.com",
			apiKey:    "apiKey\r\nX-Injected: 1",
			wantError: true,
			errMsg:    "invalid API key: must not contain control characters",
		},
		"missing-baseURL": {
			baseURL:   "",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "missing baseURL",
		},

		"invalid-baseURL": {
			baseURL:   "://invalid-url",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "invalid baseURL",
		},
		"baseURL-without-scheme": {
			baseURL:   "example.backlog.com",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "invalid baseURL",
		},
		"relative-baseURL": {
			baseURL:   "/relative",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "scheme must be http or https",
		},
		"unsupported-scheme": {
			baseURL:   "ftp://example.com",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "scheme must be http or https",
		},
		"missing-host": {
			baseURL:   "https://",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "missing host",
		},
		"missing-hostname": {
			baseURL:   "https://:443",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "missing host",
		},
		"valid-input": {
			baseURL:   "https://example.com",
			apiKey:    "apiKey",
			wantError: false,
		},
		"valid-http": {
			baseURL:   "http://127.0.0.1:8080",
			apiKey:    "apiKey",
			wantError: false,
		},
		"valid-apiKey-with-surrounding-spaces": {
			baseURL:   "https://example.com",
			apiKey:    " apiKey ",
			wantError: false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := client.NewClient(tc.baseURL, tc.apiKey)

			if tc.wantError {
				var target *client.InternalClientError
				require.ErrorAs(t, err, &target)
				assert.Nil(t, c)
				if tc.errMsg != "" {
					assert.Contains(t, err.Error(), tc.errMsg)
				}
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, c)
			assert.Equal(t, tc.baseURL, c.BaseURL.String())
			assert.Equal(t, client.Credential{Type: client.CredentialAPIKey, Value: tc.apiKey}, c.Credential)
		})
	}
}

func TestNewOAuthClient_validation(t *testing.T) {
	cases := map[string]struct {
		baseURL     string
		accessToken string
		wantError   bool
		errMsg      string
	}{
		"missing-accessToken": {
			baseURL:     "https://example.com",
			accessToken: "",
			wantError:   true,
			errMsg:      "missing access token",
		},
		"accessToken-with-trailing-newline": {
			baseURL:     "https://example.com",
			accessToken: "accessToken\n",
			wantError:   true,
			errMsg:      "invalid access token: must not contain control characters",
		},
		"accessToken-with-carriage-return": {
			baseURL:     "https://example.com",
			accessToken: "accessToken\r\n",
			wantError:   true,
			errMsg:      "invalid access token: must not contain control characters",
		},
		"accessToken-with-tab": {
			baseURL:     "https://example.com",
			accessToken: "access\tToken",
			wantError:   true,
			errMsg:      "invalid access token: must not contain control characters",
		},
		"accessToken-with-injected-header": {
			baseURL:     "https://example.com",
			accessToken: "accessToken\r\nX-Injected: 1",
			wantError:   true,
			errMsg:      "invalid access token: must not contain control characters",
		},
		"missing-baseURL": {
			baseURL:     "",
			accessToken: "accessToken",
			wantError:   true,
			errMsg:      "missing baseURL",
		},
		"invalid-baseURL": {
			baseURL:     "://invalid-url",
			accessToken: "accessToken",
			wantError:   true,
			errMsg:      "invalid baseURL",
		},
		"baseURL-without-scheme": {
			baseURL:     "example.backlog.com",
			accessToken: "accessToken",
			wantError:   true,
			errMsg:      "invalid baseURL",
		},
		"relative-baseURL": {
			baseURL:     "/relative",
			accessToken: "accessToken",
			wantError:   true,
			errMsg:      "scheme must be http or https",
		},
		"unsupported-scheme": {
			baseURL:     "ftp://example.com",
			accessToken: "accessToken",
			wantError:   true,
			errMsg:      "scheme must be http or https",
		},
		"missing-host": {
			baseURL:     "https://",
			accessToken: "accessToken",
			wantError:   true,
			errMsg:      "missing host",
		},
		"missing-hostname": {
			baseURL:     "https://:443",
			accessToken: "accessToken",
			wantError:   true,
			errMsg:      "missing host",
		},
		"valid-input": {
			baseURL:     "https://example.com",
			accessToken: "accessToken",
			wantError:   false,
		},
		"valid-http": {
			baseURL:     "http://127.0.0.1:8080",
			accessToken: "accessToken",
			wantError:   false,
		},
		"valid-accessToken-with-surrounding-spaces": {
			baseURL:     "https://example.com",
			accessToken: " accessToken ",
			wantError:   false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := client.NewOAuthClient(tc.baseURL, tc.accessToken)

			if tc.wantError {
				var target *client.InternalClientError
				require.ErrorAs(t, err, &target)
				assert.Nil(t, c)
				if tc.errMsg != "" {
					assert.Contains(t, err.Error(), tc.errMsg)
				}
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, c)
			assert.Equal(t, tc.baseURL, c.BaseURL.String())
			assert.Equal(t, client.Credential{Type: client.CredentialAccessToken, Value: tc.accessToken}, c.Credential)
		})
	}
}

func TestNewClient_initialization(t *testing.T) {
	t.Parallel()

	baseURL := "https://example.com"
	apiKey := "apiKey"

	t.Run("with-Doer", func(t *testing.T) {
		t.Parallel()

		mockDoer := &mock.Doer{T: t,
			DoFunc: func(_ *http.Request) (*http.Response, error) { return nil, errors.New("mockDoer error") },
		}
		c, err := client.NewClient(baseURL, apiKey, client.WithDoer(mockDoer))
		require.NoError(t, err)

		{
			req, _ := c.NewRequest(context.Background(), http.MethodGet, "test")
			res, err := c.Doer.Do(req)
			require.Error(t, err)
			assert.Nil(t, res)
			assert.Equal(t, "mockDoer error", err.Error())
		}

	})

	t.Run("without-Doer", func(t *testing.T) {
		t.Parallel()

		c, err := client.NewClient(baseURL, apiKey)
		require.NoError(t, err)
		assert.NotNil(t, c)

		assert.Equal(t, baseURL, c.BaseURL.String())
		assert.Equal(t, client.Credential{Type: client.CredentialAPIKey, Value: apiKey}, c.Credential)
		assert.Same(t, client.DefaultDoer, c.Doer)
		assert.IsType(t, &client.DefaultWrapper{}, c.Wrapper)
		assert.IsType(t, &client.Method{}, c.Method)
	})
}

func TestDefaultDoer_redirect(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		method string
		send   func(c *client.Client) (*http.Response, error)
	}{
		"get": {
			method: http.MethodGet,
			send: func(c *client.Client) (*http.Response, error) {
				return c.Get(context.Background(), "test", nil)
			},
		},
		"post": {
			method: http.MethodPost,
			send: func(c *client.Client) (*http.Response, error) {
				return c.Post(context.Background(), "test", url.Values{"name": {"test"}})
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var targetCalled atomic.Bool
			target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				targetCalled.Store(true)
				w.WriteHeader(http.StatusOK)
			}))
			defer target.Close()

			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.method, r.Method)
				http.Redirect(w, r, target.URL+r.URL.Path, http.StatusFound)
			}))
			defer origin.Close()

			c, err := client.NewClient(origin.URL, "apiKey")
			require.NoError(t, err)

			resp, err := tc.send(c)
			assert.Nil(t, resp)
			var apiErr *client.APIResponseError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, http.StatusFound, apiErr.StatusCode)
			assert.False(t, targetCalled.Load(), "redirect must not be followed")
		})
	}
}

func TestClient_Do(t *testing.T) {
	t.Parallel()

	user := &model.User{
		ID:          1,
		UserID:      "admin",
		Name:        "admin",
		RoleType:    1,
		Lang:        "ja",
		MailAddress: "test@example",
	}
	now := time.Now()

	wantWiki := model.Wiki{
		ID:          1,
		ProjectID:   1,
		Name:        "Home",
		Content:     "test",
		Tags:        []*model.Tag{},
		Attachments: []*model.Attachment{},
		SharedFiles: []*model.SharedFile{},
		Stars:       []*model.Star{},
		CreatedUser: user,
		Created:     now,
		UpdatedUser: user,
		Updated:     now,
	}

	wikiJSON, _ := json.Marshal(wantWiki)

	apiErrors := &client.APIResponseError{
		Errors: []*client.Error{
			{
				Message: "No project.",
				Code:    6,
			},
		},
	}
	errJSON, _ := json.Marshal(apiErrors)

	header := http.Header{}
	header.Set("Content-Type", "application/json;charset=utf-8")

	cases := map[string]struct {
		doFunc  func(*http.Request) (*http.Response, error)
		wantErr bool
	}{
		"success": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       io.NopCloser(bytes.NewReader(wikiJSON)),
				}, nil
			},
		},
		"http-client-error": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				return nil, errors.New("http client error")
			},
			wantErr: true,
		},
		"api-error-response": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: 404,
					Header:     header,
					Body:       io.NopCloser(bytes.NewReader(errJSON)),
				}, nil
			},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, tc.doFunc)

			res, err := c.Do(
				context.Background(),
				http.MethodGet,
				"test",
			)

			if tc.wantErr {
				require.Error(t, err)
				assert.Nil(t, res)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, res)

			var wiki model.Wiki
			require.NoError(t, json.NewDecoder(res.Body).Decode(&wiki))

			assert.Equal(t, wantWiki.ID, wiki.ID)
			assert.Equal(t, wantWiki.Name, wiki.Name)
			assert.Equal(t, wantWiki.CreatedUser.Name, wiki.CreatedUser.Name)
		})
	}
}

func TestClient_NewRequest(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		method    string
		spath     string
		header    http.Header
		body      io.Reader
		query     url.Values
		wantError bool
	}{
		"method-get": {
			method:    http.MethodGet,
			spath:     "get",
			header:    nil,
			body:      nil,
			query:     nil,
			wantError: false,
		},
		"method-post": {
			method:    http.MethodPost,
			spath:     "post",
			header:    nil,
			body:      nil,
			query:     nil,
			wantError: false,
		},
		"method-patch": {
			method:    http.MethodPatch,
			spath:     "patch",
			header:    nil,
			body:      nil,
			query:     nil,
			wantError: false,
		},
		"method-put": {
			method:    http.MethodPut,
			spath:     "put",
			header:    nil,
			body:      nil,
			query:     nil,
			wantError: false,
		},
		"method-delete": {
			method:    http.MethodDelete,
			spath:     "delete",
			header:    nil,
			body:      nil,
			query:     nil,
			wantError: false,
		},
		"method-empty": {
			method:    "",
			spath:     "nothing",
			header:    nil,
			body:      nil,
			query:     nil,
			wantError: false,
		},
		"method-error": {
			method:    "@error",
			spath:     "nothing",
			header:    nil,
			body:      nil,
			query:     nil,
			wantError: true,
		},
		"spath-empty": {
			method:    http.MethodGet,
			spath:     "",
			header:    nil,
			body:      nil,
			query:     nil,
			wantError: true,
		},
		"header": {
			method:    http.MethodGet,
			spath:     "test",
			header:    http.Header{},
			body:      nil,
			query:     nil,
			wantError: false,
		},
		"body": {
			method:    http.MethodGet,
			spath:     "test",
			header:    nil,
			body:      bytes.NewReader([]byte("test")),
			query:     nil,
			wantError: false,
		},
		"query": {
			method:    http.MethodGet,
			spath:     "test",
			header:    nil,
			body:      nil,
			query:     url.Values{},
			wantError: false,
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, nil)
			request, err := c.NewRequest(
				context.Background(),
				tc.method,
				tc.spath,
				client.WithHeader(tc.header),
				client.WithBody(tc.body),
				client.WithQuery(tc.query),
			)

			if tc.wantError {
				require.Error(t, err)
				assert.Nil(t, request)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, request)
			}
		})

	}

}

func TestClient_NewRequest_path(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		spath           string
		wantEscapedPath string
	}{
		"without-trailing-slash": {
			spath:           "projects/TEST",
			wantEscapedPath: "/api/v2/projects/TEST",
		},
		"trailing-slash-kept": {
			spath:           "projects/TEST/files/metadata/design/",
			wantEscapedPath: "/api/v2/projects/TEST/files/metadata/design/",
		},
		"trailing-slash-only-segment": {
			spath:           "projects/TEST/files/metadata/",
			wantEscapedPath: "/api/v2/projects/TEST/files/metadata/",
		},
		"non-ascii-and-space-escaped": {
			spath:           "projects/TEST/files/metadata/資料/a b/",
			wantEscapedPath: "/api/v2/projects/TEST/files/metadata/%E8%B3%87%E6%96%99/a%20b/",
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, nil)
			request, err := c.NewRequest(context.Background(), http.MethodGet, tc.spath)

			require.NoError(t, err)
			assert.Equal(t, tc.wantEscapedPath, request.URL.EscapedPath())
		})
	}
}

func TestClient_NewRequest_invalidPathSegment(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		spath      string
		wantErrMsg string
	}{
		"parent-directory": {
			spath:      "issues/../projects/PRJ",
			wantErrMsg: "invalid spath: must not be '.' or '..'",
		},
		"current-directory": {
			spath:      "issues/./PRJ-1",
			wantErrMsg: "invalid spath: must not be '.' or '..'",
		},
		"backslash": {
			spath:      `issues/..\projects`,
			wantErrMsg: `invalid spath: must not contain '/' or '\'`,
		},
		"control-character": {
			spath:      "issues/PRJ-1\r\n",
			wantErrMsg: "invalid spath: must not contain control characters",
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, nil)
			request, err := c.NewRequest(context.Background(), http.MethodDelete, tc.spath)

			assert.Nil(t, request)
			var ve *validation.Error
			if assert.ErrorAs(t, err, &ve) {
				assert.Equal(t, "spath", ve.Target())
				assert.Equal(t, tc.wantErrMsg, ve.Message())
			}
		})
	}
}

func TestClient_NewRequest_credential(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		newClient     func() (*client.Client, error)
		wantAPIKey    string
		wantAuthorize string
	}{
		"api-key": {
			newClient:  func() (*client.Client, error) { return client.NewClient("https://example.com", "apiKey") },
			wantAPIKey: "apiKey",
		},
		"access-token": {
			newClient:     func() (*client.Client, error) { return client.NewOAuthClient("https://example.com", "accessToken") },
			wantAuthorize: "Bearer accessToken",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := tc.newClient()
			require.NoError(t, err)

			req, err := c.NewRequest(context.Background(), http.MethodGet, "test")
			require.NoError(t, err)

			assert.Equal(t, tc.wantAPIKey, req.Header.Get("Backlog-API-Key"))
			assert.Equal(t, tc.wantAuthorize, req.Header.Get("Authorization"))
			assert.Empty(t, req.URL.Query().Get("apiKey"))
		})
	}
}

func TestClient_NewRequest_userAgent(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		header http.Header
	}{
		"without-header": {
			header: nil,
		},
		"with-header": {
			header: http.Header{"Content-Type": {"application/x-www-form-urlencoded"}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, nil)
			req, err := c.NewRequest(context.Background(), http.MethodGet, "test", client.WithHeader(tc.header))
			require.NoError(t, err)

			assert.Equal(t, client.UserAgent, req.Header.Get("User-Agent"))
		})
	}
}

func TestNewClient_userAgent(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		opts       []*client.ClientOption
		want       string
		wantErrMsg string
	}{
		"without-option": {
			want: client.UserAgent,
		},
		"product-token": {
			opts: []*client.ClientOption{client.WithUserAgent("myapp/1.2.0")},
			want: "myapp/1.2.0 " + client.UserAgent,
		},
		"product-token-and-comment": {
			opts: []*client.ClientOption{client.WithUserAgent("myapp/1.2.0 (+https://example.com)")},
			want: "myapp/1.2.0 (+https://example.com) " + client.UserAgent,
		},
		"last-option-wins": {
			opts: []*client.ClientOption{client.WithUserAgent("first/1.0"), client.WithUserAgent("second/2.0")},
			want: "second/2.0 " + client.UserAgent,
		},
		"empty": {
			opts:       []*client.ClientOption{client.WithUserAgent("")},
			wantErrMsg: `invalid user agent "": must not be empty`,
		},
		"whitespace-only": {
			opts:       []*client.ClientOption{client.WithUserAgent("  ")},
			wantErrMsg: `invalid user agent "  ": must not be empty`,
		},
		"crlf": {
			opts:       []*client.ClientOption{client.WithUserAgent("myapp/1.2.0\r\nX-Injected: 1")},
			wantErrMsg: `invalid user agent "myapp/1.2.0\r\nX-Injected: 1": must not contain control characters`,
		},
		"tab": {
			opts:       []*client.ClientOption{client.WithUserAgent("myapp/1.2.0\t")},
			wantErrMsg: `invalid user agent "myapp/1.2.0\t": must not contain control characters`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := client.NewClient("https://example.com", "apiKey", tc.opts...)

			if tc.wantErrMsg != "" {
				assert.Nil(t, c)
				var target *client.InternalClientError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantErrMsg, target.Error())
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, c.UserAgent)

			req, err := c.NewRequest(context.Background(), http.MethodGet, "test")
			require.NoError(t, err)
			assert.Equal(t, tc.want, req.Header.Get("User-Agent"))
		})
	}
}

func TestNewUserAgent(t *testing.T) {
	t.Parallel()

	const modulePath = "github.com/nattokin/go-backlog"

	cases := map[string]struct {
		info *debug.BuildInfo
		want string
	}{
		"no-build-info": {
			info: nil,
			want: "go-backlog (+https://github.com/nattokin/go-backlog)",
		},
		"dependency": {
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/app", Version: "v9.9.9"},
				Deps: []*debug.Module{
					{Path: "github.com/stretchr/testify", Version: "v1.12.1"},
					{Path: modulePath, Version: "v1.2.3"},
				},
			},
			want: "go-backlog/v1.2.3 (+https://github.com/nattokin/go-backlog)",
		},
		"not-a-dependency": {
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/app", Version: "v9.9.9"},
				Deps: []*debug.Module{
					{Path: "github.com/stretchr/testify", Version: "v1.12.1"},
				},
			},
			want: "go-backlog (+https://github.com/nattokin/go-backlog)",
		},
		"main-module": {
			info: &debug.BuildInfo{
				Main: debug.Module{Path: modulePath, Version: "v1.2.3"},
			},
			want: "go-backlog/v1.2.3 (+https://github.com/nattokin/go-backlog)",
		},
		"main-module-devel": {
			info: &debug.BuildInfo{
				Main: debug.Module{Path: modulePath, Version: "(devel)"},
			},
			want: "go-backlog (+https://github.com/nattokin/go-backlog)",
		},
		"main-module-without-version": {
			info: &debug.BuildInfo{
				Main: debug.Module{Path: modulePath},
			},
			want: "go-backlog (+https://github.com/nattokin/go-backlog)",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, client.NewUserAgent(tc.info))
		})
	}
}

func TestClient_method(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		call    func(c *client.Client) (*http.Response, error)
		check   func(t *testing.T, captured *mock.Capture)
		wantErr bool
	}{
		"GET": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Get(context.Background(), "/path1", nil)
			},
			check: func(t *testing.T, captured *mock.Capture) {
				assert.Equal(t, "GET", captured.Method)
				assert.Equal(t, "/api/v2/path1", captured.URL.Path)
				assert.Equal(t, "apiKey", captured.Header.Get("Backlog-API-Key"))
				assert.Empty(t, captured.Header.Get("Authorization"))
				assert.Empty(t, captured.URL.Query().Get("apiKey"))
				assert.Empty(t, captured.Body)
				assert.Empty(t, captured.Header.Get("Content-Type"))
			},
		},

		"DOWNLOAD": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Download(context.Background(), "/path-download", nil)
			},
			check: func(t *testing.T, captured *mock.Capture) {
				assert.Equal(t, "GET", captured.Method)
				assert.Equal(t, "/api/v2/path-download", captured.URL.Path)
				assert.Equal(t, "apiKey", captured.Header.Get("Backlog-API-Key"))
				assert.Empty(t, captured.Header.Get("Authorization"))
				assert.Empty(t, captured.Body)
			},
		},

		"POST": {
			call: func(c *client.Client) (*http.Response, error) {
				form := url.Values{}
				form.Add("k", "v")
				return c.Method.Post(context.Background(), "/path2", form)
			},
			check: func(t *testing.T, captured *mock.Capture) {
				assert.Equal(t, "POST", captured.Method)
				assert.Equal(t, "/api/v2/path2", captured.URL.Path)
				assert.Equal(t, "apiKey", captured.Header.Get("Backlog-API-Key"))
				assert.Empty(t, captured.Header.Get("Authorization"))
				assert.Empty(t, captured.URL.Query().Get("apiKey"))
				assert.Equal(t, "application/x-www-form-urlencoded", captured.Header.Get("Content-Type"))
				assert.Contains(t, string(captured.Body), "k=v")
			},
		},

		"PATCH": {
			call: func(c *client.Client) (*http.Response, error) {
				form := url.Values{}
				form.Add("id", "123")
				return c.Method.Patch(context.Background(), "/path3", form)
			},
			check: func(t *testing.T, captured *mock.Capture) {
				assert.Equal(t, "PATCH", captured.Method)
				assert.Equal(t, "/api/v2/path3", captured.URL.Path)
				assert.Equal(t, "apiKey", captured.Header.Get("Backlog-API-Key"))
				assert.Empty(t, captured.Header.Get("Authorization"))
				assert.Empty(t, captured.URL.Query().Get("apiKey"))
				assert.Contains(t, string(captured.Body), "id=123")
			},
		},

		"PUT": {
			call: func(c *client.Client) (*http.Response, error) {
				form := url.Values{}
				form.Add("content", "hello")
				return c.Method.Put(context.Background(), "/path4", form)
			},
			check: func(t *testing.T, captured *mock.Capture) {
				assert.Equal(t, "PUT", captured.Method)
				assert.Equal(t, "/api/v2/path4", captured.URL.Path)
				assert.Equal(t, "apiKey", captured.Header.Get("Backlog-API-Key"))
				assert.Empty(t, captured.Header.Get("Authorization"))
				assert.Empty(t, captured.URL.Query().Get("apiKey"))
				assert.Equal(t, "application/x-www-form-urlencoded", captured.Header.Get("Content-Type"))
				assert.Contains(t, string(captured.Body), "content=hello")
			},
		},

		"DELETE": {
			call: func(c *client.Client) (*http.Response, error) {
				form := url.Values{}
				form.Add("id", "321")
				return c.Method.Delete(context.Background(), "/path5", form)
			},
			check: func(t *testing.T, captured *mock.Capture) {
				assert.Equal(t, "DELETE", captured.Method)
				assert.Equal(t, "/api/v2/path5", captured.URL.Path)
				assert.Equal(t, "apiKey", captured.Header.Get("Backlog-API-Key"))
				assert.Empty(t, captured.Header.Get("Authorization"))
				assert.Empty(t, captured.URL.Query().Get("apiKey"))
				assert.Contains(t, string(captured.Body), "id=321")
			},
		},

		"UPLOAD": {
			call: func(c *client.Client) (*http.Response, error) {
				buf := bytes.NewBufferString("dummyfiledata")
				return c.Method.Upload(context.Background(), "/upload-path", "file.txt", buf)
			},
			check: func(t *testing.T, captured *mock.Capture) {
				assert.Equal(t, "POST", captured.Method)
				assert.Equal(t, "/api/v2/upload-path", captured.URL.Path)
				assert.Equal(t, "apiKey", captured.Header.Get("Backlog-API-Key"))
				assert.Empty(t, captured.Header.Get("Authorization"))
				assert.Empty(t, captured.URL.Query().Get("apiKey"))

				ct := captured.Header.Get("Content-Type")
				assert.Contains(t, ct, "multipart/form-data")
				assert.Contains(t, ct, "boundary=")

				boundary := strings.Split(ct, "boundary=")[1]
				reader := multipart.NewReader(bytes.NewReader(captured.Body), boundary)

				part, err := reader.NextPart()
				require.NoError(t, err)

				assert.Equal(t, "file", part.FormName())
				assert.Equal(t, "file.txt", part.FileName())

				data, err := io.ReadAll(part)
				require.NoError(t, err)
				assert.Equal(t, "dummyfiledata", string(data))

				next, err := reader.NextPart()
				assert.Nil(t, next)
				assert.Equal(t, io.EOF, err)
			},
		},

		// エラーケース
		"GET newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Get(context.Background(), "", url.Values{})
			},
			wantErr: true,
		},

		"POST newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Post(context.Background(), "", nil)
			},
			wantErr: true,
		},

		"PATCH empty params": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Patch(context.Background(), "spath", nil)
			},
		},

		"PATCH newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Patch(context.Background(), "", nil)
			},
			wantErr: true,
		},

		"PUT empty params": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Put(context.Background(), "spath", nil)
			},
		},

		"PUT newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Put(context.Background(), "", nil)
			},
			wantErr: true,
		},

		"DELETE empty params": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Delete(context.Background(), "spath", nil)
			},
		},

		"DELETE newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Delete(context.Background(), "", nil)
			},
			wantErr: true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, captured := mock.NewCaptureClient(t, "{}")

			resp, err := tc.call(c)

			if tc.wantErr {
				require.Error(t, err)
				assert.Nil(t, resp)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)

			if tc.check != nil {
				tc.check(t, captured)
			}
		})
	}
}

func TestClient_method_context(t *testing.T) {
	t.Parallel()

	cases := map[string]func(ctx context.Context, c *client.Client) (*http.Response, error){
		"GET": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Get(ctx, "path", nil)
		},
		"POST": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Post(ctx, "path", nil)
		},
		"PATCH": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Patch(ctx, "path", nil)
		},
		"PUT": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Put(ctx, "path", nil)
		},
		"DELETE": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Delete(ctx, "path", nil)
		},
		"UPLOAD": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Upload(ctx, "path", "file.txt", strings.NewReader("data"))
		},
		"DOWNLOAD": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Download(ctx, "path", nil)
		},
	}

	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			t.Run("value", func(t *testing.T) {
				t.Parallel()

				type ctxKey struct{}
				sentinel := &struct{}{}
				ctx := context.WithValue(context.Background(), ctxKey{}, sentinel)

				called := false
				doer := &mock.Doer{T: t,
					DoFunc: func(req *http.Request) (*http.Response, error) {
						called = true
						assert.Same(t, sentinel, req.Context().Value(ctxKey{}))
						return nil, errors.New("stop")
					},
				}
				c, err := client.NewClient("https://example.com", "apiKey", client.WithDoer(doer))
				require.NoError(t, err)

				call(ctx, c) //nolint:errcheck
				assert.True(t, called, "Doer was not called")
			})

			t.Run("canceled", func(t *testing.T) {
				t.Parallel()

				var serverCalled atomic.Bool
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					serverCalled.Store(true)
					w.WriteHeader(http.StatusOK)
				}))
				defer server.Close()

				ctx, cancel := context.WithCancel(context.Background())
				cancel()

				c, err := client.NewClient(server.URL, "apiKey")
				require.NoError(t, err)

				resp, err := call(ctx, c)
				assert.Nil(t, resp)
				require.ErrorIs(t, err, context.Canceled)
				assert.False(t, serverCalled.Load(), "request must not be sent")
			})
		})
	}
}

func TestClient_methodUpload_errors(t *testing.T) {
	t.Parallel()

	type testCase struct {
		spath    string
		fileName string
		fileData string
		setup    func(c *client.Client)
	}

	cases := map[string]testCase{
		"empty_fileName": {
			spath:    "spath",
			fileName: "",
			fileData: "testdata",
		},

		"empty_spath": {
			spath:    "",
			fileName: "filename",
			fileData: "dummy",
		},

		"createFormFile_error": {
			spath:    "spath",
			fileName: "filename",
			fileData: "dummy",
			setup: func(c *client.Client) {
				c.Wrapper = mock.Wrapper{CreateErr: errors.New("mock createFormFile error")}
			},
		},

		"close_error": {
			spath:    "spath",
			fileName: "filename",
			fileData: "dummy",
			setup: func(c *client.Client) {
				c.Wrapper = mock.Wrapper{CloseErr: errors.New("mock close error")}
			},
		},

		"copy_error": {
			spath:    "spath",
			fileName: "filename",
			fileData: "dummy",
			setup: func(c *client.Client) {
				c.Wrapper = mock.Wrapper{CopyErr: errors.New("mock copy error")}
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, nil)

			if tc.setup != nil {
				tc.setup(c)
			}

			f := io.NopCloser(bytes.NewBufferString(tc.fileData))

			resp, err := c.Method.Upload(context.Background(), tc.spath, tc.fileName, f)

			require.Error(t, err)
			assert.Nil(t, resp)
		})
	}
}

func TestCheckResponse(t *testing.T) {
	t.Parallel()

	const apiErrorBody = `{"errors":[{"message": "No project.", "code": 6, "moreInfo": ""}]}`
	const wantErrorStringFormat = "%d %s: No project. (code 6)"

	cases := map[string]struct {
		statusCode        int
		body              io.ReadCloser
		wantNilResponse   bool
		wantError         bool
		wantErrStatusCode int
		wantEmptyBodyTest bool // Indicates a test case with a nil response body
	}{
		"Status OK (200)": {
			statusCode:      http.StatusOK,
			body:            io.NopCloser(bytes.NewReader(nil)),
			wantNilResponse: false,
		},
		"Status Created (201)": {
			statusCode:      http.StatusCreated,
			body:            io.NopCloser(bytes.NewReader(nil)),
			wantNilResponse: false,
		},
		// Test 204 No Content handling: should return (nil, nil)
		"Status No Content (204) with nil body": {
			statusCode:      http.StatusNoContent,
			body:            io.NopCloser(bytes.NewReader(nil)),
			wantNilResponse: true,
		},
		// Test 204 No Content handling with body: should return (nil, nil)
		"Status No Content (204) with non-nil body": {
			statusCode:      http.StatusNoContent,
			body:            io.NopCloser(bytes.NewReader([]byte(`{"data":"ignored"}`))),
			wantNilResponse: true,
		},
		// Test 4xx/5xx error handling with valid body
		"Status Bad Request (400)": {
			statusCode:        http.StatusBadRequest,
			body:              io.NopCloser(bytes.NewReader([]byte(apiErrorBody))),
			wantNilResponse:   true,
			wantError:         true,
			wantErrStatusCode: http.StatusBadRequest,
		},
		// Test 4xx/5xx error handling with nil body (to check defer r.Body.Close() and JSON unmarshal resilience)
		"Status Not Found (404) with nil body": {
			statusCode:        http.StatusNotFound,
			body:              nil,
			wantNilResponse:   true,
			wantError:         true,
			wantErrStatusCode: http.StatusNotFound,
			wantEmptyBodyTest: true,
		},
		"Status Internal Server Error (500)": {
			statusCode:        http.StatusInternalServerError,
			body:              io.NopCloser(bytes.NewReader([]byte(apiErrorBody))),
			wantNilResponse:   true,
			wantError:         true,
			wantErrStatusCode: http.StatusInternalServerError,
		},
		"Status Bad Request (400) with invalid JSON": {
			statusCode:        http.StatusBadRequest,
			body:              io.NopCloser(bytes.NewReader([]byte(`{"errors":[{"invalid json...`))),
			wantNilResponse:   true,
			wantError:         true,
			wantErrStatusCode: http.StatusBadRequest,
			wantEmptyBodyTest: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := &http.Response{
				StatusCode: tc.statusCode,
				Body:       tc.body,
			}

			// Use the exported function from backlog package
			r, err := client.CheckResponse(resp)

			// 1. Validate response pointer
			if tc.wantNilResponse {
				assert.Nil(t, r, "Response should be nil")
			} else {
				assert.NotNil(t, r, "Response should NOT be nil")
			}

			// 2. Validate error
			if tc.wantError {
				require.Error(t, err)

				apiErr, ok := err.(*client.APIResponseError)
				if assert.True(t, ok, "Error should be *APIResponseError") {
					// Validate StatusCode
					assert.Equal(t, tc.wantErrStatusCode, apiErr.StatusCode, "StatusCode mismatch")

					// Validate error message only if a body was provided
					if !tc.wantEmptyBodyTest {
						wantMsg := fmt.Sprintf(wantErrorStringFormat, tc.wantErrStatusCode, http.StatusText(tc.wantErrStatusCode))
						assert.Equal(t, wantMsg, apiErr.Error(), "Error message mismatch")
					}
				}
			} else {
				assert.NoError(t, err)
			}
		})

	}
}

func TestCheckResponse_oauthError(t *testing.T) {
	t.Parallel()

	const expired = `Bearer error="invalid_token", error_description="The access token expired"`

	cases := map[string]struct {
		statusCode      int
		header          []string
		body            string
		wantOAuth       bool
		wantCode        string
		wantDescription string
		wantErrorsLen   int
	}{
		"documented-expired": {
			statusCode:      http.StatusUnauthorized,
			header:          []string{expired},
			wantOAuth:       true,
			wantCode:        "invalid_token",
			wantDescription: "The access token expired",
		},
		"documented-invalid": {
			statusCode:      http.StatusUnauthorized,
			header:          []string{`Bearer error="invalid_token", error_description="The access token is invalid"`},
			wantOAuth:       true,
			wantCode:        "invalid_token",
			wantDescription: "The access token is invalid",
		},
		"stray-leading-quote": {
			statusCode:      http.StatusUnauthorized,
			header:          []string{`"` + expired},
			wantOAuth:       true,
			wantCode:        "invalid_token",
			wantDescription: "The access token expired",
		},
		"case-and-whitespace": {
			statusCode:      http.StatusUnauthorized,
			header:          []string{`  bearer   ERROR = "invalid_token" ,  Error_Description="The access token expired"  `},
			wantOAuth:       true,
			wantCode:        "invalid_token",
			wantDescription: "The access token expired",
		},
		"token-value-and-realm": {
			statusCode: http.StatusUnauthorized,
			header:     []string{`Bearer realm="backlog", error=invalid_token`},
			wantOAuth:  true,
			wantCode:   "invalid_token",
		},
		"escaped-quote": {
			statusCode:      http.StatusUnauthorized,
			header:          []string{`Bearer error="invalid_token", error_description="say \"hi\""`},
			wantOAuth:       true,
			wantCode:        "invalid_token",
			wantDescription: `say "hi"`,
		},
		"param-without-value": {
			statusCode: http.StatusUnauthorized,
			header:     []string{`Bearer realm, error="invalid_token"`},
			wantOAuth:  true,
			wantCode:   "invalid_token",
		},
		"insufficient-scope-403": {
			statusCode: http.StatusForbidden,
			header:     []string{`Bearer error="insufficient_scope"`},
			wantOAuth:  true,
			wantCode:   "insufficient_scope",
		},
		"second-header-value": {
			statusCode:      http.StatusUnauthorized,
			header:          []string{`Basic realm="backlog"`, expired},
			wantOAuth:       true,
			wantCode:        "invalid_token",
			wantDescription: "The access token expired",
		},
		"with-json-body": {
			statusCode:      http.StatusUnauthorized,
			header:          []string{expired},
			body:            `{"errors":[{"message":"Authentication failure.","code":11,"moreInfo":""}]}`,
			wantOAuth:       true,
			wantCode:        "invalid_token",
			wantDescription: "The access token expired",
			wantErrorsLen:   1,
		},
		"bearer-without-error": {
			statusCode: http.StatusUnauthorized,
			header:     []string{`Bearer realm="backlog"`},
		},
		"non-bearer-scheme": {
			statusCode: http.StatusUnauthorized,
			header:     []string{`Basic realm="backlog"`},
		},
		"no-header-api-key-failure": {
			statusCode:    http.StatusUnauthorized,
			body:          `{"errors":[{"message":"Authentication failure.","code":11,"moreInfo":""}]}`,
			wantErrorsLen: 1,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			header := http.Header{}
			for _, v := range tc.header {
				header.Add("WWW-Authenticate", v)
			}
			resp := &http.Response{
				StatusCode: tc.statusCode,
				Header:     header,
				Body:       io.NopCloser(strings.NewReader(tc.body)),
			}

			r, err := client.CheckResponse(resp)
			assert.Nil(t, r)

			var apiErr *client.APIResponseError
			require.ErrorAs(t, err, &apiErr, "errors.As must find *APIResponseError")
			assert.Equal(t, tc.statusCode, apiErr.StatusCode)
			assert.Len(t, apiErr.Errors, tc.wantErrorsLen)

			var oauthErr *client.OAuthError
			if !tc.wantOAuth {
				assert.NotErrorAs(t, err, &oauthErr)
				return
			}

			require.ErrorAs(t, err, &oauthErr)
			assert.Equal(t, tc.wantCode, oauthErr.Code)
			assert.Equal(t, tc.wantDescription, oauthErr.Description)
			assert.Same(t, apiErr, oauthErr.Response)
		})
	}
}

func TestCheckResponse_rateLimitStatus(t *testing.T) {
	t.Parallel()

	documented := map[string]string{
		"X-RateLimit-Limit":     "150",
		"X-RateLimit-Remaining": "142",
		"X-RateLimit-Reset":     "1605484860",
	}

	with := func(key, value string) map[string]string {
		h := map[string]string{}
		for k, v := range documented {
			h[k] = v
		}
		if value == "" {
			delete(h, key)
		} else {
			h[key] = value
		}
		return h
	}

	cases := map[string]struct {
		statusCode int
		header     map[string]string
		wwwAuth    string
		want       *client.RateLimitStatus
	}{
		"documented": {
			statusCode: http.StatusTooManyRequests,
			header:     documented,
			want:       &client.RateLimitStatus{Limit: 150, Remaining: 142, Reset: 1605484860},
		},
		"remaining-zero": {
			statusCode: http.StatusTooManyRequests,
			header:     with("X-RateLimit-Remaining", "0"),
			want:       &client.RateLimitStatus{Limit: 150, Remaining: 0, Reset: 1605484860},
		},
		"surrounding-whitespace": {
			statusCode: http.StatusTooManyRequests,
			header:     with("X-RateLimit-Limit", " 150 "),
			want:       &client.RateLimitStatus{Limit: 150, Remaining: 142, Reset: 1605484860},
		},
		"with-oauth-error": {
			statusCode: http.StatusUnauthorized,
			header:     documented,
			wwwAuth:    `Bearer error="invalid_token"`,
			want:       &client.RateLimitStatus{Limit: 150, Remaining: 142, Reset: 1605484860},
		},
		"no-headers": {
			statusCode: http.StatusTooManyRequests,
			header:     map[string]string{},
		},
		"missing-limit": {
			statusCode: http.StatusTooManyRequests,
			header:     with("X-RateLimit-Limit", ""),
		},
		"missing-remaining": {
			statusCode: http.StatusTooManyRequests,
			header:     with("X-RateLimit-Remaining", ""),
		},
		"missing-reset": {
			statusCode: http.StatusTooManyRequests,
			header:     with("X-RateLimit-Reset", ""),
		},
		"non-numeric": {
			statusCode: http.StatusTooManyRequests,
			header:     with("X-RateLimit-Remaining", "many"),
		},
		"negative": {
			statusCode: http.StatusTooManyRequests,
			header:     with("X-RateLimit-Reset", "-1"),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			header := http.Header{}
			for k, v := range tc.header {
				header.Set(k, v)
			}
			if tc.wwwAuth != "" {
				header.Set("WWW-Authenticate", tc.wwwAuth)
			}
			resp := &http.Response{
				StatusCode: tc.statusCode,
				Header:     header,
				Body:       http.NoBody,
			}

			_, err := client.CheckResponse(resp)

			var apiErr *client.APIResponseError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tc.want, apiErr.RateLimitStatus)
		})
	}
}

func TestOAuthError_Error(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		err  *client.OAuthError
		want string
	}{
		"with-description": {
			err: &client.OAuthError{
				Code:        "invalid_token",
				Description: "The access token expired",
				Response:    &client.APIResponseError{StatusCode: 401},
			},
			want: "401 Unauthorized: oauth error invalid_token: The access token expired",
		},
		"without-description": {
			err: &client.OAuthError{
				Code:     "insufficient_scope",
				Response: &client.APIResponseError{StatusCode: 403},
			},
			want: "403 Forbidden: oauth error insufficient_scope",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.err.Error())
		})
	}
}

func TestDecodeResponse(t *testing.T) {
	t.Parallel()

	type target struct {
		Name string `json:"name"`
	}

	cases := map[string]struct {
		body     string
		wantErr  bool
		wantName string
	}{
		"success": {
			body:     `{"name":"test"}`,
			wantName: "test",
		},
		"invalid-json": {
			body:    `{"name":`,
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := &http.Response{
				Body: io.NopCloser(strings.NewReader(tc.body)),
			}

			var v target
			err := client.DecodeResponse(resp, &v)

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantName, v.Name)
		})
	}
}

func TestDecodeResponse_noContent(t *testing.T) {
	t.Parallel()

	type target struct {
		Name string `json:"name"`
	}

	cases := map[string]struct {
		resp *http.Response
	}{
		"nil-response": {
			resp: nil,
		},
		"nil-body": {
			resp: &http.Response{StatusCode: http.StatusOK, Body: nil},
		},
		"from-CheckResponse-204": {
			resp: func() *http.Response {
				r, err := client.CheckResponse(&http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody})
				if err != nil {
					panic(err)
				}
				return r
			}(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			v := target{Name: "untouched"}
			require.NotPanics(t, func() {
				err := client.DecodeResponse(tc.resp, &v)
				assert.NoError(t, err)
			})
			assert.Equal(t, "untouched", v.Name)
		})
	}
}

// trackingBody is a response body that records whether it was read to EOF
// and closed.
type trackingBody struct {
	r      io.Reader
	eof    bool
	closed bool
}

func (b *trackingBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	if err == io.EOF {
		b.eof = true
	}
	return n, err
}

func (b *trackingBody) Close() error {
	b.closed = true
	return nil
}

func TestCheckResponse_drainsBody(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		statusCode int
		body       string
		wantEOF    bool
	}{
		"no-content-with-body": {
			statusCode: http.StatusNoContent,
			body:       `{"data":"ignored"}`,
			wantEOF:    true,
		},
		"json-error-with-trailing-data": {
			statusCode: http.StatusBadRequest,
			body:       `{"errors":[{"message":"No project.","code":6}]}` + "\n" + strings.Repeat(" ", 8<<10),
			wantEOF:    true,
		},
		"non-json-error": {
			statusCode: http.StatusBadGateway,
			body:       "<html>" + strings.Repeat("x", 8<<10) + "</html>",
			wantEOF:    true,
		},
		"oversized-error": {
			statusCode: http.StatusBadGateway,
			body:       "<html>" + strings.Repeat("x", 1<<20) + "</html>",
			wantEOF:    false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			body := &trackingBody{r: strings.NewReader(tc.body)}

			r, _ := client.CheckResponse(&http.Response{StatusCode: tc.statusCode, Body: body})

			assert.Nil(t, r)
			assert.Equal(t, tc.wantEOF, body.eof, "body read to EOF")
			assert.True(t, body.closed, "body closed")
		})
	}
}

func TestDecodeResponse_drainsBody(t *testing.T) {
	t.Parallel()

	type target struct {
		Name string `json:"name"`
	}

	cases := map[string]struct {
		body    string
		wantErr bool
		wantEOF bool
	}{
		"trailing-data": {
			body:    `{"name":"test"}` + "\n" + strings.Repeat(" ", 8<<10),
			wantEOF: true,
		},
		"invalid-json": {
			body:    `{"name":` + strings.Repeat("x", 8<<10),
			wantErr: true,
			wantEOF: true,
		},
		"oversized": {
			body:    `{"name":"test"}` + strings.Repeat(" ", 1<<20),
			wantEOF: false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			body := &trackingBody{r: strings.NewReader(tc.body)}

			var v target
			err := client.DecodeResponse(&http.Response{StatusCode: http.StatusOK, Body: body}, &v)

			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.wantEOF, body.eof, "body read to EOF")
			assert.True(t, body.closed, "body closed")
		})
	}
}

func TestDownloadResponse(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		header http.Header

		wantFilename    string
		wantContentType string
	}{
		"filename-and-content-type": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="file.png"`},
				"Content-Type":        []string{"image/png"},
			},
			wantFilename:    "file.png",
			wantContentType: "image/png",
		},
		"content-type-with-charset": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="doc.txt"`},
				"Content-Type":        []string{"text/plain; charset=utf-8"},
			},
			wantFilename:    "doc.txt",
			wantContentType: "text/plain",
		},
		"missing-headers": {
			header: http.Header{},
		},
		"malformed-content-disposition": {
			header: http.Header{
				"Content-Disposition": []string{`not a valid header;;;`},
				"Content-Type":        []string{"image/png"},
			},
			wantContentType: "image/png",
		},
		"rfc5987-filename": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename*=UTF-8''%E8%B3%87%E6%96%99.pdf`},
			},
			wantFilename: "資料.pdf",
		},
		"path-traversal": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="../../.bashrc"`},
			},
			wantFilename: ".bashrc",
		},
		"path-traversal-rfc5987": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename*=UTF-8''..%2F..%2Fetc%2Fx`},
			},
			wantFilename: "x",
		},
		"backslash-path": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="..\\..\\x.txt"`},
			},
			wantFilename: "x.txt",
		},
		"absolute-path": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="/etc/passwd"`},
			},
			wantFilename: "passwd",
		},
		"trailing-slash": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="dir/"`},
			},
			wantFilename: "dir",
		},
		"dot": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="."`},
			},
		},
		"dot-dot": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename=".."`},
			},
		},
		"dot-dot-backslash": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="..\\"`},
			},
		},
		"slash-only": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="/"`},
			},
		},
		"empty-filename": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename=""`},
			},
		},
		"malformed-content-type": {
			header: http.Header{
				"Content-Disposition": []string{`attachment; filename="file.png"`},
				"Content-Type":        []string{`not a valid header;;;`},
			},
			wantFilename: "file.png",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := &http.Response{
				Header: tc.header,
				Body:   io.NopCloser(bytes.NewReader([]byte("data"))),
			}

			got, err := client.DownloadResponse(resp)

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
			require.NotNil(t, got.Body)

			data, err := io.ReadAll(got.Body)
			require.NoError(t, err)
			assert.Equal(t, "data", string(data))
		})
	}
}

func TestDownloadResponse_noContent(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		resp *http.Response
	}{
		"nil-response": {
			resp: nil,
		},
		"from-CheckResponse-204": {
			resp: func() *http.Response {
				r, err := client.CheckResponse(&http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody})
				if err != nil {
					panic(err)
				}
				return r
			}(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			require.NotPanics(t, func() {
				got, err := client.DownloadResponse(tc.resp)

				assert.Nil(t, got)
				require.ErrorIs(t, err, client.ErrNoContent)
				assert.EqualError(t, err, "no content to download")
			})
		})
	}
}

func TestError_Error(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		err  *client.Error
		want string
	}{
		"with-more-info": {
			err:  &client.Error{Message: "No project.", Code: 6, MoreInfo: "more info"},
			want: "No project. (code 6, more info: more info)",
		},
		"without-more-info": {
			err:  &client.Error{Message: "No project.", Code: 6},
			want: "No project. (code 6)",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.err.Error())
		})
	}
}

func TestAPIResponseError_Error(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		err  *client.APIResponseError
		want string
	}{
		"multiple-errors": {
			err: &client.APIResponseError{
				StatusCode: 404,
				Errors: []*client.Error{
					{
						Message:  "1st error",
						Code:     5,
						MoreInfo: "more info 1",
					},
					{
						Message:  "2nd error",
						Code:     9,
						MoreInfo: "more info 2",
					},
				},
			},
			want: "404 Not Found: 1st error (code 5, more info: more info 1); 2nd error (code 9, more info: more info 2)",
		},
		"rate-limited": {
			err: &client.APIResponseError{
				StatusCode: 429,
				Errors:     []*client.Error{{Message: "Too Many", Code: 0}},
			},
			want: "429 Too Many Requests: Too Many (code 0)",
		},
		"no-errors": {
			err:  &client.APIResponseError{StatusCode: 502},
			want: "502 Bad Gateway",
		},
		"unknown-status": {
			err:  &client.APIResponseError{StatusCode: 599},
			want: "599",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, tc.err.Error())
		})
	}
}

func TestAPIResponseError_errorsAs(t *testing.T) {
	resp := &http.Response{
		StatusCode: 404,
		Body:       nil,
	}
	_, err := client.CheckResponse(resp)
	require.Error(t, err)

	wrapped := fmt.Errorf("wrap: %w", err)

	var target *client.APIResponseError
	require.ErrorAs(t, wrapped, &target)
	assert.Equal(t, 404, target.StatusCode)
}

func TestInternalClientError_errorsAs(t *testing.T) {
	err := client.NewInternalClientError("missing API key")
	wrapped := fmt.Errorf("wrap: %w", err)

	var target *client.InternalClientError
	require.ErrorAs(t, wrapped, &target)
	assert.Equal(t, "missing API key", target.Error())
}
