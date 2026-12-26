package backlog

import "fmt"

// ActivityType defines the type of an activity, such as an issue being created.
type ActivityType int

// ActivityType constants for use with [ActivityOptionService.WithActivityTypeIDs],
// [ProjectWebhookOptionService.WithActivityTypeIDs], the Type field of [Activity]
// and the ActivityTypeIDs field of [Webhook].
// The Backlog API does not document the values 27 to 33. It documents 50 and 51,
// but they have no constants, because Backlog neither records activities of these
// types nor sends webhooks for them. It also documents 21, a pull request being
// deleted. That has no constant either, because neither the API nor the web UI can
// delete a pull request on its own, and deleting its repository does not record it.
const (
	// ActivityTypeIssueCreated is an issue being created.
	ActivityTypeIssueCreated ActivityType = 1
	// ActivityTypeIssueUpdated is an issue being updated.
	ActivityTypeIssueUpdated ActivityType = 2
	// ActivityTypeIssueCommented is a comment being added to an issue.
	ActivityTypeIssueCommented ActivityType = 3
	// ActivityTypeIssueDeleted is an issue being deleted.
	ActivityTypeIssueDeleted ActivityType = 4
	// ActivityTypeWikiCreated is a wiki page being created.
	ActivityTypeWikiCreated ActivityType = 5
	// ActivityTypeWikiUpdated is a wiki page being updated.
	ActivityTypeWikiUpdated ActivityType = 6
	// ActivityTypeWikiDeleted is a wiki page being deleted.
	ActivityTypeWikiDeleted ActivityType = 7
	// ActivityTypeFileAdded is a shared file being added.
	ActivityTypeFileAdded ActivityType = 8
	// ActivityTypeFileUpdated is a shared file being updated.
	ActivityTypeFileUpdated ActivityType = 9
	// ActivityTypeFileDeleted is a shared file being deleted.
	ActivityTypeFileDeleted ActivityType = 10
	// ActivityTypeSVNCommitted is a commit to a Subversion repository.
	ActivityTypeSVNCommitted ActivityType = 11
	// ActivityTypeGitPushed is a push to a Git repository.
	ActivityTypeGitPushed ActivityType = 12
	// ActivityTypeGitRepositoryCreated is a Git repository being created.
	ActivityTypeGitRepositoryCreated ActivityType = 13
	// ActivityTypeIssueMultiUpdated is issues being updated in bulk.
	ActivityTypeIssueMultiUpdated ActivityType = 14
	// ActivityTypeProjectUserAdded is a user being added to a project.
	ActivityTypeProjectUserAdded ActivityType = 15
	// ActivityTypeProjectUserDeleted is a user being removed from a project.
	ActivityTypeProjectUserDeleted ActivityType = 16
	// ActivityTypeCommentNotificationAdded is a notification being added to a comment.
	ActivityTypeCommentNotificationAdded ActivityType = 17
	// ActivityTypePullRequestAdded is a pull request being created.
	ActivityTypePullRequestAdded ActivityType = 18
	// ActivityTypePullRequestUpdated is a pull request being updated.
	ActivityTypePullRequestUpdated ActivityType = 19
	// ActivityTypePullRequestCommented is a comment being added to a pull request.
	ActivityTypePullRequestCommented ActivityType = 20
	// ActivityTypeMilestoneCreated is a milestone being created.
	ActivityTypeMilestoneCreated ActivityType = 22
	// ActivityTypeMilestoneUpdated is a milestone being updated.
	ActivityTypeMilestoneUpdated ActivityType = 23
	// ActivityTypeMilestoneDeleted is a milestone being deleted.
	ActivityTypeMilestoneDeleted ActivityType = 24
	// ActivityTypeProjectTeamAdded is a team being added to a project.
	ActivityTypeProjectTeamAdded ActivityType = 25
	// ActivityTypeProjectTeamDeleted is a team being removed from a project.
	ActivityTypeProjectTeamDeleted ActivityType = 26
	// ActivityTypeStatusDeleted is an issue status being deleted.
	ActivityTypeStatusDeleted ActivityType = 34
	// ActivityTypeIssueDatesMultiUpdated is the dates of issues being updated in bulk.
	ActivityTypeIssueDatesMultiUpdated ActivityType = 35
	// ActivityTypeDocumentCreated is a document being created.
	ActivityTypeDocumentCreated ActivityType = 36
	// ActivityTypeDocumentDeleted is a document being deleted.
	ActivityTypeDocumentDeleted ActivityType = 37
	// ActivityTypeDocumentTitleUpdated is the title of a document being updated.
	ActivityTypeDocumentTitleUpdated ActivityType = 38
	// ActivityTypeDocumentRevisionUpdated is a new revision of a document being saved.
	ActivityTypeDocumentRevisionUpdated ActivityType = 39
	// ActivityTypeDocumentCommented is a comment being added to a document.
	ActivityTypeDocumentCommented ActivityType = 40
	// ActivityTypeDocumentCommentUpdated is a comment on a document being updated.
	ActivityTypeDocumentCommentUpdated ActivityType = 41
	// ActivityTypeDocumentCommentDeleted is a comment on a document being deleted.
	ActivityTypeDocumentCommentDeleted ActivityType = 42
	// ActivityTypeDocumentCommentReplyCreated is a reply being added to a comment on a document.
	ActivityTypeDocumentCommentReplyCreated ActivityType = 43
	// ActivityTypeDocumentCommentReplyUpdated is a reply to a comment on a document being updated.
	ActivityTypeDocumentCommentReplyUpdated ActivityType = 44
	// ActivityTypeDocumentCommentReplyDeleted is a reply to a comment on a document being deleted.
	ActivityTypeDocumentCommentReplyDeleted ActivityType = 45
	// ActivityTypeDocumentAttachmentAdded is a file being attached to a document.
	ActivityTypeDocumentAttachmentAdded ActivityType = 46
	// ActivityTypeIssueMultiCreated is issues being created in bulk.
	ActivityTypeIssueMultiCreated ActivityType = 47
	// ActivityTypeDocumentMultiCreated is documents being created in bulk.
	ActivityTypeDocumentMultiCreated ActivityType = 48
	// ActivityTypeDocumentMentioned is a user being mentioned in a document.
	ActivityTypeDocumentMentioned ActivityType = 49
)

// ID returns the activity type ID used by the Backlog API.
func (t ActivityType) ID() int {
	return int(t)
}

// CustomFieldInitialValueType defines how the initial value of a date type custom field is decided.
type CustomFieldInitialValueType int

// CustomFieldInitialValueType constants for use with [ProjectCustomFieldOptionService.WithInitialValueType]
// and the InitialValueType field of [CustomFieldInitialDate].
const (
	// CustomFieldInitialValueTypeToday uses the current date.
	CustomFieldInitialValueTypeToday CustomFieldInitialValueType = 1
	// CustomFieldInitialValueTypeShift uses the current date plus the days set by
	// [ProjectCustomFieldOptionService.WithInitialShift].
	CustomFieldInitialValueTypeShift CustomFieldInitialValueType = 2
	// CustomFieldInitialValueTypeDate uses the date set by [ProjectCustomFieldOptionService.WithInitialDate].
	CustomFieldInitialValueTypeDate CustomFieldInitialValueType = 3
)

// ID returns the initial value type ID used by the Backlog API.
func (t CustomFieldInitialValueType) ID() int {
	return int(t)
}

// CustomFieldType represents the type identifier of a custom field.
type CustomFieldType int

// CustomFieldType constants for use with [ProjectCustomFieldService.Create] and the Type field of [CustomField].
const (
	// CustomFieldTypeText is a single-line text field.
	CustomFieldTypeText CustomFieldType = 1
	// CustomFieldTypeSentence is a multi-line text field.
	CustomFieldTypeSentence CustomFieldType = 2
	// CustomFieldTypeNumber is a number field.
	CustomFieldTypeNumber CustomFieldType = 3
	// CustomFieldTypeDate is a date field.
	CustomFieldTypeDate CustomFieldType = 4
	// CustomFieldTypeSingleList is a list field that allows one item to be selected.
	CustomFieldTypeSingleList CustomFieldType = 5
	// CustomFieldTypeMultipleList is a list field that allows several items to be selected.
	CustomFieldTypeMultipleList CustomFieldType = 6
	// CustomFieldTypeCheckbox is a list field shown as checkboxes.
	CustomFieldTypeCheckbox CustomFieldType = 7
	// CustomFieldTypeRadio is a list field shown as radio buttons.
	CustomFieldTypeRadio CustomFieldType = 8
)

// ID returns the custom field type ID used by the Backlog API.
func (t CustomFieldType) ID() int {
	return int(t)
}

// DocumentStatus defines the status of a document.
//
// The official documentation does not describe its values, so no constants
// are defined yet.
type DocumentStatus int

// ID returns the status ID used by the Backlog API.
func (s DocumentStatus) ID() int {
	return int(s)
}

// DocumentCommentStatus defines the status of a comment on a document.
type DocumentCommentStatus int

// DocumentCommentStatus constants for the Status field of [DocumentComment].
const (
	// DocumentCommentStatusUnresolved is a comment that is not resolved.
	DocumentCommentStatusUnresolved DocumentCommentStatus = 0
	// DocumentCommentStatusResolved is a resolved comment.
	DocumentCommentStatusResolved DocumentCommentStatus = 1
	// DocumentCommentStatusResolvedHidden is a resolved comment that is hidden.
	DocumentCommentStatusResolvedHidden DocumentCommentStatus = 2
)

// ID returns the status ID used by the Backlog API.
func (s DocumentCommentStatus) ID() int {
	return int(s)
}

// DocumentCommentType defines the type of a comment on a document.
type DocumentCommentType string

// DocumentCommentType constants for the Type field of [DocumentComment].
const (
	// DocumentCommentTypeComment is a comment.
	DocumentCommentTypeComment DocumentCommentType = "comment"
	// DocumentCommentTypeReaction is an emoji reaction to a part of the document.
	// The comment itself is empty, and the emoji is in its Replies.
	DocumentCommentTypeReaction DocumentCommentType = "reaction"
)

// DocumentSort defines the field to sort document list results by.
type DocumentSort string

// DocumentSort constants for [DocumentOptionService.WithSort].
const (
	// DocumentSortCreated sorts by creation date.
	DocumentSortCreated DocumentSort = "created"
	// DocumentSortUpdated sorts by last update date. It is the default.
	DocumentSortUpdated DocumentSort = "updated"
)

// TextFormattingRule defines the text formatting rule of a project or a space.
type TextFormattingRule string

// Available text formatting rules.
const (
	TextFormattingRuleMarkdown TextFormattingRule = "markdown"
	TextFormattingRuleBacklog  TextFormattingRule = "backlog"
)

// String returns the name of the rule, such as "Markdown".
func (r TextFormattingRule) String() string {
	switch r {
	case TextFormattingRuleMarkdown:
		return "Markdown"
	case TextFormattingRuleBacklog:
		return "Backlog"
	default:
		return fmt.Sprintf("unknown TextFormattingRule type %s", string(r))
	}
}

// IssueRelationType defines the type of the relation between an issue and a
// related issue.
type IssueRelationType string

// IssueRelationType constants for the Type field of [RelatedIssue].
const (
	// IssueRelationTypeRelates means that the issues are related.
	// It is the only type the API returns at present.
	IssueRelationTypeRelates IssueRelationType = "RELATES"
)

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
	// IssueParentChildHasSubtasks matches issues that have subtasks, including 2nd level
	// subtasks that have subtasks of their own.
	IssueParentChildHasSubtasks IssueParentChild = 4
	// IssueParentChildThirdLevelSubtask matches 3rd level subtasks.
	IssueParentChildThirdLevelSubtask IssueParentChild = 5
	// IssueParentChildSecondLevelSubtask matches 2nd level subtasks.
	IssueParentChildSecondLevelSubtask IssueParentChild = 6
	// IssueParentChildTopLevel matches top level issues that have subtasks. Issues that
	// are neither parents nor subtasks are not matched.
	IssueParentChildTopLevel IssueParentChild = 7
	// IssueParentChildExcludeThirdLevelSubtask matches issues except 3rd level subtasks.
	IssueParentChildExcludeThirdLevelSubtask IssueParentChild = 8
	// IssueParentChildExcludeTopLevel matches issues except top level issues in a 3-level
	// hierarchy. Top level issues with only 2nd level subtasks are matched.
	IssueParentChildExcludeTopLevel IssueParentChild = 9
	// IssueParentChildBottomLevelSubtask matches 2nd or 3rd level subtasks that have no
	// subtasks of their own.
	IssueParentChildBottomLevelSubtask IssueParentChild = 10
)

// NotificationReason defines the reason a notification was sent, such as being assigned to an issue.
type NotificationReason int

// NotificationReason constants for the Reason field of [Notification].
// The Backlog API does not document the values 7 and 8. It documents 5 (File
// Added), 9 (Other) and 18 (issues being created in bulk, only on the Japanese
// page), but no notification with them was found on real spaces, so they have no
// constant.
const (
	// NotificationReasonIssueAssigned is the user being assigned to an issue.
	NotificationReasonIssueAssigned NotificationReason = 1
	// NotificationReasonIssueCommented is a comment being added to an issue.
	NotificationReasonIssueCommented NotificationReason = 2
	// NotificationReasonIssueCreated is an issue being created.
	NotificationReasonIssueCreated NotificationReason = 3
	// NotificationReasonIssueUpdated is an issue being updated.
	NotificationReasonIssueUpdated NotificationReason = 4
	// NotificationReasonProjectUserAdded is a user being added to a project.
	NotificationReasonProjectUserAdded NotificationReason = 6
	// NotificationReasonPullRequestAssigned is the user being assigned to a pull request.
	NotificationReasonPullRequestAssigned NotificationReason = 10
	// NotificationReasonPullRequestCommented is a comment being added to a pull request.
	NotificationReasonPullRequestCommented NotificationReason = 11
	// NotificationReasonPullRequestAdded is a pull request being created.
	NotificationReasonPullRequestAdded NotificationReason = 12
	// NotificationReasonPullRequestUpdated is a pull request being updated.
	NotificationReasonPullRequestUpdated NotificationReason = 13
	// NotificationReasonDocumentCommented is a comment being added to a document.
	NotificationReasonDocumentCommented NotificationReason = 14
	// NotificationReasonDocumentCommentReplied is a reply being added to a comment on a document.
	NotificationReasonDocumentCommentReplied NotificationReason = 15
	// NotificationReasonIssueMultiAssigned is the user being assigned to issues created in
	// bulk. The Issue field of the notification is nil.
	NotificationReasonIssueMultiAssigned NotificationReason = 16
	// NotificationReasonDocumentMentioned is the user being mentioned in a document.
	NotificationReasonDocumentMentioned NotificationReason = 17
)

// ID returns the notification reason ID used by the Backlog API.
func (r NotificationReason) ID() int {
	return int(r)
}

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

// Role defines the role of a user in the space, such as an administrator.
type Role int

// Role constants for the RoleType field of [User].
const (
	// RoleAdministrator is an administrator.
	RoleAdministrator Role = 1
	// RoleNoRestriction is a member or a guest without a restriction.
	RoleNoRestriction Role = 2
	// RoleAddIssueOnly is a member or a guest limited to adding issues. The
	// user can view and add issues and comments, but cannot update issues or
	// use shared files and Git repositories.
	RoleAddIssueOnly Role = 3
	// RoleViewOnly is a member or a guest limited to viewing. The user can view
	// issues, but cannot add or update issues, add comments, or use shared files
	// and Git repositories.
	RoleViewOnly Role = 4
)

// String returns the name of the role, such as "Administrator".
func (r Role) String() string {
	switch r {
	case RoleAdministrator:
		return "Administrator"
	case RoleNoRestriction:
		return "NoRestriction"
	case RoleAddIssueOnly:
		return "AddIssueOnly"
	case RoleViewOnly:
		return "ViewOnly"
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

// PullRequestStatusType defines the type of a pull request status, such as open or merged.
type PullRequestStatusType int

// PullRequestStatusType constants for use with [PullRequestOptionService.WithStatusIDs]
// and [PullRequestStatus.Is].
const (
	// PullRequestStatusTypeOpen is an open pull request.
	PullRequestStatusTypeOpen PullRequestStatusType = 1
	// PullRequestStatusTypeClosed is a closed pull request.
	PullRequestStatusTypeClosed PullRequestStatusType = 2
	// PullRequestStatusTypeMerged is a merged pull request.
	PullRequestStatusTypeMerged PullRequestStatusType = 3
)

// ID returns the pull request status ID used by the Backlog API.
func (t PullRequestStatusType) ID() int {
	return int(t)
}

// SharedFileType defines the type of a shared file, such as a file or a directory.
type SharedFileType string

// SharedFileType constants for the Type field of [SharedFile].
const (
	// SharedFileTypeFile is a file.
	SharedFileTypeFile SharedFileType = "file"
	// SharedFileTypeDirectory is a directory.
	SharedFileTypeDirectory SharedFileType = "directory"
)

// WatchingSort defines the field to sort watching list results by.
type WatchingSort string

// Available sort fields for [WatchingService.List].
const (
	WatchingSortCreated      WatchingSort = "created"
	WatchingSortUpdated      WatchingSort = "updated"
	WatchingSortIssueUpdated WatchingSort = "issueUpdated"
)

// WikiMigrationStatus defines the status of the migration of a wiki page to a
// document. The Backlog API does not document its values, so they have no
// constants. On a real space it was 0 after the migration started, 2 for a few
// seconds on pages with long content, and 3 after the migration was completed.
type WikiMigrationStatus int

// ID returns the status ID used by the Backlog API.
func (s WikiMigrationStatus) ID() int {
	return int(s)
}
