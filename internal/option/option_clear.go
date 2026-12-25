package option

import (
	"net/url"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithoutActualHours returns an option to clear `actualHours`.
func WithoutActualHours() *Option {
	return clearOption(ParamActualHours, ClearActualHours)
}

// WithoutApplicableIssueTypes returns an option to clear `applicableIssueTypes[]`.
func WithoutApplicableIssueTypes() *Option {
	return clearOption(ParamApplicableIssueTypeIDs, ClearApplicableIssueTypeIDs)
}

// WithoutAssignee returns an option to clear `assigneeId`.
func WithoutAssignee() *Option {
	return clearOption(ParamAssigneeID, ClearAssigneeID)
}

// WithoutCategories returns an option to clear `categoryId[]`.
func WithoutCategories() *Option {
	return clearOption(ParamCategoryIDs, ClearCategoryIDs)
}

// WithoutCustomField returns an option to clear `customField_{id}`. The request
// is the same for every type of custom field.
func WithoutCustomField(id int) *Option {
	return &Option{
		Type:    ClearCustomField,
		KeyFunc: func() string { return customFieldKey(id) },
		CheckFunc: func() *validation.Error {
			return checkCustomFieldID(id)
		},
		SetFunc: func(vals url.Values) error {
			vals.Set(customFieldKey(id), "")
			return nil
		},
	}
}

// WithoutDueDate returns an option to clear `dueDate`.
func WithoutDueDate() *Option {
	return clearOption(ParamDueDate, ClearDueDate)
}

// WithoutEmoji returns an option to clear `emoji`.
func WithoutEmoji() *Option {
	return clearOption(ParamEmoji, ClearEmoji)
}

// WithoutEstimatedHours returns an option to clear `estimatedHours`.
func WithoutEstimatedHours() *Option {
	return clearOption(ParamEstimatedHours, ClearEstimatedHours)
}

// WithoutIssue returns an option to clear `issueId`.
func WithoutIssue() *Option {
	return clearOption(ParamIssueID, ClearIssueID)
}

// WithoutItems returns an option to clear `items[]`.
func WithoutItems() *Option {
	return clearOption(ParamItems, ClearItems)
}

// WithoutMilestones returns an option to clear `milestoneId[]`.
func WithoutMilestones() *Option {
	return clearOption(ParamMilestoneIDs, ClearMilestoneIDs)
}

// WithoutParentIssue returns an option to clear `parentIssueId`.
func WithoutParentIssue() *Option {
	return clearOption(ParamParentIssueID, ClearParentIssueID)
}

// WithoutReleaseDueDate returns an option to clear `releaseDueDate`.
func WithoutReleaseDueDate() *Option {
	return clearOption(ParamReleaseDueDate, ClearReleaseDueDate)
}

// WithoutResolution returns an option to clear `resolutionId`.
func WithoutResolution() *Option {
	return clearOption(ParamResolutionID, ClearResolutionID)
}

// WithoutStartDate returns an option to clear `startDate`.
func WithoutStartDate() *Option {
	return clearOption(ParamStartDate, ClearStartDate)
}

// WithoutTemplateDescription returns an option to clear `templateDescription`.
func WithoutTemplateDescription() *Option {
	return clearOption(ParamTemplateDescription, ClearTemplateDescription)
}

// WithoutTemplateSummary returns an option to clear `templateSummary`.
func WithoutTemplateSummary() *Option {
	return clearOption(ParamTemplateSummary, ClearTemplateSummary)
}

// WithoutVersions returns an option to clear `versionId[]`.
func WithoutVersions() *Option {
	return clearOption(ParamVersionIDs, ClearVersionIDs)
}

// clearOption returns an option that sends paramType with an empty value, which
// the update endpoints interpret as clearing the field. Its type is clearType,
// so that only the operations that can clear the field support it. It has the
// same key as the option that sets the field, so that the two cannot be
// combined.
func clearOption(paramType ParamType, clearType ParamType) *Option {
	return &Option{
		Type:    clearType,
		KeyFunc: paramType.Value,
		SetFunc: setStringFunc(paramType, ""),
	}
}
