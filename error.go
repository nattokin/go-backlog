package backlog

import (
	"errors"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// errPrefix starts the message of every error created by this package, so
// that log lines show where an error came from. It is added only here, in the
// root package: internal errors carry no prefix, and every error they return
// passes through convertError before it reaches the caller.
const errPrefix = "backlog: "

// Error represents one of the individual error entries in a Backlog API response.
// It is used as an element of [APIResponseError.Errors] and is not an error itself.
type Error struct {
	// Message is the detailed error message from the API.
	Message  string
	Code     int
	MoreInfo string
}

// APIResponseError represents an error response from the Backlog API.
// Use [errors.As] to check whether a returned error is an *APIResponseError.
// When an OAuth 2.0 access token is rejected, the returned error is an
// [*OAuthError], which wraps *APIResponseError.
type APIResponseError struct {
	inner *client.APIResponseError
}

// Error implements the error interface.
func (e *APIResponseError) Error() string { return errPrefix + e.inner.Error() }

// StatusCode returns the HTTP status code of the error response.
func (e *APIResponseError) StatusCode() int { return e.inner.StatusCode }

// Errors returns the individual error entries in the response.
func (e *APIResponseError) Errors() []*Error {
	out := make([]*Error, len(e.inner.Errors))
	for i, ce := range e.inner.Errors {
		out[i] = &Error{
			Message:  ce.Message,
			Code:     ce.Code,
			MoreInfo: ce.MoreInfo,
		}
	}
	return out
}

// RateLimitStatus returns the rate limit status reported in the
// X-RateLimit-* response headers, or nil when the headers are missing or
// cannot be parsed. After a 429 response, use Reset to decide how long to wait.
func (e *APIResponseError) RateLimitStatus() *RateLimitStatus {
	return rateLimitStatusFromClient(e.inner.RateLimitStatus)
}

// RateLimitStatus represents the rate limit status of one request type
// (read, update, search or icon). The request type is not reported in the
// response headers; it is implied by the request.
type RateLimitStatus struct {
	// Limit is the maximum number of requests accepted per minute.
	Limit int
	// Remaining is the number of requests accepted until Reset.
	Remaining int
	// Reset is the time at which the request count is reset.
	Reset Timestamp
}

// rateLimitStatusFromClient converts the rate limit status parsed by the
// client, returning nil for nil.
func rateLimitStatusFromClient(rl *client.RateLimitStatus) *RateLimitStatus {
	if rl == nil {
		return nil
	}

	return &RateLimitStatus{
		Limit:     rl.Limit,
		Remaining: rl.Remaining,
		Reset:     Timestamp{time.Unix(rl.Reset, 0).UTC()},
	}
}

// OAuthError is returned when the Backlog API rejects an OAuth 2.0 access token
// sent by a Client created with [NewOAuthClient]. It carries the error details
// from the WWW-Authenticate response header (RFC 6750).
//
// To check whether authentication failed, use the status code (401).
// OAuthError wraps *APIResponseError, so [errors.As] works with either type.
// Authentication errors for an API key are returned as *APIResponseError;
// see [APIResponseError.Errors] for their details.
//
// Description is informational text from the API. Expired and invalid tokens
// share the same Code ("invalid_token"), so do not rely on Description to
// tell them apart.
type OAuthError struct {
	inner *client.OAuthError
	resp  *APIResponseError
}

// Error implements the error interface.
func (e *OAuthError) Error() string { return errPrefix + e.inner.Error() }

// Code returns the error code from the WWW-Authenticate header, such as "invalid_token".
func (e *OAuthError) Code() string { return e.inner.Code }

// Description returns the error description from the WWW-Authenticate header.
func (e *OAuthError) Description() string { return e.inner.Description }

// StatusCode returns the HTTP status code of the error response.
func (e *OAuthError) StatusCode() int { return e.inner.Response.StatusCode }

// Unwrap returns the underlying *APIResponseError.
func (e *OAuthError) Unwrap() error { return e.resp }

// UnsupportedOptionError is returned when a method does not support an
// option, that is, the [RequestOption.Type] of the option is not one of the
// types the method supports. No request is sent.
// For an option built by this package, the message names the option, such as
// "WithCount: option is not supported". A custom [RequestOption] has no name,
// so it is called "custom option" and its type is given, such as
// `custom option: option of type "content" is not supported`. The message
// does not list the supported options: the doc comment of each method lists
// them, and [UnsupportedOptionError.SupportedTypes] returns their types.
// Use [errors.As] to check whether a returned error is an *UnsupportedOptionError.
type UnsupportedOptionError struct {
	opt *option.UnsupportedError
}

// Error implements the error interface.
func (e *UnsupportedOptionError) Error() string { return errPrefix + e.opt.Error() }

// Type returns the type of the unsupported option, such as "keyword".
func (e *UnsupportedOptionError) Type() string { return e.opt.Option.Type.Value() }

// SupportedTypes returns the option types the method supports.
func (e *UnsupportedOptionError) SupportedTypes() []string {
	types := make([]string, len(e.opt.Supported))
	for i, t := range e.opt.Supported {
		types[i] = t.Value()
	}
	return types
}

// DuplicateOptionError is returned when two or more options passed to a
// method write the same request key, that is, they have the same
// [RequestOption.Key]. No request is sent.
// The message starts with the names of all the options with that key, such as
// "WithCount: option is specified more than once". A custom [RequestOption]
// is called "custom option". The request key is given only when it is needed
// to tell what is duplicated: at the end of the message for a custom field,
// such as "WithCustomFieldString, WithCustomFieldDate: option is specified
// more than once (customField_5)", and in the message when a custom option is
// involved, such as `WithCount, custom option: option key "count" is
// specified more than once`. [DuplicateOptionError.Key] always returns it.
//
// It reports a mistake in how the options are built, and only the first
// duplicated key is reported. When options are built from input, such as
// custom field IDs, check the input for duplicates beforehand to report them
// all.
//
// Use [errors.As] to check whether a returned error is a *DuplicateOptionError.
type DuplicateOptionError struct {
	opt *option.DuplicateError
}

// Error implements the error interface.
func (e *DuplicateOptionError) Error() string { return errPrefix + e.opt.Error() }

// Key returns the request key written by more than one option, such as
// "dueDate" or "customField_5".
func (e *DuplicateOptionError) Key() string { return e.opt.Key() }

// InvalidOptionError is returned when an option itself is invalid, such as a
// nil option being passed.
// Use [errors.As] to check whether a returned error is an *InvalidOptionError.
type InvalidOptionError struct {
	opt *option.InvalidError
}

// Error implements the error interface.
func (e *InvalidOptionError) Error() string { return errPrefix + e.opt.Error() }

// ValidationError is returned when an argument or an option fails validation
// (e.g. an empty string where a non-empty value is required).
// Its target is the name of the argument as written in Go, such as
// "projectID", or for an option the name of the option method's argument,
// such as "count" for [IssueOptionService.WithCount]. For an option built by
// this package, the message starts with the name of the option:
//
//	backlog: invalid projectID: must not be less than 1
//	backlog: WithCount: invalid count: must be between 1 and 100
//
// Use [errors.As] to check whether a returned error is a *ValidationError.
// The returned error joins one *ValidationError per failed argument or option,
// even when only one fails. [errors.As] finds only the first of them; to get
// all of them, use the Unwrap() []error method of the returned error.
type ValidationError struct {
	target  string
	message string
}

// NewValidationError creates a new ValidationError with the given target and message.
// target identifies the argument that failed validation, and message is used
// as is. Use this when implementing a custom [RequestOption] to return
// validation failures. To match the errors of this package, name the option
// at the start of message, such as "WithMyOption: invalid value: must not be
// empty".
func NewValidationError(target, message string) *ValidationError {
	return &ValidationError{target: target, message: message}
}

// Error implements the error interface.
func (e *ValidationError) Error() string { return errPrefix + e.message }

// Target returns the name of the argument that failed validation, as written
// in Go.
func (e *ValidationError) Target() string { return e.target }

// Message returns the validation error message, without the "backlog: "
// prefix that Error adds.
func (e *ValidationError) Message() string { return e.message }

// ConfigError is returned by [NewClient] and [NewOAuthClient] when the
// client configuration is invalid, such as a missing API key or access token,
// a malformed base URL or an invalid user agent set with [WithUserAgent].
// Use [errors.As] to check whether a returned error is a *ConfigError.
type ConfigError struct {
	inner *client.ConfigError
}

// Error implements the error interface.
func (e *ConfigError) Error() string { return errPrefix + e.inner.Error() }

// ErrNoContent is returned by download methods, such as
// [WikiAttachmentService.Download] and [ProjectService.Icon], when the API
// responds with 204 No Content, leaving no file to download.
// Use [errors.Is] to check whether a returned error is ErrNoContent.
var ErrNoContent = errors.New(errPrefix + "no content to download")

// convertError converts an error returned from internal packages into the
// corresponding root-package error type. This prevents internal types from
// leaking into the public API surface, and the Error methods of the root types
// add errPrefix. Errors that do not come from internal packages, such as those
// returned by the Doer, are returned unchanged.
func convertError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, client.ErrNoContent) {
		return ErrNoContent
	}

	switch e := err.(type) {
	case *client.OAuthError:
		return &OAuthError{inner: e, resp: &APIResponseError{inner: e.Response}}
	case *client.APIResponseError:
		return &APIResponseError{inner: e}
	case *option.UnsupportedError:
		return &UnsupportedOptionError{opt: e}
	case *option.DuplicateError:
		return &DuplicateOptionError{opt: e}
	case *option.InvalidError:
		return &InvalidOptionError{opt: e}
	case validation.Errors:
		converted := make([]error, len(e))
		for i, ve := range e {
			converted[i] = &ValidationError{target: ve.Target(), message: ve.Message()}
		}
		return errors.Join(converted...)
	case *client.ConfigError:
		return &ConfigError{inner: e}
	default:
		return err
	}
}
