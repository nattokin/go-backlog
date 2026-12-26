package model

import (
	"encoding/json"
	"time"
)

// Activity represents a recent update or change in the project or space.
type Activity struct {
	ID            int              `json:"id,omitempty"`
	Project       *Project         `json:"project,omitempty"`
	Type          int              `json:"type,omitempty"`
	Content       *ActivityContent `json:"content,omitempty"`
	Notifications []*Notification  `json:"notifications,omitempty"`
	CreatedUser   *User            `json:"createdUser,omitempty"`
	Created       time.Time        `json:"created,omitempty"`
}

// UnmarshalJSON decodes content by the resource that type is about, since
// content has a different shape for each resource.
//
// Content is left empty, instead of returning an error, for a type that no
// field covers and for a content that does not decode as expected, so that
// one activity never makes a whole list fail.
func (a *Activity) UnmarshalJSON(data []byte) error {
	type activity Activity
	aux := struct {
		*activity
		Content json.RawMessage `json:"content"`
	}{activity: (*activity)(a)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	a.Content = nil
	if len(aux.Content) == 0 || string(aux.Content) == "null" {
		return nil
	}

	content := &ActivityContent{}
	var target any
	switch {
	case a.Type >= 1 && a.Type <= 4, a.Type == 17:
		content.Issue = &ActivityIssue{}
		target = content.Issue
	case a.Type >= 5 && a.Type <= 7:
		content.Wiki = &ActivityWiki{}
		target = content.Wiki
	case a.Type >= 8 && a.Type <= 10:
		content.File = &ActivityFile{}
		target = content.File
	case a.Type == 12 || a.Type == 13:
		content.Git = &ActivityGit{}
		target = content.Git
	case a.Type >= 18 && a.Type <= 21:
		content.PullRequest = &ActivityPullRequest{}
		target = content.PullRequest
	case a.Type >= 36 && a.Type <= 46, a.Type == 49:
		content.Document = &ActivityDocument{}
		target = content.Document
	case a.Type == 14 || a.Type == 35 || a.Type == 47:
		content.IssueMulti = &ActivityIssueMulti{}
		target = content.IssueMulti
	case a.Type == 48:
		content.DocumentMulti = &ActivityDocumentMulti{}
		target = content.DocumentMulti
	case a.Type == 15 || a.Type == 16 || a.Type == 25 || a.Type == 26:
		content.ProjectMember = &ActivityProjectMember{}
		target = content.ProjectMember
	case a.Type >= 22 && a.Type <= 24:
		content.Milestone = &ActivityMilestone{}
		target = content.Milestone
	case a.Type == 34:
		content.Status = &ActivityStatus{}
		target = content.Status
	default:
		a.Content = content
		return nil
	}
	if err := json.Unmarshal(aux.Content, target); err != nil {
		a.Content = &ActivityContent{}
		return nil
	}
	a.Content = content
	return nil
}

// ActivityContent holds the content of an activity. At most one field is set,
// depending on the type of the activity.
type ActivityContent struct {
	Issue         *ActivityIssue
	Document      *ActivityDocument
	Wiki          *ActivityWiki
	File          *ActivityFile
	Git           *ActivityGit
	PullRequest   *ActivityPullRequest
	IssueMulti    *ActivityIssueMulti
	DocumentMulti *ActivityDocumentMulti
	ProjectMember *ActivityProjectMember
	Milestone     *ActivityMilestone
	Status        *ActivityStatus
}

// ActivityIssue represents the content of an activity about an issue.
type ActivityIssue struct {
	ID                int                         `json:"id,omitempty"`
	KeyID             int                         `json:"key_id,omitempty"`
	Summary           string                      `json:"summary,omitempty"`
	Description       string                      `json:"description,omitempty"`
	Comment           *ActivityIssueComment       `json:"comment,omitempty"`
	Changes           []*ActivityIssueChange      `json:"changes,omitempty"`
	Attachments       []*Attachment               `json:"attachments,omitempty"`
	SharedFiles       []*ActivityFile             `json:"shared_files,omitempty"`
	ExternalFileLinks []*ActivityExternalFileLink `json:"external_file_links,omitempty"`
}

// ActivityExternalFileLink represents a link to an external file in the
// content of an activity about an issue.
type ActivityExternalFileLink struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

// ActivityIssueChange represents a change in the content of an activity about
// an issue.
type ActivityIssueChange struct {
	Field     string `json:"field,omitempty"`
	FieldText string `json:"field_text,omitempty"`
	NewValue  string `json:"new_value,omitempty"`
	OldValue  string `json:"old_value,omitempty"`
	Type      string `json:"type,omitempty"`
}

// ActivityIssueComment represents the comment in the content of an activity
// about an issue.
type ActivityIssueComment struct {
	ID      int    `json:"id,omitempty"`
	Content string `json:"content,omitempty"`
}

// ActivityWiki represents the content of an activity about a wiki page.
type ActivityWiki struct {
	ID          int           `json:"id,omitempty"`
	Name        string        `json:"name,omitempty"`
	Content     string        `json:"content,omitempty"`
	Diff        string        `json:"diff,omitempty"`
	Version     int           `json:"version,omitempty"`
	Attachments []*Attachment `json:"attachments,omitempty"`
}

// ActivityFile represents the content of an activity about a shared file.
type ActivityFile struct {
	ID   int    `json:"id,omitempty"`
	Dir  string `json:"dir,omitempty"`
	Name string `json:"name,omitempty"`
	Size int64  `json:"size,omitempty"`
}

// ActivityGit represents the content of an activity about a Git repository.
type ActivityGit struct {
	Repository    *ActivityGitRepository `json:"repository,omitempty"`
	ChangeType    string                 `json:"change_type,omitempty"`
	RevisionType  string                 `json:"revision_type,omitempty"`
	Ref           string                 `json:"ref,omitempty"`
	RevisionCount int                    `json:"revision_count,omitempty"`
	Revisions     []*ActivityGitRevision `json:"revisions,omitempty"`
}

// ActivityGitRepository represents the repository in the content of an
// activity about a Git repository.
type ActivityGitRepository struct {
	ID          int    `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

// ActivityGitRevision represents a revision in the content of an activity
// about a push to a Git repository.
type ActivityGitRevision struct {
	Rev     string `json:"rev,omitempty"`
	Comment string `json:"comment,omitempty"`
}

// ActivityPullRequest represents the content of an activity about a pull
// request.
type ActivityPullRequest struct {
	ID          int                         `json:"id,omitempty"`
	Number      int                         `json:"number,omitempty"`
	Summary     string                      `json:"summary,omitempty"`
	Description string                      `json:"description,omitempty"`
	Comment     *ActivityPullRequestComment `json:"comment,omitempty"`
	Changes     []*ActivityChange           `json:"changes,omitempty"`
	Issue       *ActivityPullRequestIssue   `json:"issue,omitempty"`
	Repository  *ActivityGitRepository      `json:"repository,omitempty"`
}

// ActivityPullRequestIssue represents the linked issue in the content of an
// activity about a pull request.
type ActivityPullRequestIssue struct {
	ID          int    `json:"id,omitempty"`
	KeyID       int    `json:"key_id,omitempty"`
	IssueKey    string `json:"issue_key,omitempty"`
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
}

// ActivityPullRequestComment represents the comment in the content of an
// activity about a pull request.
type ActivityPullRequestComment struct {
	ID      int    `json:"id,omitempty"`
	Content string `json:"content,omitempty"`
}

// ActivityChange represents a change in the content of an activity.
type ActivityChange struct {
	Field    string `json:"field,omitempty"`
	NewValue string `json:"new_value,omitempty"`
	OldValue string `json:"old_value,omitempty"`
}

// ActivityDocument represents the content of an activity about a document.
type ActivityDocument struct {
	ID        string                        `json:"id,omitempty"`
	Title     string                        `json:"title,omitempty"`
	IsDeleted bool                          `json:"isDeleted,omitempty"`
	Comment   *ActivityDocumentComment      `json:"comment,omitempty"`
	Reply     *ActivityDocumentCommentReply `json:"reply,omitempty"`
}

// ActivityDocumentComment represents the comment in the content of an
// activity about a document.
type ActivityDocumentComment struct {
	ID        string `json:"id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsDeleted bool   `json:"isDeleted,omitempty"`
}

// ActivityDocumentCommentReply represents the reply in the content of an
// activity about a document.
type ActivityDocumentCommentReply struct {
	ID        string `json:"id,omitempty"`
	CommentID string `json:"commentId,omitempty"`
	Content   string `json:"content,omitempty"`
	IsDeleted bool   `json:"isDeleted,omitempty"`
}

// ActivityIssueMulti represents the content of an activity about issues
// changed in bulk.
type ActivityIssueMulti struct {
	TxID    int                         `json:"tx_id,omitempty"`
	Comment *ActivityIssueMultiComment  `json:"comment,omitempty"`
	Link    []*ActivityIssueMultiLink   `json:"link,omitempty"`
	Changes []*ActivityIssueMultiChange `json:"changes,omitempty"`
}

// ActivityIssueMultiComment represents the comment in the content of an
// activity about issues updated in bulk.
type ActivityIssueMultiComment struct {
	Content string `json:"content,omitempty"`
}

// ActivityIssueMultiChange represents a change in the content of an activity
// about issues updated in bulk, or about a deleted issue status.
type ActivityIssueMultiChange struct {
	Field    string `json:"field,omitempty"`
	NewValue string `json:"new_value,omitempty"`
	Type     string `json:"type,omitempty"`
}

// ActivityIssueMultiLink represents an issue in the content of an activity
// about issues changed in bulk, or about a deleted issue status.
type ActivityIssueMultiLink struct {
	ID      int                   `json:"id,omitempty"`
	KeyID   int                   `json:"key_id,omitempty"`
	Title   string                `json:"title,omitempty"`
	Comment *ActivityIssueComment `json:"comment,omitempty"`
}

// ActivityDocumentMulti represents the content of an activity about documents
// created in bulk.
type ActivityDocumentMulti struct {
	Documents []*ActivityDocument `json:"documents,omitempty"`
}

// ActivityProjectMember represents the content of an activity about the
// members of a project.
type ActivityProjectMember struct {
	Users   []*User                       `json:"users,omitempty"`
	Comment string                        `json:"comment,omitempty"`
	Parties []*ActivityProjectMemberParty `json:"parties,omitempty"`
}

// ActivityProjectMemberParty represents a team in the content of an activity
// about the members of a project.
type ActivityProjectMemberParty struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// ActivityMilestone represents the content of an activity about a milestone.
type ActivityMilestone struct {
	ID            int               `json:"id,omitempty"`
	Name          string            `json:"name,omitempty"`
	StartDate     string            `json:"start_date,omitempty"`
	ReferenceDate string            `json:"reference_date,omitempty"`
	Description   string            `json:"description,omitempty"`
	Changes       []*ActivityChange `json:"changes,omitempty"`
}

// ActivityStatus represents the content of an activity about a deleted issue
// status.
type ActivityStatus struct {
	DeletedStatus *ActivityDeletedStatus    `json:"deletedStatus,omitempty"`
	Link          []*ActivityIssueMultiLink `json:"link,omitempty"`
	Change        *ActivityIssueMultiChange `json:"change,omitempty"`
}

// ActivityDeletedStatus represents the status in the content of an activity
// about a deleted issue status.
type ActivityDeletedStatus struct {
	Name string `json:"name,omitempty"`
}
