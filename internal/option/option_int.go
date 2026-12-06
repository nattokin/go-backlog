package option

import (
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithAssigneeID sets `assigneeId`.
// The value must be at least 1.
func WithAssigneeID(id int) *Option {
	return positiveIntOption(ParamAssigneeID, id)
}

// WithCommentID sets `commentId`.
// The value must be at least 1.
func WithCommentID(id int) *Option {
	return positiveIntOption(ParamCommentID, id)
}

// WithCount sets `count`. Valid range: 1–100.
func WithCount(count int) *Option {
	return intRangeOption(ParamCount, count, 1, 100)
}

// WithSharedFileCount sets `count` for shared file list endpoints. Valid range: 1–1000.
func WithSharedFileCount(count int) *Option {
	return intRangeOption(ParamCount, count, 1, 1000)
}

// WithFieldType sets `typeId`, the custom field type ID.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that custom field types added to the API later can be used.
func WithFieldType(fieldType int) *Option {
	return positiveIntOption(ParamTypeID, fieldType)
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
func WithInitialValueType(initialValueType int) *Option {
	return positiveIntOption(ParamInitialValueType, initialValueType)
}

// WithIssueID sets `issueId`.
// The value must be at least 1.
func WithIssueID(id int) *Option {
	return positiveIntOption(ParamIssueID, id)
}

// WithIssueTypeID sets `issueTypeId`.
// The value must be at least 1.
func WithIssueTypeID(id int) *Option {
	return positiveIntOption(ParamIssueTypeID, id)
}

// WithMaxID sets `maxId`.
// The value must be at least 1.
func WithMaxID(id int) *Option {
	return positiveIntOption(ParamMaxID, id)
}

// WithMinID sets `minId`.
// The value must be at least 1.
func WithMinID(id int) *Option {
	return positiveIntOption(ParamMinID, id)
}

// WithOffset sets `offset`.
// The value must not be negative.
func WithOffset(offset int) *Option {
	return &Option{
		Type: ParamOffset,
		CheckFunc: func() *validation.Error {
			if offset < 0 {
				return validation.NewError(ParamOffset.Value(), "offset must not be negative")
			}
			return nil
		},
		SetFunc: setIntFunc(ParamOffset, offset),
	}
}

// WithParentChild sets `parentChild`.
// Only values that can never be valid (negative) are rejected; the upper bound is
// not checked so that values added to the API later can be used.
func WithParentChild(parentChild int) *Option {
	return nonNegativeIntOption(ParamParentChild, parentChild)
}

// WithParentIssueID sets `parentIssueId`.
// The value must be at least 1.
func WithParentIssueID(id int) *Option {
	return positiveIntOption(ParamParentIssueID, id)
}

// WithPriorityID sets `priorityId`.
// The value must be at least 1.
func WithPriorityID(id int) *Option {
	return positiveIntOption(ParamPriorityID, id)
}

// WithPullRequestCommentID sets `pullRequestCommentId`.
// The value must be at least 1.
func WithPullRequestCommentID(id int) *Option {
	return positiveIntOption(ParamPullRequestCommentID, id)
}

// WithPullRequestID sets `pullRequestId`.
// The value must be at least 1.
func WithPullRequestID(id int) *Option {
	return positiveIntOption(ParamPullRequestID, id)
}

// WithResolutionID sets `resolutionId`.
// The value must be at least 0.
func WithResolutionID(id int) *Option {
	return nonNegativeIntOption(ParamResolutionID, id)
}

// WithSenderID sets `senderId`.
// The value must be at least 1.
func WithSenderID(id int) *Option {
	return positiveIntOption(ParamSenderID, id)
}

// WithStatusID sets `statusId`.
// The value must be at least 1.
func WithStatusID(id int) *Option {
	return positiveIntOption(ParamStatusID, id)
}

// WithWikiID sets `wikiId`.
// The value must be at least 1.
func WithWikiID(id int) *Option {
	return positiveIntOption(ParamWikiID, id)
}

// intRangeOption builds a *Option that validates an int is within [min, max].
func intRangeOption(paramType ParamType, value, min, max int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.IntRange(paramType.Value(), value, min, max)
		},
		SetFunc: setIntFunc(paramType, value),
	}
}

// nonNegativeIntOption builds a *Option that validates an int is >= 0.
func nonNegativeIntOption(paramType ParamType, value int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.NonNegativeInt(paramType.Value(), value)
		},
		SetFunc: setIntFunc(paramType, value),
	}
}

// positiveIntOption builds a *Option that validates an int is >= 1.
func positiveIntOption(paramType ParamType, value int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.PositiveInt(paramType.Value(), value)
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
