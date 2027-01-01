package backlog

import (
	"io"
	"time"
)

// Attachment represents a file attached to an issue, wiki page, pull request, or
// document.
type Attachment struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// Size is the file size in bytes.
	Size        int64     `json:"size"`
	CreatedUser *User     `json:"createdUser"`
	Created     time.Time `json:"created"`
}

// MarshalJSON encodes the attachment in the format of the Backlog API. A time
// without a value is null.
func (a Attachment) MarshalJSON() ([]byte, error) {
	return marshalModel(a)
}

// Activity represents a recent update or change in the project or space.
type Activity struct {
	ID      int
	Project *Project
	// Type is the type of the activity, such as [ActivityTypeIssueCreated].
	Type    ActivityType
	Content *ActivityContent
	// Notifications is always empty in the lists of activities, since Backlog
	// stopped returning it there. It is set only by [SpaceActivityService.One].
	Notifications []*Notification
	CreatedUser   *User
	Created       time.Time
}

// ActivityContent holds the content of an activity. The content has a
// different shape for each resource that the activity is about, so one field
// is set, depending on the Type of the [Activity].
//
// No field is set for an activity type that the library does not cover yet,
// or for a content that does not have the shape the library expects. Listing
// activities does not fail on them; use [OptionService.CaptureRawJSON] to
// read their content.
type ActivityContent struct {
	// Issue is set for the activities about an issue
	// ([ActivityTypeIssueCreated] to [ActivityTypeIssueDeleted], and
	// [ActivityTypeCommentNotificationAdded]).
	Issue *ActivityIssue
	// Document is set for the activities about a document
	// ([ActivityTypeDocumentCreated] to [ActivityTypeDocumentAttachmentAdded],
	// and [ActivityTypeDocumentMentioned]).
	Document *ActivityDocument
	// Wiki is set for the activities about a wiki page
	// ([ActivityTypeWikiCreated] to [ActivityTypeWikiDeleted]).
	Wiki *ActivityWiki
	// File is set for the activities about a shared file
	// ([ActivityTypeFileAdded] to [ActivityTypeFileDeleted]).
	File *ActivityFile
	// Git is set for the activities about a Git repository
	// ([ActivityTypeGitPushed] and [ActivityTypeGitRepositoryCreated]).
	Git *ActivityGit
	// PullRequest is set for the activities about a pull request
	// ([ActivityTypePullRequestAdded] to [ActivityTypePullRequestCommented]).
	PullRequest *ActivityPullRequest
	// IssueMulti is set for the activities about issues changed in bulk
	// ([ActivityTypeIssueMultiUpdated], [ActivityTypeIssueDatesMultiUpdated]
	// and [ActivityTypeIssueMultiCreated]).
	IssueMulti *ActivityIssueMulti
	// DocumentMulti is set for the activities about documents created in bulk
	// ([ActivityTypeDocumentMultiCreated]).
	DocumentMulti *ActivityDocumentMulti
	// ProjectMember is set for the activities about the members of a project
	// ([ActivityTypeProjectUserAdded], [ActivityTypeProjectUserDeleted],
	// [ActivityTypeProjectTeamAdded] and [ActivityTypeProjectTeamDeleted]).
	ProjectMember *ActivityProjectMember
	// Milestone is set for the activities about a milestone
	// ([ActivityTypeMilestoneCreated] to [ActivityTypeMilestoneDeleted]).
	Milestone *ActivityMilestone
	// Status is set for the activities about an issue status
	// ([ActivityTypeStatusDeleted]).
	Status *ActivityStatus
}

// ActivityIssue represents the issue in the content of an activity.
type ActivityIssue struct {
	ID          int
	KeyID       int
	Summary     string
	Description string
	// Comment is set for the activities that add a comment.
	Comment *ActivityIssueComment
	// Changes is the changes made by the update.
	Changes []*ActivityIssueChange
	// Attachments is the files attached by the update. Only ID, Name and Size
	// are set, since the activity returns only them.
	Attachments []*Attachment
	// SharedFiles is the shared files linked by the update.
	SharedFiles []*ActivityFile
	// ExternalFileLinks is the links to external files, such as files on Google
	// Drive, added by the update.
	ExternalFileLinks []*ActivityExternalFileLink
}

// ActivityExternalFileLink represents a link to an external file in the
// content of an activity about an issue. It holds only what the activity
// returns.
type ActivityExternalFileLink struct {
	Name string
	URL  string
}

// ActivityIssueChange represents a change in the content of an activity about
// an issue.
type ActivityIssueChange struct {
	// Field is the name of the changed field, such as "status". For a custom
	// field, it is the name of the custom field.
	Field string
	// FieldText is the label of the field that the API returns as is.
	FieldText string
	NewValue  string
	OldValue  string
	// Type is "standard" for the fields that every issue has, such as
	// "status", and "custom" for custom fields.
	Type string
}

// ActivityIssueComment represents the comment in the content of an activity
// about an issue. It holds only what the activity returns; get the issue
// comment with this ID for the rest.
type ActivityIssueComment struct {
	ID      int
	Content string
}

// ActivityIssueMulti represents the issues in the content of an activity
// about issues changed in bulk.
//
// Only Issues is set for [ActivityTypeIssueMultiCreated]. The other fields
// describe the update of [ActivityTypeIssueMultiUpdated] and
// [ActivityTypeIssueDatesMultiUpdated].
type ActivityIssueMulti struct {
	TxID int
	// Comment is the comment added with the update.
	Comment *ActivityIssueMultiComment
	Issues  []*ActivityIssueMultiItem
	// Changes is the changes made by the update.
	Changes []*ActivityIssueMultiChange
}

// ActivityIssueMultiComment represents the comment in the content of an
// activity about issues updated in bulk. It holds only what the activity
// returns.
type ActivityIssueMultiComment struct {
	Content string
}

// ActivityIssueMultiChange represents a change in the content of an activity
// about issues updated in bulk, or about a deleted issue status.
type ActivityIssueMultiChange struct {
	// Field is the name of the changed field, such as "status".
	Field    string
	NewValue string
	// Type is "standard" for the fields that every issue has, such as
	// "status".
	Type string
}

// ActivityIssueMultiItem represents one of the issues changed in bulk, or by
// the deletion of their status. It holds only what the activity returns; get
// the issue with this ID for the rest.
type ActivityIssueMultiItem struct {
	ID      int
	KeyID   int
	Summary string
	// Comment is the comment that the update added to this issue, or nil if there
	// is none.
	Comment *ActivityIssueComment
}

// ActivityDocument represents the document in the content of an activity.
type ActivityDocument struct {
	// ID is the document ID. Like in [Document], it is a string.
	ID      string
	Title   string
	Deleted bool
	// Comment is set for the activities about a comment on the document.
	Comment *ActivityDocumentComment
	// Reply is set for the activities about a reply to a comment on the
	// document.
	Reply *ActivityDocumentCommentReply
}

// ActivityDocumentMulti represents the documents in the content of an
// activity about documents created in bulk.
type ActivityDocumentMulti struct {
	Documents []*ActivityDocument
}

// ActivityProjectMember represents the users or teams in the content of an
// activity about the members of a project.
//
// Users and Comment are set for [ActivityTypeProjectUserAdded] and
// [ActivityTypeProjectUserDeleted]. Teams is set for
// [ActivityTypeProjectTeamAdded] and [ActivityTypeProjectTeamDeleted].
type ActivityProjectMember struct {
	Users   []*User
	Comment string
	Teams   []*ActivityProjectMemberTeam
}

// ActivityProjectMemberTeam represents a team added to or removed from a
// project. It holds only what the activity returns.
type ActivityProjectMemberTeam struct {
	ID   int
	Name string
}

// ActivityDocumentComment represents the comment in the content of an activity
// about a document. It holds only what the activity returns.
type ActivityDocumentComment struct {
	// ID is the comment ID. Like in [DocumentComment], it is a string.
	ID      string
	Content string
	Deleted bool
}

// ActivityDocumentCommentReply represents the reply in the content of an
// activity about a document. It holds only what the activity returns.
type ActivityDocumentCommentReply struct {
	ID string
	// CommentID is the ID of the comment replied to.
	CommentID string
	Content   string
	Deleted   bool
}

// ActivityWiki represents the wiki page in the content of an activity.
type ActivityWiki struct {
	ID      int
	Name    string
	Content string
	// Diff is the difference made by the update. It is set only for
	// [ActivityTypeWikiUpdated], and can be empty even for it, such as when a
	// file was attached.
	Diff string
	// Version is the version of the page after the update. It is set only
	// for [ActivityTypeWikiUpdated], and can be 0 even for it, such as when a
	// file was attached.
	Version int
	// Attachments is the files attached by the update. Only ID, Name and Size
	// are set, since the activity returns only them.
	Attachments []*Attachment
}

// ActivityFile represents the shared file in the content of an activity.
type ActivityFile struct {
	ID int
	// Dir is the directory of the file, such as "/docs/".
	Dir  string
	Name string
	Size int64
}

// ActivityGit represents the Git repository in the content of an activity.
//
// Only Repository is set for [ActivityTypeGitRepositoryCreated]. The other
// fields describe the push of [ActivityTypeGitPushed].
type ActivityGit struct {
	Repository *ActivityGitRepository
	// ChangeType is the kind of change to Ref, such as "create" or "update".
	ChangeType string
	// RevisionType is the kind of revisions pushed, such as "commit".
	RevisionType  string
	Ref           string
	RevisionCount int
	Revisions     []*ActivityGitRevision
}

// ActivityGitRepository represents the repository in the content of an
// activity. It holds only what the activity returns; get the repository with
// this ID for the rest.
type ActivityGitRepository struct {
	ID          int
	Name        string
	Description string
}

// ActivityGitRevision represents a revision pushed to a Git repository.
type ActivityGitRevision struct {
	// Rev is the commit hash.
	Rev string
	// Comment is the commit message.
	Comment string
}

// ActivityPullRequest represents the pull request in the content of an
// activity.
type ActivityPullRequest struct {
	ID          int
	Number      int
	Summary     string
	Description string
	// Comment is set for the activities that add a comment.
	Comment *ActivityPullRequestComment
	// Changes is the changes made by the update.
	Changes []*ActivityChange
	// Issue is the issue linked to the pull request, or nil if none is
	// linked.
	Issue      *ActivityPullRequestIssue
	Repository *ActivityGitRepository
}

// ActivityPullRequestIssue represents the issue linked to a pull request in
// the content of an activity. It holds only what the activity returns; get the
// issue with this ID for the rest.
type ActivityPullRequestIssue struct {
	ID          int
	KeyID       int
	IssueKey    string
	Summary     string
	Description string
}

// ActivityPullRequestComment represents the comment in the content of an
// activity about a pull request. It holds only what the activity returns; get
// the pull request comment with this ID for the rest.
type ActivityPullRequestComment struct {
	ID      int
	Content string
}

// ActivityMilestone represents the milestone in the content of an activity.
//
// StartDate, ReleaseDueDate and Description are set for
// [ActivityTypeMilestoneCreated] and [ActivityTypeMilestoneDeleted]. Changes
// is set for [ActivityTypeMilestoneUpdated].
type ActivityMilestone struct {
	ID   int
	Name string
	// StartDate is the start date in the "yyyy-MM-dd" format, or empty if
	// not set.
	StartDate string
	// ReleaseDueDate is the release due date in the "yyyy-MM-dd" format, or
	// empty if not set.
	ReleaseDueDate string
	Description    string
	// Changes is the changes made by the update.
	Changes []*ActivityChange
}

// ActivityStatus represents the deleted issue status in the content of an
// activity. The activity does not return the ID of the status.
type ActivityStatus struct {
	Name string
	// Issues is the issues changed by the deletion.
	Issues []*ActivityIssueMultiItem
	// Change is the change made to Issues. It can be nil, such as when Issues
	// is empty.
	Change *ActivityIssueMultiChange
}

// ActivityChange represents a change in the content of an activity.
type ActivityChange struct {
	// Field is the name of the changed field, such as "status" or "assignee".
	Field    string
	NewValue string
	OldValue string
}

// ChangeLog represents a history of changes made to an issue.
//
// AttachmentInfo has only ID and Name set, since the change log returns only
// them.
type ChangeLog struct {
	Field            string
	NewValue         string
	OriginalValue    string
	AttachmentInfo   *Attachment
	AttributeInfo    *ChangeLogAttributeInfo
	NotificationInfo *ChangeLogNotificationInfo
}

// ChangeLogAttributeInfo represents the custom field involved in a change log entry.
type ChangeLogAttributeInfo struct {
	ID int
	// TypeID is the kind of the custom field. The values differ from
	// [CustomFieldType]:
	//   - 1: Text and Sentence
	//   - 2: Number
	//   - 3: Date
	//   - 4: Single list, Multiple list, Checkbox and Radio
	TypeID int
}

// ChangeLogNotificationInfo represents the notification involved in a change log entry.
type ChangeLogNotificationInfo struct {
	Type string
}

// IssueComment represents a comment on an issue.
//
// The IDs of issue comments are separate from the IDs of pull request
// comments ([PullRequestComment]).
type IssueComment struct {
	ID            int
	ProjectID     int
	IssueID       int
	Content       string
	ChangeLogs    []*ChangeLog
	CreatedUser   *User
	Created       time.Time
	Updated       time.Time
	Stars         []*Star
	Notifications []*Notification
}

// PullRequestComment represents a comment on a pull request.
//
// The IDs of pull request comments are separate from the IDs of issue comments
// ([IssueComment]).
type PullRequestComment struct {
	ID int
	// Location is the line of the diff that the comment is on. It is nil when the
	// comment is not on a line of the diff.
	Location      *PullRequestCommentLocation
	Content       string
	ChangeLogs    []*ChangeLog
	CreatedUser   *User
	Created       time.Time
	Updated       time.Time
	Stars         []*Star
	Notifications []*Notification
}

// PullRequestCommentLocation represents the line of the diff that a pull request
// comment is on.
type PullRequestCommentLocation struct {
	// FilePath is the path of the file in the repository.
	FilePath string
	// Position is the position of the line in the diff of the whole file,
	// starting at 1. Unchanged, removed and added lines all count, so it is not a
	// line number of the file before or after the change.
	Position int
	// OldBlobID is the ID of the Git blob of the file before the change. It is
	// empty when the pull request adds the file. A file that is renamed and
	// changed counts as added.
	OldBlobID string
	// NewBlobID is the ID of the Git blob of the file after the change.
	NewBlobID string
}

// FileData represents a downloaded binary file with its metadata.
// Body must be closed by the caller after use.
//
// Filename is the base name taken from the Content-Disposition header, or ""
// when none is given. It never contains a path separator, but it is chosen by
// whoever uploaded the file, so it may collide with other files or be reserved
// on some platforms. When saving the file, open the destination directory with
// [os.OpenRoot] and create the file through the returned [os.Root].
type FileData struct {
	Body        io.ReadCloser
	Filename    string
	ContentType string
}

// Notification represents a notification delivered to a user.
type Notification struct {
	ID          int
	AlreadyRead bool
	// Reason is the reason the notification was sent, such as [NotificationReasonIssueAssigned].
	Reason              NotificationReason
	ResourceAlreadyRead bool
	Project             *Project
	Issue               *Issue
	IssueComment        *IssueComment
	// Repository is the repository of the pull request the notification is about.
	// Only ID, Name and Description are set.
	Repository         *GitRepository
	PullRequest        *PullRequest
	PullRequestComment *PullRequestComment
	Document           *Document
	// DocumentComment is the comment on a document that the notification is about.
	// For a reply to a comment, it is the comment, with the reply in Replies.
	DocumentComment *DocumentComment
	Sender          *User
	User            *User
	Created         time.Time
}

// SharedFile represents a file shared within the project or space.
type SharedFile struct {
	ID          int            `json:"id"`
	Type        SharedFileType `json:"type"`
	Dir         string         `json:"dir"`
	Name        string         `json:"name"`
	Size        int64          `json:"size"`
	CreatedUser *User          `json:"createdUser"`
	Created     time.Time      `json:"created"`
	UpdatedUser *User          `json:"updatedUser"`
	Updated     time.Time      `json:"updated"`

	ProjectID int `json:"projectId"`
}

// MarshalJSON encodes the shared file in the format of the Backlog API. A time
// without a value is null.
func (f SharedFile) MarshalJSON() ([]byte, error) {
	return marshalModel(f)
}

// WikiTag represents a tag attached to a wiki page.
//
// The tags of wiki pages are separate from the tags of documents
// ([DocumentTag]), and their IDs do not refer to the same tags.
type WikiTag struct {
	ID   int
	Name string
}

// Version represents a version or milestone in a project.
//
// StartDate and ReleaseDueDate hold midnight UTC of the date
// (e.g. 2014-07-01T00:00:00Z is 2014-07-01).
// Use t.Format(time.DateOnly) to get the date.
type Version struct {
	ID             int       `json:"id"`
	ProjectID      int       `json:"projectId"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	StartDate      time.Time `json:"startDate"`
	ReleaseDueDate time.Time `json:"releaseDueDate"`
	Archived       bool      `json:"archived"`
	DisplayOrder   int       `json:"displayOrder"`
}

// MarshalJSON encodes the version in the format of the Backlog API. A time
// without a value is null.
func (v Version) MarshalJSON() ([]byte, error) {
	return marshalModel(v)
}

// Watching represents an item in a user's watching list.
type Watching struct {
	ID int
	// ResourceAlreadyRead reports whether the watched issue is read.
	ResourceAlreadyRead bool
	Note                string
	Type                string
	Issue               *Issue
	LastContentUpdated  time.Time
	Created             time.Time
	Updated             time.Time
}
