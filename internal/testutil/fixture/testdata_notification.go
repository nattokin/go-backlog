package fixture

import (
	"encoding/json"

	backlog "github.com/nattokin/go-backlog"
)

type notificationFixtures struct {
	// ListJSON has the keys that Get Notification returned on a real space for a
	// comment on an issue, with made-up values.
	ListJSON string
	List     []*backlog.Notification

	// PullRequestListJSON has the keys that Get Notification returned on a real
	// space for a comment on a pull request, with made-up values. It carries
	// repository, pullRequest and pullRequestComment instead of issue and comment.
	PullRequestListJSON string
	PullRequestList     []*backlog.Notification

	// DocumentListJSON has the keys that Get Notification returned on a real space
	// for a reply to a comment on a document, with made-up values. The reply was in
	// documentComment, and documentCommentReply was null.
	DocumentListJSON string
	DocumentList     []*backlog.Notification

	// CountJSON has the key that Count Notification returned on a real space, with
	// a made-up value.
	CountJSON string

	// ResetUnreadCountJSON has the key that Reset Unread Notification Count
	// returned on a real space, with a made-up value.
	ResetUnreadCountJSON string
}

// Notification provides test fixtures for Notification-related tests.
var Notification = notificationFixtures{
	ListJSON: `
[
    {
        "id": 299,
        "alreadyRead": true,
        "reason": 2,
        "resourceAlreadyRead": true,
        "project": {
            "id": 2,
            "projectKey": "TEST2",
            "name": "test2",
            "chartEnabled": true,
            "useResolvedForChart": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "useWiki": true,
            "useDocument": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "textFormattingRule": "backlog",
            "archived": false,
            "displayOrder": 3,
            "useDevAttributes": true,
            "grandchildIssueEnabled": false
        },
        "issue": {
            "id": 4531,
            "projectId": 2,
            "issueKey": "TEST2-17",
            "keyId": 17,
            "issueType": {
                "id": 7,
                "projectId": 2,
                "name": "Bug",
                "color": "#990000",
                "displayOrder": 0
            },
            "summary": "aaa",
            "description": "",
            "resolution": null,
            "priority": {
                "id": 3,
                "name": "Normal"
            },
            "status": {
                "id": 1,
                "projectId": 2,
                "name": "Open",
                "color": "#ed8077",
                "displayOrder": 1000
            },
            "assignee": {
                "id": 2,
                "userId": "eguchi",
                "name": "eguchi",
                "roleType": 2,
                "lang": null,
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
                    "name": "eguchi",
                    "uniqueId": "eguchi",
                    "iconUrl": "https://example.com/icons/eguchi.png"
                },
                "keyword": "eguchi EGUCHI",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "category": [],
            "versions": [],
            "milestone": [],
            "startDate": "2013-08-29T15:00:00Z",
            "dueDate": "2013-09-03T15:00:00Z",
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
            "created": "2013-04-23T07:38:59Z",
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
            "updated": "2013-09-06T09:25:41Z",
            "customFields": [],
            "attachments": [],
            "sharedFiles": [],
            "externalFileLinks": [],
            "stars": []
        },
        "comment": {
            "id": 7007,
            "projectId": 5,
            "issueId": 50,
            "content": "hoge",
            "changeLog": [],
            "createdUser": {
                "id": 2,
                "userId": "eguchi",
                "name": "eguchi",
                "roleType": 2,
                "lang": null,
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
                    "name": "eguchi",
                    "uniqueId": "eguchi",
                    "iconUrl": "https://example.com/icons/eguchi.png"
                },
                "keyword": "eguchi EGUCHI",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "created": "2013-10-31T06:58:58Z",
            "updated": "2013-10-31T06:58:58Z",
            "stars": [],
            "notifications": []
        },
        "repository": null,
        "pullRequest": null,
        "pullRequestComment": null,
        "document": null,
        "documentComment": null,
        "documentCommentReply": null,
        "sender": {
            "id": 2,
            "userId": "eguchi",
            "name": "eguchi",
            "roleType": 2,
            "lang": null,
            "mailAddress": "eguchi@nulab.example",
            "nulabAccount": {
                "nulabId": "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
                "name": "eguchi",
                "uniqueId": "eguchi",
                "iconUrl": "https://example.com/icons/eguchi.png"
            },
            "keyword": "eguchi EGUCHI",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2013-10-31T06:58:59Z"
    }
]
`,
	List: []*backlog.Notification{
		{
			ID:                  299,
			AlreadyRead:         true,
			Reason:              2,
			ResourceAlreadyRead: true,
			Project: &backlog.Project{
				ID:                  2,
				ProjectKey:          "TEST2",
				Name:                "test2",
				ChartEnabled:        true,
				UseResolvedForChart: true,
				SubtaskingEnabled:   true,
				UseWiki:             true,
				UseDocument:         true,
				UseFileSharing:      true,
				UseWikiTreeView:     true,
				UseGit:              true,
				TextFormattingRule:  backlog.TextFormattingRuleBacklog,
				DisplayOrder:        3,
				UseDevAttributes:    true,
			},
			Issue: &backlog.Issue{
				ID:        4531,
				ProjectID: 2,
				IssueKey:  "TEST2-17",
				KeyID:     17,
				IssueType: &backlog.IssueType{
					ID:           7,
					ProjectID:    2,
					Name:         "Bug",
					Color:        "#990000",
					DisplayOrder: 0,
				},
				Summary:  "aaa",
				Priority: &backlog.Priority{ID: 3, Name: "Normal"},
				Status: &backlog.Status{
					ID:           1,
					ProjectID:    2,
					Name:         "Open",
					Color:        "#ed8077",
					DisplayOrder: 1000,
				},
				Assignee: &backlog.User{
					ID:          2,
					UserID:      "eguchi",
					Name:        "eguchi",
					RoleType:    backlog.RoleNoRestriction,
					MailAddress: "eguchi@nulab.example",
					NulabAccount: &backlog.NulabAccount{
						NulabID:  "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
						Name:     "eguchi",
						UniqueID: "eguchi",
						IconURL:  "https://example.com/icons/eguchi.png",
					},
					Keyword:       "eguchi EGUCHI",
					LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
				},
				Categories: []*backlog.Category{},
				Versions:   []*backlog.Version{},
				Milestones: []*backlog.Version{},
				StartDate:  mustTimestamp("2013-08-29T15:00:00Z"),
				DueDate:    mustTimestamp("2013-09-03T15:00:00Z"),
				CreatedUser: &backlog.User{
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
				},
				Created: mustTimestamp("2013-04-23T07:38:59Z"),
				UpdatedUser: &backlog.User{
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
				},
				Updated:           mustTimestamp("2013-09-06T09:25:41Z"),
				CustomFields:      []*backlog.IssueCustomField{},
				Attachments:       []*backlog.Attachment{},
				SharedFiles:       []*backlog.SharedFile{},
				ExternalFileLinks: []*backlog.ExternalFileLink{},
				Stars:             []*backlog.Star{},
			},
			IssueComment: &backlog.IssueComment{
				ID:         7007,
				Content:    "hoge",
				ChangeLogs: []*backlog.ChangeLog{},
				CreatedUser: &backlog.User{
					ID:          2,
					UserID:      "eguchi",
					Name:        "eguchi",
					RoleType:    backlog.RoleNoRestriction,
					MailAddress: "eguchi@nulab.example",
					NulabAccount: &backlog.NulabAccount{
						NulabID:  "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
						Name:     "eguchi",
						UniqueID: "eguchi",
						IconURL:  "https://example.com/icons/eguchi.png",
					},
					Keyword:       "eguchi EGUCHI",
					LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
				},
				Created:       mustTimestamp("2013-10-31T06:58:58Z"),
				Updated:       mustTimestamp("2013-10-31T06:58:58Z"),
				Stars:         []*backlog.Star{},
				Notifications: []*backlog.Notification{},
				ProjectID:     5,
				IssueID:       50,
			},
			Sender: &backlog.User{
				ID:          2,
				UserID:      "eguchi",
				Name:        "eguchi",
				RoleType:    backlog.RoleNoRestriction,
				MailAddress: "eguchi@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
					Name:     "eguchi",
					UniqueID: "eguchi",
					IconURL:  "https://example.com/icons/eguchi.png",
				},
				Keyword:       "eguchi EGUCHI",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2013-10-31T06:58:59Z"),
		},
	},
	PullRequestListJSON: `
[
    {
        "id": 300,
        "alreadyRead": false,
        "reason": 11,
        "resourceAlreadyRead": false,
        "project": {
            "id": 3,
            "projectKey": "TEST3",
            "name": "test3",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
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
            "displayOrder": 4,
            "useDevAttributes": true,
            "grandchildIssueEnabled": false
        },
        "issue": null,
        "comment": null,
        "repository": {
            "id": 5,
            "name": "app",
            "description": null
        },
        "pullRequest": {
            "id": 2,
            "projectId": 3,
            "repositoryId": 5,
            "number": 1,
            "summary": "test PR",
            "description": "Adds a test.",
            "base": "main",
            "branch": "feature/test",
            "status": {
                "id": 1,
                "name": "Open"
            },
            "assignee": null,
            "issue": null,
            "baseCommit": null,
            "branchCommit": null,
            "mergeCommit": null,
            "closeAt": null,
            "mergeAt": null,
            "createdUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "admin@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "created": "2014-07-10T06:21:07Z",
            "updatedUser": {
                "id": 2,
                "userId": "eguchi",
                "name": "eguchi",
                "roleType": 2,
                "lang": null,
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
                    "name": "eguchi",
                    "uniqueId": "eguchi",
                    "iconUrl": "https://example.com/icons/eguchi.png"
                },
                "keyword": "eguchi EGUCHI",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "updated": "2014-07-11T06:21:07Z",
            "attachments": [],
            "stars": []
        },
        "pullRequestComment": {
            "id": 35,
            "oldBlobId": null,
            "newBlobId": null,
            "filePath": null,
            "position": null,
            "content": "Looks good",
            "changeLog": [],
            "createdUser": {
                "id": 2,
                "userId": "eguchi",
                "name": "eguchi",
                "roleType": 2,
                "lang": null,
                "mailAddress": "eguchi@nulab.example",
                "nulabAccount": {
                    "nulabId": "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
                    "name": "eguchi",
                    "uniqueId": "eguchi",
                    "iconUrl": "https://example.com/icons/eguchi.png"
                },
                "keyword": "eguchi EGUCHI",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "created": "2014-07-11T06:21:07Z",
            "updated": "2014-07-11T06:21:07Z",
            "stars": [],
            "notifications": [
                {
                    "id": 300,
                    "alreadyRead": false,
                    "reason": 11,
                    "user": {
                        "id": 1,
                        "userId": "admin",
                        "name": "admin",
                        "roleType": 1,
                        "lang": "ja",
                        "mailAddress": "admin@nulab.example",
                        "nulabAccount": {
                            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                            "name": "admin",
                            "uniqueId": "admin",
                            "iconUrl": "https://example.com/icons/admin.png"
                        },
                        "keyword": "admin ADMIN",
                        "lastLoginTime": "2022-09-01T06:35:39Z"
                    },
                    "resourceAlreadyRead": false
                }
            ]
        },
        "sender": {
            "id": 2,
            "userId": "eguchi",
            "name": "eguchi",
            "roleType": 2,
            "lang": null,
            "mailAddress": "eguchi@nulab.example",
            "nulabAccount": {
                "nulabId": "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
                "name": "eguchi",
                "uniqueId": "eguchi",
                "iconUrl": "https://example.com/icons/eguchi.png"
            },
            "keyword": "eguchi EGUCHI",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2014-07-11T06:21:07Z",
        "document": null,
        "documentComment": null,
        "documentCommentReply": null
    }
]
`,
	PullRequestList: []*backlog.Notification{
		{
			ID:         300,
			Reason:     backlog.NotificationReasonPullRequestCommented,
			Project:    notificationProject(),
			Repository: &backlog.GitRepository{ID: 5, Name: "app"},
			PullRequest: &backlog.PullRequest{
				ID:           2,
				ProjectID:    3,
				RepositoryID: 5,
				Number:       1,
				Summary:      "test PR",
				Description:  "Adds a test.",
				Base:         "main",
				Branch:       "feature/test",
				Status:       &backlog.PullRequestStatus{ID: 1, Name: "Open"},
				CreatedUser:  notificationRecipient(),
				Created:      mustTimestamp("2014-07-10T06:21:07Z"),
				UpdatedUser:  notificationSender(),
				Updated:      mustTimestamp("2014-07-11T06:21:07Z"),
				Attachments:  []*backlog.Attachment{},
				Stars:        []*backlog.Star{},
			},
			PullRequestComment: &backlog.PullRequestComment{
				ID:          35,
				Content:     "Looks good",
				ChangeLogs:  []*backlog.ChangeLog{},
				CreatedUser: notificationSender(),
				Created:     mustTimestamp("2014-07-11T06:21:07Z"),
				Updated:     mustTimestamp("2014-07-11T06:21:07Z"),
				Stars:       []*backlog.Star{},
				Notifications: []*backlog.Notification{
					{
						ID:     300,
						Reason: backlog.NotificationReasonPullRequestCommented,
						User:   notificationRecipient(),
					},
				},
			},
			Sender:  notificationSender(),
			Created: mustTimestamp("2014-07-11T06:21:07Z"),
		},
	},
	DocumentListJSON: `
[
    {
        "id": 301,
        "alreadyRead": false,
        "reason": 15,
        "resourceAlreadyRead": false,
        "project": {
            "id": 3,
            "projectKey": "TEST3",
            "name": "test3",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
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
            "displayOrder": 4,
            "useDevAttributes": true,
            "grandchildIssueEnabled": false
        },
        "issue": null,
        "comment": null,
        "repository": null,
        "pullRequest": null,
        "pullRequestComment": null,
        "sender": {
            "id": 2,
            "userId": "eguchi",
            "name": "eguchi",
            "roleType": 2,
            "lang": null,
            "mailAddress": "eguchi@nulab.example",
            "nulabAccount": {
                "nulabId": "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
                "name": "eguchi",
                "uniqueId": "eguchi",
                "iconUrl": "https://example.com/icons/eguchi.png"
            },
            "keyword": "eguchi EGUCHI",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2014-07-11T06:21:07Z",
        "document": {
            "id": "019d46599c2d7e19adfa562d5b9019a6",
            "projectId": 3,
            "title": "Release notes",
            "json": null,
            "plain": "Draft",
            "statusId": 1,
            "emoji": null,
            "attachments": [],
            "tags": [],
            "createdUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "admin@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "created": "2014-07-10T06:21:07Z",
            "updatedUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "admin@nulab.example",
                "nulabAccount": {
                    "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                    "name": "admin",
                    "uniqueId": "admin",
                    "iconUrl": "https://example.com/icons/admin.png"
                },
                "keyword": "admin ADMIN",
                "lastLoginTime": "2022-09-01T06:35:39Z"
            },
            "updated": "2014-07-10T06:21:07Z",
            "childDocumentIds": []
        },
        "documentComment": {
            "id": "019d465a795177e3a63069a79bbfe0e8",
            "documentId": "019d46599c2d7e19adfa562d5b9019a6",
            "statusId": 0,
            "content": "{\"type\":\"doc\",\"content\":[{\"type\":\"paragraph\",\"content\":[{\"type\":\"text\",\"text\":\"Is this final?\"}]}]}",
            "plain": "Is this final?",
            "commentType": "comment",
            "createdUserId": 2,
            "created": "2014-07-11T06:20:07Z",
            "updatedUserId": 2,
            "updated": "2014-07-11T06:20:07Z",
            "createdUser": {
                "id": 2,
                "userId": "eguchi",
                "uniqueId": "eguchi",
                "name": "eguchi",
                "mailAddress": "eguchi@nulab.example",
                "roleType": 2,
                "lang": "ja",
                "icon": "icons/default/09.png"
            },
            "replies": [
                {
                    "id": "019d4661a4cc781ba6d94ac1d73e3af6",
                    "documentId": "019d46599c2d7e19adfa562d5b9019a6",
                    "commentId": "019d465a795177e3a63069a79bbfe0e8",
                    "content": "{\"type\":\"doc\",\"content\":[{\"type\":\"paragraph\",\"content\":[{\"type\":\"text\",\"text\":\"Please check it.\"}]}]}",
                    "plain": "Please check it.",
                    "createdUserId": 2,
                    "created": "2014-07-11T06:21:07Z",
                    "updatedUserId": 2,
                    "updated": "2014-07-11T06:21:07Z",
                    "createdUser": {
                        "id": 2,
                        "userId": "eguchi",
                        "uniqueId": "eguchi",
                        "name": "eguchi",
                        "mailAddress": "eguchi@nulab.example",
                        "roleType": 2,
                        "lang": "ja",
                        "icon": "icons/default/09.png"
                    }
                }
            ]
        },
        "documentCommentReply": null
    }
]
`,
	DocumentList: []*backlog.Notification{
		{
			ID:      301,
			Reason:  backlog.NotificationReasonDocumentCommentReplied,
			Project: notificationProject(),
			Document: &backlog.Document{
				ID:               "019d46599c2d7e19adfa562d5b9019a6",
				ProjectID:        3,
				Title:            "Release notes",
				Plain:            "Draft",
				Status:           1,
				Attachments:      []*backlog.Attachment{},
				Tags:             []*backlog.DocumentTag{},
				ChildDocumentIDs: []string{},
				CreatedUser:      notificationRecipient(),
				CreatedUserID:    1,
				Created:          mustTimestamp("2014-07-10T06:21:07Z"),
				UpdatedUser:      notificationRecipient(),
				UpdatedUserID:    1,
				Updated:          mustTimestamp("2014-07-10T06:21:07Z"),
			},
			DocumentComment: &backlog.DocumentComment{
				ID:            "019d465a795177e3a63069a79bbfe0e8",
				DocumentID:    "019d46599c2d7e19adfa562d5b9019a6",
				Status:        backlog.DocumentCommentStatusUnresolved,
				Content:       json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Is this final?"}]}]}`),
				Plain:         "Is this final?",
				Type:          backlog.DocumentCommentTypeComment,
				CreatedUser:   notificationDocumentCommentUser(),
				CreatedUserID: 2,
				Created:       mustTimestamp("2014-07-11T06:20:07Z"),
				UpdatedUserID: 2,
				Updated:       mustTimestamp("2014-07-11T06:20:07Z"),
				Replies: []*backlog.DocumentCommentReply{
					{
						ID:            "019d4661a4cc781ba6d94ac1d73e3af6",
						DocumentID:    "019d46599c2d7e19adfa562d5b9019a6",
						CommentID:     "019d465a795177e3a63069a79bbfe0e8",
						Content:       json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Please check it."}]}]}`),
						Plain:         "Please check it.",
						CreatedUser:   notificationDocumentCommentUser(),
						CreatedUserID: 2,
						Created:       mustTimestamp("2014-07-11T06:21:07Z"),
						UpdatedUserID: 2,
						Updated:       mustTimestamp("2014-07-11T06:21:07Z"),
					},
				},
			},
			Sender:  notificationSender(),
			Created: mustTimestamp("2014-07-11T06:21:07Z"),
		},
	},
	CountJSON:            `{"count": 138}`,
	ResetUnreadCountJSON: `{"count": 4}`,
}

// notificationProject returns the project of the pull request and document
// notifications in Notification.
func notificationProject() *backlog.Project {
	return &backlog.Project{
		ID:                 3,
		ProjectKey:         "TEST3",
		Name:               "test3",
		ChartEnabled:       true,
		SubtaskingEnabled:  true,
		TextFormattingRule: backlog.TextFormattingRuleMarkdown,
		UseWiki:            true,
		UseDocument:        true,
		UseFileSharing:     true,
		UseWikiTreeView:    true,
		UseGit:             true,
		DisplayOrder:       4,
		UseDevAttributes:   true,
	}
}

// notificationSender returns the user who sent the pull request and document
// notifications in Notification.
func notificationSender() *backlog.User {
	return &backlog.User{
		ID:          2,
		UserID:      "eguchi",
		Name:        "eguchi",
		RoleType:    backlog.RoleNoRestriction,
		MailAddress: "eguchi@nulab.example",
		NulabAccount: &backlog.NulabAccount{
			NulabID:  "Hn5tYb2VqKs8WdRm3ZcLx7PgJf9TaUe4oQiBv6NkMwXyCrEzSh",
			Name:     "eguchi",
			UniqueID: "eguchi",
			IconURL:  "https://example.com/icons/eguchi.png",
		},
		Keyword:       "eguchi EGUCHI",
		LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
	}
}

// notificationRecipient returns the user who got the pull request and document
// notifications in Notification.
func notificationRecipient() *backlog.User {
	return &backlog.User{
		ID:          1,
		UserID:      "admin",
		Name:        "admin",
		RoleType:    backlog.RoleAdministrator,
		Lang:        "ja",
		MailAddress: "admin@nulab.example",
		NulabAccount: &backlog.NulabAccount{
			NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
			Name:     "admin",
			UniqueID: "admin",
			IconURL:  "https://example.com/icons/admin.png",
		},
		Keyword:       "admin ADMIN",
		LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
	}
}

// notificationDocumentCommentUser returns the sender in the form that document
// comments and replies have.
func notificationDocumentCommentUser() *backlog.User {
	return &backlog.User{
		ID:           2,
		UserID:       "eguchi",
		Name:         "eguchi",
		RoleType:     backlog.RoleNoRestriction,
		Lang:         "ja",
		MailAddress:  "eguchi@nulab.example",
		NulabAccount: &backlog.NulabAccount{UniqueID: "eguchi"},
		Icon:         "icons/default/09.png",
	}
}
