package option

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithActivityTypeIDs sets `activityTypeId[]` for activity list endpoints.
// typeIDs must not be empty. Only values that can never be valid (less than 1) are
// rejected; the upper bound is not checked so that activity types added to the API
// later can be used.
func WithActivityTypeIDs(target string, typeIDs []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamActivityTypeIDs, target, typeIDs)
}

// WithWebhookActivityTypeIDs sets `activityTypeIds[]` for the Add/Update Webhook endpoints.
// typeIDs must not be empty. Only values that can never be valid (less than 1) are
// rejected; the upper bound is not checked so that activity types added to the API
// later can be used.
func WithWebhookActivityTypeIDs(target string, typeIDs []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamWebhookActivityTypeIDs, target, typeIDs)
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
// items must not be empty, and must not contain empty strings.
func WithItems(target string, items []string) *Option {
	return &Option{
		Type: ParamItems,
		CheckFunc: func() *validation.Error {
			if len(items) == 0 {
				return validation.Invalid(target, "must not be empty")
			}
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
// ids must not be empty, and each ID must be at least 1.
func WithProjectIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamProjectIDs, target, ids)
}

// WithIssueTypeIDs sets `issueTypeId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithIssueTypeIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamIssueTypeIDs, target, ids)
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
// ids must not be empty, and each ID must be at least 1.
func WithIssueIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamIssueIDs, target, ids)
}

// WithNotifiedUserIDs sets `notifiedUserId[]`.
// Each ID must be at least 1.
func WithNotifiedUserIDs(target string, ids []int) *Option {
	return positiveIntSliceOption(ParamNotifiedUserIDs, target, ids)
}

// WithStatusIDs sets `statusId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithStatusIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamStatusIDs, target, ids)
}

// WithPriorityIDs sets `priorityId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithPriorityIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamPriorityIDs, target, ids)
}

// WithAssigneeIDs sets `assigneeId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithAssigneeIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamAssigneeIDs, target, ids)
}

// WithCreatedUserIDs sets `createdUserId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithCreatedUserIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamCreatedUserIDs, target, ids)
}

// WithResolutionIDs sets `resolutionId[]`.
// ids must not be empty, and each ID must be at least 0.
func WithResolutionIDs(target string, ids []int) *Option {
	return nonEmptyNonNegativeIntSliceOption(ParamResolutionIDs, target, ids)
}

// WithIDs sets `id[]`.
// ids must not be empty, and each ID must be at least 1.
func WithIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamIDs, target, ids)
}

// WithParentIssueIDs sets `parentIssueId[]`.
// ids must not be empty, and each ID must be at least 1.
func WithParentIssueIDs(target string, ids []int) *Option {
	return nonEmptyPositiveIntSliceOption(ParamParentIssueIDs, target, ids)
}

// nonEmptyNonNegativeIntSliceOption is like nonEmptyPositiveIntSliceOption, but
// accepts 0.
func nonEmptyNonNegativeIntSliceOption(paramType ParamType, target string, values []int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			if ve := validation.NonEmptyInts(target, values); ve != nil {
				return ve
			}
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

// positiveIntSliceOption accepts an empty slice, which sends nothing. Use it only
// when an empty slice has a clear meaning, such as notifying nobody.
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
