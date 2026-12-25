package backlog

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// RequestOption defines a common interface for all option types.
// It allows unified validation and application handling across different request-level options.
// Callers can implement this interface to provide custom options (e.g. for mocking in tests).
//
// The With options build the request, and the doc comment of each method
// lists the ones it accepts. Options that do not change the request, such
// as [OptionService.CaptureHeader], are accepted by every method. The doc
// comment of each method points to [OptionService] instead of listing them.
//
// A method applies its options in three steps, and sends no request if any
// step fails:
//
//  1. For every option, it checks that the method supports its Type and that
//     no other option has the same Key. An option with an empty Type or Key
//     skips that check.
//  2. It calls Check on every option and collects the validation errors.
//  3. Only when every check passes, it calls Set on every option.
type RequestOption interface {
	// Type returns the type of the API parameter the option sets, such as
	// "keyword", "categoryId[]" or "customField". If the method does not
	// support it, the method returns an *UnsupportedOptionError.
	//
	// An option that clears a field, such as
	// [IssueOptionService.WithoutAssignee], has a type of its own, such as
	// "_clearAssigneeId", because a method that sets a field may not clear it.
	// In the same way, an option that filters issues by a custom field, such as
	// [IssueOptionService.WithCustomFieldFilterKeyword], has the type
	// "_filterCustomField".
	//
	// An option that returns an empty string is accepted by every method.
	// A custom option can use it to send a parameter that a method does not
	// list yet; it is then up to the option not to break the request, such
	// as by overwriting a parameter that the method sets from its arguments.
	Type() string
	// Key returns the request key the option writes. It is the same as Type
	// for most options, but can differ, such as "customField_5" for an option
	// of type "customField", or "assigneeId" for one of type
	// "_clearAssigneeId". If two options have the same key, the method returns
	// a *DuplicateOptionError.
	//
	// An option that returns an empty string is not checked for duplicates.
	Key() string
	// Check validates the option's value and returns nil if it is valid.
	// Validation errors from all options are collected and returned together;
	// use [NewValidationError] to create one.
	Check() *ValidationError
	// Set writes the option's value to the request parameters. If Set returns
	// an error, the method returns it without sending a request.
	Set(url.Values) error
}

// requestOption is the internal implementation of RequestOption that wraps
// a *option.Option, converting *validation.Error to *ValidationError.
type requestOption struct {
	opt *option.Option
}

func (o *requestOption) Type() string { return o.opt.Type.Value() }
func (o *requestOption) Key() string  { return o.opt.Key() }
func (o *requestOption) Check() *ValidationError {
	if ve := o.opt.Check(); ve != nil {
		return &ValidationError{target: ve.Target(), message: ve.Message()}
	}
	return nil
}
func (o *requestOption) Set(v url.Values) error { return o.opt.Set(v) }

// ──────────────────────────────────────────────────────────────
//  OptionService
// ──────────────────────────────────────────────────────────────

// OptionService provides the options accepted by every method, such as
// [OptionService.CaptureHeader]. Use it through [Client.Option].
type OptionService struct{}

// CaptureHeader returns an option that stores the headers of the response to
// the call in h. Every method accepts it.
//
// CaptureHeader clears h at once, so h does not keep the headers of a previous
// call when this one fails without a response. Create the option for each call:
// an option that is used again does not clear h until a response is received.
//
// The headers are stored for an error response too, so they can be read
// when the method returns an [*APIResponseError]. They are not stored when
// no response is received. With an iterator, such as the one returned by
// [IssueService.All], h holds the headers of the last page fetched.
//
// When a download is redirected, h holds the headers of the response from
// Backlog, so the rate limit status can be read as usual, and h.Redirects holds
// the headers of the responses that follow. They are stored even when a later
// request fails. If a [Doer] set with [WithDoer] follows redirects itself, h
// holds the headers of the last response, and h.Redirects is nil.
//
// h must not be nil. Unlike the With options, which build the request,
// CaptureHeader does not change the request. It stores nothing when wrapped in
// a custom [RequestOption].
func (s *OptionService) CaptureHeader(h *ResponseHeader) RequestOption {
	var store, storeRedirect func(http.Header)
	if h != nil {
		*h = ResponseHeader{}
		store = func(header http.Header) { *h = ResponseHeader{Header: header} }
		storeRedirect = func(header http.Header) { h.Redirects = append(h.Redirects, header) }
	}
	return &requestOption{opt: option.CaptureHeader("h", store, storeRedirect).SetName("CaptureHeader")}
}

// CaptureRawJSON returns an option that stores the JSON body of the response
// to the call in raw. Every method accepts it.
//
// CaptureRawJSON sets raw to nil at once, so raw does not keep the JSON of a
// previous call when this one fails. Create the option for each call: an option
// that is used again does not clear raw when the method rejects its arguments or
// options, such as with a [*ValidationError].
//
// It is for reading what the library does not decode into its types, such as
// keys that the API returns but the types do not have yet. raw holds the body
// of a successful response that the method decodes as JSON. raw is nil
// when the method decodes no JSON, such as for a download or a response with
// no body, and when the API returns an error response, whose errors the
// returned [*APIResponseError] holds, or no response is received. With an
// iterator, such as the one returned by [IssueService.All], raw holds the
// JSON of the last page fetched.
//
// raw must not be nil. Like [OptionService.CaptureHeader], CaptureRawJSON does
// not change the request. It stores nothing when wrapped in a custom
// [RequestOption].
func (s *OptionService) CaptureRawJSON(raw *json.RawMessage) RequestOption {
	var store func(json.RawMessage)
	if raw != nil {
		*raw = nil
		store = func(v json.RawMessage) { *raw = v }
	}
	return &requestOption{opt: option.CaptureRawJSON("raw", store).SetName("CaptureRawJSON")}
}

// ──────────────────────────────────────────────────────────────
//  ActivityOptionService
// ──────────────────────────────────────────────────────────────

// ActivityOptionService provides option builders for activity list operations.
type ActivityOptionService struct{}

// WithActivityTypeIDs filters activities by type.
// Use the [ActivityType] constants; other positive values are sent to the API as is.
// activityTypes must not be empty.
func (s *ActivityOptionService) WithActivityTypeIDs(activityTypes []ActivityType) RequestOption {
	return &requestOption{opt: option.WithActivityTypeIDs("activityTypes", toInts(activityTypes)).SetName("WithActivityTypeIDs")}
}

// WithIDAfter filters to the activities whose ID is greater than id. The
// activity with this ID is not returned. The value must be at least 1. It
// sets the minId parameter of the API.
func (s *ActivityOptionService) WithIDAfter(id int) RequestOption {
	return &requestOption{opt: option.WithMinID("id", id).SetName("WithIDAfter")}
}

// WithIDBefore filters to the activities whose ID is less than id. The
// activity with this ID is not returned. The value must be at least 1. It
// sets the maxId parameter of the API.
func (s *ActivityOptionService) WithIDBefore(id int) RequestOption {
	return &requestOption{opt: option.WithMaxID("id", id).SetName("WithIDBefore")}
}

// WithCount sets the number of activities to retrieve (1-100). The API
// returns up to 20 if this option is not passed.
func (s *ActivityOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *ActivityOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newOptionService() *OptionService {
	return &OptionService{}
}

func newActivityOptionService() *ActivityOptionService {
	return &ActivityOptionService{}
}

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

// toInnerOptions converts a slice of RequestOption to []*option.Option.
// A nil RequestOption is passed through as a nil *option.Option so that
// the internal layer can detect it and return InvalidOptionError.
func toInnerOptions(opts []RequestOption) []*option.Option {
	innerOpts := make([]*option.Option, len(opts))
	for i, o := range opts {
		if o == nil {
			innerOpts[i] = nil
			continue
		}
		innerOpts[i] = toInnerOption(o)
	}
	return innerOpts
}

// toInts converts a slice of an integer-based enum type, such as ActivityType,
// to the []int taken by the internal options.
func toInts[T ~int](values []T) []int {
	ints := make([]int, len(values))
	for i, v := range values {
		ints[i] = int(v)
	}
	return ints
}

// toInnerOption converts a backlog.RequestOption to *option.Option so it
// can be applied with option.Apply. A nil opt gives nil, which
// option.Apply reports as an InvalidOptionError.
func toInnerOption(opt RequestOption) *option.Option {
	if opt == nil {
		return nil
	}
	if ro, ok := opt.(*requestOption); ok {
		// An option built by this package keeps its name, so that its errors
		// name the option.
		return ro.opt
	}
	return &option.Option{
		Type:    option.ParamType(opt.Type()),
		KeyFunc: opt.Key,
		CheckFunc: func() *validation.Error {
			if ve := opt.Check(); ve != nil {
				return validation.NewError(ve.Target(), ve.Message())
			}
			return nil
		},
		SetFunc: opt.Set,
	}
}
