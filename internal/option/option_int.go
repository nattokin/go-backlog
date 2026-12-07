package option

import (
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithAssigneeID sets `assigneeId`.
// The value must be at least 1.
func WithAssigneeID(target string, id int) *Option {
	return positiveIntOption(ParamAssigneeID, target, id)
}

// WithCommentID sets `commentId`.
// The value must be at least 1.
func WithCommentID(target string, id int) *Option {
	return positiveIntOption(ParamCommentID, target, id)
}

// WithCount sets `count`. Valid range: 1–100.
func WithCount(target string, count int) *Option {
	return intRangeOption(ParamCount, target, count, 1, 100)
}

// WithSharedFileCount sets `count` for shared file list endpoints. Valid range: 1–1000.
func WithSharedFileCount(target string, count int) *Option {
	return intRangeOption(ParamCount, target, count, 1, 1000)
}

// WithFieldType sets `typeId`, the custom field type ID.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that custom field types added to the API later can be used.
func WithFieldType(target string, fieldType int) *Option {
	return positiveIntOption(ParamTypeID, target, fieldType)
}

// WithInitialShift sets `initialShift` for Date type custom fields.
func WithInitialShift(days int) *Option {
	return &Option{
		Type:    ParamInitialShift,
		SetFunc: setIntFunc(ParamInitialShift, days),
	}
}

// WithInitialValueType sets `initialValueType` for Date type custom fields.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that values added to the API later can be used.
func WithInitialValueType(target string, initialValueType int) *Option {
	return positiveIntOption(ParamInitialValueType, target, initialValueType)
}

// WithIssueID sets `issueId`.
// The value must be at least 1.
func WithIssueID(target string, id int) *Option {
	return positiveIntOption(ParamIssueID, target, id)
}

// WithIssueTypeID sets `issueTypeId`.
// The value must be at least 1.
func WithIssueTypeID(target string, id int) *Option {
	return positiveIntOption(ParamIssueTypeID, target, id)
}

// WithMaxID sets `maxId`.
// The value must be at least 1.
func WithMaxID(target string, id int) *Option {
	return positiveIntOption(ParamMaxID, target, id)
}

// WithMinID sets `minId`.
// The value must be at least 1.
func WithMinID(target string, id int) *Option {
	return positiveIntOption(ParamMinID, target, id)
}

// WithOffset sets `offset`.
// The value must not be negative.
func WithOffset(target string, offset int) *Option {
	return nonNegativeIntOption(ParamOffset, target, offset)
}

// WithParentChild sets `parentChild`.
// Only values that can never be valid (negative) are rejected; the upper bound is
// not checked so that values added to the API later can be used.
func WithParentChild(target string, parentChild int) *Option {
	return nonNegativeIntOption(ParamParentChild, target, parentChild)
}

// WithParentIssueID sets `parentIssueId`.
// The value must be at least 1.
func WithParentIssueID(target string, id int) *Option {
	return positiveIntOption(ParamParentIssueID, target, id)
}

// WithPriorityID sets `priorityId`.
// The value must be at least 1.
func WithPriorityID(target string, id int) *Option {
	return positiveIntOption(ParamPriorityID, target, id)
}

// WithPullRequestCommentID sets `pullRequestCommentId`.
// The value must be at least 1.
func WithPullRequestCommentID(target string, id int) *Option {
	return positiveIntOption(ParamPullRequestCommentID, target, id)
}

// WithPullRequestID sets `pullRequestId`.
// The value must be at least 1.
func WithPullRequestID(target string, id int) *Option {
	return positiveIntOption(ParamPullRequestID, target, id)
}

// WithResolutionID sets `resolutionId`.
// The value must be at least 0.
func WithResolutionID(target string, id int) *Option {
	return nonNegativeIntOption(ParamResolutionID, target, id)
}

// WithSenderID sets `senderId`.
// The value must be at least 1.
func WithSenderID(target string, id int) *Option {
	return positiveIntOption(ParamSenderID, target, id)
}

// WithStatusID sets `statusId`.
// The value must be at least 1.
func WithStatusID(target string, id int) *Option {
	return positiveIntOption(ParamStatusID, target, id)
}

// WithWikiID sets `wikiId`.
// The value must be at least 1.
func WithWikiID(target string, id int) *Option {
	return positiveIntOption(ParamWikiID, target, id)
}

// intRangeOption builds a *Option that validates an int is within [min, max].
func intRangeOption(paramType ParamType, target string, value, min, max int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.IntRange(target, value, min, max)
		},
		SetFunc: setIntFunc(paramType, value),
	}
}

// nonNegativeIntOption builds a *Option that validates an int is >= 0.
func nonNegativeIntOption(paramType ParamType, target string, value int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.NonNegativeInt(target, value)
		},
		SetFunc: setIntFunc(paramType, value),
	}
}

// positiveIntOption builds a *Option that validates an int is >= 1.
func positiveIntOption(paramType ParamType, target string, value int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.PositiveInt(target, value)
		},
		SetFunc: setIntFunc(paramType, value),
	}
}

func setIntFunc(key ParamType, value int) func(url.Values) error {
	return func(v url.Values) error {
		v.Set(key.Value(), strconv.Itoa(value))
		return nil
	}
}
