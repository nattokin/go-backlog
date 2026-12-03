package option

import (
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// WithAssigneeID sets `assigneeId`.
// The value must be at least 1.
func (s *OptionService) WithAssigneeID(id int) *APIParamOption {
	return positiveIntOption(ParamAssigneeID, id)
}

// WithCommentID sets `commentId`.
// The value must be at least 1.
func (s *OptionService) WithCommentID(id int) *APIParamOption {
	return positiveIntOption(ParamCommentID, id)
}

// WithCount sets `count`. Valid range: 1–100.
func (s *OptionService) WithCount(count int) *APIParamOption {
	return intRangeOption(ParamCount, count, 1, 100)
}

// WithSharedFileCount sets `count` for shared file list endpoints. Valid range: 1–1000.
func (s *OptionService) WithSharedFileCount(count int) *APIParamOption {
	return intRangeOption(ParamCount, count, 1, 1000)
}

// WithFieldType sets `typeId`, the custom field type ID.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that custom field types added to the API later can be used.
func (s *OptionService) WithFieldType(fieldType int) *APIParamOption {
	return positiveIntOption(ParamTypeID, fieldType)
}

// WithInitialShift sets `initialShift` for Date type custom fields.
func (s *OptionService) WithInitialShift(days int) *APIParamOption {
	return &APIParamOption{
		Type:    ParamInitialShift,
		SetFunc: setIntFunc(ParamInitialShift, days),
	}
}

// WithInitialValueType sets `initialValueType` for Date type custom fields.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that values added to the API later can be used.
func (s *OptionService) WithInitialValueType(initialValueType int) *APIParamOption {
	return positiveIntOption(ParamInitialValueType, initialValueType)
}

// WithIssueID sets `issueId`.
// The value must be at least 1.
func (s *OptionService) WithIssueID(id int) *APIParamOption {
	return positiveIntOption(ParamIssueID, id)
}

// WithIssueTypeID sets `issueTypeId`.
// The value must be at least 1.
func (s *OptionService) WithIssueTypeID(id int) *APIParamOption {
	return positiveIntOption(ParamIssueTypeID, id)
}

// WithMaxID sets `maxId`.
// The value must be at least 1.
func (s *OptionService) WithMaxID(id int) *APIParamOption {
	return positiveIntOption(ParamMaxID, id)
}

// WithMinID sets `minId`.
// The value must be at least 1.
func (s *OptionService) WithMinID(id int) *APIParamOption {
	return positiveIntOption(ParamMinID, id)
}

// WithOffset sets `offset`.
// The value must not be negative.
func (s *OptionService) WithOffset(offset int) *APIParamOption {
	return &APIParamOption{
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
func (s *OptionService) WithParentChild(parentChild int) *APIParamOption {
	return nonNegativeIntOption(ParamParentChild, parentChild)
}

// WithParentIssueID sets `parentIssueId`.
// The value must be at least 1.
func (s *OptionService) WithParentIssueID(id int) *APIParamOption {
	return positiveIntOption(ParamParentIssueID, id)
}

// WithPriorityID sets `priorityId`.
// The value must be at least 1.
func (s *OptionService) WithPriorityID(id int) *APIParamOption {
	return positiveIntOption(ParamPriorityID, id)
}

// WithPullRequestCommentID sets `pullRequestCommentId`.
// The value must be at least 1.
func (s *OptionService) WithPullRequestCommentID(id int) *APIParamOption {
	return positiveIntOption(ParamPullRequestCommentID, id)
}

// WithPullRequestID sets `pullRequestId`.
// The value must be at least 1.
func (s *OptionService) WithPullRequestID(id int) *APIParamOption {
	return positiveIntOption(ParamPullRequestID, id)
}

// WithResolutionID sets `resolutionId`.
// The value must be at least 0.
func (s *OptionService) WithResolutionID(id int) *APIParamOption {
	return nonNegativeIntOption(ParamResolutionID, id)
}

// WithRoleType sets `roleType`.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that values added to the API later can be used.
func (s *OptionService) WithRoleType(roleType int) *APIParamOption {
	return positiveIntOption(ParamRoleType, roleType)
}

// WithSenderID sets `senderId`.
// The value must be at least 1.
func (s *OptionService) WithSenderID(id int) *APIParamOption {
	return positiveIntOption(ParamSenderID, id)
}

// WithStatusID sets `statusId`.
// The value must be at least 1.
func (s *OptionService) WithStatusID(id int) *APIParamOption {
	return positiveIntOption(ParamStatusID, id)
}

// WithWikiID sets `wikiId`.
// The value must be at least 1.
func (s *OptionService) WithWikiID(id int) *APIParamOption {
	return positiveIntOption(ParamWikiID, id)
}

// intRangeOption builds a *APIParamOption that validates an int is within [min, max].
func intRangeOption(paramType APIParamOptionType, value, min, max int) *APIParamOption {
	return &APIParamOption{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validate.ValidateIntRange(paramType.Value(), value, min, max)
		},
		SetFunc: setIntFunc(paramType, value),
	}
}

// nonNegativeIntOption builds a *APIParamOption that validates an int is >= 0.
func nonNegativeIntOption(paramType APIParamOptionType, value int) *APIParamOption {
	return &APIParamOption{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validate.ValidateNonNegativeInt(paramType.Value(), value)
		},
		SetFunc: setIntFunc(paramType, value),
	}
}

// positiveIntOption builds a *APIParamOption that validates an int is >= 1.
func positiveIntOption(paramType APIParamOptionType, value int) *APIParamOption {
	return &APIParamOption{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validate.ValidatePositiveInt(paramType.Value(), value)
		},
		SetFunc: setIntFunc(paramType, value),
	}
}

func setIntFunc(key APIParamOptionType, value int) func(url.Values) error {
	return func(v url.Values) error {
		v.Set(key.Value(), strconv.Itoa(value))
		return nil
	}
}
