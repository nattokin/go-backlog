package model

import (
	"testing"
	"time"
)

func TestDiskUsageSpace_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "capacity": 1,
    "issue": 2,
    "details": [{"projectId": 3}]
}`, DiskUsageSpace{
		DiskUsageBase: DiskUsageBase{Issue: 2},
		Capacity:      1,
		Details:       []*DiskUsageProject{{ProjectID: 3}},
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
    "grandchildIssueEnabled": true,
    "issueLimit": 7,
    "licenceTypeId": 8,
    "limitDate": "2024-01-01T00:00:00Z",
    "nulabAccount": true,
    "parentChildIssue": true,
    "postIssueByMail": true,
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
		GrandchildIssueEnabled:            true,
		IssueLimit:                        7,
		LicenceTypeID:                     8,
		LimitDate:                         time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		NulabAccount:                      true,
		ParentChildIssue:                  true,
		PostIssueByMail:                   true,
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

func TestSpace_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "spaceKey": "example",
    "name": "Example",
    "ownerId": 1,
    "lang": "ja",
    "timezone": "Asia/Tokyo",
    "reportSendTime": "08:00:00",
    "textFormattingRule": "markdown",
    "created": "2024-01-01T00:00:00Z",
    "updated": "2024-01-02T00:00:00Z"
}`, Space{
		SpaceKey:           "example",
		Name:               "Example",
		OwnerID:            1,
		Lang:               "ja",
		Timezone:           "Asia/Tokyo",
		ReportSendTime:     "08:00:00",
		TextFormattingRule: "markdown",
		Created:            time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Updated:            time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	})
}

func TestSpaceNotification_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "content": "notification",
    "updated": "2024-01-01T00:00:00Z"
}`, SpaceNotification{
		Content: "notification",
		Updated: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}
