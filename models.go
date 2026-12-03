package backlog

import (
	"io"

	"github.com/nattokin/go-backlog/internal/model"
)

// Attachment represents a file attached to an issue, wiki page, or pull request.
type Attachment struct {
	ID   int
	Name string
	// Size is the file size in bytes.
	Size        int
	CreatedUser *User
	Created     Timestamp
}

// Activity represents a recent update or change in the project or space.
type Activity struct {
	ID      int
	Project *Project
	// Type is the type of the activity, such as [ActivityTypeIssueCreated].
	Type          ActivityType
	Content       *ActivityContent
	Notifications []*Notification
	CreatedUser   *User
	Created       Timestamp
}

// ActivityContent represents the detailed content of an activity.
type ActivityContent struct {
	ID          int
	KeyID       int
	Summary     string
	Description string
	Comment     *Comment
}

// ChangeLog represents a history of changes made to an issue.
type ChangeLog struct {
	Field            string
	NewValue         string
	OriginalValue    string
	AttachmentInfo   *ChangeLogAttachmentInfo
	AttributeInfo    *ChangeLogAttributeInfo
	NotificationInfo *ChangeLogNotificationInfo
}

// ChangeLogAttachmentInfo represents the attachment involved in a change log entry.
type ChangeLogAttachmentInfo struct {
	ID   int
	Name string
}

// ChangeLogAttributeInfo represents the custom field involved in a change log entry.
type ChangeLogAttributeInfo struct {
	ID     int
	TypeID string
}

// ChangeLogNotificationInfo represents the notification involved in a change log entry.
type ChangeLogNotificationInfo struct {
	Type string
}

// Comment represents a comment on an issue or pull request.
//
// ProjectID and IssueID are set for comments on an issue. They are 0 for
// comments on a pull request, which the API returns without them.
type Comment struct {
	ID            int
	Content       string
	ChangeLogs    []*ChangeLog
	CreatedUser   *User
	Created       Timestamp
	Updated       Timestamp
	Stars         []*Star
	Notifications []*Notification

	ProjectID int
	IssueID   int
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

// Licence represents the licence information for a Backlog space.
type Licence struct {
	Active                            bool
	AttachmentLimit                   int
	AttachmentLimitPerFile            int
	AttachmentNumLimit                int
	Attribute                         bool
	AttributeLimit                    int
	Burndown                          bool
	CommentLimit                      int
	ComponentLimit                    int
	FileSharing                       bool
	Gantt                             bool
	Git                               bool
	IssueLimit                        int
	LicenceTypeID                     int
	LimitDate                         Timestamp
	NulabAccount                      bool
	ParentChildIssue                  bool
	PostIssueByMail                   bool
	ProjectGroup                      bool
	ProjectLimit                      int
	PullRequestAttachmentLimitPerFile int
	PullRequestAttachmentNumLimit     int
	RemoteAddress                     bool
	RemoteAddressLimit                int
	StartedOn                         Timestamp
	StorageLimit                      int64
	Subversion                        bool
	SubversionExternal                bool
	UserLimit                         int
	VersionLimit                      int
	WikiAttachment                    bool
	WikiAttachmentLimitPerFile        int
	WikiAttachmentNumLimit            int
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
	Comment             *Comment
	PullRequest         *PullRequest
	PullRequestComment  *Comment
	Sender              *User
	User                *User
	Created             Timestamp
}

// SharedFile represents a file shared within the project or space.
type SharedFile struct {
	ID          int
	Type        string
	Dir         string
	Name        string
	Size        int
	CreatedUser *User
	Created     Timestamp
	UpdatedUser *User
	Updated     Timestamp

	ProjectID int
}

// Tag represents a tag attached to a wiki page.
type Tag struct {
	ID   int
	Name string
}

// Team represents a team within a space.
type Team struct {
	ID           int
	Name         string
	Members      []*User
	DisplayOrder int
	CreatedUser  *User
	Created      Timestamp
	UpdatedUser  *User
	Updated      Timestamp
}

// Version represents a version or milestone in a project.
//
// StartDate and ReleaseDueDate hold midnight of the date in the space's time zone, expressed in UTC
// (e.g. 2014-06-30T15:00:00Z is 2014-07-01 in Asia/Tokyo).
// Use t.In(loc).Format(time.DateOnly) to get the date, where loc is the space's time zone.
type Version struct {
	ID             int
	ProjectID      int
	Name           string
	Description    string
	StartDate      Timestamp
	ReleaseDueDate Timestamp
	Archived       bool
	DisplayOrder   int
}

// Watching represents an item in a user's watching list.
type Watching struct {
	ID                 int
	AlreadyRead        bool
	Note               string
	Type               string
	Issue              *Issue
	LastContentUpdated Timestamp
	Created            Timestamp
	Updated            Timestamp
}

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

func activityContentFromModel(m *model.ActivityContent) *ActivityContent {
	if m == nil {
		return nil
	}
	return &ActivityContent{
		ID:          m.ID,
		KeyID:       m.KeyID,
		Summary:     m.Summary,
		Description: m.Description,
		Comment:     commentFromModel(m.Comment),
	}
}

func activityFromModel(m *model.Activity) *Activity {
	if m == nil {
		return nil
	}
	notifications := make([]*Notification, len(m.Notifications))
	for i, v := range m.Notifications {
		notifications[i] = notificationFromModel(v)
	}
	return &Activity{
		ID:            m.ID,
		Project:       projectFromModel(m.Project),
		Type:          ActivityType(m.Type),
		Content:       activityContentFromModel(m.Content),
		Notifications: notifications,
		CreatedUser:   userFromModel(m.CreatedUser),
		Created:       Timestamp{m.Created},
	}
}

func activitiesFromModel(ms []*model.Activity) []*Activity {
	result := make([]*Activity, len(ms))
	for i, v := range ms {
		result[i] = activityFromModel(v)
	}
	return result
}

func changeLogFromModel(m *model.ChangeLog) *ChangeLog {
	if m == nil {
		return nil
	}
	out := &ChangeLog{
		Field:         m.Field,
		NewValue:      m.NewValue,
		OriginalValue: m.OriginalValue,
	}
	if m.AttachmentInfo != nil {
		out.AttachmentInfo = &ChangeLogAttachmentInfo{
			ID:   m.AttachmentInfo.ID,
			Name: m.AttachmentInfo.Name,
		}
	}
	if m.AttributeInfo != nil {
		out.AttributeInfo = &ChangeLogAttributeInfo{
			ID:     m.AttributeInfo.ID,
			TypeID: m.AttributeInfo.TypeID,
		}
	}
	if m.NotificationInfo != nil {
		out.NotificationInfo = &ChangeLogNotificationInfo{
			Type: m.NotificationInfo.Type,
		}
	}
	return out
}

func attachmentFromModel(m *model.Attachment) *Attachment {
	if m == nil {
		return nil
	}
	return &Attachment{
		ID:          m.ID,
		Name:        m.Name,
		Size:        m.Size,
		CreatedUser: userFromModel(m.CreatedUser),
		Created:     Timestamp{m.Created},
	}
}

func attachmentsFromModel(m []*model.Attachment) []*Attachment {
	if m == nil {
		return nil
	}
	result := make([]*Attachment, len(m))
	for i, v := range m {
		result[i] = attachmentFromModel(v)
	}
	return result
}

func commentFromModel(m *model.Comment) *Comment {
	if m == nil {
		return nil
	}
	changeLogs := make([]*ChangeLog, len(m.ChangeLogs))
	for i, v := range m.ChangeLogs {
		changeLogs[i] = changeLogFromModel(v)
	}
	notifications := make([]*Notification, len(m.Notifications))
	for i, v := range m.Notifications {
		notifications[i] = notificationFromModel(v)
	}
	return &Comment{
		ID:            m.ID,
		Content:       m.Content,
		ChangeLogs:    changeLogs,
		CreatedUser:   userFromModel(m.CreatedUser),
		Created:       Timestamp{m.Created},
		Updated:       Timestamp{m.Updated},
		Stars:         starsFromModel(m.Stars),
		Notifications: notifications,

		ProjectID: m.ProjectID,
		IssueID:   m.IssueID,
	}
}

func notificationFromModel(m *model.Notification) *Notification {
	if m == nil {
		return nil
	}
	return &Notification{
		ID:                  m.ID,
		AlreadyRead:         m.AlreadyRead,
		Reason:              NotificationReason(m.Reason),
		ResourceAlreadyRead: m.ResourceAlreadyRead,
		Project:             projectFromModel(m.Project),
		Issue:               issueFromModel(m.Issue),
		Comment:             commentFromModel(m.Comment),
		PullRequest:         pullRequestFromModel(m.PullRequest),
		PullRequestComment:  commentFromModel(m.PullRequestComment),
		Sender:              userFromModel(m.Sender),
		User:                userFromModel(m.User),
		Created:             Timestamp{m.Created},
	}
}

func sharedFileFromModel(m *model.SharedFile) *SharedFile {
	if m == nil {
		return nil
	}
	return &SharedFile{
		ID:          m.ID,
		Type:        m.Type,
		Dir:         m.Dir,
		Name:        m.Name,
		Size:        m.Size,
		CreatedUser: userFromModel(m.CreatedUser),
		Created:     Timestamp{m.Created},
		UpdatedUser: userFromModel(m.UpdatedUser),
		Updated:     Timestamp{m.Updated},

		ProjectID: m.ProjectID,
	}
}

func sharedFilesFromModel(m []*model.SharedFile) []*SharedFile {
	if m == nil {
		return nil
	}
	result := make([]*SharedFile, len(m))
	for i, v := range m {
		result[i] = sharedFileFromModel(v)
	}
	return result
}

func tagFromModel(m *model.Tag) *Tag {
	if m == nil {
		return nil
	}
	return &Tag{
		ID:   m.ID,
		Name: m.Name,
	}
}

func tagsFromModel(ms []*model.Tag) []*Tag {
	if ms == nil {
		return nil
	}
	result := make([]*Tag, len(ms))
	for i, v := range ms {
		result[i] = tagFromModel(v)
	}
	return result
}

func fileDataFromModel(m *model.FileData) *FileData {
	if m == nil {
		return nil
	}
	return &FileData{
		Body:        m.Body,
		Filename:    m.Filename,
		ContentType: m.ContentType,
	}
}
