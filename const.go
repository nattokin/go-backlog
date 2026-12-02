package backlog

import "fmt"

// CustomFieldInitialValueType defines how the initial value of a date type custom field is decided.
type CustomFieldInitialValueType int

// CustomFieldInitialValueType constants for use with [ProjectCustomFieldOptionService.WithInitialValueType].
const (
	// CustomFieldInitialValueToday uses the current date.
	CustomFieldInitialValueToday CustomFieldInitialValueType = 1
	// CustomFieldInitialValueShift uses the current date plus the days set by
	// [ProjectCustomFieldOptionService.WithInitialShift].
	CustomFieldInitialValueShift CustomFieldInitialValueType = 2
	// CustomFieldInitialValueDate uses the date set by [ProjectCustomFieldOptionService.WithInitialDate].
	CustomFieldInitialValueDate CustomFieldInitialValueType = 3
)

// CustomFieldType represents the type identifier of a custom field.
type CustomFieldType int

// CustomFieldType constants for use with [ProjectCustomFieldService.Create].
const (
	CustomFieldTypeText         CustomFieldType = 1
	CustomFieldTypeSentence     CustomFieldType = 2
	CustomFieldTypeNumber       CustomFieldType = 3
	CustomFieldTypeDate         CustomFieldType = 4
	CustomFieldTypeSingleList   CustomFieldType = 5
	CustomFieldTypeMultipleList CustomFieldType = 6
	CustomFieldTypeCheckbox     CustomFieldType = 7
	CustomFieldTypeRadio        CustomFieldType = 8
)

// Format defines the text formatting rule for the Backlog wiki.
type Format string

// Available text formatting rules.
const (
	FormatMarkdown Format = "markdown"
	FormatBacklog  Format = "backlog"
)

// String returns the name of the format, such as "Markdown".
func (f Format) String() string {
	switch f {
	case FormatMarkdown:
		return "Markdown"
	case FormatBacklog:
		return "Backlog"
	default:
		return fmt.Sprintf("unknown Format type %s", string(f))
	}
}

// IssueSort defines the field to sort issue list results by.
type IssueSort string

// Available sort fields for issue list operations.
const (
	IssueSortIssueType      IssueSort = "issueType"
	IssueSortCategory       IssueSort = "category"
	IssueSortVersion        IssueSort = "version"
	IssueSortMilestone      IssueSort = "milestone"
	IssueSortSummary        IssueSort = "summary"
	IssueSortStatus         IssueSort = "status"
	IssueSortPriority       IssueSort = "priority"
	IssueSortAttachment     IssueSort = "attachment"
	IssueSortSharedFile     IssueSort = "sharedFile"
	IssueSortCreated        IssueSort = "created"
	IssueSortCreatedUser    IssueSort = "createdUser"
	IssueSortUpdated        IssueSort = "updated"
	IssueSortUpdatedUser    IssueSort = "updatedUser"
	IssueSortAssignee       IssueSort = "assignee"
	IssueSortStartDate      IssueSort = "startDate"
	IssueSortDueDate        IssueSort = "dueDate"
	IssueSortEstimatedHours IssueSort = "estimatedHours"
	IssueSortActualHours    IssueSort = "actualHours"
	IssueSortChildIssue     IssueSort = "childIssue"
)

// IssueExpand defines an extra field to include in issue results.
type IssueExpand string

// Available expansion fields for issue retrieval operations.
const (
	// IssueExpandChildIssueSummary adds [Issue.ChildIssueSummary] to the returned issues.
	IssueExpandChildIssueSummary IssueExpand = "childIssueSummary"
)

// IssueParentChild defines the parent/child (subtask) relationship to filter issues by.
type IssueParentChild int

// IssueParentChild constants for use with [IssueOptionService.WithParentChild].
const (
	// IssueParentChildAll matches all issues.
	IssueParentChildAll IssueParentChild = 0
	// IssueParentChildExcludeSubtasks matches issues that are not subtasks.
	IssueParentChildExcludeSubtasks IssueParentChild = 1
	// IssueParentChildSubtask matches 2nd or 3rd level subtasks.
	IssueParentChildSubtask IssueParentChild = 2
	// IssueParentChildStandalone matches issues that are neither parents nor subtasks.
	IssueParentChildStandalone IssueParentChild = 3
	// IssueParentChildHasSubtasks matches issues that have subtasks.
	IssueParentChildHasSubtasks IssueParentChild = 4
	// IssueParentChildThirdLevelSubtask matches 3rd level subtasks.
	IssueParentChildThirdLevelSubtask IssueParentChild = 5
	// IssueParentChildSecondLevelSubtask matches 2nd level subtasks.
	IssueParentChildSecondLevelSubtask IssueParentChild = 6
	// IssueParentChildTopLevel matches top level issues.
	IssueParentChildTopLevel IssueParentChild = 7
	// IssueParentChildExcludeThirdLevelSubtask matches issues except 3rd level subtasks.
	IssueParentChildExcludeThirdLevelSubtask IssueParentChild = 8
	// IssueParentChildExcludeTopLevel matches issues except top level issues in a 3-level hierarchy.
	IssueParentChildExcludeTopLevel IssueParentChild = 9
	// IssueParentChildBottomLevelSubtask matches bottom level subtasks.
	IssueParentChildBottomLevelSubtask IssueParentChild = 10
)

// Order defines the sort order (ascending or descending).
type Order string

// Available sort orders.
const (
	OrderAsc  Order = "asc"
	OrderDesc Order = "desc"
)

// String returns the name of the sort order, such as "Asc".
func (o Order) String() string {
	switch o {
	case OrderAsc:
		return "Asc"
	case OrderDesc:
		return "Desc"
	default:
		return fmt.Sprintf("unknown Order type %s", string(o))
	}
}

// Role defines the type of user role within a project.
type Role int

// Available user roles within a project.
const (
	RoleAdministrator Role = 1
	RoleNormalUser    Role = 2
	RoleReporter      Role = 3
	RoleViewer        Role = 4
	RoleGuestReporter Role = 5
	RoleGuestViewer   Role = 6
)

// String returns the name of the role, such as "Administrator".
func (r Role) String() string {
	switch r {
	case RoleAdministrator:
		return "Administrator"
	case RoleNormalUser:
		return "NormalUser"
	case RoleReporter:
		return "Reporter"
	case RoleViewer:
		return "Viewer"
	case RoleGuestReporter:
		return "GuestReporter"
	case RoleGuestViewer:
		return "GuestViewer"
	default:
		return fmt.Sprintf("unknown Role type %d", r)
	}
}

// Issue status ID constants for use with [IssueOptionService.WithStatusIDs].
const (
	IssueStatusOpen       = 1
	IssueStatusInProgress = 2
	IssueStatusResolved   = 3
	IssueStatusClosed     = 4
)

// Priority ID constants for use with [IssueOptionService.WithPriorityID],
// [IssueOptionService.WithPriorityIDs] and [IssueService.Create].
const (
	PriorityHigh   = 2
	PriorityNormal = 3
	PriorityLow    = 4
)

// Resolution ID constants for use with [IssueOptionService.WithResolutionID]
// and [IssueOptionService.WithResolutionIDs].
const (
	ResolutionFixed           = 0
	ResolutionWontFix         = 1
	ResolutionInvalid         = 2
	ResolutionDuplication     = 3
	ResolutionCannotReproduce = 4
)

// PullRequestStatus defines the status of a pull request to filter pull requests by.
type PullRequestStatus int

// PullRequestStatus constants for use with [PullRequestOptionService.WithStatusIDs].
const (
	// PullRequestStatusOpen matches open pull requests.
	PullRequestStatusOpen PullRequestStatus = 1
	// PullRequestStatusClosed matches closed pull requests.
	PullRequestStatusClosed PullRequestStatus = 2
	// PullRequestStatusMerged matches merged pull requests.
	PullRequestStatusMerged PullRequestStatus = 3
	// PullRequestStatusDraft matches draft pull requests.
	PullRequestStatusDraft PullRequestStatus = 4
)

// WatchingSort defines the field to sort watching list results by.
type WatchingSort string

// Available sort fields for [WatchingService.List].
const (
	WatchingSortCreated      WatchingSort = "created"
	WatchingSortUpdated      WatchingSort = "updated"
	WatchingSortIssueUpdated WatchingSort = "issueUpdated"
)
