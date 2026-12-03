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
    "issueId": 6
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

func TestLicence_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "active": true,
    "attachmentLimit": 1,
    "attachmentLimitPerFile": 2,
    "attachmentNumLimit": 3,
    "attribute": true,
    "attributeLimit": 4,
    "burndown": true,
    "commentLimit": 5,
    "componentLimit": 6,
    "fileSharing": true,
    "gantt": true,
    "git": true,
    "issueLimit": 7,
    "licenceTypeId": 8,
    "limitDate": "2024-01-01T00:00:00Z",
    "nulabAccount": true,
    "parentChildIssue": true,
    "postIssueByMail": true,
    "projectGroup": true,
    "projectLimit": 9,
    "pullRequestAttachmentLimitPerFile": 10,
    "pullRequestAttachmentNumLimit": 11,
    "remoteAddress": true,
    "remoteAddressLimit": 12,
    "startedOn": "2024-01-02T00:00:00Z",
    "storageLimit": 13,
    "subversion": true,
    "subversionExternal": true,
    "userLimit": 14,
    "versionLimit": 15,
    "wikiAttachment": true,
    "wikiAttachmentLimitPerFile": 16,
    "wikiAttachmentNumLimit": 17
}`, Licence{
		Active:                            true,
		AttachmentLimit:                   1,
		AttachmentLimitPerFile:            2,
		AttachmentNumLimit:                3,
		Attribute:                         true,
		AttributeLimit:                    4,
		Burndown:                          true,
		CommentLimit:                      5,
		ComponentLimit:                    6,
		FileSharing:                       true,
		Gantt:                             true,
		Git:                               true,
		IssueLimit:                        7,
		LicenceTypeID:                     8,
		LimitDate:                         time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		NulabAccount:                      true,
		ParentChildIssue:                  true,
		PostIssueByMail:                   true,
		ProjectGroup:                      true,
		ProjectLimit:                      9,
		PullRequestAttachmentLimitPerFile: 10,
		PullRequestAttachmentNumLimit:     11,
		RemoteAddress:                     true,
		RemoteAddressLimit:                12,
		StartedOn:                         time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		StorageLimit:                      13,
		Subversion:                        true,
		SubversionExternal:                true,
		UserLimit:                         14,
		VersionLimit:                      15,
		WikiAttachment:                    true,
		WikiAttachmentLimitPerFile:        16,
		WikiAttachmentNumLimit:            17,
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
    "pullRequest": {"id": 6},
    "pullRequestComment": {"id": 7},
    "sender": {"id": 8},
    "user": {"id": 9},
    "created": "2024-01-01T00:00:00Z"
}`, Notification{
		ID:                  1,
		AlreadyRead:         true,
		Reason:              2,
		ResourceAlreadyRead: true,
		Project:             &Project{ID: 3},
		Issue:               &Issue{ID: 4},
		Comment:             &Comment{ID: 5},
		PullRequest:         &PullRequest{ID: 6},
		PullRequestComment:  &Comment{ID: 7},
		Sender:              &User{ID: 8},
		User:                &User{ID: 9},
		Created:             time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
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

func TestTeam_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "team",
    "members": [{"id": 2}],
    "displayOrder": 3,
    "createdUser": {"id": 4},
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {"id": 5},
    "updated": "2024-01-02T00:00:00Z"
}`, Team{
		ID:           1,
		Name:         "team",
		Members:      []*User{{ID: 2}},
		DisplayOrder: 3,
		CreatedUser:  &User{ID: 4},
		Created:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUser:  &User{ID: 5},
		Updated:      time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	})
}

func TestWatching_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "alreadyRead": true,
    "note": "note",
    "type": "issue",
    "issue": {"id": 2},
    "lastContentUpdated": "2024-01-01T00:00:00Z",
    "created": "2024-01-02T00:00:00Z",
    "updated": "2024-01-03T00:00:00Z"
}`, Watching{
		ID:                 1,
		AlreadyRead:        true,
		Note:               "note",
		Type:               "issue",
		Issue:              &Issue{ID: 2},
		LastContentUpdated: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Created:            time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		Updated:            time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
	})
}
