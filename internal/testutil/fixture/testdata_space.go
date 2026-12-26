package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type spaceFixtures struct {
	// SpaceJSON has the keys that Get Space returned on a real space, with
	// made-up values.
	SpaceJSON string
	Space     *backlog.Space
	// DiskUsageJSON has the keys that Get Space Disk Usage returned on a real
	// space, with made-up values.
	DiskUsageJSON string
	DiskUsage     *backlog.SpaceDiskUsage
	// LicenceJSON has the keys that Get Licence returned on a real space, with
	// made-up values. Licence has no fields for paymentId, paymentMonth and
	// licenceKey, because they were always null and their types are not known.
	LicenceJSON string
	Licence     *backlog.Licence
	// NotificationJSON has the keys that Get Space Notification and Update Space
	// Notification returned on a real space, with made-up values. The updated of a
	// notification that was never set was null there.
	NotificationJSON string
	Notification     *backlog.SpaceNotification
}

// Space provides test fixtures for Space-related tests.
var Space = spaceFixtures{
	SpaceJSON: `
{
    "spaceKey": "nulab",
    "name": "Nulab Inc.",
    "ownerId": 1,
    "lang": "ja",
    "timezone": "Asia/Tokyo",
    "reportSendTime": "08:00:00",
    "textFormattingRule": "markdown",
    "created": "2008-07-06T15:00:00Z",
    "updated": "2013-06-18T07:55:37Z"
}
`,
	Space: &backlog.Space{
		SpaceKey:           "nulab",
		Name:               "Nulab Inc.",
		OwnerID:            1,
		Lang:               "ja",
		Timezone:           "Asia/Tokyo",
		ReportSendTime:     "08:00:00",
		TextFormattingRule: backlog.TextFormattingRuleMarkdown,
		Created:            mustTime("2008-07-06T15:00:00Z"),
		Updated:            mustTime("2013-06-18T07:55:37Z"),
	},
	DiskUsageJSON: `
{
    "capacity": 1073741824,
    "issue": 119511,
    "wiki": 5120,
    "file": 10240,
    "subversion": 20480,
    "git": 40960,
    "gitLFS": 81920,
    "document": 163840,
    "pullRequest": 327680,
    "details": [
        {
            "projectId": 1,
            "issue": 11931,
            "wiki": 4096,
            "file": 8192,
            "subversion": 16384,
            "git": 32768,
            "gitLFS": 65536,
            "document": 131072,
            "pullRequest": 262144
        }
    ]
}
`,
	DiskUsage: &backlog.SpaceDiskUsage{
		Capacity:    1073741824,
		Issue:       119511,
		Wiki:        5120,
		File:        10240,
		Subversion:  20480,
		Git:         40960,
		GitLFS:      81920,
		Document:    163840,
		PullRequest: 327680,
		Details: []*backlog.ProjectDiskUsage{
			{
				ProjectID:   1,
				Issue:       11931,
				Wiki:        4096,
				File:        8192,
				Subversion:  16384,
				Git:         32768,
				GitLFS:      65536,
				Document:    131072,
				PullRequest: 262144,
			},
		},
	},
	LicenceJSON: `
{
    "active": true,
    "attachmentLimit": 0,
    "attachmentLimitPerFile": 10485760,
    "attachmentNumLimit": 50,
    "attribute": true,
    "attributeLimit": 100,
    "burndown": true,
    "commentLimit": 0,
    "componentLimit": 0,
    "fileSharing": true,
    "gantt": true,
    "git": true,
    "issueLimit": 0,
    "licenceTypeId": 51,
    "limitDate": "2019-01-02T15:00:00Z",
    "nulabAccount": true,
    "parentChildIssue": true,
    "grandchildIssueEnabled": false,
    "postIssueByMail": true,
    "projectLimit": 0,
    "pullRequestAttachmentLimitPerFile": 10485760,
    "pullRequestAttachmentNumLimit": 50,
    "remoteAddress": true,
    "remoteAddressLimit": 100,
    "startedOn": "2018-01-03T15:00:00Z",
    "storageLimit": 1073741824000,
    "subversion": true,
    "subversionExternal": true,
    "userLimit": 0,
    "versionLimit": 0,
    "wikiAttachment": true,
    "wikiAttachmentLimitPerFile": 10485760,
    "wikiAttachmentNumLimit": 50,
    "created": "2018-01-03T15:00:00Z",
    "createdUserId": 1,
    "initialCosts": 1000,
    "issueTemplate": true,
    "nulabAppsIntegration": true,
    "price": 2000,
    "subscribedOn": "2018-01-04T15:00:00Z",
    "updated": "2018-12-03T15:00:00Z",
    "updatedUserId": 2,
    "paymentId": null,
    "paymentMonth": null,
    "trialExpiryDate": "2018-02-03T15:00:00Z",
    "licenceKey": null
}
`,
	Licence: &backlog.Licence{
		Active:                            true,
		AttachmentLimitPerFile:            10485760,
		AttachmentNumLimit:                50,
		Attribute:                         true,
		AttributeLimit:                    100,
		Burndown:                          true,
		Created:                           mustTime("2018-01-03T15:00:00Z"),
		CreatedUserID:                     1,
		FileSharing:                       true,
		Gantt:                             true,
		Git:                               true,
		IssueTemplate:                     true,
		LicenceTypeID:                     51,
		LimitDate:                         mustTime("2019-01-02T15:00:00Z"),
		NulabAccount:                      true,
		NulabAppsIntegration:              true,
		ParentChildIssue:                  true,
		PostIssueByMail:                   true,
		PullRequestAttachmentLimitPerFile: 10485760,
		PullRequestAttachmentNumLimit:     50,
		RemoteAddress:                     true,
		RemoteAddressLimit:                100,
		StartedOn:                         mustTime("2018-01-03T15:00:00Z"),
		StorageLimit:                      1073741824000,
		SubscribedOn:                      mustTime("2018-01-04T15:00:00Z"),
		TrialExpiryDate:                   mustTime("2018-02-03T15:00:00Z"),
		Updated:                           mustTime("2018-12-03T15:00:00Z"),
		UpdatedUserID:                     2,
		WikiAttachment:                    true,
		WikiAttachmentLimitPerFile:        10485760,
		WikiAttachmentNumLimit:            50,
	},
	NotificationJSON: `
{
    "content": "Backlog is a project management tool.",
    "updated": "2013-06-18T07:55:37Z"
}
`,
	Notification: &backlog.SpaceNotification{
		Content: "Backlog is a project management tool.",
		Updated: mustTime("2013-06-18T07:55:37Z"),
	},
}
