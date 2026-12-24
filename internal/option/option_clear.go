package option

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

// WithoutParentIssue returns an option to clear `parentIssueId`.
func WithoutParentIssue() *Option {
	return clearOption(ParamParentIssueID, ClearParentIssueID)
}

// WithoutReleaseDueDate returns an option to clear `releaseDueDate`.
func WithoutReleaseDueDate() *Option {
	return clearOption(ParamReleaseDueDate, ClearReleaseDueDate)
}

// WithoutStartDate returns an option to clear `startDate`.
func WithoutStartDate() *Option {
	return clearOption(ParamStartDate, ClearStartDate)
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
