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
func WithActivityTypeIDs(typeIDs []int) *Option {
	return positiveIntSliceOption(ParamActivityTypeIDs, "activityTypeIds", typeIDs)
}

// WithWebhookActivityTypeIDs sets `activityTypeIds[]` for the Add/Update Webhook endpoints.
// Only values that can never be valid (less than 1) are rejected; the upper bound is
// not checked so that activity types added to the API later can be used.
func WithWebhookActivityTypeIDs(typeIDs []int) *Option {
	return positiveIntSliceOption(ParamWebhookActivityTypeIDs, "activityTypeIds", typeIDs)
}

// WithApplicableIssueTypeIDs sets `applicableIssueTypes[]`.
// Each ID must be at least 1.
func WithApplicableIssueTypeIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamApplicableIssueTypeIDs, "applicableIssueTypes", ids)
}

// WithAttachmentIDs sets `attachmentId[]`.
// Each ID must be at least 1.
func WithAttachmentIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamAttachmentIDs, "attachmentId", ids)
}

// WithIssueExpand sets `expand[]` for the issue list endpoints.
// Only empty or whitespace-only elements are rejected; the known expansion fields are not
// checked so that values added to the API later can be used.
func WithIssueExpand(expands []string) *Option {
	return &Option{
		Type: ParamExpand,
		CheckFunc: func() *validation.Error {
			for _, expand := range expands {
				if ve := validation.NonEmptyString(ParamExpand.Value(), expand); ve != nil {
					return ve
				}
			}
			return nil
		},
		SetFunc: addStringFunc(ParamExpand, expands),
	}
}

// WithItems sets `items[]` for List type custom fields.
func WithItems(items []string) *Option {
	return &Option{
		Type: ParamItems,
		CheckFunc: func() *validation.Error {
			for i, item := range items {
				if item == "" {
					return validation.NewError(ParamItems.Value(), fmt.Sprintf("items[%d] must not be empty", i))
				}
			}
			return nil
		},
		SetFunc: addStringFunc(ParamItems, items),
	}
}

// WithProjectIDs sets `projectId[]`.
// Each ID must be at least 1.
func WithProjectIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamProjectIDs, "projectId", ids)
}

// WithIssueTypeIDs sets `issueTypeId[]`.
// Each ID must be at least 1.
func WithIssueTypeIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamIssueTypeIDs, "issueTypeId", ids)
}

// WithCategoryIDs sets `categoryId[]`.
// Each ID must be at least 1.
func WithCategoryIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamCategoryIDs, "categoryId", ids)
}

// WithVersionIDs sets `versionId[]`.
// Each ID must be at least 1.
func WithVersionIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamVersionIDs, "versionId", ids)
}

// WithMilestoneIDs sets `milestoneId[]`.
// Each ID must be at least 1.
func WithMilestoneIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamMilestoneIDs, "milestoneId", ids)
}

// WithIssueIDs sets `issueId[]`.
// Each ID must be at least 1.
func WithIssueIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamIssueIDs, "issueId", ids)
}

// WithNotifiedUserIDs sets `notifiedUserId[]`.
// Each ID must be at least 1.
func WithNotifiedUserIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamNotifiedUserIDs, "notifiedUserId", ids)
}

// WithStatusIDs sets `statusId[]`.
// Each ID must be at least 1.
func WithStatusIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamStatusIDs, "statusId", ids)
}

// WithPriorityIDs sets `priorityId[]`.
// Each ID must be at least 1.
func WithPriorityIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamPriorityIDs, "priorityId", ids)
}

// WithAssigneeIDs sets `assigneeId[]`.
// Each ID must be at least 1.
func WithAssigneeIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamAssigneeIDs, "assigneeId", ids)
}

// WithCreatedUserIDs sets `createdUserId[]`.
// Each ID must be at least 1.
func WithCreatedUserIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamCreatedUserIDs, "createdUserId", ids)
}

// WithResolutionIDs sets `resolutionId[]`.
// Each ID must be at least 0.
func WithResolutionIDs(ids []int) *Option {
	return nonNegativeIntSliceOption(ParamResolutionIDs, "resolutionId", ids)
}

// WithIDs sets `id[]`.
// Each ID must be at least 1.
func WithIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamIDs, "id", ids)
}

// WithParentIssueIDs sets `parentIssueId[]`.
// Each ID must be at least 1.
func WithParentIssueIDs(ids []int) *Option {
	return positiveIntSliceOption(ParamParentIssueIDs, "parentIssueId", ids)
}

func nonNegativeIntSliceOption(paramType ParamType, paramName string, values []int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.NonNegativeInts(paramName, values)
		},
		SetFunc: addIntFunc(paramType, values),
	}
}

func positiveIntSliceOption(paramType ParamType, paramName string, values []int) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.PositiveInts(paramName, values)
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
