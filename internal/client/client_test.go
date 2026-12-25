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
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestNew_validation(t *testing.T) {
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
		"baseURL-with-query": {
			baseURL:   "https://example.com/?x=1",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "invalid baseURL: must not have a query or a fragment",
		},
		"baseURL-with-empty-query": {
			baseURL:   "https://example.com?",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "invalid baseURL: must not have a query or a fragment",
		},
		"baseURL-with-fragment": {
			baseURL:   "https://example.com/#frag",
			apiKey:    "apiKey",
			wantError: true,
			errMsg:    "invalid baseURL: must not have a query or a fragment",
		},
		"valid-path": {
			baseURL:   "https://example.com/backlog/",
			apiKey:    "apiKey",
			wantError: false,
		},
		"valid-path-with-escaped-characters": {
			baseURL:   "https://example.com/a%3Fb%23c/",
			apiKey:    "apiKey",
			wantError: false,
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
			c, err := client.New(tc.baseURL, tc.apiKey)

			if tc.wantError {
				var target *client.ConfigError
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
			assert.Equal(t, client.Credential{Type: client.CredentialAPIKey, APIKey: tc.apiKey}, c.Credential)
		})
	}
}

// staticToken returns an access token function that always returns token.
func staticToken(token string) func(context.Context) (string, error) {
	return func(context.Context) (string, error) { return token, nil }
}

func TestNewOAuth_validation(t *testing.T) {
	cases := map[string]struct {
		baseURL     string
		accessToken func(context.Context) (string, error)
		wantError   bool
		errMsg      string
	}{
		"missing-accessToken": {
			baseURL:     "https://example.com",
			accessToken: nil,
			wantError:   true,
			errMsg:      "missing access token function",
		},
		"missing-baseURL": {
			baseURL:     "",
			accessToken: staticToken("accessToken"),
			wantError:   true,
			errMsg:      "missing baseURL",
		},
		"invalid-baseURL": {
			baseURL:     "://invalid-url",
			accessToken: staticToken("accessToken"),
			wantError:   true,
			errMsg:      "invalid baseURL",
		},
		"baseURL-without-scheme": {
			baseURL:     "example.backlog.com",
			accessToken: staticToken("accessToken"),
			wantError:   true,
			errMsg:      "invalid baseURL",
		},
		"relative-baseURL": {
			baseURL:     "/relative",
			accessToken: staticToken("accessToken"),
			wantError:   true,
			errMsg:      "scheme must be http or https",
		},
		"unsupported-scheme": {
			baseURL:     "ftp://example.com",
			accessToken: staticToken("accessToken"),
			wantError:   true,
			errMsg:      "scheme must be http or https",
		},
		"missing-host": {
			baseURL:     "https://",
			accessToken: staticToken("accessToken"),
			wantError:   true,
			errMsg:      "missing host",
		},
		"missing-hostname": {
			baseURL:     "https://:443",
			accessToken: staticToken("accessToken"),
			wantError:   true,
			errMsg:      "missing host",
		},
		"valid-input": {
			baseURL:     "https://example.com",
			accessToken: staticToken("accessToken"),
			wantError:   false,
		},
		"valid-http": {
			baseURL:     "http://127.0.0.1:8080",
			accessToken: staticToken("accessToken"),
			wantError:   false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := client.NewOAuth(tc.baseURL, tc.accessToken)

			if tc.wantError {
				var target *client.ConfigError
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
			assert.Equal(t, client.CredentialAccessToken, c.Credential.Type)
		})
	}
}

func TestNew_initialization(t *testing.T) {
	t.Parallel()

	baseURL := "https://example.com"
	apiKey := "apiKey"

	t.Run("with-Doer", func(t *testing.T) {
		t.Parallel()

		mockDoer := mock.NewDoer(t, func(_ *http.Request) (*http.Response, error) { return nil, errors.New("mockDoer error") })
		c, err := client.New(baseURL, apiKey, client.WithDoer(mockDoer))
		require.NoError(t, err)

		{
			req, _ := c.NewRequest(t.Context(), http.MethodGet, "test")
			res, err := c.Doer.Do(req)
			require.Error(t, err)
			assert.Nil(t, res)
			assert.Equal(t, "mockDoer error", err.Error())
		}

	})

	t.Run("without-Doer", func(t *testing.T) {
		t.Parallel()

		c, err := client.New(baseURL, apiKey)
		require.NoError(t, err)
		assert.NotNil(t, c)

		assert.Equal(t, baseURL, c.BaseURL.String())
		assert.Equal(t, client.Credential{Type: client.CredentialAPIKey, APIKey: apiKey}, c.Credential)
		assert.Same(t, client.DefaultDoer, c.Doer)
		assert.IsType(t, &client.DefaultWrapper{}, c.Wrapper)
		assert.IsType(t, &client.Method{}, c.Method)
	})
}

// newDefaultDoerWithOwnTransport returns a copy of DefaultDoer that uses its
// own Transport. DefaultDoer uses http.DefaultTransport, and
// httptest.Server.Close closes the idle connections of http.DefaultTransport,
// which can break a request of another parallel test that is reusing one of
// them ("http: CloseIdleConnections called"). The copy keeps the redirect
// policy and the timeout of DefaultDoer.
func newDefaultDoerWithOwnTransport(t *testing.T) *http.Client {
	t.Helper()

	d, ok := client.DefaultDoer.(*http.Client)
	require.True(t, ok, "DefaultDoer must be an *http.Client")

	c := *d
	c.Transport = newTransport(t)
	return &c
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
				return c.Get(t.Context(), "test", nil, option.CallConfig{})
			},
		},
		"post": {
			method: http.MethodPost,
			send: func(c *client.Client) (*http.Response, error) {
				return c.Post(t.Context(), "test", url.Values{"name": {"test"}}, option.CallConfig{})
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

			c, err := client.New(origin.URL, "apiKey", client.WithDoer(newDefaultDoerWithOwnTransport(t)))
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

// newTransport returns a copy of http.DefaultTransport, for the reasons given
// for newDefaultDoerWithOwnTransport.
func newTransport(t *testing.T) *http.Transport {
	t.Helper()

	tr, ok := http.DefaultTransport.(*http.Transport)
	require.True(t, ok, "http.DefaultTransport must be an *http.Transport")
	own := tr.Clone()
	t.Cleanup(own.CloseIdleConnections)
	return own
}

func TestWithDoer_httpClient(t *testing.T) {
	t.Parallel()

	t.Run("without CheckRedirect uses a copy", func(t *testing.T) {
		t.Parallel()

		given := &http.Client{Transport: newTransport(t), Timeout: 30 * time.Second}
		c, err := client.New("https://example.com", "apiKey", client.WithDoer(given))
		require.NoError(t, err)

		used, ok := c.Doer.(*http.Client)
		require.True(t, ok)
		assert.NotSame(t, given, used)
		assert.Same(t, given.Transport, used.Transport)
		assert.Equal(t, given.Timeout, used.Timeout)
		assert.NotNil(t, used.CheckRedirect)
		assert.Nil(t, given.CheckRedirect, "the given client must not be modified")
	})

	t.Run("with CheckRedirect is used as is", func(t *testing.T) {
		t.Parallel()

		given := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return nil }}
		c, err := client.New("https://example.com", "apiKey", client.WithDoer(given))
		require.NoError(t, err)
		assert.Same(t, given, c.Doer)
	})

	t.Run("nil uses DefaultDoer", func(t *testing.T) {
		t.Parallel()

		var given *http.Client
		c, err := client.New("https://example.com", "apiKey", client.WithDoer(given))
		require.NoError(t, err)
		assert.Same(t, client.DefaultDoer, c.Doer)
	})
}

func TestWithDoer_httpClientRedirect(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		send       func(c *client.Client) (*http.Response, error)
		wantFollow bool
	}{
		"get": {
			send: func(c *client.Client) (*http.Response, error) {
				return c.Get(t.Context(), "test", nil, option.CallConfig{})
			},
		},
		"post": {
			send: func(c *client.Client) (*http.Response, error) {
				return c.Post(t.Context(), "test", url.Values{"name": {"test"}}, option.CallConfig{})
			},
		},
		"download": {
			send: func(c *client.Client) (*http.Response, error) {
				return c.Download(t.Context(), "test", nil, option.CallConfig{})
			},
			wantFollow: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			targetHeaders := make(chan http.Header, 1)
			target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				targetHeaders <- r.Header
				_, _ = w.Write([]byte("body"))
			}))
			defer target.Close()

			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "secret", r.Header.Get("Backlog-API-Key"))
				http.Redirect(w, r, target.URL+r.URL.Path, http.StatusSeeOther)
			}))
			defer origin.Close()

			given := &http.Client{Transport: newTransport(t), Timeout: 30 * time.Second}
			c, err := client.New(origin.URL, "secret", client.WithDoer(given))
			require.NoError(t, err)

			resp, err := tc.send(c)
			if !tc.wantFollow {
				assert.Nil(t, resp)
				var apiErr *client.APIResponseError
				require.ErrorAs(t, err, &apiErr)
				assert.Equal(t, http.StatusSeeOther, apiErr.StatusCode)
				assert.Empty(t, targetHeaders, "redirect must not be followed")
				return
			}

			require.NoError(t, err)
			defer resp.Body.Close()
			got, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			assert.Equal(t, "body", string(got))
			assert.NotContains(t, <-targetHeaders, "Backlog-Api-Key", "the API key must not be sent to another host")
		})
	}
}

func TestClient_Download_redirect(t *testing.T) {
	t.Parallel()

	const start = "https://example.backlog.com/api/v2/users/1/icon"

	errDoer := errors.New("http client error")

	type hop struct {
		status   int
		location string
		err      error
	}

	repeat := func(h hop, n int) []hop {
		hops := make([]hop, n)
		for i := range hops {
			hops[i] = h
		}
		return hops
	}

	cases := map[string]struct {
		hops []hop
		// wantURLs are the URLs requested, and wantCredential says for each
		// whether the credential is sent.
		wantURLs       []string
		wantCredential []bool
		wantStatus     int // of the *client.APIResponseError, or 0 for success
		wantErr        error
	}{
		"no-redirect": {
			hops:           []hop{{status: http.StatusOK}},
			wantURLs:       []string{start},
			wantCredential: []bool{true},
		},
		"other-host": {
			hops: []hop{
				{status: http.StatusSeeOther, location: "https://apps.example.com/icon"},
				{status: http.StatusFound, location: "https://cdn.example.com/icon.png"},
				{status: http.StatusOK},
			},
			wantURLs:       []string{start, "https://apps.example.com/icon", "https://cdn.example.com/icon.png"},
			wantCredential: []bool{true, false, false},
		},
		"same-host": {
			hops: []hop{
				{status: http.StatusMovedPermanently, location: "/icons/1"},
				{status: http.StatusTemporaryRedirect, location: "https://example.backlog.com/icons/2"},
				{status: http.StatusOK},
			},
			wantURLs:       []string{start, "https://example.backlog.com/icons/1", "https://example.backlog.com/icons/2"},
			wantCredential: []bool{true, true, true},
		},
		"other-host-and-back": {
			hops: []hop{
				{status: http.StatusPermanentRedirect, location: "https://apps.example.com/icon"},
				{status: http.StatusFound, location: "https://example.backlog.com/icons/1"},
				{status: http.StatusOK},
			},
			wantURLs:       []string{start, "https://apps.example.com/icon", "https://example.backlog.com/icons/1"},
			wantCredential: []bool{true, false, false},
		},
		"other-port": {
			hops: []hop{
				{status: http.StatusFound, location: "https://example.backlog.com:8443/icon"},
				{status: http.StatusOK},
			},
			wantURLs:       []string{start, "https://example.backlog.com:8443/icon"},
			wantCredential: []bool{true, false},
		},
		"limit": {
			hops:           append(repeat(hop{status: http.StatusFound, location: start}, 10), hop{status: http.StatusOK}),
			wantURLs:       slices.Repeat([]string{start}, 11),
			wantCredential: slices.Repeat([]bool{true}, 11),
		},

		"error-too-many-redirects": {
			hops:           repeat(hop{status: http.StatusFound, location: start}, 11),
			wantURLs:       slices.Repeat([]string{start}, 11),
			wantCredential: slices.Repeat([]bool{true}, 11),
			wantStatus:     http.StatusFound,
		},
		"error-not-a-redirect-status": {
			hops:           []hop{{status: http.StatusNotModified, location: start}},
			wantURLs:       []string{start},
			wantCredential: []bool{true},
			wantStatus:     http.StatusNotModified,
		},
		"error-no-location": {
			hops:           []hop{{status: http.StatusSeeOther}},
			wantURLs:       []string{start},
			wantCredential: []bool{true},
			wantStatus:     http.StatusSeeOther,
		},
		"error-invalid-location": {
			hops:           []hop{{status: http.StatusSeeOther, location: "https://example.com/%zz"}},
			wantURLs:       []string{start},
			wantCredential: []bool{true},
			wantStatus:     http.StatusSeeOther,
		},
		"error-no-host": {
			hops:           []hop{{status: http.StatusSeeOther, location: "https:///icon"}},
			wantURLs:       []string{start},
			wantCredential: []bool{true},
			wantStatus:     http.StatusSeeOther,
		},
		"error-https-to-http": {
			hops:           []hop{{status: http.StatusSeeOther, location: "http://example.backlog.com/icon"}},
			wantURLs:       []string{start},
			wantCredential: []bool{true},
			wantStatus:     http.StatusSeeOther,
		},
		"error-not-found-after-redirect": {
			hops: []hop{
				{status: http.StatusSeeOther, location: "https://apps.example.com/icon"},
				{status: http.StatusNotFound},
			},
			wantURLs:       []string{start, "https://apps.example.com/icon"},
			wantCredential: []bool{true, false},
			wantStatus:     http.StatusNotFound,
		},
		"error-client": {
			hops:           []hop{{err: errDoer}},
			wantURLs:       []string{start},
			wantCredential: []bool{true},
			wantErr:        errDoer,
		},
		"error-client-after-redirect": {
			hops: []hop{
				{status: http.StatusSeeOther, location: "https://apps.example.com/icon"},
				{err: errDoer},
			},
			wantURLs:       []string{start, "https://apps.example.com/icon"},
			wantCredential: []bool{true, false},
			wantErr:        errDoer,
		},
	}

	credentials := map[string]struct {
		newClient func(baseURL, credential string, opts ...*client.Option) (*client.Client, error)
		header    string
		want      string
	}{
		"api-key": {newClient: client.New, header: "Backlog-API-Key", want: "secret"},
		"access-token": {
			newClient: func(baseURL, credential string, opts ...*client.Option) (*client.Client, error) {
				return client.NewOAuth(baseURL, staticToken(credential), opts...)
			},
			header: "Authorization",
			want:   "Bearer secret",
		},
	}

	for name, tc := range cases {
		for credName, cred := range credentials {
			t.Run(name+"/"+credName, func(t *testing.T) {
				t.Parallel()

				var urls []string
				var bodies []*trackingBody
				doer := mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
					i := len(urls)
					require.Less(t, i, len(tc.hops), "unexpected request to %s", req.URL)
					urls = append(urls, req.URL.String())

					assert.Equal(t, http.MethodGet, req.Method)
					assert.Equal(t, req.URL.Host, req.Host)
					assert.NotEmpty(t, req.Header.Get("User-Agent"))
					want := ""
					if tc.wantCredential[i] {
						want = cred.want
					}
					assert.Equal(t, want, req.Header.Get(cred.header), "credential sent to %s", req.URL)

					h := tc.hops[i]
					if h.err != nil {
						return nil, h.err
					}
					header := http.Header{}
					if h.location != "" {
						header.Set("Location", h.location)
					}
					header.Set("X-Hop", strconv.Itoa(i))
					body := &trackingBody{r: strings.NewReader("body")}
					bodies = append(bodies, body)
					return &http.Response{StatusCode: h.status, Header: header, Body: body}, nil
				})

				c, err := cred.newClient("https://example.backlog.com", "secret", client.WithDoer(doer))
				require.NoError(t, err)

				var captured []string
				cfg := option.CallConfig{
					ResponseFunc: func(r *http.Response) {
						captured = append(captured, "response "+r.Header.Get("X-Hop"))
					},
					RedirectFunc: func(r *http.Response) {
						captured = append(captured, "redirect "+r.Header.Get("X-Hop"))
					},
				}
				resp, err := c.Download(t.Context(), "users/1/icon", nil, cfg)

				assert.Equal(t, tc.wantURLs, urls)
				var wantCaptured []string
				for i := range bodies {
					if i == 0 {
						wantCaptured = append(wantCaptured, "response 0")
						continue
					}
					wantCaptured = append(wantCaptured, "redirect "+strconv.Itoa(i))
				}
				assert.Equal(t, wantCaptured, captured)
				if tc.wantErr != nil {
					assert.Nil(t, resp)
					require.ErrorIs(t, err, tc.wantErr)
					return
				}
				for _, b := range bodies[:len(bodies)-1] {
					assert.True(t, b.closed, "the body of a redirect must be closed")
				}
				if tc.wantStatus != 0 {
					assert.Nil(t, resp)
					var apiErr *client.APIResponseError
					require.ErrorAs(t, err, &apiErr)
					assert.Equal(t, tc.wantStatus, apiErr.StatusCode)
					return
				}
				require.NoError(t, err)
				defer resp.Body.Close()
				got, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				assert.Equal(t, "body", string(got))
			})
		}
	}
}

func TestClient_Download_redirectWithoutBody(t *testing.T) {
	t.Parallel()

	calls := 0
	doer := mock.NewDoer(t, func(*http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return &http.Response{
				StatusCode: http.StatusSeeOther,
				Header:     http.Header{"Location": {"https://apps.example.com/icon"}},
			}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})
	c, err := client.New("https://example.backlog.com", "apiKey", client.WithDoer(doer))
	require.NoError(t, err)

	resp, err := c.Download(t.Context(), "users/1/icon", nil, option.CallConfig{})
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, 2, calls)
}

func TestClient_Do(t *testing.T) {
	t.Parallel()

	const body = `{"id":1,"name":"Home"}`
	const apiErrorBody = `{"errors":[{"message":"No project.","code":6}]}`

	errDoer := errors.New("http client error")

	header := http.Header{}
	header.Set("Content-Type", "application/json;charset=utf-8")

	cases := map[string]struct {
		doFunc         func(*http.Request) (*http.Response, error)
		wantStatusCode int
		wantBody       string
		wantErr        error
		wantAPIErr     *client.APIResponseError
	}{
		"success": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			},
			wantStatusCode: http.StatusOK,
			wantBody:       body,
		},
		"http-client-error": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				return nil, errDoer
			},
			wantErr: errDoer,
		},
		"api-error-response": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(apiErrorBody)),
				}, nil
			},
			wantAPIErr: &client.APIResponseError{
				StatusCode: http.StatusNotFound,
				Errors: []*client.Error{
					{Message: "No project.", Code: 6},
				},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, tc.doFunc)

			res, err := c.Do(
				t.Context(),
				http.MethodGet,
				"test",
				option.CallConfig{},
			)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				assert.Nil(t, res)
				return
			}

			if tc.wantAPIErr != nil {
				var apiErr *client.APIResponseError
				require.ErrorAs(t, err, &apiErr)
				assert.Equal(t, tc.wantAPIErr.StatusCode, apiErr.StatusCode)
				assert.Equal(t, tc.wantAPIErr.Errors, apiErr.Errors)
				assert.Nil(t, res)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, res)
			assert.Equal(t, tc.wantStatusCode, res.StatusCode)

			got, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			assert.Equal(t, tc.wantBody, string(got))
		})
	}
}

func TestClient_Do_responseFunc(t *testing.T) {
	t.Parallel()

	errDoer := errors.New("http client error")

	respond := func(status int) func(*http.Request) (*http.Response, error) {
		return func(*http.Request) (*http.Response, error) {
			header := http.Header{}
			header.Set("X-RateLimit-Remaining", "42")
			return &http.Response{
				StatusCode: status,
				Header:     header,
				Body:       io.NopCloser(strings.NewReader(`{"errors":[{"message":"Too many requests.","code":0}]}`)),
			}, nil
		}
	}

	cases := map[string]struct {
		doFunc     func(*http.Request) (*http.Response, error)
		wantCalled bool
		wantStatus int
		wantErr    bool
	}{
		"success": {
			doFunc:     respond(http.StatusOK),
			wantCalled: true,
			wantStatus: http.StatusOK,
		},
		// ResponseFunc is called before CheckResponse turns the response
		// into an error, so the headers of an error response can be read.
		"error-status": {
			doFunc:     respond(http.StatusTooManyRequests),
			wantCalled: true,
			wantStatus: http.StatusTooManyRequests,
			wantErr:    true,
		},
		"no-response": {
			doFunc: func(*http.Request) (*http.Response, error) {
				return nil, errDoer
			},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, tc.doFunc)

			var called bool
			var gotStatus int
			var gotHeader string
			cfg := option.CallConfig{
				ResponseFunc: func(r *http.Response) {
					called = true
					gotStatus = r.StatusCode
					gotHeader = r.Header.Get("X-RateLimit-Remaining")
				},
			}

			_, err := c.Do(t.Context(), http.MethodGet, "test", cfg)

			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.wantCalled, called)
			if tc.wantCalled {
				assert.Equal(t, tc.wantStatus, gotStatus)
				assert.Equal(t, "42", gotHeader)
			}
		})
	}
}

func TestClient_Do_jsonFunc(t *testing.T) {
	t.Parallel()

	type target struct {
		Name string `json:"name"`
	}

	respond := func(status int, body string) func(*http.Request) (*http.Response, error) {
		return func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: status,
				Header:     http.Header{},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}
	}

	// decode decodes the response as the methods of the root package do.
	decode := func(resp *http.Response) error {
		var v target
		return client.DecodeResponse(resp, &v)
	}

	cases := map[string]struct {
		doFunc  func(*http.Request) (*http.Response, error)
		read    func(resp *http.Response) error // how the method reads the response
		want    json.RawMessage
		wantErr bool
	}{
		"decoded": {
			doFunc: respond(http.StatusOK, " {\"name\":\"test\"}\n"),
			read:   decode,
			want:   json.RawMessage(`{"name":"test"}`),
		},
		// The JSON is stored even when it does not decode into the target,
		// so that it can still be read.
		"decoded-into-wrong-type": {
			doFunc:  respond(http.StatusOK, `[{"name":"test"}]`),
			read:    decode,
			want:    json.RawMessage(`[{"name":"test"}]`),
			wantErr: true,
		},
		"invalid-json": {
			doFunc:  respond(http.StatusOK, `{"name":`),
			read:    decode,
			want:    nil,
			wantErr: true,
		},
		// The errors of an error response are in the returned error, so its
		// body is not stored.
		"error-status": {
			doFunc:  respond(http.StatusNotFound, `{"errors":[{"message":"No issue.","code":6}]}`),
			read:    decode,
			want:    nil,
			wantErr: true,
		},
		"no-content": {
			doFunc: respond(http.StatusNoContent, ``),
			read:   decode,
			want:   nil,
		},
		// A body that is not decoded as JSON, such as a download, is passed
		// as is and not stored.
		"not-decoded": {
			doFunc: respond(http.StatusOK, `{"name":"test"}`),
			read: func(resp *http.Response) error {
				defer func() { _ = resp.Body.Close() }()
				b, err := io.ReadAll(resp.Body)
				if err == nil && string(b) != `{"name":"test"}` {
					err = fmt.Errorf("body = %q", b)
				}
				return err
			},
			want: nil,
		},
		"no-response": {
			doFunc: func(*http.Request) (*http.Response, error) {
				return nil, errors.New("http client error")
			},
			want:    nil,
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, tc.doFunc)

			// got starts with a value, to check that each request replaces it.
			got := json.RawMessage(`"stale"`)
			cfg := option.CallConfig{JSONFunc: func(raw json.RawMessage) { got = raw }}

			resp, err := c.Do(t.Context(), http.MethodGet, "test", cfg)
			if err == nil {
				err = tc.read(resp)
			}

			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

// TestClient_method_callConfig checks that every HTTP method passes its
// CallConfig on to Do.
func TestClient_method_callConfig(t *testing.T) {
	t.Parallel()

	cases := map[string]func(c *client.Client, cfg option.CallConfig) (*http.Response, error){
		"GET": func(c *client.Client, cfg option.CallConfig) (*http.Response, error) {
			return c.Method.Get(t.Context(), "path", nil, cfg)
		},
		"POST": func(c *client.Client, cfg option.CallConfig) (*http.Response, error) {
			return c.Method.Post(t.Context(), "path", nil, cfg)
		},
		"PATCH": func(c *client.Client, cfg option.CallConfig) (*http.Response, error) {
			return c.Method.Patch(t.Context(), "path", nil, cfg)
		},
		"PUT": func(c *client.Client, cfg option.CallConfig) (*http.Response, error) {
			return c.Method.Put(t.Context(), "path", nil, cfg)
		},
		"DELETE": func(c *client.Client, cfg option.CallConfig) (*http.Response, error) {
			return c.Method.Delete(t.Context(), "path", nil, cfg)
		},
		"Upload": func(c *client.Client, cfg option.CallConfig) (*http.Response, error) {
			return c.Method.Upload(t.Context(), "path", "file.txt", strings.NewReader("data"), nil, cfg)
		},
		"Download": func(c *client.Client, cfg option.CallConfig) (*http.Response, error) {
			return c.Method.Download(t.Context(), "path", nil, cfg)
		},
	}

	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, _ := mock.NewCaptureClient(t, "{}")

			var called bool
			cfg := option.CallConfig{ResponseFunc: func(*http.Response) { called = true }}

			_, err := call(c, cfg)

			require.NoError(t, err)
			assert.True(t, called)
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
				t.Context(),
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
			request, err := c.NewRequest(t.Context(), http.MethodGet, tc.spath)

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
			request, err := c.NewRequest(t.Context(), http.MethodDelete, tc.spath)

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
			newClient:  func() (*client.Client, error) { return client.New("https://example.com", "apiKey") },
			wantAPIKey: "apiKey",
		},
		"access-token": {
			newClient: func() (*client.Client, error) {
				return client.NewOAuth("https://example.com", staticToken("accessToken"))
			},
			wantAuthorize: "Bearer accessToken",
		},
		"access-token-with-surrounding-spaces": {
			newClient: func() (*client.Client, error) {
				return client.NewOAuth("https://example.com", staticToken(" accessToken "))
			},
			wantAuthorize: "Bearer  accessToken ",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := tc.newClient()
			require.NoError(t, err)

			req, err := c.NewRequest(t.Context(), http.MethodGet, "test")
			require.NoError(t, err)

			assert.Equal(t, tc.wantAPIKey, req.Header.Get("Backlog-API-Key"))
			assert.Equal(t, tc.wantAuthorize, req.Header.Get("Authorization"))
			assert.Empty(t, req.URL.Query().Get("apiKey"))
		})
	}
}

func TestClient_NewRequest_accessTokenError(t *testing.T) {
	t.Parallel()

	errSource := errors.New("refresh failed")

	cases := map[string]struct {
		token   string
		err     error
		wantErr string
	}{
		"function-error": {
			token:   "accessToken",
			err:     errSource,
			wantErr: "failed to get the access token: refresh failed",
		},
		"empty": {
			token:   "",
			wantErr: "failed to get the access token: the token is empty",
		},
		"trailing-newline": {
			token:   "accessToken\n",
			wantErr: "failed to get the access token: the token must not contain control characters",
		},
		"tab": {
			token:   "access\tToken",
			wantErr: "failed to get the access token: the token must not contain control characters",
		},
		"injected-header": {
			token:   "accessToken\r\nX-Injected: 1",
			wantErr: "failed to get the access token: the token must not contain control characters",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := client.NewOAuth("https://example.com", func(context.Context) (string, error) {
				return tc.token, tc.err
			})
			require.NoError(t, err)

			req, err := c.NewRequest(t.Context(), http.MethodGet, "test")
			assert.Nil(t, req)
			var target *client.AccessTokenError
			require.ErrorAs(t, err, &target)
			require.EqualError(t, err, tc.wantErr)
			if tc.err != nil {
				assert.ErrorIs(t, err, tc.err)
			}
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
			req, err := c.NewRequest(t.Context(), http.MethodGet, "test", client.WithHeader(tc.header))
			require.NoError(t, err)

			assert.Equal(t, client.UserAgent, req.Header.Get("User-Agent"))
		})
	}
}

func TestNew_userAgent(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		opts       []*client.Option
		want       string
		wantErrMsg string
	}{
		"without-option": {
			want: client.UserAgent,
		},
		"product-token": {
			opts: []*client.Option{client.WithUserAgent("myapp/1.2.0")},
			want: "myapp/1.2.0 " + client.UserAgent,
		},
		"product-token-and-comment": {
			opts: []*client.Option{client.WithUserAgent("myapp/1.2.0 (+https://example.com)")},
			want: "myapp/1.2.0 (+https://example.com) " + client.UserAgent,
		},
		"last-option-wins": {
			opts: []*client.Option{client.WithUserAgent("first/1.0"), client.WithUserAgent("second/2.0")},
			want: "second/2.0 " + client.UserAgent,
		},
		"empty": {
			opts:       []*client.Option{client.WithUserAgent("")},
			wantErrMsg: `invalid user agent "": must not be empty`,
		},
		"whitespace-only": {
			opts:       []*client.Option{client.WithUserAgent("  ")},
			wantErrMsg: `invalid user agent "  ": must not be empty`,
		},
		"crlf": {
			opts:       []*client.Option{client.WithUserAgent("myapp/1.2.0\r\nX-Injected: 1")},
			wantErrMsg: `invalid user agent "myapp/1.2.0\r\nX-Injected: 1": must not contain control characters`,
		},
		"tab": {
			opts:       []*client.Option{client.WithUserAgent("myapp/1.2.0\t")},
			wantErrMsg: `invalid user agent "myapp/1.2.0\t": must not contain control characters`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := client.New("https://example.com", "apiKey", tc.opts...)

			if tc.wantErrMsg != "" {
				assert.Nil(t, c)
				var target *client.ConfigError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantErrMsg, target.Error())
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, c.UserAgent)

			req, err := c.NewRequest(t.Context(), http.MethodGet, "test")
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
				return c.Method.Get(t.Context(), "/path1", nil, option.CallConfig{})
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
				return c.Method.Download(t.Context(), "/path-download", nil, option.CallConfig{})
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
				return c.Method.Post(t.Context(), "/path2", form, option.CallConfig{})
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
				return c.Method.Patch(t.Context(), "/path3", form, option.CallConfig{})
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
				return c.Method.Put(t.Context(), "/path4", form, option.CallConfig{})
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
				return c.Method.Delete(t.Context(), "/path5", form, option.CallConfig{})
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
				return c.Method.Upload(t.Context(), "/upload-path", "file.txt", buf, nil, option.CallConfig{})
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
				return c.Method.Get(t.Context(), "", url.Values{}, option.CallConfig{})
			},
			wantErr: true,
		},

		"POST newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Post(t.Context(), "", nil, option.CallConfig{})
			},
			wantErr: true,
		},

		"PATCH empty params": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Patch(t.Context(), "spath", nil, option.CallConfig{})
			},
		},

		"PATCH newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Patch(t.Context(), "", nil, option.CallConfig{})
			},
			wantErr: true,
		},

		"PUT empty params": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Put(t.Context(), "spath", nil, option.CallConfig{})
			},
		},

		"PUT newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Put(t.Context(), "", nil, option.CallConfig{})
			},
			wantErr: true,
		},

		"DELETE empty params": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Delete(t.Context(), "spath", nil, option.CallConfig{})
			},
		},

		"DELETE newRequest error": {
			call: func(c *client.Client) (*http.Response, error) {
				return c.Method.Delete(t.Context(), "", nil, option.CallConfig{})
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
			return c.Method.Get(ctx, "path", nil, option.CallConfig{})
		},
		"POST": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Post(ctx, "path", nil, option.CallConfig{})
		},
		"PATCH": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Patch(ctx, "path", nil, option.CallConfig{})
		},
		"PUT": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Put(ctx, "path", nil, option.CallConfig{})
		},
		"DELETE": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Delete(ctx, "path", nil, option.CallConfig{})
		},
		"UPLOAD": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Upload(ctx, "path", "file.txt", strings.NewReader("data"), nil, option.CallConfig{})
		},
		"DOWNLOAD": func(ctx context.Context, c *client.Client) (*http.Response, error) {
			return c.Method.Download(ctx, "path", nil, option.CallConfig{})
		},
	}

	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			t.Run("value", func(t *testing.T) {
				t.Parallel()

				type ctxKey struct{}
				sentinel := &struct{}{}
				ctx := context.WithValue(t.Context(), ctxKey{}, sentinel)

				called := false
				doer := mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
					called = true
					assert.Same(t, sentinel, req.Context().Value(ctxKey{}))
					return nil, errors.New("stop")
				})
				c, err := client.New("https://example.com", "apiKey", client.WithDoer(doer))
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

				ctx, cancel := context.WithCancel(t.Context())
				cancel()

				c, err := client.New(server.URL, "apiKey", client.WithDoer(newDefaultDoerWithOwnTransport(t)))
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

	errWriteField := errors.New("mock writeField error")
	errCreate := errors.New("mock createFormFile error")
	errCopy := errors.New("mock copy error")
	errClose := errors.New("mock close error")

	// readBody reads the whole request body, as a transport does, and wraps
	// the read error in a *url.Error, as *http.Client does.
	readBody := func(req *http.Request) (*http.Response, error) {
		if _, err := io.ReadAll(req.Body); err != nil {
			return nil, &url.Error{Op: "Post", URL: req.URL.String(), Err: err}
		}
		return mock.NewResponse("{}"), nil
	}

	type testCase struct {
		spath    string
		fileName string
		nilR     bool
		form     url.Values
		wrapper  client.Wrapper
		doFunc   func(*http.Request) (*http.Response, error)
		wantErr  error
	}

	cases := map[string]testCase{
		"empty_fileName": {
			spath:    "spath",
			fileName: "",
		},

		"nil_reader": {
			spath:    "spath",
			fileName: "filename",
			nilR:     true,
		},

		"empty_spath": {
			spath:    "",
			fileName: "filename",
		},

		"writeField_error": {
			spath:    "spath",
			fileName: "filename",
			form:     url.Values{"key": {"value"}},
			wrapper:  mock.Wrapper{WriteFieldErr: errWriteField},
			doFunc:   readBody,
			wantErr:  errWriteField,
		},

		"createFormFile_error": {
			spath:    "spath",
			fileName: "filename",
			wrapper:  mock.Wrapper{CreateErr: errCreate},
			doFunc:   readBody,
			wantErr:  errCreate,
		},

		"copy_error": {
			spath:    "spath",
			fileName: "filename",
			wrapper:  mock.Wrapper{CopyErr: errCopy},
			doFunc:   readBody,
			wantErr:  errCopy,
		},

		"close_error": {
			spath:    "spath",
			fileName: "filename",
			wrapper:  mock.Wrapper{CloseErr: errClose},
			doFunc:   readBody,
			wantErr:  errClose,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := mock.NewClient(t, tc.doFunc)

			if tc.wrapper != nil {
				c.Wrapper = tc.wrapper
			}

			var r io.Reader = strings.NewReader("dummy")
			if tc.nilR {
				r = nil
			}
			resp, err := c.Method.Upload(t.Context(), tc.spath, tc.fileName, r, tc.form, option.CallConfig{})

			require.Error(t, err)
			assert.Nil(t, resp)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				var urlErr *url.Error
				require.ErrorAs(t, err, &urlErr)
			}
		})
	}
}

// closeTrackingBody is a response body that records whether it was closed.
type closeTrackingBody struct {
	io.Reader
	closed atomic.Bool
}

func (b *closeTrackingBody) Close() error {
	b.closed.Store(true)
	return nil
}

func TestClient_methodUpload_incompleteBody(t *testing.T) {
	t.Parallel()

	errCopy := errors.New("mock copy error")

	type testCase struct {
		wrapper    client.Wrapper
		statusCode int
		readBody   func(body io.Reader)
		wantErr    error
		wantErrMsg string
	}

	cases := map[string]testCase{
		"Doer reads part of the body and succeeds": {
			statusCode: http.StatusOK,
			readBody: func(body io.Reader) {
				_, _ = io.ReadFull(body, make([]byte, 1))
			},
			wantErrMsg: "upload request finished before the body was fully sent",
		},

		"Doer succeeds although building the body failed": {
			wrapper:    mock.Wrapper{CopyErr: errCopy},
			statusCode: http.StatusOK,
			readBody: func(body io.Reader) {
				_, _ = io.ReadAll(body)
			},
			wantErr: errCopy,
		},

		"Doer responds with 204 although building the body failed": {
			wrapper:    mock.Wrapper{CopyErr: errCopy},
			statusCode: http.StatusNoContent,
			readBody: func(body io.Reader) {
				_, _ = io.ReadAll(body)
			},
			wantErr: errCopy,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			respBody := &closeTrackingBody{Reader: strings.NewReader("{}")}
			c := mock.NewClient(t, func(req *http.Request) (*http.Response, error) {
				tc.readBody(req.Body)
				return &http.Response{StatusCode: tc.statusCode, Body: respBody, Header: make(http.Header)}, nil
			})
			if tc.wrapper != nil {
				c.Wrapper = tc.wrapper
			}

			resp, err := c.Method.Upload(t.Context(), "spath", "file.txt", strings.NewReader("dummyfiledata"), nil, option.CallConfig{})

			assert.Nil(t, resp)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			} else {
				require.EqualError(t, err, tc.wantErrMsg)
			}
			assert.True(t, respBody.closed.Load(), "response body must be closed")
		})
	}
}

func TestClient_methodUpload_writerGoroutineExits(t *testing.T) {
	t.Parallel()

	// The Doer returns without reading or closing the body, so the writer
	// goroutine blocks on the pipe until Upload closes it.
	c := mock.NewClient(t, func(_ *http.Request) (*http.Response, error) {
		return nil, mock.ErrNetwork
	})

	done := make(chan error, 1)
	go func() {
		_, err := c.Method.Upload(t.Context(), "spath", "file.txt", strings.NewReader("dummyfiledata"), nil, option.CallConfig{})
		done <- err
	}()

	select {
	case err := <-done:
		require.ErrorIs(t, err, mock.ErrNetwork)
	case <-time.After(5 * time.Second):
		t.Fatal("Upload did not return: the writer goroutine did not exit")
	}
}

func TestClient_methodUpload_transport(t *testing.T) {
	t.Parallel()

	t.Run("streams the body without Content-Length", func(t *testing.T) {
		t.Parallel()

		type received struct {
			contentLength int64
			fileName      string
			data          string
		}
		got := make(chan received, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			f, header, err := r.FormFile("file")
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			data, err := io.ReadAll(f)
			_ = f.Close()
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			got <- received{contentLength: r.ContentLength, fileName: header.Filename, data: string(data)}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{}"))
		}))
		defer server.Close()

		c, err := client.New(server.URL, "apiKey", client.WithDoer(newDefaultDoerWithOwnTransport(t)))
		require.NoError(t, err)

		resp, err := c.Method.Upload(t.Context(), "space/attachment", "file.txt", strings.NewReader("dummyfiledata"), nil, option.CallConfig{})
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.NoError(t, client.DecodeResponse(resp, &struct{}{}))

		r := <-got
		assert.Equal(t, int64(-1), r.contentLength)
		assert.Equal(t, "file.txt", r.fileName)
		assert.Equal(t, "dummyfiledata", r.data)
	})

	t.Run("sends the form values as fields before the file", func(t *testing.T) {
		t.Parallel()

		type part struct {
			name, fileName, data string
		}
		got := make(chan []part, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mr, err := r.MultipartReader()
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			var parts []part
			for {
				p, err := mr.NextPart()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				data, _ := io.ReadAll(p)
				parts = append(parts, part{name: p.FormName(), fileName: p.FileName(), data: string(data)})
			}
			got <- parts
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{}"))
		}))
		defer server.Close()

		c, err := client.New(server.URL, "apiKey", client.WithDoer(newDefaultDoerWithOwnTransport(t)))
		require.NoError(t, err)

		form := url.Values{"b": {"2", "3"}, "a": {"1"}}
		resp, err := c.Method.Upload(t.Context(), "space/attachment", "file.txt", strings.NewReader("dummyfiledata"), form, option.CallConfig{})
		require.NoError(t, err)
		require.NoError(t, client.DecodeResponse(resp, &struct{}{}))

		assert.Equal(t, []part{
			{name: "a", data: "1"},
			{name: "b", data: "2"},
			{name: "b", data: "3"},
			{name: "file", fileName: "file.txt", data: "dummyfiledata"},
		}, <-got)
	})

	t.Run("returns the error of the reader through the transport", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		c, err := client.New(server.URL, "apiKey", client.WithDoer(newDefaultDoerWithOwnTransport(t)))
		require.NoError(t, err)

		errRead := errors.New("read error")
		resp, err := c.Method.Upload(t.Context(), "space/attachment", "file.txt", iotest.ErrReader(errRead), nil, option.CallConfig{})

		assert.Nil(t, resp)
		require.ErrorIs(t, err, errRead)
		var urlErr *url.Error
		require.ErrorAs(t, err, &urlErr)
	})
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

func TestDecodeResponse_error(t *testing.T) {
	t.Parallel()

	const syntaxErr = "invalid character '<' looking for beginning of value"

	request := func(rawURL string) *http.Request {
		req, err := http.NewRequest(http.MethodGet, rawURL, nil)
		if err != nil {
			panic(err)
		}
		return req
	}
	header := func(contentType string) http.Header {
		return http.Header{"Content-Type": {contentType}}
	}

	cases := map[string]struct {
		req        *http.Request
		statusCode int
		header     http.Header
		body       io.Reader
		assertErr  assert.ErrorAssertionFunc
		wantMsg    string
	}{
		"html": {
			req:        request("https://example.backlog.com/api/v2/issues/A-1"),
			statusCode: http.StatusOK,
			header:     header("text/html; charset=utf-8"),
			body:       strings.NewReader("<html>login</html>"),
			assertErr:  mock.ErrorAs[*json.SyntaxError](),
			wantMsg:    "failed to decode the response of GET /api/v2/issues/A-1 (200 OK, text/html): " + syntaxErr,
		},
		"empty-body": {
			req:        request("https://example.backlog.com/api/v2/space"),
			statusCode: http.StatusCreated,
			header:     header("application/json"),
			body:       strings.NewReader(""),
			assertErr:  mock.ErrorIs(io.EOF),
			wantMsg:    "failed to decode the response of GET /api/v2/space (201 Created, application/json): EOF",
		},
		"wrong-type": {
			req:        request("https://example.backlog.com/api/v2/space"),
			statusCode: http.StatusOK,
			header:     header("application/json"),
			body:       strings.NewReader(`{"id":"x"}`),
			assertErr:  mock.ErrorAs[*json.UnmarshalTypeError](),
			wantMsg:    "failed to decode the response of GET /api/v2/space (200 OK, application/json): json: cannot unmarshal string into Go struct field .id of type int",
		},
		"read-error": {
			req:        request("https://example.backlog.com/api/v2/space"),
			statusCode: http.StatusOK,
			header:     header("application/json"),
			body:       io.MultiReader(strings.NewReader(`{"id":`), iotest.ErrReader(context.Canceled)),
			assertErr:  mock.ErrorIs(context.Canceled),
			wantMsg:    "failed to decode the response of GET /api/v2/space (200 OK, application/json): context canceled",
		},
		"query-is-omitted-and-path-is-escaped": {
			req:        request("https://example.backlog.com/api/v2/a%0Ab?keyword=secret"),
			statusCode: http.StatusOK,
			header:     header("text/html"),
			body:       strings.NewReader("<"),
			assertErr:  mock.ErrorAs[*json.SyntaxError](),
			wantMsg:    "failed to decode the response of GET /api/v2/a%0Ab (200 OK, text/html): " + syntaxErr,
		},
		"no-content-type": {
			req:        request("https://example.backlog.com/api/v2/space"),
			statusCode: http.StatusOK,
			body:       strings.NewReader("<"),
			assertErr:  mock.ErrorAs[*json.SyntaxError](),
			wantMsg:    "failed to decode the response of GET /api/v2/space (200 OK): " + syntaxErr,
		},
		"no-request": {
			statusCode: http.StatusOK,
			header:     header("text/html"),
			body:       strings.NewReader("<"),
			assertErr:  mock.ErrorAs[*json.SyntaxError](),
			wantMsg:    "failed to decode the response (200 OK, text/html): " + syntaxErr,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var v struct {
				ID int `json:"id"`
			}
			err := client.DecodeResponse(&http.Response{
				StatusCode: tc.statusCode,
				Header:     tc.header,
				Body:       io.NopCloser(tc.body),
				Request:    tc.req,
			}, &v)

			var target *client.DecodeError
			require.ErrorAs(t, err, &target)
			require.EqualError(t, err, tc.wantMsg)
			tc.assertErr(t, err)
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

func TestDecodeCount(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		resp    *http.Response
		want    int
		wantErr bool
	}{
		"success": {
			resp: &http.Response{Body: io.NopCloser(strings.NewReader(`{"count":42}`))},
			want: 42,
		},
		"missing-count": {
			resp: &http.Response{Body: io.NopCloser(strings.NewReader(`{}`))},
			want: 0,
		},
		"nil-response": {
			resp: nil,
			want: 0,
		},
		"invalid-json": {
			resp:    &http.Response{Body: io.NopCloser(strings.NewReader(`{"count":`))},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := client.DecodeCount(tc.resp)

			if tc.wantErr {
				require.Error(t, err)
				assert.Zero(t, got)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDiscardResponse(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		body    string
		wantEOF bool
	}{
		"empty": {
			body:    "",
			wantEOF: true,
		},
		"json": {
			body:    `{"name":"test"}`,
			wantEOF: true,
		},
		"oversized": {
			body:    strings.Repeat(" ", 1<<20),
			wantEOF: false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			body := &trackingBody{r: strings.NewReader(tc.body)}

			client.DiscardResponse(&http.Response{StatusCode: http.StatusOK, Body: body})

			assert.Equal(t, tc.wantEOF, body.eof, "body read to EOF")
			assert.True(t, body.closed, "body closed")
		})
	}
}

func TestDiscardResponse_noBody(t *testing.T) {
	t.Parallel()

	cases := map[string]*http.Response{
		"nil-response": nil,
		"nil-body":     {StatusCode: http.StatusOK, Body: nil},
	}

	for name, resp := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.NotPanics(t, func() { client.DiscardResponse(resp) })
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

func TestConfigError_errorsAs(t *testing.T) {
	err := client.NewConfigError("missing API key")
	wrapped := fmt.Errorf("wrap: %w", err)

	var target *client.ConfigError
	require.ErrorAs(t, wrapped, &target)
	assert.Equal(t, "missing API key", target.Error())
}
