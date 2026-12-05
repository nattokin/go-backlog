package backlog

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// IssueOptionService provides a domain-specific set of option builders
// for operations within the IssueService.
type IssueOptionService struct {
	base *option.OptionService
}

// WithActualHours sets the actual hours of the issue.
func (s *IssueOptionService) WithActualHours(hours float64) RequestOption {
	return &requestOption{opt: s.base.WithActualHours(hours)}
}

// WithAssigneeID sets the ID of the user assigned to the issue.
func (s *IssueOptionService) WithAssigneeID(id int) RequestOption {
	return &requestOption{opt: s.base.WithAssigneeID(id)}
}

// WithAssigneeIDs filters issues by assignee user IDs.
func (s *IssueOptionService) WithAssigneeIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithAssigneeIDs(ids)}
}

// WithAttachment filters to include only issues with attachments.
func (s *IssueOptionService) WithAttachment(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithAttachment(enabled)}
}

// WithAttachmentIDs sets the IDs of the attachments to attach to the issue.
func (s *IssueOptionService) WithAttachmentIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithAttachmentIDs(ids)}
}

// WithCategoryIDs filters issues by category IDs.
func (s *IssueOptionService) WithCategoryIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithCategoryIDs(ids)}
}

// WithComment sets the comment added along with the issue update.
func (s *IssueOptionService) WithComment(comment string) RequestOption {
	return &requestOption{opt: s.base.WithComment(comment)}
}

// WithCount sets the number of issues to retrieve (1-100).
func (s *IssueOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithCreatedSince filters issues created on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithCreatedSince(date string) RequestOption {
	return &requestOption{opt: s.base.WithCreatedSince(date)}
}

// WithCreatedUntil filters issues created on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithCreatedUntil(date string) RequestOption {
	return &requestOption{opt: s.base.WithCreatedUntil(date)}
}

// WithCreatedUserIDs filters issues by created user IDs.
func (s *IssueOptionService) WithCreatedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithCreatedUserIDs(ids)}
}

// WithCustomFieldDate sets the value of a Date type custom field.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// The parameter name is dynamically generated as "customField_{id}".
//
// Returns an error if id is less than 1 or date is not formatted as "yyyy-MM-dd".
func (s *IssueOptionService) WithCustomFieldDate(id int, date string) RequestOption {
	return &requestOption{opt: withCustomFieldDate(id, date)}
}

// WithCustomFieldItems sets the selected items of a list-type custom field
// (Single list, Multiple list, Checkbox, Radio).
//
// The parameter name is dynamically generated as "customField_{id}". Multiple
// item IDs are sent as repeated values under the same key, which the Backlog API
// interprets as a list.
//
// Returns an error if id is less than 1.
func (s *IssueOptionService) WithCustomFieldItems(id int, itemIDs []int) RequestOption {
	return &requestOption{opt: withCustomFieldItems(id, itemIDs)}
}

// WithCustomFieldNum sets the value of a Number type custom field.
//
// The parameter name is dynamically generated as "customField_{id}".
// Both integer and fractional values are supported (e.g. 1.0, -3.5).
//
// Returns an error if id is less than 1.
func (s *IssueOptionService) WithCustomFieldNum(id int, value float64) RequestOption {
	return &requestOption{opt: withCustomField(id, value)}
}

// WithCustomFieldOther sets the free-text "Other" value of a list-type custom
// field where allowInput is enabled.
//
// The parameter name is dynamically generated as "customField_{id}_otherValue".
//
// Returns an error if id is less than 1.
func (s *IssueOptionService) WithCustomFieldOther(id int, value string) RequestOption {
	return &requestOption{opt: withCustomFieldOther(id, value)}
}

// WithCustomFieldString sets the value of a Text or Sentence type custom field.
//
// The parameter name is dynamically generated as "customField_{id}".
//
// Returns an error if id is less than 1 or value is empty.
func (s *IssueOptionService) WithCustomFieldString(id int, value string) RequestOption {
	return &requestOption{opt: withCustomField(id, value)}
}

// WithDescription sets the description of the issue.
func (s *IssueOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: s.base.WithDescription(description)}
}

// WithDueDate sets the due date of the issue.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// On update, passing an empty string clears the due date. On create, an empty
// string is equivalent to leaving the due date unset.
func (s *IssueOptionService) WithDueDate(date string) RequestOption {
	return &requestOption{opt: s.base.WithDueDate(date)}
}

// WithDueDateSince filters issues with a due date on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithDueDateSince(date string) RequestOption {
	return &requestOption{opt: s.base.WithDueDateSince(date)}
}

// WithDueDateUntil filters issues with a due date on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithDueDateUntil(date string) RequestOption {
	return &requestOption{opt: s.base.WithDueDateUntil(date)}
}

// WithEstimatedHours sets the estimated hours of the issue.
func (s *IssueOptionService) WithEstimatedHours(hours float64) RequestOption {
	return &requestOption{opt: s.base.WithEstimatedHours(hours)}
}

// WithExpand adds extra fields to the returned issues,
// such as [IssueExpandChildIssueSummary].
// Use the [IssueExpand] constants; other non-empty values are sent to the API as is.
func (s *IssueOptionService) WithExpand(expands []IssueExpand) RequestOption {
	values := make([]string, len(expands))
	for i, v := range expands {
		values[i] = string(v)
	}
	return &requestOption{opt: s.base.WithIssueExpand(values)}
}

// WithHasDueDate filters to exclude issues without a due date.
// Note: Setting this to true is not supported by the Backlog API and will result in an error.
func (s *IssueOptionService) WithHasDueDate(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithHasDueDate(enabled)}
}

// WithIDs filters issues by issue IDs.
func (s *IssueOptionService) WithIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithIDs(ids)}
}

// WithIssueTypeID sets the issue type ID of the issue.
func (s *IssueOptionService) WithIssueTypeID(id int) RequestOption {
	return &requestOption{opt: s.base.WithIssueTypeID(id)}
}

// WithIssueTypeIDs filters issues by issue type IDs.
func (s *IssueOptionService) WithIssueTypeIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithIssueTypeIDs(ids)}
}

// WithKeyword filters issues by keyword.
func (s *IssueOptionService) WithKeyword(keyword string) RequestOption {
	return &requestOption{opt: s.base.WithKeyword(keyword)}
}

// WithMilestoneIDs filters issues by milestone IDs.
func (s *IssueOptionService) WithMilestoneIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithMilestoneIDs(ids)}
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the issue.
func (s *IssueOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithNotifiedUserIDs(ids)}
}

// WithOffset sets the number of issues to skip.
func (s *IssueOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: s.base.WithOffset(offset)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *IssueOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// WithParentChild filters issues by parent/child (subtask) relationship.
// Use the [IssueParentChild] constants; other non-negative values are sent to the API as is.
func (s *IssueOptionService) WithParentChild(parentChild IssueParentChild) RequestOption {
	return &requestOption{opt: s.base.WithParentChild(int(parentChild))}
}

// WithParentIssueID sets the ID of the parent issue.
func (s *IssueOptionService) WithParentIssueID(id int) RequestOption {
	return &requestOption{opt: s.base.WithParentIssueID(id)}
}

// WithParentIssueIDs filters issues by parent issue IDs.
func (s *IssueOptionService) WithParentIssueIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithParentIssueIDs(ids)}
}

// WithPriorityID sets the priority ID of the issue.
func (s *IssueOptionService) WithPriorityID(id int) RequestOption {
	return &requestOption{opt: s.base.WithPriorityID(id)}
}

// WithPriorityIDs filters issues by priority IDs.
func (s *IssueOptionService) WithPriorityIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithPriorityIDs(ids)}
}

// WithProjectIDs filters issues by project IDs.
func (s *IssueOptionService) WithProjectIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithProjectIDs(ids)}
}

// WithResolutionID sets the resolution ID of the issue.
func (s *IssueOptionService) WithResolutionID(id int) RequestOption {
	return &requestOption{opt: s.base.WithResolutionID(id)}
}

// WithResolutionIDs filters issues by resolution IDs.
func (s *IssueOptionService) WithResolutionIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithResolutionIDs(ids)}
}

// WithSharedFile filters to include only issues with shared files.
func (s *IssueOptionService) WithSharedFile(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithSharedFile(enabled)}
}

// WithSort sets the field to sort issue list results by.
// Use the [IssueSort] constants; other non-empty values are sent to the API as is.
func (s *IssueOptionService) WithSort(sort IssueSort) RequestOption {
	return &requestOption{opt: s.base.WithIssueSort(string(sort))}
}

// WithStartDate sets the start date of the issue.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// On update, passing an empty string clears the start date. On create, an empty
// string is equivalent to leaving the start date unset.
func (s *IssueOptionService) WithStartDate(date string) RequestOption {
	return &requestOption{opt: s.base.WithStartDate(date)}
}

// WithStartDateSince filters issues with a start date on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithStartDateSince(date string) RequestOption {
	return &requestOption{opt: s.base.WithStartDateSince(date)}
}

// WithStartDateUntil filters issues with a start date on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithStartDateUntil(date string) RequestOption {
	return &requestOption{opt: s.base.WithStartDateUntil(date)}
}

// WithStatusID sets the status ID of the issue.
func (s *IssueOptionService) WithStatusID(id int) RequestOption {
	return &requestOption{opt: s.base.WithStatusID(id)}
}

// WithStatusIDs filters issues by status IDs.
func (s *IssueOptionService) WithStatusIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithStatusIDs(ids)}
}

// WithSummary sets the summary of the issue.
func (s *IssueOptionService) WithSummary(summary string) RequestOption {
	return &requestOption{opt: s.base.WithSummary(summary)}
}

// WithUpdatedSince filters issues updated on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithUpdatedSince(date string) RequestOption {
	return &requestOption{opt: s.base.WithUpdatedSince(date)}
}

// WithUpdatedUntil filters issues updated on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithUpdatedUntil(date string) RequestOption {
	return &requestOption{opt: s.base.WithUpdatedUntil(date)}
}

// WithVersionIDs filters issues by version IDs.
func (s *IssueOptionService) WithVersionIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithVersionIDs(ids)}
}

func newIssueOptionService(option *option.OptionService) *IssueOptionService {
	return &IssueOptionService{base: option}
}

// withCustomField returns a *option.APIParamOption that sets a custom field value for
// Text, Sentence and Number types.
func withCustomField[T string | float64](id int, value T) *option.APIParamOption {
	return &option.APIParamOption{
		Type: option.ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := validate.ValidateCustomFieldID(id); ve != nil {
				return ve
			}

			name := option.ParamCustomField.Value()
			switch v := any(value).(type) {
			case string:
				if v == "" {
					return validation.NewError(name, fmt.Sprintf("%s value must not be empty", name))
				}
			}
			return nil
		},
		SetFunc: func(vals url.Values) error {
			key := fmt.Sprintf("customField_%d", id)
			var serialized string
			switch v := any(value).(type) {
			case string:
				serialized = v
			case float64:
				serialized = strconv.FormatFloat(v, 'f', -1, 64)
			}
			vals.Set(key, serialized)
			return nil
		},
	}
}

// withCustomFieldDate returns a *option.APIParamOption that sets the value of a
// Date type custom field. The date must be formatted as yyyy-MM-dd.
func withCustomFieldDate(id int, date string) *option.APIParamOption {
	return &option.APIParamOption{
		Type: option.ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := validate.ValidateCustomFieldID(id); ve != nil {
				return ve
			}
			return validate.ValidateDateFormat(option.ParamCustomField.Value(), date)
		},
		SetFunc: func(vals url.Values) error {
			vals.Set(fmt.Sprintf("customField_%d", id), date)
			return nil
		},
	}
}

// withCustomFieldItems returns a *option.APIParamOption that sets predefined item selections
// for list-type custom fields.
func withCustomFieldItems(id int, itemIDs []int) *option.APIParamOption {
	return &option.APIParamOption{
		Type: option.ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := validate.ValidateCustomFieldID(id); ve != nil {
				return ve
			}
			return validateItemIDs(itemIDs)
		},
		SetFunc: func(vals url.Values) error {
			key := fmt.Sprintf("customField_%d", id)
			for _, itemID := range itemIDs {
				vals.Add(key, strconv.Itoa(itemID))
			}
			return nil
		},
	}
}

// withCustomFieldOther returns a *option.APIParamOption that sets the free-text "Other"
// value for list-type custom fields where allowInput is enabled.
func withCustomFieldOther(id int, value string) *option.APIParamOption {
	return &option.APIParamOption{
		Type: option.ParamCustomField,
		CheckFunc: func() *validation.Error {
			return validate.ValidateCustomFieldID(id)
		},
		SetFunc: func(vals url.Values) error {
			key := fmt.Sprintf("customField_%d_otherValue", id)
			vals.Set(key, value)
			return nil
		},
	}
}

func validateItemIDs(ids []int) *validation.Error {
	for _, id := range ids {
		if id < 1 {
			return validation.NewError("customField_itemID", fmt.Sprintf("customField itemID must not be less than 1, got %d", id))
		}
	}
	return nil
}
