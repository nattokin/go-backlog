package backlog

import (
	"net/url"

	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// RequestOption defines a common interface for all option types.
// It allows unified validation and application handling across different request-level options.
// Callers can implement this interface to provide custom options (e.g. for mocking in tests).
//
// A method applies its options in three steps, and sends no request if any
// step fails:
//
//  1. For every option, it checks that the method supports its Type and that
//     no other option has the same Key.
//  2. It calls Check on every option and collects the validation errors.
//  3. Only when every check passes, it calls Set on every option.
type RequestOption interface {
	// Type returns the type of the API parameter the option sets, such as
	// "keyword", "categoryId[]" or "customField". If the method does not
	// support it, the method returns an *UnsupportedOptionError.
	Type() string
	// Key returns the request key the option writes. It is the same as Type
	// for most options, but can differ, such as "customField_5" for an option
	// of type "customField". If two options have the same key, the method
	// returns a *DuplicateOptionError.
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

// newOption returns the RequestOption built by the option method name, such
// as "WithCount", from opt. arg is the name of the method's argument, such as
// "count": validation errors are reported for it, and their messages start
// with name. Leave arg empty for a method with no argument, or with several
// arguments whose option reports the failing one itself.
func newOption(name, arg string, opt *option.Option) RequestOption {
	opt.Name = name
	opt.Arg = arg
	return &requestOption{opt: opt}
}

// argOption returns opt, built from the fixed argument arg of a method, such
// as "perPage", so that its validation errors are reported for arg.
func argOption(arg string, opt *option.Option) *option.Option {
	opt.Arg = arg
	return opt
}

// ──────────────────────────────────────────────────────────────
//  ActivityOptionService
// ──────────────────────────────────────────────────────────────

// ActivityOptionService provides option builders for activity list operations.
type ActivityOptionService struct{}

// WithActivityTypeIDs filters activities by type.
// Use the [ActivityType] constants; other positive values are sent to the API as is.
func (s *ActivityOptionService) WithActivityTypeIDs(activityTypes []ActivityType) RequestOption {
	return newOption("WithActivityTypeIDs", "activityTypes", option.WithActivityTypeIDs(toInts(activityTypes)))
}

// WithMinID filters activities whose ID is greater than or equal to id.
func (s *ActivityOptionService) WithMinID(id int) RequestOption {
	return newOption("WithMinID", "id", option.WithMinID(id))
}

// WithMaxID filters activities whose ID is less than or equal to id.
func (s *ActivityOptionService) WithMaxID(id int) RequestOption {
	return newOption("WithMaxID", "id", option.WithMaxID(id))
}

// WithCount sets the number of activities to retrieve (1-100).
func (s *ActivityOptionService) WithCount(count int) RequestOption {
	return newOption("WithCount", "count", option.WithCount(count))
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *ActivityOptionService) WithOrder(order Order) RequestOption {
	return newOption("WithOrder", "order", option.WithOrder(string(order)))
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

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
		// An option built by this package keeps its name and argument, so
		// that its errors are reported in the caller's terms.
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
