package option

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithActivityTypeIDs sets `activityTypeId[]` for activity list endpoints.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that activity types added to the API later can be used.
func WithActivityTypeIDs(target string, typeIDs []int) *Option {
	return positiveIntSliceOption(ParamActivityTypeIDs, target, typeIDs)
}

// WithWebhookActivityTypeIDs sets `activityTypeIds[]` for the Add/Update Webhook endpoints.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that activity types added to the API later can be used.
func WithWebhookActivityTypeIDs(target string, typeIDs []int) *Option {
	return positiveIntSliceOption(ParamWebhookActivityTypeIDs, target, typeIDs)
}

// WithApplicableIssueTypeIDs sets `applicableIssueTypes[]`.
// ids must not be empty, and each ID must be at least 1.
func WithApplicableIssueTypeIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamApplicableIssueTypeIDs, target, ids)
}

// WithAttachmentIDs sets `attachmentId[]`.
// Each ID must be at least 1.
func WithAttachmentIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamAttachmentIDs, target, ids)
}

// WithIssueExpand sets `expand[]` for the issue list endpoints.
// Only empty or whitespace-only elements are rejected; the known expansion fields are not
// checked so that values added to the API later can be used.
func WithIssueExpand(target string, expands []string) *Option {
	return &Option{
		Type: ParamExpand,
		CheckFunc: func() *validation.Error {
			for _, expand := range expands {
				if ve := validation.NonEmptyString(target, expand); ve != nil {
					return ve
				}
			}
			return nil
		},
		SetFunc: addStringFunc(ParamExpand, expands),
	}
}

// WithItems sets `items[]` for List type custom fields.
func WithItems(target string, items []string) *Option {
	return &Option{
		Type: ParamItems,
		CheckFunc: func() *validation.Error {
			for i, item := range items {
				if item == "" {
					return validation.Invalid(target, fmt.Sprintf("element %d must not be empty", i))
				}
			}
			return nil
		},
		SetFunc: addStringFunc(ParamItems, items),
	}
}

// WithProjectIDs sets `projectId[]`.
// Each ID must be at least 1.
func WithProjectIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamProjectIDs, target, ids)
}

// WithIssueTypeIDs sets `issueTypeId[]`.
// Each ID must be at least 1.
func WithIssueTypeIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamIssueTypeIDs, target, ids)
}

// WithCategoryIDs sets `categoryId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithCategoryIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamCategoryIDs, target, ids)
}

// WithVersionIDs sets `versionId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithVersionIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamVersionIDs, target, ids)
}

// WithMilestoneIDs sets `milestoneId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithMilestoneIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamMilestoneIDs, target, ids)
}

// WithIssueIDs sets `issueId[]`.
// Each ID must be at least 1.
func WithIssueIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamIssueIDs, target, ids)
}

// WithNotifiedUserIDs sets `notifiedUserId[]`.
// Each ID must be at least 1.
func WithNotifiedUserIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamNotifiedUserIDs, target, ids)
}

// WithStatusIDs sets `statusId[]`.
// Each ID must be at least 1.
func WithStatusIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamStatusIDs, target, ids)
}

// WithPriorityIDs sets `priorityId[]`.
// Each ID must be at least 1.
func WithPriorityIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamPriorityIDs, target, ids)
}

// WithAssigneeIDs sets `assigneeId[]`.
// Each ID must be at least 1.
func WithAssigneeIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamAssigneeIDs, target, ids)
}

// WithCreatedUserIDs sets `createdUserId[]`.
// Each ID must be at least 1.
func WithCreatedUserIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamCreatedUserIDs, target, ids)
}

// WithResolutionIDs sets `resolutionId[]`.
// Each ID must be at least 0.
func WithResolutionIDs(target string, ids []int) *Option {
	return nonNegativeIntSliceOption(ParamResolutionIDs, target, ids)
}

// WithIDs sets `id[]`.
// Each ID must be at least 1.
func WithIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamIDs, target, ids)
}

// WithParentIssueIDs sets `parentIssueId[]`.
// Each ID must be at least 1.
func WithParentIssueIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamParentIssueIDs, target, ids)
}

func nonNegativeIntSliceOption(paramType ParamType, target string, values []int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.NonNegativeInts(target, values)
		},
		SetFunc: addIntFunc(paramType, values),
	}
}

// nonEmptyPositiveIntSliceOption is like positiveIntSliceOption, but rejects an
// empty slice, which would otherwise send nothing without an error.
func nonEmptyPositiveIntSliceOption(paramType ParamType, target string, values []int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			if ve := validation.NonEmptyInts(target, values); ve != nil {
				return ve
			}
			return validation.PositiveInts(target, values)
		},
		SetFunc: addIntFunc(paramType, values),
	}
}

func positiveIntSliceOption(paramType ParamType, target string, values []int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.PositiveInts(target, values)
		},
		SetFunc: addIntFunc(paramType, values),
	}
}

func addIntFunc(key ParamType, values []int) func(url.Values) error {
	return func(v url.Values) error {
		for _, val := range values {
			v.Add(key.Value(), strconv.Itoa(val))
		}
		return nil
	}
}

func addStringFunc(key ParamType, values []string) func(url.Values) error {
	return func(v url.Values) error {
		for _, val := range values {
			v.Add(key.Value(), val)
		}
		return nil
	}
}
