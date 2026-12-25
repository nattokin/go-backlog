package client

import (
	"io"
	"net/http"
	"net/url"
)

// Option configures a Client when it is created.
type Option struct {
	set func(config *clientConfig)
}

type clientConfig struct {
	Doer      Doer
	UserAgent *string
}

// WithDoer sets the Doer that sends requests. DefaultDoer is used when it is
// not set, or when doer is nil or a nil *http.Client. When doer is an
// *http.Client without CheckRedirect, a copy of it that does not follow
// redirects is used.
func WithDoer(doer Doer) *Option {
	return &Option{
		set: func(config *clientConfig) {
			config.Doer = doer
		},
	}
}

// WithUserAgent sets the product token of the application, which is placed
// before UserAgent in the User-Agent header.
func WithUserAgent(userAgent string) *Option {
	return &Option{
		set: func(config *clientConfig) {
			config.UserAgent = &userAgent
		},
	}
}

// HTTPRequestOption configures a request built by Client.NewRequest.
type HTTPRequestOption struct {
	set func(config *httpRequestConfig)
}

type httpRequestConfig struct {
	Header http.Header
	Body   io.Reader
	Query  url.Values
}

// WithHeader sets the request headers. The header is cloned, so later
// changes to it do not affect the request.
func WithHeader(header http.Header) *HTTPRequestOption {
	return &HTTPRequestOption{
		set: func(config *httpRequestConfig) {
			config.Header = header
		},
	}
}

// WithBody sets the request body.
func WithBody(body io.Reader) *HTTPRequestOption {
	return &HTTPRequestOption{
		set: func(config *httpRequestConfig) {
			config.Body = body
		},
	}
}

// WithQuery sets the query string of the request URL.
func WithQuery(query url.Values) *HTTPRequestOption {
	return &HTTPRequestOption{
		set: func(config *httpRequestConfig) {
			config.Query = query
		},
	}
}
