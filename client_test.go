package backlog

import (
	"net/http"
	"reflect"
	"testing"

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
			if field.Type.Kind() == reflect.Ptr {
				assert.Falsef(t, value.IsNil(), "%s should not be nil", field.Name)
			}
		}

		assert.NotNil(t, c.httpClient)
		assert.Equal(t, client.Credential{Type: client.CredentialAPIKey, Value: apiKey}, c.httpClient.Credential)
	})

	t.Run("with-doer", func(t *testing.T) {
		mockDoer := &mock.Doer{T: t,
			DoFunc: func(_ *http.Request) (*http.Response, error) { return nil, nil },
		}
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
		var target *InternalClientError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})

	t.Run("error-client.NewClient", func(t *testing.T) {
		c, err := NewClient("", "")
		var target *InternalClientError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})

	t.Run("error-invalid-baseURL", func(t *testing.T) {
		c, err := NewClient("example.backlog.com", "credential")
		var target *InternalClientError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})
}

func TestNewOAuthClient(t *testing.T) {
	t.Parallel()

	baseURL := "https://example.com"
	accessToken := "accessToken"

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
			if field.Type.Kind() == reflect.Ptr {
				assert.Falsef(t, value.IsNil(), "%s should not be nil", field.Name)
			}
		}

		assert.NotNil(t, c.httpClient)
		assert.Equal(t, client.Credential{Type: client.CredentialAccessToken, Value: accessToken}, c.httpClient.Credential)
	})

	t.Run("with-doer", func(t *testing.T) {
		mockDoer := &mock.Doer{T: t,
			DoFunc: func(_ *http.Request) (*http.Response, error) { return nil, nil },
		}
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
		var target *InternalClientError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})

	t.Run("error-client.NewOAuthClient", func(t *testing.T) {
		c, err := NewOAuthClient("", "")
		var target *InternalClientError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})

	t.Run("error-invalid-baseURL", func(t *testing.T) {
		c, err := NewOAuthClient("example.backlog.com", "credential")
		var target *InternalClientError
		require.ErrorAs(t, err, &target)
		assert.Nil(t, c)
	})
}
