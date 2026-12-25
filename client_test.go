package backlog

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestNewClient(t *testing.T) {
	t.Parallel()

	baseURL := "https://example.com"
	apiKey := "apiKey"

	t.Run("initialization", func(t *testing.T) {
		t.Parallel()

		c, err := NewClient(baseURL, apiKey)
		require.NoError(t, err)
		assert.NotNil(t, c)

		// Reflection-based safety check
		clientType := reflect.TypeOf(*c)
		clientValue := reflect.ValueOf(*c)
		for i := 0; i < clientType.NumField(); i++ {
			field := clientType.Field(i)
			value := clientValue.Field(i)
			if field.Type.Kind() == reflect.Pointer {
				assert.Falsef(t, value.IsNil(), "%s should not be nil", field.Name)
			}
		}

		assert.NotNil(t, c.httpClient)
		assert.Equal(t, client.Credential{Type: client.CredentialAPIKey, APIKey: apiKey}, c.httpClient.Credential)
	})

	t.Run("with-doer", func(t *testing.T) {
		mockDoer := mock.NewDoer(t, func(_ *http.Request) (*http.Response, error) { return nil, nil })
		c, err := NewClient(baseURL, apiKey, WithDoer(mockDoer))
		require.NoError(t, err)
		assert.NotNil(t, c)

		assert.Same(t, c.httpClient.Doer, mockDoer)
	})

	t.Run("with-user-agent", func(t *testing.T) {
		c, err := NewClient(baseURL, apiKey, WithUserAgent("myapp/1.2.0"))
		require.NoError(t, err)
		assert.NotNil(t, c)

		assert.Equal(t, "myapp/1.2.0 "+client.UserAgent, c.httpClient.UserAgent)
	})

	t.Run("with-nil-option", func(t *testing.T) {
		c, err := NewClient(baseURL, apiKey, nil)
		require.NoError(t, err)
		assert.NotNil(t, c)
		assert.Same(t, client.DefaultDoer, c.httpClient.Doer)
		assert.Equal(t, client.UserAgent, c.httpClient.UserAgent)
	})

	t.Run("with-nil-and-real-option", func(t *testing.T) {
		c, err := NewClient(baseURL, apiKey, nil, WithUserAgent("myapp/1.2.0"))
		require.NoError(t, err)
		assert.NotNil(t, c)
		assert.Same(t, client.DefaultDoer, c.httpClient.Doer)
		assert.Equal(t, "myapp/1.2.0 "+client.UserAgent, c.httpClient.UserAgent)
	})

	t.Run("error-invalid-user-agent", func(t *testing.T) {
		c, err := NewClient(baseURL, apiKey, WithUserAgent(""))
		var target *ConfigError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})

	t.Run("error-client.New", func(t *testing.T) {
		c, err := NewClient("", "")
		var target *ConfigError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})

	t.Run("error-invalid-baseURL", func(t *testing.T) {
		c, err := NewClient("example.backlog.com", "credential")
		var target *ConfigError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})
}

func TestNewOAuthClient(t *testing.T) {
	t.Parallel()

	baseURL := "https://example.com"
	accessToken := func(context.Context) (string, error) { return "accessToken", nil }

	t.Run("initialization", func(t *testing.T) {
		t.Parallel()

		c, err := NewOAuthClient(baseURL, accessToken)
		require.NoError(t, err)
		assert.NotNil(t, c)

		// Reflection-based safety check
		clientType := reflect.TypeOf(*c)
		clientValue := reflect.ValueOf(*c)
		for i := 0; i < clientType.NumField(); i++ {
			field := clientType.Field(i)
			value := clientValue.Field(i)
			if field.Type.Kind() == reflect.Pointer {
				assert.Falsef(t, value.IsNil(), "%s should not be nil", field.Name)
			}
		}

		assert.NotNil(t, c.httpClient)
		assert.Equal(t, client.CredentialAccessToken, c.httpClient.Credential.Type)
	})

	t.Run("with-doer", func(t *testing.T) {
		mockDoer := mock.NewDoer(t, func(_ *http.Request) (*http.Response, error) { return nil, nil })
		c, err := NewOAuthClient(baseURL, accessToken, WithDoer(mockDoer))
		require.NoError(t, err)
		assert.NotNil(t, c)

		assert.Same(t, c.httpClient.Doer, mockDoer)
	})

	t.Run("with-user-agent", func(t *testing.T) {
		c, err := NewOAuthClient(baseURL, accessToken, WithUserAgent("myapp/1.2.0"))
		require.NoError(t, err)
		assert.NotNil(t, c)

		assert.Equal(t, "myapp/1.2.0 "+client.UserAgent, c.httpClient.UserAgent)
	})

	t.Run("with-nil-option", func(t *testing.T) {
		c, err := NewOAuthClient(baseURL, accessToken, nil)
		require.NoError(t, err)
		assert.NotNil(t, c)
		assert.Same(t, client.DefaultDoer, c.httpClient.Doer)
		assert.Equal(t, client.UserAgent, c.httpClient.UserAgent)
	})

	t.Run("with-nil-and-real-option", func(t *testing.T) {
		c, err := NewOAuthClient(baseURL, accessToken, nil, WithUserAgent("myapp/1.2.0"))
		require.NoError(t, err)
		assert.NotNil(t, c)
		assert.Same(t, client.DefaultDoer, c.httpClient.Doer)
		assert.Equal(t, "myapp/1.2.0 "+client.UserAgent, c.httpClient.UserAgent)
	})

	t.Run("error-invalid-user-agent", func(t *testing.T) {
		c, err := NewOAuthClient(baseURL, accessToken, WithUserAgent(""))
		var target *ConfigError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})

	t.Run("error-client.NewOAuth", func(t *testing.T) {
		c, err := NewOAuthClient(baseURL, nil)
		var target *ConfigError
		require.ErrorAs(t, err, &target)
		require.EqualError(t, err, "backlog: missing access token function")
		assert.Nil(t, c)
	})

	t.Run("error-invalid-baseURL", func(t *testing.T) {
		c, err := NewOAuthClient("example.backlog.com", accessToken)
		var target *ConfigError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})
}

func TestNewOAuthClient_accessTokenPerRequest(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	calls := 0
	var got []string
	c, err := NewOAuthClient(
		"https://example.com",
		func(ctx context.Context) (string, error) {
			assert.Equal(t, "value", ctx.Value(ctxKey{}))
			calls++
			return fmt.Sprintf("token%d", calls), nil
		},
		WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
			got = append(got, req.Header.Get("Authorization"))
			body := `[{"id":1}]`
			if len(got) > 2 {
				body = `[]`
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		})),
	)
	require.NoError(t, err)
	assert.Zero(t, calls, "called before a request")

	// Each page is one request.
	ctx := context.WithValue(t.Context(), ctxKey{}, "value")
	issues, err := c.Issue.All(ctx, 1)
	require.NoError(t, err)
	for _, err := range issues {
		require.NoError(t, err)
	}
	assert.Equal(t, []string{"Bearer token1", "Bearer token2", "Bearer token3"}, got)
}

func TestResponseHeader_RateLimitStatus(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		header http.Header
		want   *RateLimitStatus
	}{
		"documented": {
			header: http.Header{
				"X-Ratelimit-Limit":     {"150"},
				"X-Ratelimit-Remaining": {"142"},
				"X-Ratelimit-Reset":     {"1605484860"},
			},
			want: &RateLimitStatus{
				Limit:     150,
				Remaining: 142,
				Reset:     Timestamp{Time: time.Unix(1605484860, 0).UTC()},
			},
		},
		"missing": {
			header: http.Header{"X-Ratelimit-Limit": {"150"}},
		},
		"zero-value": {},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h := ResponseHeader{Header: tc.header}

			assert.Equal(t, tc.want, h.RateLimitStatus())
		})
	}
}
