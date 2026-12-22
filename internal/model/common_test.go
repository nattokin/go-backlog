package model

import (
	"testing"
	"time"
)

func TestAttachment_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "a.png",
    "size": 2,
    "createdUser": {"id": 3},
    "created": "2024-01-01T00:00:00Z"
}`, Attachment{
		ID:          1,
		Name:        "a.png",
		Size:        2,
		CreatedUser: &User{ID: 3},
		Created:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}

func TestAttachmentInfo_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "a.png"
}`, AttachmentInfo{
		ID:   1,
		Name: "a.png",
	})
}

func TestAttributeInfo_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "typeId": "2"
}`, AttributeInfo{
		ID:     1,
		TypeID: "2",
	})
}

func TestNotificationInfo_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "type": "issue.update"
}`, NotificationInfo{
		Type: "issue.update",
	})
}

func TestChangeLog_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "field": "status",
    "newValue": "2",
    "originalValue": "1",
    "attachmentInfo": {"id": 1},
    "attributeInfo": {"id": 2},
    "notificationInfo": {"type": "issue.update"}
}`, ChangeLog{
		Field:            "status",
		NewValue:         "2",
		OriginalValue:    "1",
		AttachmentInfo:   &AttachmentInfo{ID: 1},
		AttributeInfo:    &AttributeInfo{ID: 2},
		NotificationInfo: &NotificationInfo{Type: "issue.update"},
	})
}

func TestComment_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "content": "comment",
    "changeLog": [{"field": "status"}],
    "createdUser": {"id": 2},
    "created": "2024-01-01T00:00:00Z",
    "updated": "2024-01-02T00:00:00Z",
    "stars": [{"id": 3}],
    "notifications": [{"id": 4}],
    "projectId": 5,
    "issueId": 6,
    "oldBlobId": "89abcdef0123456789abcdef0123456789abcdef",
    "newBlobId": "0123456789abcdef0123456789abcdef01234567",
    "filePath": "docs/guide.md",
    "position": 33
}`, Comment{
		ID:            1,
		Content:       "comment",
		ChangeLogs:    []*ChangeLog{{Field: "status"}},
		CreatedUser:   &User{ID: 2},
		Created:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Updated:       time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		Stars:         []*Star{{ID: 3}},
		Notifications: []*Notification{{ID: 4}},
		ProjectID:     5,
		IssueID:       6,
		OldBlobID:     "89abcdef0123456789abcdef0123456789abcdef",
		NewBlobID:     "0123456789abcdef0123456789abcdef01234567",
		FilePath:      "docs/guide.md",
		Position:      33,
	})
}

func TestDiskUsageBase_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "issue": 1,
    "wiki": 2,
    "file": 3,
    "subversion": 4,
    "git": 5,
    "gitLFS": 6
}`, DiskUsageBase{
		Issue:      1,
		Wiki:       2,
		File:       3,
		Subversion: 4,
		Git:        5,
		GitLFS:     6,
	})
}

func TestNotification_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "alreadyRead": true,
    "reason": 2,
    "resourceAlreadyRead": true,
    "project": {"id": 3},
    "issue": {"id": 4},
    "comment": {"id": 5},
    "repository": {"id": 10},
    "pullRequest": {"id": 6},
    "pullRequestComment": {"id": 7},
    "document": {"id": "a"},
    "documentComment": {"id": "b"},
    "documentCommentReply": {"id": "c"},
    "sender": {"id": 8},
    "user": {"id": 9},
    "created": "2024-01-01T00:00:00Z"
}`, Notification{
		ID:                   1,
		AlreadyRead:          true,
		Reason:               2,
		ResourceAlreadyRead:  true,
		Project:              &Project{ID: 3},
		Issue:                &Issue{ID: 4},
		Comment:              &Comment{ID: 5},
		Repository:           &Repository{ID: 10},
		PullRequest:          &PullRequest{ID: 6},
		PullRequestComment:   &Comment{ID: 7},
		Document:             &Document{ID: "a"},
		DocumentComment:      &DocumentComment{ID: "b"},
		DocumentCommentReply: &DocumentCommentReply{ID: "c"},
		Sender:               &User{ID: 8},
		User:                 &User{ID: 9},
		Created:              time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}

func TestSharedFile_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "type": "file",
    "dir": "/docs/",
    "name": "a.txt",
    "size": 2,
    "createdUser": {"id": 3},
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {"id": 4},
    "updated": "2024-01-02T00:00:00Z",
    "projectId": 5
}`, SharedFile{
		ID:          1,
		Type:        "file",
		Dir:         "/docs/",
		Name:        "a.txt",
		Size:        2,
		CreatedUser: &User{ID: 3},
		Created:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUser: &User{ID: 4},
		Updated:     time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		ProjectID:   5,
	})
}

func TestTag_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "tag"
}`, Tag{
		ID:   1,
		Name: "tag",
	})
}

func TestWatching_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "resourceAlreadyRead": true,
    "note": "note",
    "type": "issue",
    "issue": {"id": 2},
    "lastContentUpdated": "2024-01-01T00:00:00Z",
    "created": "2024-01-02T00:00:00Z",
    "updated": "2024-01-03T00:00:00Z"
}`, Watching{
		ID:                  1,
		ResourceAlreadyRead: true,
		Note:                "note",
		Type:                "issue",
		Issue:               &Issue{ID: 2},
		LastContentUpdated:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Created:             time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		Updated:             time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
	})
}
