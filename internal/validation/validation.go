// Package validation provides the argument validation used by the services of
// the root package and the internal packages they rely on: the Error and
// Errors types, and validators such as ProjectIDOrKey and DateFormat that
// return an *Error.
package validation

import "strings"

// Error represents an argument validation error.
type Error struct {
	target  string
	message string
	// reason is the part of message after "invalid <target>: ". It is set
	// only for errors created by Invalid, and lets WithTarget rebuild the
	// message for another target.
	reason string
}

// NewError returns an *Error for target, the name of the invalid argument,
// with the given message as is. Use Invalid to build a message in the
// standard form instead.
func NewError(target, message string) *Error {
	return &Error{
		target:  target,
		message: message,
	}
}

// Invalid returns an *Error for target with the message
// "invalid <target>: <reason>", such as "invalid count: must be between 1
// and 100".
func Invalid(target, reason string) *Error {
	return &Error{
		target:  target,
		message: "invalid " + target + ": " + reason,
		reason:  reason,
	}
}

// WithTarget returns a copy of e reported for target, the name of the
// argument as the caller wrote it. The message is rebuilt for target. An
// error not created by Invalid is returned as is, since its message has no
// part to replace.
func (e *Error) WithTarget(target string) *Error {
	if e.reason == "" {
		return e
	}
	return Invalid(target, e.reason)
}

// WithPrefix returns a copy of e whose message starts with prefix, such as
// the name of the option that failed: "WithCount: invalid count: ...".
func (e *Error) WithPrefix(prefix string) *Error {
	return &Error{
		target:  e.target,
		message: prefix + ": " + e.message,
		reason:  e.reason,
	}
}

// Target returns the name of the argument that failed validation.
func (e *Error) Target() string { return e.target }

// Message returns the validation error message.
func (e *Error) Message() string { return e.message }

// Error implements the error interface.
func (e *Error) Error() string { return e.message }

// Errors is a collection of Error values returned when
// multiple options fail validation simultaneously.
type Errors []*Error

// Error implements the error interface. It joins the messages of all errors
// with newlines.
func (es Errors) Error() string {
	msgs := make([]string, len(es))
	for i, e := range es {
		msgs[i] = e.Error()
	}
	return strings.Join(msgs, "\n")
}
