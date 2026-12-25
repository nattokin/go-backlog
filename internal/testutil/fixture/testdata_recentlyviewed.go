package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type recentlyViewedFixtures struct {
	// IssueListJSON has the keys that Get List of Recently Viewed Issues returned
	// on a real space, with made-up values.
	IssueListJSON string
	IssueList     []*backlog.RecentlyViewedIssue
	// IssueSingleJSON has the keys that Add Recently Viewed Issue returned on a
	// real space, with made-up values.
	IssueSingleJSON string
	IssueSingle     *backlog.Issue

	// ProjectListJSON has the keys that Get List of Recently Viewed Projects
	// returned on a real space, with made-up values.
	ProjectListJSON   string
	ProjectList       []*backlog.RecentlyViewedProject
	ProjectSingleJSON string
	ProjectSingle     *backlog.Project

	// WikiListJSON has the keys that Get List of Recently Viewed Wikis returned on
	// a real space, with made-up values. No wiki page had tags there, so the tags
	// have the keys that Get Wiki Page returned.
	WikiListJSON string
	WikiList     []*backlog.RecentlyViewedWiki
	// WikiSingleJSON has the keys that Add Recently Viewed Wiki returned on a real
	// space, with made-up values. Its tags are the same as in WikiListJSON.
	WikiSingleJSON string
	WikiSingle     *backlog.Wiki
}

var recentlyViewedAdmin = &backlog.User{
	ID:          1,
	UserID:      "admin",
	Name:        "admin",
	RoleType:    backlog.RoleAdministrator,
	Lang:        "ja",
	MailAddress: "eguchi@nulab.example",
	NulabAccount: &backlog.NulabAccount{
		NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
		Name:     "admin",
		UniqueID: "admin",
		IconURL:  "https://example.com/icons/admin.png",
	},
	Keyword:       "admin ADMIN",
	LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
}

// RecentlyViewed provides test fixtures for RecentlyViewed-related tests.
var RecentlyViewed = recentlyViewedFixtures{
	IssueListJSON: `
[
    {
        "issue": {
            "id": 1,
            "projectId": 1,
            "issueKey": "TEST-1",
            "keyId": 1,
            "issueType": {
                "id": 2,
                "projectId": 1,
                "name": "Task",
                "color": "#7ea800",
                "displayOrder": 0
            },
            "summary": "first issue",
            "description": "",
            "resolution": null,
            "priority": {
                "id": 3,
                "name": "Normal"
            },
            "status": {
                "id": 1,
                "projectId": 1,
                "name": "Open",
                "color": "#ed8077",
                "displayOrder": 1000
            },
            "assignee": null,
            "category": [],
            "versions": [],
            "milestone": [],
            "startDate": null,
            "dueDate": null,
            "estimatedHours": null,
            "actualHours": null,
            "parentIssueId": null,
            "createdUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "created": "2012-07-23T06:10:15Z",
            "updatedUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "updated": "2013-02-07T08:09:49Z",
            "customFields": [],
            "attachments": [],
            "sharedFiles": [],
            "externalFileLinks": [],
            "stars": []
        },
        "updated": "2014-07-11T06:21:07Z"
    },
    {
        "issue": {
            "id": 2,
            "projectId": 1,
            "issueKey": "TEST-2",
            "keyId": 2,
            "issueType": {
                "id": 2,
                "projectId": 1,
                "name": "Task",
                "color": "#7ea800",
                "displayOrder": 0
            },
            "summary": "second issue",
            "description": "",
            "resolution": null,
            "priority": {
                "id": 3,
                "name": "Normal"
            },
            "status": {
                "id": 1,
                "projectId": 1,
                "name": "Open",
                "color": "#ed8077",
                "displayOrder": 1000
            },
            "assignee": null,
            "category": [],
            "versions": [],
            "milestone": [],
            "startDate": null,
            "dueDate": null,
            "estimatedHours": null,
            "actualHours": null,
            "parentIssueId": null,
            "createdUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "created": "2012-07-23T06:10:15Z",
            "updatedUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "updated": "2013-02-07T08:09:49Z",
            "customFields": [],
            "attachments": [],
            "sharedFiles": [],
            "externalFileLinks": [],
            "stars": []
        },
        "updated": "2014-07-10T03:15:42Z"
    }
]
`,
	IssueList: []*backlog.RecentlyViewedIssue{
		{
			Issue: &backlog.Issue{
				ID:        1,
				ProjectID: 1,
				IssueKey:  "TEST-1",
				KeyID:     1,
				IssueType: &backlog.IssueType{
					ID:        2,
					ProjectID: 1,
					Name:      "Task",
					Color:     "#7ea800",
				},
				Summary:  "first issue",
				Priority: &backlog.Priority{ID: 3, Name: "Normal"},
				Status: &backlog.Status{
					ID:           1,
					ProjectID:    1,
					Name:         "Open",
					Color:        "#ed8077",
					DisplayOrder: 1000,
				},
				Categories:        []*backlog.Category{},
				Versions:          []*backlog.Version{},
				Milestones:        []*backlog.Version{},
				CreatedUser:       recentlyViewedAdmin,
				Created:           mustTimestamp("2012-07-23T06:10:15Z"),
				UpdatedUser:       recentlyViewedAdmin,
				Updated:           mustTimestamp("2013-02-07T08:09:49Z"),
				CustomFields:      []*backlog.IssueCustomField{},
				Attachments:       []*backlog.Attachment{},
				SharedFiles:       []*backlog.SharedFile{},
				ExternalFileLinks: []*backlog.ExternalFileLink{},
				Stars:             []*backlog.Star{},
			},
			Updated: mustTimestamp("2014-07-11T06:21:07Z"),
		},
		{
			Issue: &backlog.Issue{
				ID:        2,
				ProjectID: 1,
				IssueKey:  "TEST-2",
				KeyID:     2,
				IssueType: &backlog.IssueType{
					ID:        2,
					ProjectID: 1,
					Name:      "Task",
					Color:     "#7ea800",
				},
				Summary:  "second issue",
				Priority: &backlog.Priority{ID: 3, Name: "Normal"},
				Status: &backlog.Status{
					ID:           1,
					ProjectID:    1,
					Name:         "Open",
					Color:        "#ed8077",
					DisplayOrder: 1000,
				},
				Categories:        []*backlog.Category{},
				Versions:          []*backlog.Version{},
				Milestones:        []*backlog.Version{},
				CreatedUser:       recentlyViewedAdmin,
				Created:           mustTimestamp("2012-07-23T06:10:15Z"),
				UpdatedUser:       recentlyViewedAdmin,
				Updated:           mustTimestamp("2013-02-07T08:09:49Z"),
				CustomFields:      []*backlog.IssueCustomField{},
				Attachments:       []*backlog.Attachment{},
				SharedFiles:       []*backlog.SharedFile{},
				ExternalFileLinks: []*backlog.ExternalFileLink{},
				Stars:             []*backlog.Star{},
			},
			Updated: mustTimestamp("2014-07-10T03:15:42Z"),
		},
	},
	IssueSingleJSON: `
{
    "id": 1,
    "projectId": 1,
    "issueKey": "TEST-1",
    "keyId": 1,
    "issueType": {
        "id": 2,
        "projectId": 1,
        "name": "Task",
        "color": "#7ea800",
        "displayOrder": 0
    },
    "summary": "first issue",
    "description": "",
    "resolution": null,
    "priority": {
        "id": 3,
        "name": "Normal"
    },
    "status": {
        "id": 1,
        "projectId": 1,
        "name": "Open",
        "color": "#ed8077",
        "displayOrder": 1000
    },
    "assignee": null,
    "category": [],
    "versions": [],
    "milestone": [],
    "startDate": null,
    "dueDate": null,
    "estimatedHours": null,
    "actualHours": null,
    "parentIssueId": null,
    "createdUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "eguchi@nulab.example",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "created": "2012-07-23T06:10:15Z",
    "updatedUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "eguchi@nulab.example",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "updated": "2013-02-07T08:09:49Z",
    "customFields": [],
    "attachments": [],
    "sharedFiles": [],
    "externalFileLinks": [],
    "stars": []
}
`,
	IssueSingle: &backlog.Issue{
		ID:        1,
		ProjectID: 1,
		IssueKey:  "TEST-1",
		KeyID:     1,
		IssueType: &backlog.IssueType{
			ID:        2,
			ProjectID: 1,
			Name:      "Task",
			Color:     "#7ea800",
		},
		Summary:  "first issue",
		Priority: &backlog.Priority{ID: 3, Name: "Normal"},
		Status: &backlog.Status{
			ID:           1,
			ProjectID:    1,
			Name:         "Open",
			Color:        "#ed8077",
			DisplayOrder: 1000,
		},
		Categories:        []*backlog.Category{},
		Versions:          []*backlog.Version{},
		Milestones:        []*backlog.Version{},
		CreatedUser:       recentlyViewedAdmin,
		Created:           mustTimestamp("2012-07-23T06:10:15Z"),
		UpdatedUser:       recentlyViewedAdmin,
		Updated:           mustTimestamp("2013-02-07T08:09:49Z"),
		CustomFields:      []*backlog.IssueCustomField{},
		Attachments:       []*backlog.Attachment{},
		SharedFiles:       []*backlog.SharedFile{},
		ExternalFileLinks: []*backlog.ExternalFileLink{},
		Stars:             []*backlog.Star{},
	},
	ProjectListJSON: `
[
    {
        "project": {
            "id": 1,
            "projectKey": "TEST",
            "name": "Test Project",
            "chartEnabled": false,
            "useResolvedForChart": false,
            "subtaskingEnabled": false,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "useWiki": true,
            "useDocument": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": false,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 2147483646,
            "useDevAttributes": true
        },
        "updated": "2014-07-11T06:21:07Z"
    },
    {
        "project": {
            "id": 2,
            "projectKey": "DEMO",
            "name": "Demo Project",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "useWiki": true,
            "useDocument": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": false,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "textFormattingRule": "backlog",
            "archived": false,
            "displayOrder": 2147483646,
            "useDevAttributes": true
        },
        "updated": "2014-07-10T03:15:42Z"
    }
]
`,
	ProjectList: []*backlog.RecentlyViewedProject{
		{
			Project: &backlog.Project{
				ID:                 1,
				ProjectKey:         "TEST",
				Name:               "Test Project",
				TextFormattingRule: backlog.TextFormattingRuleMarkdown,
				UseWiki:            true,
				UseDocument:        true,
				UseFileSharing:     true,
				UseWikiTreeView:    true,
				UseGit:             true,
				DisplayOrder:       2147483646,
				UseDevAttributes:   true,
			},
			Updated: mustTimestamp("2014-07-11T06:21:07Z"),
		},
		{
			Project: &backlog.Project{
				ID:                 2,
				ProjectKey:         "DEMO",
				Name:               "Demo Project",
				ChartEnabled:       true,
				SubtaskingEnabled:  true,
				TextFormattingRule: backlog.TextFormattingRuleBacklog,
				UseWiki:            true,
				UseDocument:        true,
				UseFileSharing:     true,
				UseWikiTreeView:    true,
				UseGit:             true,
				DisplayOrder:       2147483646,
				UseDevAttributes:   true,
			},
			Updated: mustTimestamp("2014-07-10T03:15:42Z"),
		},
	},
	ProjectSingleJSON: `
{
    "id": 1,
    "projectKey": "TEST",
    "name": "Test Project",
    "chartEnabled": false,
    "subtaskingEnabled": false,
    "projectLeaderCanEditProjectLeader": false,
    "textFormattingRule": "markdown"
}
`,
	ProjectSingle: &backlog.Project{
		ID:                 1,
		ProjectKey:         "TEST",
		Name:               "Test Project",
		TextFormattingRule: backlog.TextFormattingRuleMarkdown,
	},
	WikiListJSON: `
[
    {
        "page": {
            "id": 10,
            "projectId": 1,
            "name": "Home",
            "content": "Welcome!",
            "tags": [
                {
                    "id": 12,
                    "name": "proceedings"
                }
            ],
            "attachments": [],
            "sharedFiles": [],
            "stars": [],
            "migration": null,
            "createdUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "created": "2013-05-30T09:11:36Z",
            "updatedUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "updated": "2013-05-30T09:11:36Z"
        },
        "updated": "2014-07-11T06:21:07Z"
    },
    {
        "page": {
            "id": 11,
            "projectId": 1,
            "name": "Guide",
            "content": "How to start.",
            "tags": [
                {
                    "id": 12,
                    "name": "proceedings"
                }
            ],
            "attachments": [],
            "sharedFiles": [],
            "stars": [],
            "migration": null,
            "createdUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "created": "2013-05-30T09:11:36Z",
            "updatedUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "updated": "2013-05-30T09:11:36Z"
        },
        "updated": "2014-07-10T03:15:42Z"
    }
]
`,
	WikiList: []*backlog.RecentlyViewedWiki{
		{
			Page: &backlog.Wiki{
				ID:          10,
				ProjectID:   1,
				Name:        "Home",
				Content:     "Welcome!",
				Tags:        []*backlog.WikiTag{{ID: 12, Name: "proceedings"}},
				Attachments: []*backlog.Attachment{},
				SharedFiles: []*backlog.SharedFile{},
				Stars:       []*backlog.Star{},
				CreatedUser: recentlyViewedAdmin,
				Created:     mustTimestamp("2013-05-30T09:11:36Z"),
				UpdatedUser: recentlyViewedAdmin,
				Updated:     mustTimestamp("2013-05-30T09:11:36Z"),
			},
			Updated: mustTimestamp("2014-07-11T06:21:07Z"),
		},
		{
			Page: &backlog.Wiki{
				ID:          11,
				ProjectID:   1,
				Name:        "Guide",
				Content:     "How to start.",
				Tags:        []*backlog.WikiTag{{ID: 12, Name: "proceedings"}},
				Attachments: []*backlog.Attachment{},
				SharedFiles: []*backlog.SharedFile{},
				Stars:       []*backlog.Star{},
				CreatedUser: recentlyViewedAdmin,
				Created:     mustTimestamp("2013-05-30T09:11:36Z"),
				UpdatedUser: recentlyViewedAdmin,
				Updated:     mustTimestamp("2013-05-30T09:11:36Z"),
			},
			Updated: mustTimestamp("2014-07-10T03:15:42Z"),
		},
	},
	WikiSingleJSON: `
{
    "id": 10,
    "projectId": 1,
    "name": "Home",
    "content": "Welcome!",
    "tags": [
        {
            "id": 12,
            "name": "proceedings"
        }
    ],
    "attachments": [],
    "sharedFiles": [],
    "stars": [],
    "migration": null,
    "createdUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "eguchi@nulab.example",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "created": "2013-05-30T09:11:36Z",
    "updatedUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "eguchi@nulab.example",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "updated": "2013-05-30T09:11:36Z"
}
`,
	WikiSingle: &backlog.Wiki{
		ID:          10,
		ProjectID:   1,
		Name:        "Home",
		Content:     "Welcome!",
		Tags:        []*backlog.WikiTag{{ID: 12, Name: "proceedings"}},
		Attachments: []*backlog.Attachment{},
		SharedFiles: []*backlog.SharedFile{},
		Stars:       []*backlog.Star{},
		CreatedUser: recentlyViewedAdmin,
		Created:     mustTimestamp("2013-05-30T09:11:36Z"),
		UpdatedUser: recentlyViewedAdmin,
		Updated:     mustTimestamp("2013-05-30T09:11:36Z"),
	},
}
