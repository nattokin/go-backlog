package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type issueCommentFixtures struct {
	// SingleJSON has the keys that Get, Add, Update and Delete Comment returned
	// on a real space, with made-up values. The response of Add Comment
	// Notification was not seen there; the official documentation shows the same
	// comment, with notifications.
	SingleJSON string
	Single     *backlog.IssueComment
	// ListJSON has the keys that Get Comment List returned on a real space, with
	// made-up values. The second comment is an update of the issue without a
	// comment, whose content is null.
	ListJSON string
	List     []*backlog.IssueComment
}

// IssueComment provides test fixtures for issue comment tests.
var IssueComment = issueCommentFixtures{
	SingleJSON: `
{
    "id": 1,
    "projectId": 5,
    "issueId": 50,
    "content": "This is a comment.",
    "changeLog": [],
    "createdUser": {
        "id": 5686,
        "userId": "takada",
        "name": "takada",
        "roleType": 2,
        "lang": "ja",
        "mailAddress": "takada@nulab.example",
        "nulabAccount": {
            "nulabId": "Hd7RmW2qLz9XcVb4NtKs8YfGj3PaEu6CoTi1BnQe5ZwMx0UvAr",
            "name": "takada",
            "uniqueId": "takada",
            "iconUrl": "https://example.com/icons/takada.png"
        },
        "keyword": "takada TAKADA",
        "lastLoginTime": "2022-09-03T09:20:10Z"
    },
    "created": "2013-08-05T06:15:06Z",
    "updated": "2013-08-05T06:15:06Z",
    "stars": [
        {
            "id": 75,
            "comment": null,
            "url": "https://example.backlog.com/view/PRJ-1#comment-1",
            "title": "[PRJ-1] First issue",
            "presenter": {
                "id": 5686,
                "userId": "takada",
                "name": "takada",
                "roleType": 2,
                "lang": "ja",
                "mailAddress": "takada@nulab.example",
                "nulabAccount": {
                    "nulabId": "Hd7RmW2qLz9XcVb4NtKs8YfGj3PaEu6CoTi1BnQe5ZwMx0UvAr",
                    "name": "takada",
                    "uniqueId": "takada",
                    "iconUrl": "https://example.com/icons/takada.png"
                },
                "keyword": "takada TAKADA",
                "lastLoginTime": "2022-09-03T09:20:10Z"
            },
            "created": "2013-08-05T07:00:00Z"
        }
    ],
    "notifications": []
}
`,
	Single: &backlog.IssueComment{
		ID:         1,
		Content:    "This is a comment.",
		ChangeLogs: []*backlog.ChangeLog{},
		CreatedUser: &backlog.User{
			ID:          5686,
			UserID:      "takada",
			Name:        "takada",
			RoleType:    backlog.RoleNormalUser,
			Lang:        "ja",
			MailAddress: "takada@nulab.example",
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Hd7RmW2qLz9XcVb4NtKs8YfGj3PaEu6CoTi1BnQe5ZwMx0UvAr",
				Name:     "takada",
				UniqueID: "takada",
				IconURL:  "https://example.com/icons/takada.png",
			},
			Keyword:       "takada TAKADA",
			LastLoginTime: mustTimestamp("2022-09-03T09:20:10Z"),
		},
		Created: mustTimestamp("2013-08-05T06:15:06Z"),
		Updated: mustTimestamp("2013-08-05T06:15:06Z"),
		Stars: []*backlog.Star{
			{
				ID:    75,
				URL:   "https://example.backlog.com/view/PRJ-1#comment-1",
				Title: "[PRJ-1] First issue",
				Presenter: &backlog.User{
					ID:          5686,
					UserID:      "takada",
					Name:        "takada",
					RoleType:    backlog.RoleNormalUser,
					Lang:        "ja",
					MailAddress: "takada@nulab.example",
					NulabAccount: &backlog.NulabAccount{
						NulabID:  "Hd7RmW2qLz9XcVb4NtKs8YfGj3PaEu6CoTi1BnQe5ZwMx0UvAr",
						Name:     "takada",
						UniqueID: "takada",
						IconURL:  "https://example.com/icons/takada.png",
					},
					Keyword:       "takada TAKADA",
					LastLoginTime: mustTimestamp("2022-09-03T09:20:10Z"),
				},
				Created: mustTimestamp("2013-08-05T07:00:00Z"),
			},
		},
		Notifications: []*backlog.Notification{},

		ProjectID: 5,
		IssueID:   50,
	},
	ListJSON: `
[
    {
        "id": 1,
        "projectId": 5,
        "issueId": 50,
        "content": "This is a comment.",
        "changeLog": [],
        "createdUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example",
            "nulabAccount": {
                "nulabId": "Hd7RmW2qLz9XcVb4NtKs8YfGj3PaEu6CoTi1BnQe5ZwMx0UvAr",
                "name": "takada",
                "uniqueId": "takada",
                "iconUrl": "https://example.com/icons/takada.png"
            },
            "keyword": "takada TAKADA",
            "lastLoginTime": "2022-09-03T09:20:10Z"
        },
        "created": "2013-08-05T06:15:06Z",
        "updated": "2013-08-05T06:15:06Z",
        "stars": [],
        "notifications": []
    },
    {
        "id": 2,
        "projectId": 5,
        "issueId": 50,
        "content": null,
        "changeLog": [
            {
                "field": "status",
                "newValue": "In Progress",
                "originalValue": "Open",
                "attachmentInfo": null,
                "attributeInfo": null,
                "notificationInfo": null
            },
            {
                "field": "attachment",
                "newValue": "screenshot.png",
                "originalValue": null,
                "attachmentInfo": {
                    "id": 8,
                    "name": "screenshot.png"
                },
                "attributeInfo": null,
                "notificationInfo": null
            }
        ],
        "createdUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example",
            "nulabAccount": {
                "nulabId": "Hd7RmW2qLz9XcVb4NtKs8YfGj3PaEu6CoTi1BnQe5ZwMx0UvAr",
                "name": "takada",
                "uniqueId": "takada",
                "iconUrl": "https://example.com/icons/takada.png"
            },
            "keyword": "takada TAKADA",
            "lastLoginTime": "2022-09-03T09:20:10Z"
        },
        "created": "2013-08-06T06:15:06Z",
        "updated": "2013-08-06T06:15:06Z",
        "stars": [],
        "notifications": []
    }
]
`,
	List: []*backlog.IssueComment{
		{
			ID:         1,
			Content:    "This is a comment.",
			ChangeLogs: []*backlog.ChangeLog{},
			CreatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNormalUser,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Hd7RmW2qLz9XcVb4NtKs8YfGj3PaEu6CoTi1BnQe5ZwMx0UvAr",
					Name:     "takada",
					UniqueID: "takada",
					IconURL:  "https://example.com/icons/takada.png",
				},
				Keyword:       "takada TAKADA",
				LastLoginTime: mustTimestamp("2022-09-03T09:20:10Z"),
			},
			Created:       mustTimestamp("2013-08-05T06:15:06Z"),
			Updated:       mustTimestamp("2013-08-05T06:15:06Z"),
			Stars:         []*backlog.Star{},
			Notifications: []*backlog.Notification{},

			ProjectID: 5,
			IssueID:   50,
		},
		{
			ID: 2,
			ChangeLogs: []*backlog.ChangeLog{
				{Field: "status", NewValue: "In Progress", OriginalValue: "Open"},
				{
					Field:          "attachment",
					NewValue:       "screenshot.png",
					AttachmentInfo: &backlog.Attachment{ID: 8, Name: "screenshot.png"},
				},
			},
			CreatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNormalUser,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Hd7RmW2qLz9XcVb4NtKs8YfGj3PaEu6CoTi1BnQe5ZwMx0UvAr",
					Name:     "takada",
					UniqueID: "takada",
					IconURL:  "https://example.com/icons/takada.png",
				},
				Keyword:       "takada TAKADA",
				LastLoginTime: mustTimestamp("2022-09-03T09:20:10Z"),
			},
			Created:       mustTimestamp("2013-08-06T06:15:06Z"),
			Updated:       mustTimestamp("2013-08-06T06:15:06Z"),
			Stars:         []*backlog.Star{},
			Notifications: []*backlog.Notification{},

			ProjectID: 5,
			IssueID:   50,
		},
	},
}

type pullRequestCommentFixtures struct {
	SingleJSON string
	Single     *backlog.PullRequestComment
	ListJSON   string
	List       []*backlog.PullRequestComment
}

// PullRequestComment provides test fixtures for pull request comment tests.
var PullRequestComment = pullRequestCommentFixtures{
	SingleJSON: `
{
    "id": 1,
    "content": "This is a comment.",
    "changeLog": [],
    "createdUser": {
        "id": 5686,
        "userId": "takada",
        "name": "takada",
        "roleType": 2,
        "lang": "ja",
        "mailAddress": "takada@nulab.example"
    },
    "created": "2013-08-05T06:15:06Z",
    "updated": "2013-08-05T06:15:06Z",
    "stars": [],
    "notifications": []
}
`,
	Single: &backlog.PullRequestComment{
		ID:         1,
		Content:    "This is a comment.",
		ChangeLogs: []*backlog.ChangeLog{},
		CreatedUser: &backlog.User{
			ID:          5686,
			UserID:      "takada",
			Name:        "takada",
			RoleType:    backlog.RoleNormalUser,
			Lang:        "ja",
			MailAddress: "takada@nulab.example",
		},
		Created:       mustTimestamp("2013-08-05T06:15:06Z"),
		Updated:       mustTimestamp("2013-08-05T06:15:06Z"),
		Stars:         []*backlog.Star{},
		Notifications: []*backlog.Notification{},
	},
	ListJSON: `
[
    {
        "id": 1,
        "content": "This is a comment.",
        "changeLog": [],
        "createdUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example"
        },
        "created": "2013-08-05T06:15:06Z",
        "updated": "2013-08-05T06:15:06Z",
        "stars": [],
        "notifications": []
    },
    {
        "id": 2,
        "content": "Second comment.",
        "changeLog": [],
        "createdUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example"
        },
        "created": "2013-08-06T06:15:06Z",
        "updated": "2013-08-06T06:15:06Z",
        "stars": [],
        "notifications": []
    }
]
`,
	List: []*backlog.PullRequestComment{
		{
			ID:         1,
			Content:    "This is a comment.",
			ChangeLogs: []*backlog.ChangeLog{},
			CreatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNormalUser,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
			},
			Created:       mustTimestamp("2013-08-05T06:15:06Z"),
			Updated:       mustTimestamp("2013-08-05T06:15:06Z"),
			Stars:         []*backlog.Star{},
			Notifications: []*backlog.Notification{},
		},
		{
			ID:         2,
			Content:    "Second comment.",
			ChangeLogs: []*backlog.ChangeLog{},
			CreatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNormalUser,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
			},
			Created:       mustTimestamp("2013-08-06T06:15:06Z"),
			Updated:       mustTimestamp("2013-08-06T06:15:06Z"),
			Stars:         []*backlog.Star{},
			Notifications: []*backlog.Notification{},
		},
	},
}
