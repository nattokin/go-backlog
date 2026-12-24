package model

import (
	"io"
	"time"
)

// Attachment represents an attached file.
type Attachment struct {
	ID          int       `json:"id,omitempty"`
	Name        string    `json:"name,omitempty"`
	Size        int64     `json:"size,omitempty"`
	CreatedUser *User     `json:"createdUser,omitempty"`
	Created     time.Time `json:"created,omitempty"`
}

// AttachmentInfo represents information about an attachment involved in a change log entry.
type AttachmentInfo struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// AttributeInfo represents information about a custom attribute involved in a change log entry.
type AttributeInfo struct {
	ID     int    `json:"id,omitempty"`
	TypeID string `json:"typeId,omitempty"`
}

// NotificationInfo represents information about a notification involved in a change log entry.
type NotificationInfo struct {
	Type string `json:"type,omitempty"`
}

// ChangeLog represents a history of changes made to an issue.
type ChangeLog struct {
	Field            string            `json:"field,omitempty"`
	NewValue         string            `json:"newValue,omitempty"`
	OriginalValue    string            `json:"originalValue,omitempty"`
	AttachmentInfo   *AttachmentInfo   `json:"attachmentInfo,omitempty"`
	AttributeInfo    *AttributeInfo    `json:"attributeInfo,omitempty"`
	NotificationInfo *NotificationInfo `json:"notificationInfo,omitempty"`
}

// Comment represents a comment on an issue or pull request.
type Comment struct {
	ID            int             `json:"id,omitempty"`
	Content       string          `json:"content,omitempty"`
	ChangeLogs    []*ChangeLog    `json:"changeLog,omitempty"`
	CreatedUser   *User           `json:"createdUser,omitempty"`
	Created       time.Time       `json:"created,omitempty"`
	Updated       time.Time       `json:"updated,omitempty"`
	Stars         []*Star         `json:"stars,omitempty"`
	Notifications []*Notification `json:"notifications,omitempty"`

	ProjectID int `json:"projectId,omitempty"`
	IssueID   int `json:"issueId,omitempty"`

	OldBlobID string `json:"oldBlobId,omitempty"`
	NewBlobID string `json:"newBlobId,omitempty"`
	FilePath  string `json:"filePath,omitempty"`
	Position  int    `json:"position,omitempty"`
}

// DiskUsageBase holds the common disk usage breakdown shared by space and project.
type DiskUsageBase struct {
	Issue      int64 `json:"issue,omitempty"`
	Wiki       int64 `json:"wiki,omitempty"`
	File       int64 `json:"file,omitempty"`
	Subversion int64 `json:"subversion,omitempty"`
	Git        int64 `json:"git,omitempty"`
	GitLFS     int64 `json:"gitLFS,omitempty"`
}

// FileData represents a downloaded binary file with its metadata.
// Body must be closed by the caller after use.
type FileData struct {
	Body        io.ReadCloser
	Filename    string
	ContentType string
}

// Notification represents a notification sent to a user.
type Notification struct {
	ID                   int                   `json:"id,omitempty"`
	AlreadyRead          bool                  `json:"alreadyRead,omitempty"`
	Reason               int                   `json:"reason,omitempty"`
	ResourceAlreadyRead  bool                  `json:"resourceAlreadyRead,omitempty"`
	Project              *Project              `json:"project,omitempty"`
	Issue                *Issue                `json:"issue,omitempty"`
	Comment              *Comment              `json:"comment,omitempty"`
	Repository           *Repository           `json:"repository,omitempty"`
	PullRequest          *PullRequest          `json:"pullRequest,omitempty"`
	PullRequestComment   *Comment              `json:"pullRequestComment,omitempty"`
	Document             *Document             `json:"document,omitempty"`
	DocumentComment      *DocumentComment      `json:"documentComment,omitempty"`
	DocumentCommentReply *DocumentCommentReply `json:"documentCommentReply,omitempty"`
	Sender               *User                 `json:"sender,omitempty"`
	User                 *User                 `json:"user,omitempty"`
	Created              time.Time             `json:"created,omitempty"`
}

// SharedFile represents a file shared within the project or space.
type SharedFile struct {
	ID          int       `json:"id,omitempty"`
	Type        string    `json:"type,omitempty"`
	Dir         string    `json:"dir,omitempty"`
	Name        string    `json:"name,omitempty"`
	Size        int64     `json:"size,omitempty"`
	CreatedUser *User     `json:"createdUser,omitempty"`
	Created     time.Time `json:"created,omitempty"`
	UpdatedUser *User     `json:"updatedUser,omitempty"`
	Updated     time.Time `json:"updated,omitempty"`

	ProjectID int `json:"projectId,omitempty"`
}

// Tag represents a tag attached to a wiki page.
type Tag struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Watching represents an entry in a user's watching list.
type Watching struct {
	ID                  int       `json:"id,omitempty"`
	ResourceAlreadyRead bool      `json:"resourceAlreadyRead,omitempty"`
	Note                string    `json:"note,omitempty"`
	Type                string    `json:"type,omitempty"`
	Issue               *Issue    `json:"issue,omitempty"`
	LastContentUpdated  time.Time `json:"lastContentUpdated,omitempty"`
	Created             time.Time `json:"created,omitempty"`
	Updated             time.Time `json:"updated,omitempty"`
}
