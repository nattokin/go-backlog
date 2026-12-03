package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type spaceFixtures struct {
	SpaceJSON        string
	Space            *backlog.Space
	DiskUsageJSON    string
	DiskUsage        *backlog.DiskUsageSpace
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
		TextFormattingRule: backlog.FormatMarkdown,
		Created:            mustTimestamp("2008-07-06T15:00:00Z"),
		Updated:            mustTimestamp("2013-06-18T07:55:37Z"),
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
    "details": [
        {
            "projectId": 1,
            "issue": 11931,
            "wiki": 4096,
            "file": 8192,
            "subversion": 16384,
            "git": 32768,
            "gitLFS": 65536
        }
    ]
}
`,
	DiskUsage: &backlog.DiskUsageSpace{
		Capacity:   1073741824,
		Issue:      119511,
		Wiki:       5120,
		File:       10240,
		Subversion: 20480,
		Git:        40960,
		GitLFS:     81920,
		Details: []*backlog.DiskUsageProject{
			{
				ProjectID:  1,
				Issue:      11931,
				Wiki:       4096,
				File:       8192,
				Subversion: 16384,
				Git:        32768,
				GitLFS:     65536,
			},
		},
	},
	NotificationJSON: `
{
    "content": "Backlog is a project management tool.",
    "updated": "2013-06-18T07:55:37Z"
}
`,
	Notification: &backlog.SpaceNotification{
		Content: "Backlog is a project management tool.",
		Updated: mustTimestamp("2013-06-18T07:55:37Z"),
	},
}
