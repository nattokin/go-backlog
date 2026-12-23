package option

// WithoutActualHours returns an option to clear `actualHours`.
func WithoutActualHours() *Option {
	return clearOption(ClearActualHours, ParamActualHours)
}

// WithoutAssignee returns an option to clear `assigneeId`.
func WithoutAssignee() *Option {
	return clearOption(ClearAssigneeID, ParamAssigneeID)
}

// WithoutDueDate returns an option to clear `dueDate`.
func WithoutDueDate() *Option {
	return clearOption(ClearDueDate, ParamDueDate)
}

// WithoutEmoji returns an option to clear `emoji`.
func WithoutEmoji() *Option {
	return clearOption(ClearEmoji, ParamEmoji)
}

// WithoutEstimatedHours returns an option to clear `estimatedHours`.
func WithoutEstimatedHours() *Option {
	return clearOption(ClearEstimatedHours, ParamEstimatedHours)
}

// WithoutIssue returns an option to clear `issueId`.
func WithoutIssue() *Option {
	return clearOption(ClearIssueID, ParamIssueID)
}

// WithoutParentIssue returns an option to clear `parentIssueId`.
func WithoutParentIssue() *Option {
	return clearOption(ClearParentIssueID, ParamParentIssueID)
}

// WithoutReleaseDueDate returns an option to clear `releaseDueDate`.
func WithoutReleaseDueDate() *Option {
	return clearOption(ClearReleaseDueDate, ParamReleaseDueDate)
}

// WithoutStartDate returns an option to clear `startDate`.
func WithoutStartDate() *Option {
	return clearOption(ClearStartDate, ParamStartDate)
}

// clearOption returns an option that sends param with an empty value, which
// the update endpoints interpret as clearing the field. Its type is clearType,
// so that only the operations that can clear the field support it, and its key
// is param, so that it cannot be combined with an option that sets the field.
func clearOption(clearType ParamType, param ParamType) *Option {
	return &Option{
		Type:    clearType,
		KeyFunc: param.Value,
		SetFunc: setStringFunc(param, ""),
	}
}
