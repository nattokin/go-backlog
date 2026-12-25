// Package client provides the HTTP client and request/response primitives
// used by the services of the root package.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

const (
	apiVersion = "v2"

	// maxDrainBytes bounds how much of an unread response body is discarded
	// before it is closed. Beyond this size, dropping the connection is
	// cheaper than reading the rest of the body.
	maxDrainBytes = 64 << 10

	// maxRedirects bounds how many redirects Download follows.
	maxRedirects = 10

	modulePath = "github.com/nattokin/go-backlog"
)

// UserAgent is the product token of go-backlog sent in the User-Agent header
// of every request. A product token given with WithUserAgent is placed before
// it.
var UserAgent = NewUserAgent(readBuildInfo())

func readBuildInfo() *debug.BuildInfo {
	info, _ := debug.ReadBuildInfo()
	return info
}

// NewUserAgent returns a User-Agent header value that identifies go-backlog,
// such as "go-backlog/v1.2.3 (+https://github.com/nattokin/go-backlog)".
// The version is taken from info and is omitted when info is nil or records
// no version of the module.
func NewUserAgent(info *debug.BuildInfo) string {
	product := "go-backlog"
	if v := moduleVersion(info); v != "" {
		product += "/" + v
	}

	return product + " (+https://" + modulePath + ")"
}

// moduleVersion returns the version of the go-backlog module recorded in
// info, whether it is the main module or a dependency. It returns "" when the
// version is unknown, such as "(devel)".
func moduleVersion(info *debug.BuildInfo) string {
	if info == nil {
		return ""
	}

	if info.Main.Path == modulePath {
		if info.Main.Version == "(devel)" {
			return ""
		}
		return info.Main.Version
	}

	for _, dep := range info.Deps {
		if dep.Path == modulePath {
			return dep.Version
		}
	}

	return ""
}

// Error represents one of Backlog API response errors.
type Error struct {
	Message  string `json:"message,omitempty"`
	Code     int    `json:"code,omitempty"`
	MoreInfo string `json:"moreInfo,omitempty"`
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.MoreInfo == "" {
		return fmt.Sprintf("%s (code %d)", e.Message, e.Code)
	}

	return fmt.Sprintf("%s (code %d, more info: %s)", e.Message, e.Code, e.MoreInfo)
}

// APIResponseError represents Error Response of Backlog API.
type APIResponseError struct {
	StatusCode      int              `json:"-"` // HTTP status code (3xx, 4xx or 5xx)
	Errors          []*Error         `json:"errors,omitempty"`
	RateLimitStatus *RateLimitStatus `json:"-"` // nil when the rate limit headers are missing or invalid
}

// RateLimitStatus represents the rate limit status reported in the
// X-RateLimit-* response headers. Reset is in UTC epoch seconds.
type RateLimitStatus struct {
	Limit     int
	Remaining int
	Reset     int64
}

// Error implements the error interface.
func (e *APIResponseError) Error() string {
	msg := statusLine(e.StatusCode)

	if len(e.Errors) == 0 {
		return msg
	}

	msgs := make([]string, len(e.Errors))

	for i, err := range e.Errors {
		msgs[i] = err.Error()
	}

	return msg + ": " + strings.Join(msgs, "; ")
}

// statusLine returns the status code followed by its status text, such as
// "404 Not Found", or only the code when the status text is unknown.
func statusLine(code int) string {
	if text := http.StatusText(code); text != "" {
		return fmt.Sprintf("%d %s", code, text)
	}

	return strconv.Itoa(code)
}

// DecodeError is returned when the body of a successful response cannot be read
// or decoded. Its message describes the response without the query and the
// body, which can hold private data.
type DecodeError struct {
	Method      string // empty when the request is unknown
	Path        string // escaped path of the request URL, without the query
	StatusCode  int
	ContentType string // media type without parameters, empty when missing or invalid
	Err         error
}

// newDecodeError returns a *DecodeError that describes resp and wraps err.
func newDecodeError(resp *http.Response, err error) *DecodeError {
	e := &DecodeError{StatusCode: resp.StatusCode, Err: err}
	if resp.Request != nil {
		e.Method = resp.Request.Method
		e.Path = resp.Request.URL.EscapedPath()
	}
	// The media type is empty when the header cannot be parsed.
	e.ContentType, _, _ = mime.ParseMediaType(resp.Header.Get("Content-Type"))
	return e
}

// Error implements the error interface.
func (e *DecodeError) Error() string {
	msg := "failed to decode the response"
	if e.Method != "" {
		msg += " of " + e.Method + " " + e.Path
	}

	desc := statusLine(e.StatusCode)
	if e.ContentType != "" {
		desc += ", " + e.ContentType
	}

	return fmt.Sprintf("%s (%s): %v", msg, desc, e.Err)
}

// Unwrap returns the error from reading or decoding the body.
func (e *DecodeError) Unwrap() error { return e.Err }

// AccessTokenError is returned when no usable OAuth 2.0 access token is
// obtained for a request. The request is not sent. Its message never includes
// the token.
type AccessTokenError struct {
	Err error
}

// Error implements the error interface.
func (e *AccessTokenError) Error() string {
	return fmt.Sprintf("failed to get the access token: %v", e.Err)
}

// Unwrap returns the reason, such as the error from the function that returns
// the access token.
func (e *AccessTokenError) Unwrap() error { return e.Err }

// OAuthError represents an OAuth 2.0 error reported in the WWW-Authenticate
// response header (RFC 6750), such as an invalid or expired access token.
// Response holds the underlying API error response.
type OAuthError struct {
	Code        string
	Description string
	Response    *APIResponseError
}

// Error implements the error interface.
func (e *OAuthError) Error() string {
	msg := fmt.Sprintf("%s: oauth error %s", statusLine(e.Response.StatusCode), e.Code)

	if e.Description == "" {
		return msg
	}

	return msg + ": " + e.Description
}

// Unwrap returns the underlying *APIResponseError.
func (e *OAuthError) Unwrap() error {
	return e.Response
}

// ConfigError reports an invalid client configuration, such as a missing
// credential, a malformed base URL or an invalid user agent. It is returned
// when a Client is created, before any request is sent.
type ConfigError struct {
	msg string
}

// Error implements the error interface.
func (e *ConfigError) Error() string {
	return e.msg
}

// NewConfigError returns a *ConfigError with the given message.
func NewConfigError(msg string) *ConfigError {
	return &ConfigError{msg: msg}
}

// ErrNoContent is returned by DownloadResponse when the API responds with
// 204 No Content, leaving no file to download.
var ErrNoContent = errors.New("no content to download")

// Doer sends an HTTP request and returns its response. *http.Client
// satisfies it, and it is the extension point for a custom transport.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// DefaultDoer is the Doer used when none is set with WithDoer. It sends
// requests with http.DefaultTransport and does not follow redirects, so a 3xx
// response is returned as an *APIResponseError. Following a redirect would
// forward the Backlog-API-Key header to the redirect target, and would resend
// a POST, PATCH or DELETE request as a GET without its body. Download follows
// redirects itself, without sending the credential to another host.
var DefaultDoer Doer = &http.Client{
	CheckRedirect: useLastResponse,
}

// useLastResponse is a CheckRedirect function that stops an *http.Client from
// following redirects.
func useLastResponse(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// resolveDoer returns the Doer that a Client uses for doer, the one set with
// WithDoer. It is DefaultDoer when doer is nil or a nil *http.Client. An
// *http.Client without CheckRedirect would follow redirects, so it is replaced
// with a copy that does not, for the reasons given for DefaultDoer. Any other
// Doer is returned as is.
func resolveDoer(doer Doer) Doer {
	if doer == nil {
		return DefaultDoer
	}

	hc, ok := doer.(*http.Client)
	if !ok {
		return doer
	}
	if hc == nil {
		return DefaultDoer
	}
	if hc.CheckRedirect != nil {
		return hc
	}

	noRedirect := *hc
	noRedirect.CheckRedirect = useLastResponse
	return &noRedirect
}

// CredentialType identifies how a credential is sent to the Backlog API.
type CredentialType int

const (
	// CredentialAPIKey is an API key sent in the Backlog-API-Key header.
	CredentialAPIKey CredentialType = iota + 1
	// CredentialAccessToken is an OAuth 2.0 access token sent in the Authorization header.
	CredentialAccessToken
)

// Credential holds what is used to authenticate requests.
type Credential struct {
	Type CredentialType
	// APIKey is the API key of a CredentialAPIKey.
	APIKey string
	// AccessToken returns the access token of a CredentialAccessToken. It is
	// called for each request.
	AccessToken func(ctx context.Context) (string, error)
}

// Client sends authenticated requests to the Backlog API at BaseURL.
// Services call it through Method rather than directly, so that tests can
// replace individual HTTP operations.
type Client struct {
	BaseURL    *url.URL
	Credential Credential
	Doer       Doer
	Wrapper    Wrapper
	Method     *Method
	UserAgent  string
}

// Method holds injected HTTP operation functions.
// Each function delegates to Client.Do() but can be replaced in tests
// for fine-grained unit testing of individual services.
type Method struct {
	Get      func(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*http.Response, error)
	Post     func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error)
	Patch    func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error)
	Put      func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error)
	Delete   func(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error)
	Upload   func(ctx context.Context, spath, fileName string, r io.Reader, form url.Values, cfg option.CallConfig) (*http.Response, error)
	Download func(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*http.Response, error)
}

// New creates a Client that authenticates with an API key.
//
// The API key must not contain characters that are not allowed in a header
// field value, such as a trailing newline left by os.ReadFile. Otherwise
// New returns a *ConfigError.
func New(baseURL, apiKey string, opts ...*Option) (*Client, error) {
	if apiKey == "" {
		return nil, NewConfigError("missing API key")
	}
	if hasControl(apiKey) {
		return nil, NewConfigError("invalid API key: must not contain control characters")
	}
	return newClient(baseURL, Credential{Type: CredentialAPIKey, APIKey: apiKey}, opts...)
}

// NewOAuth creates a Client that authenticates with the OAuth 2.0 access token
// that accessToken returns. accessToken is called for each request, and must not
// be nil. Otherwise NewOAuth returns a *ConfigError.
//
// The access token must not be empty or contain characters that are not
// allowed in a header field value, such as a trailing newline left by
// os.ReadFile. Otherwise the request fails with an *AccessTokenError.
func NewOAuth(baseURL string, accessToken func(ctx context.Context) (string, error), opts ...*Option) (*Client, error) {
	if accessToken == nil {
		return nil, NewConfigError("missing access token function")
	}
	return newClient(baseURL, Credential{Type: CredentialAccessToken, AccessToken: accessToken}, opts...)
}

// hasControl reports whether value has a control character, which cannot be
// sent in a header field value.
func hasControl(value string) bool {
	return strings.IndexFunc(value, unicode.IsControl) >= 0
}

// accessToken returns the access token for one request. The error is an
// *AccessTokenError.
func (c Credential) accessToken(ctx context.Context) (string, error) {
	token, err := c.AccessToken(ctx)
	switch {
	case err != nil:
		return "", &AccessTokenError{Err: err}
	case token == "":
		return "", &AccessTokenError{Err: errors.New("the token is empty")}
	case hasControl(token):
		return "", &AccessTokenError{Err: errors.New("the token must not contain control characters")}
	}
	return token, nil
}

func newClient(baseURL string, credential Credential, opts ...*Option) (*Client, error) {
	if baseURL == "" {
		return nil, NewConfigError("missing baseURL")
	}

	u, err := url.ParseRequestURI(baseURL)
	if err != nil {
		return nil, NewConfigError(fmt.Sprintf("invalid baseURL: %v", err))
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, NewConfigError(fmt.Sprintf("invalid baseURL %q: scheme must be http or https", baseURL))
	}

	if u.Hostname() == "" {
		return nil, NewConfigError(fmt.Sprintf("invalid baseURL %q: missing host", baseURL))
	}

	// url.ParseRequestURI does not parse a fragment, so look for the characters.
	// The message does not include the URL, because its query may have a
	// credential.
	if strings.ContainsAny(baseURL, "?#") {
		return nil, NewConfigError("invalid baseURL: must not have a query or a fragment")
	}

	config := &clientConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt.set(config)
		}
	}

	userAgent := UserAgent
	if ua := config.UserAgent; ua != nil {
		switch {
		case strings.TrimSpace(*ua) == "":
			return nil, NewConfigError(fmt.Sprintf("invalid user agent %q: must not be empty", *ua))
		case strings.IndexFunc(*ua, unicode.IsControl) >= 0:
			return nil, NewConfigError(fmt.Sprintf("invalid user agent %q: must not contain control characters", *ua))
		}
		userAgent = *ua + " " + UserAgent
	}

	c := &Client{
		BaseURL:    u,
		Credential: credential,
		Doer:       resolveDoer(config.Doer),
		Wrapper:    &DefaultWrapper{},
		UserAgent:  userAgent,
	}

	c.Method = &Method{
		Get:      c.Get,
		Post:     c.Post,
		Patch:    c.Patch,
		Put:      c.Put,
		Delete:   c.Delete,
		Upload:   c.Upload,
		Download: c.Download,
	}

	return c, nil
}

// NewRequest builds a request for spath, a path relative to /api/v2/, with
// the User-Agent and credential headers set. It rejects an empty spath and
// any segment that would change the path structure, such as "..".
// With a CredentialAccessToken, it gets the access token last, and returns an
// *AccessTokenError if that fails.
func (c *Client) NewRequest(ctx context.Context, Method, spath string, opts ...*HTTPRequestOption) (*http.Request, error) {
	if spath == "" {
		return nil, errors.New("spath must not be empty")
	}

	config := &httpRequestConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt.set(config)
		}
	}

	// Last line of defense: services validate caller-supplied segments, but a
	// dot segment, backslash or control character must never reach the wire.
	for _, segment := range strings.Split(spath, "/") {
		if segment == "" {
			continue
		}
		if ve := validation.PathSegment("spath", segment); ve != nil {
			return nil, ve
		}
	}

	u := *c.BaseURL
	// Concatenate rather than path.Join: cleaning would resolve dot segments
	// and drop the trailing slash of directory paths (e.g. the shared file
	// list).
	u.Path = strings.TrimSuffix(u.Path, "/") + "/api/" + apiVersion + "/" + strings.TrimPrefix(spath, "/")
	if config.Query != nil {
		u.RawQuery = config.Query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, Method, u.String(), config.Body)
	if err != nil {
		return nil, err
	}

	if config.Header != nil {
		req.Header = config.Header.Clone()
	}
	req.Header.Set("User-Agent", c.UserAgent)
	switch c.Credential.Type {
	case CredentialAPIKey:
		req.Header.Set("Backlog-API-Key", c.Credential.APIKey)
	case CredentialAccessToken:
		token, err := c.Credential.accessToken(ctx)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	return req, nil
}

// Do executes the given HTTP request using the injected Doer.
// All HTTP calls pass through this function, ensuring consistent error handling.
// When cfg.ResponseFunc is set, Do calls it with the response before checking
// its status.
func (c *Client) Do(ctx context.Context, Method, spath string, cfg option.CallConfig, opts ...*HTTPRequestOption) (*http.Response, error) {
	return c.do(ctx, Method, spath, cfg, false, opts...)
}

// do is Do, and also follows redirects when followRedirects is true, which is
// only for GET requests. cfg.ResponseFunc is called with the first response, and
// cfg.RedirectFunc with each following one.
func (c *Client) do(ctx context.Context, Method, spath string, cfg option.CallConfig, followRedirects bool, opts ...*HTTPRequestOption) (*http.Response, error) {
	// Clear the captured JSON first, since NewRequest can fail to get the access
	// token.
	if cfg.JSONFunc != nil {
		cfg.JSONFunc(nil)
	}

	req, err := c.NewRequest(ctx, Method, spath, opts...)
	if err != nil {
		return nil, err
	}

	resp, err := c.Doer.Do(req)
	if err != nil {
		return nil, err
	}

	if cfg.ResponseFunc != nil {
		cfg.ResponseFunc(resp)
	}

	if followRedirects {
		resp, err = c.followRedirects(req, resp, cfg.RedirectFunc)
		if err != nil {
			return nil, err
		}
	}

	// A Doer set with WithDoer may leave Request empty, or set it to the request
	// of a redirect that it followed. DecodeResponse describes this one.
	resp.Request = req

	if cfg.JSONFunc != nil && resp.Body != nil {
		resp.Body = &jsonBody{ReadCloser: resp.Body, store: cfg.JSONFunc}
	}

	return CheckResponse(resp)
}

// jsonBody marks the body of a response whose JSON is captured: when it is
// decoded with decodeJSON, the JSON is passed to store. Reading it in any
// other way, such as for a download, passes nothing.
type jsonBody struct {
	io.ReadCloser
	store func(json.RawMessage)
}

// decodeJSON decodes the JSON in body into v. If body is a *jsonBody, it
// reads the rest of the body and passes the whole body to its store when it
// is valid JSON, even when it does not decode into v.
func decodeJSON(body io.Reader, v any) error {
	b, ok := body.(*jsonBody)
	if !ok {
		return json.NewDecoder(body).Decode(v)
	}

	var buf bytes.Buffer
	r := io.TeeReader(b.ReadCloser, &buf)
	err := json.NewDecoder(r).Decode(v)
	_, _ = io.Copy(io.Discard, io.LimitReader(r, maxDrainBytes))

	if raw := bytes.TrimSpace(buf.Bytes()); json.Valid(raw) {
		b.store(json.RawMessage(raw))
	}
	return err
}

// Get sends a GET request with query as the query string.
func (c *Client) Get(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*http.Response, error) {
	return c.Do(ctx, http.MethodGet, spath, cfg, WithQuery(query))
}

// Post sends a POST request with form as a URL-encoded body.
func (c *Client) Post(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	header := http.Header{}
	header.Set("Content-Type", "application/x-www-form-urlencoded")
	if form == nil {
		form = url.Values{}
	}
	return c.Do(ctx, http.MethodPost, spath, cfg, WithHeader(header), WithBody(strings.NewReader(form.Encode())))
}

// Patch sends a PATCH request with form as a URL-encoded body.
func (c *Client) Patch(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	header := http.Header{}
	header.Set("Content-Type", "application/x-www-form-urlencoded")
	if form == nil {
		form = url.Values{}
	}
	return c.Do(ctx, http.MethodPatch, spath, cfg, WithHeader(header), WithBody(strings.NewReader(form.Encode())))
}

// Put sends a PUT request with form as a URL-encoded body.
func (c *Client) Put(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	header := http.Header{}
	header.Set("Content-Type", "application/x-www-form-urlencoded")
	if form == nil {
		form = url.Values{}
	}
	return c.Do(ctx, http.MethodPut, spath, cfg, WithHeader(header), WithBody(strings.NewReader(form.Encode())))
}

// Delete sends a DELETE request with form as a URL-encoded body.
func (c *Client) Delete(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	header := http.Header{}
	header.Set("Content-Type", "application/x-www-form-urlencoded")
	if form == nil {
		form = url.Values{}
	}
	return c.Do(ctx, http.MethodDelete, spath, cfg, WithHeader(header), WithBody(strings.NewReader(form.Encode())))
}

// Upload sends a POST request with the values of form as multipart fields,
// followed by the content of r as a multipart form file named fileName in
// the "file" field. fileName must not be empty and r must not be nil.
//
// The body is streamed while r is read, so the whole file is not held in
// memory, and the request is sent without a Content-Length. A body that
// cannot be resent fails on a 307 or 308 redirect, which a Doer set with
// WithDoer may follow. An error from building the body, such as one returned
// by r, is returned as is or wrapped by the Doer, after part of the request
// may already have been sent. Upload returns only after it stops reading r.
func (c *Client) Upload(ctx context.Context, spath, fileName string, r io.Reader, form url.Values, cfg option.CallConfig) (*http.Response, error) {
	if fileName == "" {
		return nil, errors.New("fileName is required")
	}
	if r == nil {
		return nil, errors.New("r is required")
	}

	pr, pw := io.Pipe()
	mw := c.Wrapper.NewMultipartWriter(pw)

	// Read before the writer goroutine starts using mw.
	header := http.Header{}
	header.Set("Content-Type", mw.FormDataContentType())

	writeErr := make(chan error, 1)
	go func() {
		err := c.writeMultipart(mw, form, fileName, r)
		// A nil error closes the pipe with io.EOF, ending the body.
		pw.CloseWithError(err)
		writeErr <- err
	}()

	resp, err := c.Do(ctx, http.MethodPost, spath, cfg, WithHeader(header), WithBody(pr))

	// Do may return before reading the whole body, and a Doer set with
	// WithDoer is not guaranteed to close it. Closing the reader makes the
	// pending write fail, so the goroutine stops reading r and exits.
	pr.CloseWithError(errUploadFinished)
	wErr := <-writeErr

	if err != nil {
		return nil, err
	}

	// The response does not confirm a body that was not fully sent.
	if wErr != nil {
		if resp != nil && resp.Body != nil {
			drainAndClose(resp.Body)
		}
		return nil, wErr
	}

	return resp, nil
}

// errUploadFinished is the error that writes to the upload body fail with
// after the request has finished.
var errUploadFinished = errors.New("upload request finished before the body was fully sent")

// writeMultipart writes the values of form to mw as fields, in the order of
// their keys, then the content of r as a form file named fileName in the
// "file" field, and closes mw.
func (c *Client) writeMultipart(mw MultipartWriter, form url.Values, fileName string, r io.Reader) error {
	for _, key := range slices.Sorted(maps.Keys(form)) {
		for _, value := range form[key] {
			if err := mw.WriteField(key, value); err != nil {
				return err
			}
		}
	}

	fw, err := mw.CreateFormFile("file", fileName)
	if err != nil {
		return err
	}
	if err := c.Wrapper.Copy(fw, r); err != nil {
		return err
	}
	return mw.Close()
}

// Download sends a GET request for a binary resource with query as the
// query string. Pass the response to DownloadResponse to read the file.
//
// It follows redirects, since the API redirects some files, such as the icon
// of a user, to another host. The credential is not sent to another host. A
// redirect that cannot be followed is returned as an *APIResponseError.
func (c *Client) Download(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*http.Response, error) {
	return c.do(ctx, http.MethodGet, spath, cfg, true, WithQuery(query))
}

// followRedirects follows up to maxRedirects redirects, starting with resp, the
// response to req, a GET request. It returns the last response. redirectFunc,
// if not nil, is called with each response that it receives.
func (c *Client) followRedirects(req *http.Request, resp *http.Response, redirectFunc func(*http.Response)) (*http.Response, error) {
	for range maxRedirects {
		req = redirectRequest(req, resp)
		if req == nil {
			break
		}

		if resp.Body != nil {
			drainAndClose(resp.Body)
		}

		var err error
		resp, err = c.Doer.Do(req)
		if err != nil {
			return nil, err
		}
		if redirectFunc != nil {
			redirectFunc(resp)
		}
	}

	return resp, nil
}

// redirectRequest returns the request that follows the redirect in resp, the
// response to req. It returns nil when resp is not a redirect, or is one that
// must not be followed: without a valid Location, or to a URL that is not
// https, unless the scheme is the same as in req.
//
// The credential is removed when the scheme or the host changes. Since each
// request is made from the previous one, it is not added back later.
func redirectRequest(req *http.Request, resp *http.Response) *http.Request {
	switch resp.StatusCode {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
	default:
		return nil
	}

	location := resp.Header.Get("Location")
	if location == "" {
		return nil
	}
	u, err := req.URL.Parse(location)
	if err != nil || u.Host == "" {
		return nil
	}
	if u.Scheme != "https" && u.Scheme != req.URL.Scheme {
		return nil
	}

	next := req.Clone(req.Context())
	next.URL = u
	next.Host = u.Host
	if u.Scheme != req.URL.Scheme || u.Host != req.URL.Host {
		next.Header.Del("Backlog-API-Key")
		next.Header.Del("Authorization")
	}

	return next
}

// CheckResponse validates an HTTP response and decodes API errors if present.
// When the WWW-Authenticate header carries a Bearer error (RFC 6750), the
// returned error is an *OAuthError wrapping the *APIResponseError.
// It closes the response body in error cases to avoid leaks.
func CheckResponse(r *http.Response) (*http.Response, error) {
	sc := r.StatusCode

	if 200 <= sc && sc <= 299 {
		if sc == http.StatusNoContent {
			if r.Body != nil {
				drainAndClose(r.Body)
			}
			return nil, nil
		}
		return r, nil
	}

	defer func() {
		if r.Body != nil {
			drainAndClose(r.Body)
		}
	}()

	e := &APIResponseError{StatusCode: sc, RateLimitStatus: ParseRateLimitStatus(r.Header)}

	if r.Body != nil {
		// A body that is not a JSON error response leaves Errors empty.
		_ = json.NewDecoder(r.Body).Decode(e)
	}

	if code, description, ok := parseBearerError(r.Header); ok {
		return nil, &OAuthError{Code: code, Description: description, Response: e}
	}

	return nil, e
}

var (
	// bearerChallenge matches a WWW-Authenticate value using the Bearer scheme,
	// allowing a stray leading quote.
	bearerChallenge = regexp.MustCompile(`(?i)^"?bearer\s`)
	// bearerParam matches an error or error_description attribute. The value is
	// captured as a quoted-string body (group 2) or a token (group 3).
	bearerParam = regexp.MustCompile(`(?i)[\s,](error|error_description)\s*=\s*(?:"((?:[^"\\]|\\.)*)"|([^\s,"]+))`)
	// quotedPair matches a backslash escape in a quoted-string.
	quotedPair = regexp.MustCompile(`\\(.)`)
)

// parseBearerError extracts the error and error_description attributes of a
// Bearer challenge in the WWW-Authenticate header (RFC 6750 Section 3).
// ok is false when no Bearer challenge with an error attribute is found.
func parseBearerError(header http.Header) (code, description string, ok bool) {
	for _, v := range header.Values("WWW-Authenticate") {
		v = strings.TrimSpace(v)
		if !bearerChallenge.MatchString(v) {
			continue
		}

		params := map[string]string{}
		for _, m := range bearerParam.FindAllStringSubmatch(v, -1) {
			params[strings.ToLower(m[1])] = quotedPair.ReplaceAllString(m[2], "$1") + m[3]
		}

		if params["error"] != "" {
			return params["error"], params["error_description"], true
		}
	}

	return "", "", false
}

// ParseRateLimitStatus parses the X-RateLimit-Limit, X-RateLimit-Remaining
// and X-RateLimit-Reset headers. It returns nil unless all three are present
// and are non-negative integers.
func ParseRateLimitStatus(header http.Header) *RateLimitStatus {
	limit, err := strconv.Atoi(strings.TrimSpace(header.Get("X-RateLimit-Limit")))
	if err != nil || limit < 0 {
		return nil
	}

	remaining, err := strconv.Atoi(strings.TrimSpace(header.Get("X-RateLimit-Remaining")))
	if err != nil || remaining < 0 {
		return nil
	}

	reset, err := strconv.ParseInt(strings.TrimSpace(header.Get("X-RateLimit-Reset")), 10, 64)
	if err != nil || reset < 0 {
		return nil
	}

	return &RateLimitStatus{Limit: limit, Remaining: remaining, Reset: reset}
}

// DecodeResponse decodes the JSON body of resp into v and closes the body.
// A nil resp (as returned by CheckResponse for 204 No Content) or a nil body
// has nothing to decode, so v is left untouched and nil is returned.
// When the body cannot be read or decoded, the error is a *DecodeError.
func DecodeResponse(resp *http.Response, v any) error {
	if resp == nil || resp.Body == nil {
		return nil
	}
	defer drainAndClose(resp.Body)

	if err := decodeJSON(resp.Body, v); err != nil {
		return newDecodeError(resp, err)
	}
	return nil
}

// DecodeCount decodes a JSON body of the form {"count": N} and returns N.
// It closes the body like DecodeResponse.
func DecodeCount(resp *http.Response) (int, error) {
	var v struct {
		Count int `json:"count"`
	}
	if err := DecodeResponse(resp, &v); err != nil {
		return 0, err
	}
	return v.Count, nil
}

// DiscardResponse drains and closes the body of resp without decoding it.
// It is for endpoints whose response carries no data, which normally answer
// 204 No Content: CheckResponse already closes that body and returns a nil
// resp, but a body sent with another 2xx status would otherwise stay open and
// keep the connection from being reused. A nil resp or a nil body is ignored.
func DiscardResponse(resp *http.Response) {
	if resp == nil || resp.Body == nil {
		return
	}
	drainAndClose(resp.Body)
}

// drainAndClose discards up to maxDrainBytes of the remaining body and closes
// it. json.Decoder stops reading at the end of the JSON value, before seeing
// EOF; net/http reuses a keep-alive connection only when the body was read to
// EOF before Close.
func drainAndClose(body io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, maxDrainBytes))
	_ = body.Close()
}

// DownloadResponse extracts FileData from a binary HTTP response.
// It parses the filename from Content-Disposition and the media type from Content-Type.
// The filename is reduced to its base name (see sanitizeFilename), since it is
// chosen by whoever uploaded the file.
// The caller is responsible for closing FileData.Body.
// A nil resp (as returned by CheckResponse for 204 No Content) has no file to
// download, so ErrNoContent is returned.
func DownloadResponse(resp *http.Response) (*model.FileData, error) {
	if resp == nil {
		return nil, ErrNoContent
	}

	filename := ""
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		_, params, err := mime.ParseMediaType(cd)
		if err == nil {
			filename = sanitizeFilename(params["filename"])
		}
	}

	contentType := ""
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		mediaType, _, err := mime.ParseMediaType(ct)
		if err == nil {
			contentType = mediaType
		}
	}

	return &model.FileData{
		Body:        resp.Body,
		Filename:    filename,
		ContentType: contentType,
	}, nil
}

// sanitizeFilename reduces name to its last path element, treating both "/"
// and "\" as separators regardless of the OS. It returns "" when no usable
// name remains, such as for "", ".", ".." or "/".
func sanitizeFilename(name string) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	switch name {
	case ".", "..", "/":
		return ""
	}

	return name
}
