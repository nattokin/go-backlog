package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type issueCommentFixtures struct {
	SingleJSON string
	Single     *backlog.IssueComment
	ListJSON   string
	List       []*backlog.IssueComment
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
        "mailAddress": "takada@nulab.example"
    },
    "created": "2013-08-05T06:15:06Z",
    "updated": "2013-08-05T06:15:06Z",
    "stars": [],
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
		},
		Created:       mustTimestamp("2013-08-05T06:15:06Z"),
		Updated:       mustTimestamp("2013-08-05T06:15:06Z"),
		Stars:         []*backlog.Star{},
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
            "mailAddress": "takada@nulab.example"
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
			},
			Created:       mustTimestamp("2013-08-05T06:15:06Z"),
			Updated:       mustTimestamp("2013-08-05T06:15:06Z"),
			Stars:         []*backlog.Star{},
			Notifications: []*backlog.Notification{},

			ProjectID: 5,
			IssueID:   50,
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
