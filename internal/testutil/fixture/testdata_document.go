package fixture

import backlog "github.com/nattokin/go-backlog"

type documentFixtures struct {
	// SingleJSON is the full form returned by Get document.
	SingleJSON string
	Single     *backlog.Document
	ListJSON   string
	List       []*backlog.Document

	// ShortJSON is the shorter form returned by Add, Update and Delete
	// document, with json as an object.
	ShortJSON string
	Short     *backlog.Document

	// NullJSONShortJSON is the shorter form with json and plain set to null,
	// as returned by Update document title and emoji and Delete document.
	NullJSONShortJSON string
	NullJSONShort     *backlog.Document

	ContentUpdateJSON string
	ContentUpdate     *backlog.DocumentContentUpdate

	TreeJSON string
	Tree     *backlog.DocumentTree

	CommentListJSON string
	CommentList     []*backlog.DocumentComment

	TagListJSON string
	TagList     []*backlog.Tag

	AttachmentJSON string
	Attachment     *backlog.Attachment
}

const documentJSON = `
{
    "id": "0193b335c62173de9547bab5dd0b5324",
    "projectId": 1,
    "title": "top",
    "plain": "hello",
    "json": "{\"type\":\"doc\"}",
    "statusId": 1,
    "emoji": null,
    "attachments": [
        {
            "id": 22067,
            "name": "test.png",
            "size": 8718,
            "createdUser": {
                "id": 3,
                "userId": "woody",
                "name": "woody",
                "roleType": 2,
                "lang": "ja",
                "mailAddress": "woody@nulab.com",
                "nulabAccount": {
                    "nulabId": "aaa",
                    "name": "woody",
                    "uniqueId": "woody",
                    "iconUrl": "https://photo"
                },
                "keyword": "woody",
                "lastLoginTime": "2025-05-22T23:04:03Z"
            },
            "created": "2025-05-29T02:19:54Z"
        }
    ],
    "tags": [
        {
            "id": 1,
            "name": "Backlog"
        }
    ],
    "createdUser": {
        "id": 2,
        "userId": "woody",
        "name": "woody",
        "roleType": 1,
        "lang": "en",
        "mailAddress": "woody@nulab.com",
        "nulabAccount": null,
        "keyword": "Woody",
        "lastLoginTime": "2025-05-28T22:24:36Z"
    },
    "created": "2024-12-06T01:08:56Z",
    "updatedUser": {
        "id": 2,
        "userId": "woody",
        "name": "woody",
        "roleType": 1,
        "lang": "en",
        "mailAddress": "woody@nulab.com",
        "nulabAccount": null,
        "keyword": "Woody",
        "lastLoginTime": "2025-05-28T22:24:36Z"
    },
    "updated": "2025-04-28T01:47:02Z"
}`

func newDocument() *backlog.Document {
	woody := func() *backlog.User {
		return &backlog.User{
			ID:            2,
			UserID:        "woody",
			Name:          "woody",
			RoleType:      backlog.RoleAdministrator,
			Lang:          "en",
			MailAddress:   "woody@nulab.com",
			LastLoginTime: mustTimestamp("2025-05-28T22:24:36Z"),
		}
	}
	return &backlog.Document{
		ID:        "0193b335c62173de9547bab5dd0b5324",
		ProjectID: 1,
		Title:     "top",
		Plain:     "hello",
		JSON:      `{"type":"doc"}`,
		StatusID:  1,
		Attachments: []*backlog.Attachment{
			{
				ID:   22067,
				Name: "test.png",
				Size: 8718,
				CreatedUser: &backlog.User{
					ID:            3,
					UserID:        "woody",
					Name:          "woody",
					RoleType:      backlog.RoleNormalUser,
					Lang:          "ja",
					MailAddress:   "woody@nulab.com",
					LastLoginTime: mustTimestamp("2025-05-22T23:04:03Z"),
				},
				Created: mustTimestamp("2025-05-29T02:19:54Z"),
			},
		},
		Tags: []*backlog.Tag{
			{ID: 1, Name: "Backlog"},
		},
		CreatedUser:   woody(),
		CreatedUserID: 2,
		Created:       mustTimestamp("2024-12-06T01:08:56Z"),
		UpdatedUser:   woody(),
		UpdatedUserID: 2,
		Updated:       mustTimestamp("2025-04-28T01:47:02Z"),
	}
}

const documentShortJSON = `
{
    "id": "019b4e27b88b7cc4ae16d72c3de62299",
    "projectId": 1,
    "title": "document title",
    "json": {"type": "doc", "content": [{"type": "paragraph", "content": [{"type": "text", "text": "document content"}]}]},
    "plain": "document content",
    "statusId": 1,
    "emoji": "👍",
    "createdUserId": 2,
    "created": "2025-12-24T02:19:42Z",
    "updatedUserId": 2,
    "updated": "2025-12-24T02:19:42Z"
}`

func newShortDocument() *backlog.Document {
	return &backlog.Document{
		ID:            "019b4e27b88b7cc4ae16d72c3de62299",
		ProjectID:     1,
		Title:         "document title",
		Plain:         "document content",
		JSON:          `{"type": "doc", "content": [{"type": "paragraph", "content": [{"type": "text", "text": "document content"}]}]}`,
		StatusID:      1,
		Emoji:         "👍",
		CreatedUserID: 2,
		Created:       mustTimestamp("2025-12-24T02:19:42Z"),
		UpdatedUserID: 2,
		Updated:       mustTimestamp("2025-12-24T02:19:42Z"),
	}
}

// Document provides test fixtures for Document-related tests.
// They follow the example responses of the official API documentation.
var Document = documentFixtures{
	SingleJSON: documentJSON,
	Single:     newDocument(),
	ListJSON:   "[" + documentJSON + "\n]",
	List:       []*backlog.Document{newDocument()},

	ShortJSON: documentShortJSON,
	Short:     newShortDocument(),

	NullJSONShortJSON: `
{
    "id": "019b4e27b88b7cc4ae16d72c3de62299",
    "projectId": 1,
    "title": "Updated title",
    "json": null,
    "plain": null,
    "statusId": 1,
    "emoji": "📝",
    "createdUserId": 2,
    "created": "2025-12-24T02:19:42Z",
    "updatedUserId": 2,
    "updated": "2025-12-25T04:11:08Z"
}`,
	NullJSONShort: &backlog.Document{
		ID:            "019b4e27b88b7cc4ae16d72c3de62299",
		ProjectID:     1,
		Title:         "Updated title",
		StatusID:      1,
		Emoji:         "📝",
		CreatedUserID: 2,
		Created:       mustTimestamp("2025-12-24T02:19:42Z"),
		UpdatedUserID: 2,
		Updated:       mustTimestamp("2025-12-25T04:11:08Z"),
	},

	ContentUpdateJSON: `
{
    "id": "019b4e27b88b7cc4ae16d72c3de62299",
    "projectId": 1,
    "title": "document title",
    "json": {"type": "doc"},
    "plain": "# head\n\nUpdated document content",
    "statusId": 1,
    "emoji": "👍",
    "createdUserId": 2,
    "created": "2025-12-24T02:19:42Z",
    "updatedUserId": 2,
    "updated": "2025-12-25T04:11:08Z",
    "code": null
}`,
	ContentUpdate: &backlog.DocumentContentUpdate{
		Document: backlog.Document{
			ID:            "019b4e27b88b7cc4ae16d72c3de62299",
			ProjectID:     1,
			Title:         "document title",
			Plain:         "# head\n\nUpdated document content",
			JSON:          `{"type": "doc"}`,
			StatusID:      1,
			Emoji:         "👍",
			CreatedUserID: 2,
			Created:       mustTimestamp("2025-12-24T02:19:42Z"),
			UpdatedUserID: 2,
			Updated:       mustTimestamp("2025-12-25T04:11:08Z"),
		},
	},

	TreeJSON: `
{
    "projectId": 1,
    "activeTree": {
        "id": "Active",
        "children": [
            {
                "id": "01934345404771adb2113d7792bb4351",
                "name": "local test",
                "children": [
                    {
                        "id": "019347fc760c7b0abff04b44628c94d7",
                        "name": "test2",
                        "children": [
                            {
                                "id": "0192ff5990da76c289dee06b1f11fa01",
                                "name": "aaatest234",
                                "children": []
                            }
                        ],
                        "emoji": ""
                    }
                ],
                "emoji": "📝"
            }
        ]
    },
    "trashTree": {
        "id": "Trash",
        "children": []
    }
}`,
	Tree: &backlog.DocumentTree{
		ProjectID: 1,
		ActiveTree: &backlog.DocumentTreeNode{
			ID: "Active",
			Children: []*backlog.DocumentTreeNode{
				{
					ID:    "01934345404771adb2113d7792bb4351",
					Name:  "local test",
					Emoji: "📝",
					Children: []*backlog.DocumentTreeNode{
						{
							ID:   "019347fc760c7b0abff04b44628c94d7",
							Name: "test2",
							Children: []*backlog.DocumentTreeNode{
								{
									ID:       "0192ff5990da76c289dee06b1f11fa01",
									Name:     "aaatest234",
									Children: []*backlog.DocumentTreeNode{},
								},
							},
						},
					},
				},
			},
		},
		TrashTree: &backlog.DocumentTreeNode{
			ID:       "Trash",
			Children: []*backlog.DocumentTreeNode{},
		},
	},

	CommentListJSON: `
[
    {
        "id": "019d465a795177e3a63069a79bbfe0e8",
        "documentId": "019d46599c2d7e19adfa562d5b9019a6",
        "statusId": 0,
        "content": "{\"type\":\"doc\"}",
        "plain": "What's this?",
        "commentType": "comment",
        "createdUserId": 2,
        "created": "2026-04-01T00:03:47Z",
        "updatedUserId": 2,
        "updated": "2026-04-01T00:03:47Z",
        "createdUser": {
            "id": 2,
            "userId": "admin",
            "uniqueId": null,
            "name": "admin",
            "mailAddress": "admin@nulab.example",
            "roleType": 1,
            "lang": null,
            "icon": "icons/person_168.gif"
        },
        "replies": [
            {
                "id": "019d4661a4cc781ba6d94ac1d73e3af6",
                "documentId": "019d46599c2d7e19adfa562d5b9019a6",
                "commentId": "019d465a795177e3a63069a79bbfe0e8",
                "content": "{\"type\":\"doc\"}",
                "plain": "This is the one we talked about before.",
                "createdUserId": 5,
                "created": "2026-04-01T00:33:37Z",
                "updatedUserId": 5,
                "updated": "2026-04-01T00:33:37Z",
                "createdUser": {
                    "id": 5,
                    "userId": "test02",
                    "uniqueId": null,
                    "name": "Test Two",
                    "mailAddress": "test02@nulab.example",
                    "roleType": 2,
                    "lang": null,
                    "icon": "icons/default/09.png"
                }
            }
        ]
    }
]`,
	CommentList: []*backlog.DocumentComment{
		{
			ID:          "019d465a795177e3a63069a79bbfe0e8",
			DocumentID:  "019d46599c2d7e19adfa562d5b9019a6",
			Content:     `{"type":"doc"}`,
			Plain:       "What's this?",
			CommentType: "comment",
			CreatedUser: &backlog.User{
				ID:          2,
				UserID:      "admin",
				Name:        "admin",
				MailAddress: "admin@nulab.example",
				RoleType:    backlog.RoleAdministrator,
			},
			CreatedUserID: 2,
			Created:       mustTimestamp("2026-04-01T00:03:47Z"),
			UpdatedUserID: 2,
			Updated:       mustTimestamp("2026-04-01T00:03:47Z"),
			Replies: []*backlog.DocumentCommentReply{
				{
					ID:         "019d4661a4cc781ba6d94ac1d73e3af6",
					DocumentID: "019d46599c2d7e19adfa562d5b9019a6",
					CommentID:  "019d465a795177e3a63069a79bbfe0e8",
					Content:    `{"type":"doc"}`,
					Plain:      "This is the one we talked about before.",
					CreatedUser: &backlog.User{
						ID:          5,
						UserID:      "test02",
						Name:        "Test Two",
						MailAddress: "test02@nulab.example",
						RoleType:    backlog.RoleNormalUser,
					},
					CreatedUserID: 5,
					Created:       mustTimestamp("2026-04-01T00:33:37Z"),
					UpdatedUserID: 5,
					Updated:       mustTimestamp("2026-04-01T00:33:37Z"),
				},
			},
		},
	},

	TagListJSON: `
[
    {
        "id": 11,
        "name": "tag1"
    },
    {
        "id": 12,
        "name": "tag2"
    }
]`,
	TagList: []*backlog.Tag{
		{ID: 11, Name: "tag1"},
		{ID: 12, Name: "tag2"},
	},

	AttachmentJSON: `
{
    "id": 22067,
    "name": "test.png",
    "size": 8718,
    "created": "2025-12-24T02:19:42Z",
    "createdUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "admin@nulab.example",
        "keyword": "admin admin",
        "lastLoginTime": "2025-12-24T02:10:00Z",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin"
        }
    }
}`,
	Attachment: &backlog.Attachment{
		ID:   22067,
		Name: "test.png",
		Size: 8718,
		CreatedUser: &backlog.User{
			ID:            1,
			UserID:        "admin",
			Name:          "admin",
			RoleType:      backlog.RoleAdministrator,
			Lang:          "ja",
			MailAddress:   "admin@nulab.example",
			LastLoginTime: mustTimestamp("2025-12-24T02:10:00Z"),
		},
		Created: mustTimestamp("2025-12-24T02:19:42Z"),
	},
}
