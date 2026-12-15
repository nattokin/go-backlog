package fixture

import (
	"encoding/json"

	"github.com/nattokin/go-backlog"
)

type activityFixtures struct {
	ListJSON   string
	List       []*backlog.Activity
	SingleJSON string
	Single     *backlog.Activity
}

// activitySVNContentJSON is the content of the Subversion activity in
// Activity.ListJSON, kept apart so that Activity.List can hold it as is.
const activitySVNContentJSON = `{
            "rev": 42,
            "comment": "Fix the build"
        }`

// Activity provides test fixtures for Activity-related tests.
var Activity = activityFixtures{
	ListJSON: `
[
    {
        "id": 3153,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true
        },
        "type": 2,
        "content": {
            "id": 4809,
            "key_id": 121,
            "summary": "Fix the login page",
            "description": "The login page does not load.",
            "comment": {
                "id": 7237,
                "content": "Fixed in the latest build."
            },
            "changes": [
                {
                    "field": "status",
                    "new_value": "4",
                    "old_value": "1",
                    "type": "standard"
                }
            ],
            "attachments": [],
            "shared_files": [],
            "external_file_links": []
        },
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example",
            "nulabAccount": null,
            "keyword": "admin ADMIN",
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-21T06:48:40Z"
    },
    {
        "id": 3154,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true
        },
        "type": 40,
        "content": {
            "id": "01939983409c79d5a06a49859789e38f",
            "title": "Release notes",
            "isDeleted": false,
            "comment": {
                "id": "0193998340a17e6bb1e0e8fd0e83c6a4",
                "content": "Please check the wording.",
                "isDeleted": false
            },
            "reply": null
        },
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example"
        },
        "created": "2014-07-22T01:00:00Z"
    },
    {
        "id": 3155,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true
        },
        "type": 43,
        "content": {
            "id": "01939983409c79d5a06a49859789e38f",
            "title": "Release notes",
            "isDeleted": false,
            "comment": null,
            "reply": {
                "id": "0193998340b27c1d9f4e0a5b6c7d8e9f",
                "commentId": "0193998340a17e6bb1e0e8fd0e83c6a4",
                "content": "Updated.",
                "isDeleted": false
            }
        },
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example"
        },
        "created": "2014-07-22T02:00:00Z"
    },
    {
        "id": 3156,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true
        },
        "type": 6,
        "content": {
            "id": 112,
            "name": "Home",
            "content": "Welcome to the wiki.",
            "diff": "1c1\n< Welcome.\n---\n> Welcome to the wiki.",
            "version": 2,
            "attachments": [],
            "shared_files": []
        },
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example"
        },
        "created": "2014-07-22T03:00:00Z"
    },
    {
        "id": 3157,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true
        },
        "type": 8,
        "content": {
            "id": 825,
            "dir": "/docs/",
            "name": "manual.pdf",
            "size": 2048
        },
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example"
        },
        "created": "2014-07-22T04:00:00Z"
    },
    {
        "id": 3158,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true
        },
        "type": 12,
        "content": {
            "repository": {
                "id": 21,
                "name": "app",
                "description": null
            },
            "change_type": "update",
            "revision_type": "commit",
            "ref": "refs/heads/main",
            "revision_count": 1,
            "revisions": [
                {
                    "rev": "3f2a9c1d8e7b6a5f4e3d2c1b0a9f8e7d6c5b4a39",
                    "comment": "Fix the login page"
                }
            ]
        },
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example"
        },
        "created": "2014-07-22T05:00:00Z"
    },
    {
        "id": 3159,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true
        },
        "type": 20,
        "content": {
            "id": 301,
            "number": 7,
            "summary": "Add the login page",
            "description": "",
            "comment": {
                "id": 501,
                "content": "Looks good."
            },
            "changes": [
                {
                    "field": "status",
                    "new_value": "3",
                    "old_value": "1"
                }
            ],
            "issue": null,
            "repository": {
                "id": 21,
                "name": "app",
                "description": null
            }
        },
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example"
        },
        "created": "2014-07-22T06:00:00Z"
    },
    {
        "id": 3160,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "subtaskingEnabled": true,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true
        },
        "type": 11,
        "content": ` + activitySVNContentJSON + `,
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example"
        },
        "created": "2014-07-22T07:00:00Z"
    }
]
`,
	List: []*backlog.Activity{
		{
			ID:      3153,
			Project: activityProject(),
			Type:    backlog.ActivityTypeIssueUpdated,
			Content: &backlog.ActivityContent{
				Issue: &backlog.ActivityIssue{
					ID:          4809,
					KeyID:       121,
					Summary:     "Fix the login page",
					Description: "The login page does not load.",
					Comment: &backlog.ActivityIssueComment{
						ID:      7237,
						Content: "Fixed in the latest build.",
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser: &backlog.User{
				ID:            1,
				UserID:        "admin",
				Name:          "admin",
				RoleType:      backlog.RoleAdministrator,
				Lang:          "ja",
				MailAddress:   "eguchi@nulab.example",
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2014-07-21T06:00:00Z"),
			},
			Created: mustTimestamp("2014-07-21T06:48:40Z"),
		},
		{
			ID:      3154,
			Project: activityProject(),
			Type:    backlog.ActivityTypeDocumentCommented,
			Content: &backlog.ActivityContent{
				Document: &backlog.ActivityDocument{
					ID:    "01939983409c79d5a06a49859789e38f",
					Title: "Release notes",
					Comment: &backlog.ActivityDocumentComment{
						ID:      "0193998340a17e6bb1e0e8fd0e83c6a4",
						Content: "Please check the wording.",
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTimestamp("2014-07-22T01:00:00Z"),
		},
		{
			ID:      3155,
			Project: activityProject(),
			Type:    backlog.ActivityTypeDocumentCommentReplyCreated,
			Content: &backlog.ActivityContent{
				Document: &backlog.ActivityDocument{
					ID:    "01939983409c79d5a06a49859789e38f",
					Title: "Release notes",
					Reply: &backlog.ActivityDocumentCommentReply{
						ID:        "0193998340b27c1d9f4e0a5b6c7d8e9f",
						CommentID: "0193998340a17e6bb1e0e8fd0e83c6a4",
						Content:   "Updated.",
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTimestamp("2014-07-22T02:00:00Z"),
		},
		{
			ID:      3156,
			Project: activityProject(),
			Type:    backlog.ActivityTypeWikiUpdated,
			Content: &backlog.ActivityContent{
				Wiki: &backlog.ActivityWiki{
					ID:      112,
					Name:    "Home",
					Content: "Welcome to the wiki.",
					Diff:    "1c1\n< Welcome.\n---\n> Welcome to the wiki.",
					Version: 2,
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTimestamp("2014-07-22T03:00:00Z"),
		},
		{
			ID:      3157,
			Project: activityProject(),
			Type:    backlog.ActivityTypeFileAdded,
			Content: &backlog.ActivityContent{
				File: &backlog.ActivityFile{
					ID:   825,
					Dir:  "/docs/",
					Name: "manual.pdf",
					Size: 2048,
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTimestamp("2014-07-22T04:00:00Z"),
		},
		{
			ID:      3158,
			Project: activityProject(),
			Type:    backlog.ActivityTypeGitPushed,
			Content: &backlog.ActivityContent{
				Git: &backlog.ActivityGit{
					Repository: &backlog.ActivityGitRepository{
						ID:   21,
						Name: "app",
					},
					ChangeType:    "update",
					RevisionType:  "commit",
					Ref:           "refs/heads/main",
					RevisionCount: 1,
					Revisions: []*backlog.ActivityGitRevision{
						{
							Rev:     "3f2a9c1d8e7b6a5f4e3d2c1b0a9f8e7d6c5b4a39",
							Comment: "Fix the login page",
						},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTimestamp("2014-07-22T05:00:00Z"),
		},
		{
			ID:      3159,
			Project: activityProject(),
			Type:    backlog.ActivityTypePullRequestCommented,
			Content: &backlog.ActivityContent{
				PullRequest: &backlog.ActivityPullRequest{
					ID:      301,
					Number:  7,
					Summary: "Add the login page",
					Comment: &backlog.ActivityPullRequestComment{
						ID:      501,
						Content: "Looks good.",
					},
					Changes: []*backlog.ActivityChange{
						{
							Field:    "status",
							NewValue: "3",
							OldValue: "1",
						},
					},
					Repository: &backlog.ActivityGitRepository{
						ID:   21,
						Name: "app",
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTimestamp("2014-07-22T06:00:00Z"),
		},
		{
			ID:      3160,
			Project: activityProject(),
			Type:    backlog.ActivityTypeSVNCommitted,
			Content: &backlog.ActivityContent{
				Raw: json.RawMessage(activitySVNContentJSON),
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTimestamp("2014-07-22T07:00:00Z"),
		},
	},
	SingleJSON: `{
    "id": 3153,
    "project": {
        "id": 92,
        "projectKey": "SUB",
        "name": "Subtasking",
        "chartEnabled": true,
        "subtaskingEnabled": true,
        "projectLeaderCanEditProjectLeader": false,
        "textFormattingRule": "markdown",
        "archived": false,
        "displayOrder": 0,
        "useDocument": true
    },
    "type": 2,
    "content": {
        "id": 4809,
        "key_id": 121,
        "summary": "Fix the login page",
        "description": "",
        "comment": null,
        "changes": [],
        "attachments": [],
        "shared_files": [],
        "external_file_links": []
    },
    "notifications": [
        {
            "id": 25,
            "alreadyRead": false,
            "reason": 2,
            "user": {
                "id": 5686,
                "userId": "takada",
                "name": "takada",
                "roleType": 2,
                "lang": "ja",
                "mailAddress": "takada@nulab.example"
            },
            "resourceAlreadyRead": false
        }
    ],
    "createdUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "eguchi@nulab.example"
    },
    "created": "2014-07-21T06:48:40Z"
}`,
	Single: &backlog.Activity{
		ID:      3153,
		Project: activityProject(),
		Type:    backlog.ActivityTypeIssueUpdated,
		Content: &backlog.ActivityContent{
			Issue: &backlog.ActivityIssue{
				ID:      4809,
				KeyID:   121,
				Summary: "Fix the login page",
			},
		},
		Notifications: []*backlog.Notification{
			{
				ID:          25,
				AlreadyRead: false,
				Reason:      2,
				User: &backlog.User{
					ID:          5686,
					UserID:      "takada",
					Name:        "takada",
					RoleType:    backlog.RoleNormalUser,
					Lang:        "ja",
					MailAddress: "takada@nulab.example",
				},
			},
		},
		CreatedUser: activityUser(),
		Created:     mustTimestamp("2014-07-21T06:48:40Z"),
	},
}

// activityProject returns the project of the activities in Activity.
func activityProject() *backlog.Project {
	return &backlog.Project{
		ID:                 92,
		ProjectKey:         "SUB",
		Name:               "Subtasking",
		ChartEnabled:       true,
		SubtaskingEnabled:  true,
		TextFormattingRule: backlog.FormatMarkdown,
	}
}

// activityUser returns the user who created the activities in Activity.
func activityUser() *backlog.User {
	return &backlog.User{
		ID:          1,
		UserID:      "admin",
		Name:        "admin",
		RoleType:    backlog.RoleAdministrator,
		Lang:        "ja",
		MailAddress: "eguchi@nulab.example",
	}
}
