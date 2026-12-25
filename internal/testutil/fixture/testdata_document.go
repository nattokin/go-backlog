package fixture

import (
	"encoding/json"

	backlog "github.com/nattokin/go-backlog"
)

type documentFixtures struct {
	// SingleJSON is the example response of Get document (the full form).
	SingleJSON string
	Single     *backlog.Document
	// ListJSON is the example response of Get document list.
	ListJSON string
	List     []*backlog.Document

	// CreateJSON is the example response of Add document (the shorter form,
	// with json as an object).
	CreateJSON string
	Create     *backlog.Document
	// UpdateJSON is the example response of Update document title and emoji
	// (the shorter form, with json and plain set to null).
	UpdateJSON string
	Update     *backlog.Document
	// DeleteJSON is the example response of Delete document.
	DeleteJSON string
	Delete     *backlog.Document

	// ContentUpdateJSON is the example response of Update document content.
	ContentUpdateJSON string
	ContentUpdate     *backlog.DocumentContentUpdate

	// TreeJSON is the example response of Get document tree.
	TreeJSON string
	Tree     *backlog.DocumentTree

	// CommentListJSON is the example response of Get document comment, with a
	// reaction added in the structure of a real response.
	CommentListJSON string
	CommentList     []*backlog.DocumentComment

	// TagListJSON is the example response of Add document tag.
	TagListJSON string
	TagList     []*backlog.DocumentTag

	// AttachmentJSON is the example response of Add document attachment.
	AttachmentJSON string
	Attachment     *backlog.Attachment
}

// The JSON below is the example responses of the official API documentation
// as they are, except that trailing commas in the example of Get document tree
// are removed to make it valid JSON.

const documentGetJSON = `
{
  "id": "0193b335c62173de9547bab5dd0b5324",
  "projectId": 1,
  "title": "top",
  "plain": "hello",
  "json": "{}",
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

const documentListJSON = `
[
  {
    "id": "01939983409c79d5a06a49859789e38f",
    "projectId": 1,
    "title": "Hello",
    "plain": "hello",
    "json": "{}",
    "statusId": 1,
    "emoji": "🎉",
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
      "mailAddress": "uchida@nulab.com",
      "nulabAccount": null,
      "keyword": "Woody",
      "lastLoginTime": "2025-05-28T22:24:36Z"
    },
    "updated": "2025-04-28T01:47:02Z"
  },
  {
    "id": "0193b335c62173de9547bab5dd0b5324",
    "projectId": 1,
    "title": "top",
    "plain": "hello",
    "json": "{}",
    "statusId": 1,
    "emoji": null,
    "attachments": [],
    "tags": [],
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
  }
]`

const documentCreateJSON = `
{
    "id": "019b4e27b88b7cc4ae16d72c3de62299",
    "projectId": 1,
    "title": "document title",
    "json": {
        "type": "doc",
        "content": [
            {
                "type": "heading",
                "attrs": {
                    "id": "NmU",
                    "level": 1
                },
                "content": [
                    {
                        "type": "text",
                        "text": "head"
                    }
                ]
            },
            {
                "type": "paragraph",
                "content": [
                    {
                        "type": "text",
                        "text": "hello"
                    }
                ]
            }
        ]
    },
    "plain": "# head \n hello",
    "statusId": 1,
    "emoji": "👍",
    "createdUserId": 2,
    "created": "2025-12-24T02:19:42Z",
    "updatedUserId": 2,
    "updated": "2025-12-24T02:19:42Z"
}`

const documentContentUpdateJSON = `
{
    "id": "019b4e27b88b7cc4ae16d72c3de62299",
    "projectId": 1,
    "title": "document title",
    "json": {
        "type": "doc",
        "content": [
            {
                "type": "heading",
                "attrs": {
                    "id": "NmU",
                    "level": 1
                },
                "content": [
                    {
                        "type": "text",
                        "text": "head"
                    }
                ]
            },
            {
                "type": "paragraph",
                "content": [
                    {
                        "type": "text",
                        "text": "Updated document content"
                    }
                ]
            }
        ]
    },
    "plain": "# head\n\nUpdated document content",
    "statusId": 1,
    "emoji": "👍",
    "createdUserId": 2,
    "created": "2025-12-24T02:19:42Z",
    "updatedUserId": 2,
    "updated": "2025-12-25T04:11:08Z",
    "code": null
}`

// rawJSONField returns the value of key in the JSON object as it is written,
// so that a fixture can expect the exact text that the API returned.
func rawJSONField(object string, key string) json.RawMessage {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(object), &fields); err != nil {
		panic(err)
	}
	return fields[key]
}

func documentWoody(mailAddress string) *backlog.User {
	return &backlog.User{
		ID:            2,
		UserID:        "woody",
		Name:          "woody",
		RoleType:      backlog.RoleAdministrator,
		Lang:          "en",
		MailAddress:   mailAddress,
		Keyword:       "Woody",
		LastLoginTime: mustTime("2025-05-28T22:24:36Z"),
	}
}

func documentAttachments() []*backlog.Attachment {
	return []*backlog.Attachment{
		{
			ID:   22067,
			Name: "test.png",
			Size: 8718,
			CreatedUser: &backlog.User{
				ID:            3,
				UserID:        "woody",
				Name:          "woody",
				RoleType:      backlog.RoleNoRestriction,
				Lang:          "ja",
				MailAddress:   "woody@nulab.com",
				Keyword:       "woody",
				LastLoginTime: mustTime("2025-05-22T23:04:03Z"),
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "aaa",
					Name:     "woody",
					UniqueID: "woody",
					IconURL:  "https://photo",
				},
			},
			Created: mustTime("2025-05-29T02:19:54Z"),
		},
	}
}

func documentCommentAdmin() *backlog.User {
	return &backlog.User{
		ID:          2,
		UserID:      "admin",
		Name:        "管理者",
		MailAddress: "yamamoto@nulab.co.jp",
		RoleType:    backlog.RoleAdministrator,
		Icon:        "icons/person_168.gif",
	}
}

// Document provides test fixtures for Document-related tests.
var Document = documentFixtures{
	SingleJSON: documentGetJSON,
	Single: &backlog.Document{
		ID:            "0193b335c62173de9547bab5dd0b5324",
		ProjectID:     1,
		Title:         "top",
		Plain:         "hello",
		JSON:          json.RawMessage(`{}`),
		Status:        1,
		Attachments:   documentAttachments(),
		Tags:          []*backlog.DocumentTag{{ID: 1, Name: "Backlog"}},
		CreatedUser:   documentWoody("woody@nulab.com"),
		CreatedUserID: 2,
		Created:       mustTime("2024-12-06T01:08:56Z"),
		UpdatedUser:   documentWoody("woody@nulab.com"),
		UpdatedUserID: 2,
		Updated:       mustTime("2025-04-28T01:47:02Z"),
	},

	ListJSON: documentListJSON,
	List: []*backlog.Document{
		{
			ID:            "01939983409c79d5a06a49859789e38f",
			ProjectID:     1,
			Title:         "Hello",
			Plain:         "hello",
			JSON:          json.RawMessage(`{}`),
			Status:        1,
			Emoji:         "🎉",
			Attachments:   documentAttachments(),
			Tags:          []*backlog.DocumentTag{{ID: 1, Name: "Backlog"}},
			CreatedUser:   documentWoody("woody@nulab.com"),
			CreatedUserID: 2,
			Created:       mustTime("2024-12-06T01:08:56Z"),
			UpdatedUser:   documentWoody("uchida@nulab.com"),
			UpdatedUserID: 2,
			Updated:       mustTime("2025-04-28T01:47:02Z"),
		},
		{
			ID:            "0193b335c62173de9547bab5dd0b5324",
			ProjectID:     1,
			Title:         "top",
			Plain:         "hello",
			JSON:          json.RawMessage(`{}`),
			Status:        1,
			Attachments:   []*backlog.Attachment{},
			Tags:          []*backlog.DocumentTag{},
			CreatedUser:   documentWoody("woody@nulab.com"),
			CreatedUserID: 2,
			Created:       mustTime("2024-12-06T01:08:56Z"),
			UpdatedUser:   documentWoody("woody@nulab.com"),
			UpdatedUserID: 2,
			Updated:       mustTime("2025-04-28T01:47:02Z"),
		},
	},

	CreateJSON: documentCreateJSON,
	Create: &backlog.Document{
		ID:            "019b4e27b88b7cc4ae16d72c3de62299",
		ProjectID:     1,
		Title:         "document title",
		Plain:         "# head \n hello",
		JSON:          rawJSONField(documentCreateJSON, "json"),
		Status:        1,
		Emoji:         "👍",
		CreatedUserID: 2,
		Created:       mustTime("2025-12-24T02:19:42Z"),
		UpdatedUserID: 2,
		Updated:       mustTime("2025-12-24T02:19:42Z"),
	},

	UpdateJSON: `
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
	Update: &backlog.Document{
		ID:            "019b4e27b88b7cc4ae16d72c3de62299",
		ProjectID:     1,
		Title:         "Updated title",
		Status:        1,
		Emoji:         "📝",
		CreatedUserID: 2,
		Created:       mustTime("2025-12-24T02:19:42Z"),
		UpdatedUserID: 2,
		Updated:       mustTime("2025-12-25T04:11:08Z"),
	},

	DeleteJSON: `
{
    "id": "019b4e27b88b7cc4ae16d72c3de62299",
    "projectId": 17,
    "title": "Document Title",
    "json": null,
    "plain": null,
    "statusId": 1,
    "emoji": "👍",
    "createdUserId": 2,
    "created": "2025-12-24T02:19:42Z",
    "updatedUserId": 2,
    "updated": "2025-12-24T02:19:42Z"
}`,
	Delete: &backlog.Document{
		ID:            "019b4e27b88b7cc4ae16d72c3de62299",
		ProjectID:     17,
		Title:         "Document Title",
		Status:        1,
		Emoji:         "👍",
		CreatedUserID: 2,
		Created:       mustTime("2025-12-24T02:19:42Z"),
		UpdatedUserID: 2,
		Updated:       mustTime("2025-12-24T02:19:42Z"),
	},

	ContentUpdateJSON: documentContentUpdateJSON,
	ContentUpdate: &backlog.DocumentContentUpdate{
		Document: backlog.Document{
			ID:            "019b4e27b88b7cc4ae16d72c3de62299",
			ProjectID:     1,
			Title:         "document title",
			Plain:         "# head\n\nUpdated document content",
			JSON:          rawJSONField(documentContentUpdateJSON, "json"),
			Status:        1,
			Emoji:         "👍",
			CreatedUserID: 2,
			Created:       mustTime("2025-12-24T02:19:42Z"),
			UpdatedUserID: 2,
			Updated:       mustTime("2025-12-25T04:11:08Z"),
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
        "emoji": ""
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
					ID:   "01934345404771adb2113d7792bb4351",
					Name: "local test",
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
        "content": "{\"type\":\"doc\",\"content\":[{\"type\":\"paragraph\",\"content\":[{\"type\":\"text\",\"text\":\"What's this?\"}]}]}",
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
            "name": "管理者",
            "mailAddress": "yamamoto@nulab.co.jp",
            "roleType": 1,
            "lang": null,
            "icon": "icons/person_168.gif"
        },
        "replies": [
            {
                "id": "019d4661a4cc781ba6d94ac1d73e3af6",
                "documentId": "019d46599c2d7e19adfa562d5b9019a6",
                "commentId": "019d465a795177e3a63069a79bbfe0e8",
                "content": "{\"type\":\"doc\",\"content\":[{\"type\":\"paragraph\",\"content\":[{\"type\":\"text\",\"text\":\"This is the one we talked about before.\"}]}]}",
                "plain": "This is the one we talked about before.",
                "createdUserId": 5,
                "created": "2026-04-01T00:11:37Z",
                "updatedUserId": 5,
                "updated": "2026-04-01T00:11:37Z",
                "createdUser": {
                    "id": 5,
                    "userId": "test02",
                    "uniqueId": null,
                    "name": "Test Two",
                    "mailAddress": "test02@a.com",
                    "roleType": 2,
                    "lang": null,
                    "icon": "icons/default/09.png"
                }
            }
        ]
    },
    {
        "id": "019d465ab46f7418999f1c2818550f39",
        "documentId": "019d46599c2d7e19adfa562d5b9019a6",
        "statusId": 0,
        "content": "{\"type\":\"doc\",\"content\":[{\"type\":\"paragraph\",\"content\":[{\"type\":\"text\",\"text\":\"It's OK.\"}]}]}",
        "plain": "It's OK.",
        "commentType": "comment",
        "createdUserId": 2,
        "created": "2026-04-01T00:04:02Z",
        "updatedUserId": 2,
        "updated": "2026-04-01T00:04:02Z",
        "createdUser": {
            "id": 2,
            "userId": "admin",
            "uniqueId": null,
            "name": "管理者",
            "mailAddress": "yamamoto@nulab.co.jp",
            "roleType": 1,
            "lang": null,
            "icon": "icons/person_168.gif"
        },
        "replies": []
    },
    {
        "id": "019d465be0a17c2f8d3b5a6c7e8f9012",
        "documentId": "019d46599c2d7e19adfa562d5b9019a6",
        "statusId": 0,
        "content": "{\"type\":\"doc\",\"content\":[{\"type\":\"paragraph\",\"content\":[]}]}",
        "plain": "",
        "commentType": "reaction",
        "createdUserId": 2,
        "created": "2026-04-01T00:05:20Z",
        "updatedUserId": 2,
        "updated": "2026-04-01T00:05:20Z",
        "createdUser": {
            "id": 2,
            "userId": "admin",
            "uniqueId": null,
            "name": "管理者",
            "mailAddress": "yamamoto@nulab.co.jp",
            "roleType": 1,
            "lang": null,
            "icon": "icons/person_168.gif"
        },
        "replies": [
            {
                "id": "019d465be0a27d3e9c4c6b7d8f9a0123",
                "documentId": "019d46599c2d7e19adfa562d5b9019a6",
                "commentId": "019d465be0a17c2f8d3b5a6c7e8f9012",
                "content": "👍",
                "plain": "👍",
                "createdUserId": 2,
                "created": "2026-04-01T00:05:20Z",
                "updatedUserId": 2,
                "updated": "2026-04-01T00:05:20Z",
                "createdUser": {
                    "id": 2,
                    "userId": "admin",
                    "uniqueId": null,
                    "name": "管理者",
                    "mailAddress": "yamamoto@nulab.co.jp",
                    "roleType": 1,
                    "lang": null,
                    "icon": "icons/person_168.gif"
                }
            }
        ]
    }
]`,
	CommentList: []*backlog.DocumentComment{
		{
			ID:            "019d465a795177e3a63069a79bbfe0e8",
			DocumentID:    "019d46599c2d7e19adfa562d5b9019a6",
			Content:       json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"What's this?"}]}]}`),
			Plain:         "What's this?",
			Status:        backlog.DocumentCommentStatusUnresolved,
			Type:          backlog.DocumentCommentTypeComment,
			CreatedUser:   documentCommentAdmin(),
			CreatedUserID: 2,
			Created:       mustTime("2026-04-01T00:03:47Z"),
			UpdatedUserID: 2,
			Updated:       mustTime("2026-04-01T00:03:47Z"),
			Replies: []*backlog.DocumentCommentReply{
				{
					ID:         "019d4661a4cc781ba6d94ac1d73e3af6",
					DocumentID: "019d46599c2d7e19adfa562d5b9019a6",
					CommentID:  "019d465a795177e3a63069a79bbfe0e8",
					Content:    json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"This is the one we talked about before."}]}]}`),
					Plain:      "This is the one we talked about before.",
					CreatedUser: &backlog.User{
						ID:          5,
						UserID:      "test02",
						Name:        "Test Two",
						MailAddress: "test02@a.com",
						RoleType:    backlog.RoleNoRestriction,
						Icon:        "icons/default/09.png",
					},
					CreatedUserID: 5,
					Created:       mustTime("2026-04-01T00:11:37Z"),
					UpdatedUserID: 5,
					Updated:       mustTime("2026-04-01T00:11:37Z"),
				},
			},
		},
		{
			ID:            "019d465ab46f7418999f1c2818550f39",
			DocumentID:    "019d46599c2d7e19adfa562d5b9019a6",
			Content:       json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"It's OK."}]}]}`),
			Plain:         "It's OK.",
			Status:        backlog.DocumentCommentStatusUnresolved,
			Type:          backlog.DocumentCommentTypeComment,
			CreatedUser:   documentCommentAdmin(),
			CreatedUserID: 2,
			Created:       mustTime("2026-04-01T00:04:02Z"),
			UpdatedUserID: 2,
			Updated:       mustTime("2026-04-01T00:04:02Z"),
			Replies:       []*backlog.DocumentCommentReply{},
		},
		{
			ID:            "019d465be0a17c2f8d3b5a6c7e8f9012",
			DocumentID:    "019d46599c2d7e19adfa562d5b9019a6",
			Content:       json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[]}]}`),
			Status:        backlog.DocumentCommentStatusUnresolved,
			Type:          backlog.DocumentCommentTypeReaction,
			CreatedUser:   documentCommentAdmin(),
			CreatedUserID: 2,
			Created:       mustTime("2026-04-01T00:05:20Z"),
			UpdatedUserID: 2,
			Updated:       mustTime("2026-04-01T00:05:20Z"),
			Replies: []*backlog.DocumentCommentReply{
				{
					ID:            "019d465be0a27d3e9c4c6b7d8f9a0123",
					DocumentID:    "019d46599c2d7e19adfa562d5b9019a6",
					CommentID:     "019d465be0a17c2f8d3b5a6c7e8f9012",
					Content:       json.RawMessage(`"👍"`),
					Plain:         "👍",
					CreatedUser:   documentCommentAdmin(),
					CreatedUserID: 2,
					Created:       mustTime("2026-04-01T00:05:20Z"),
					UpdatedUserID: 2,
					Updated:       mustTime("2026-04-01T00:05:20Z"),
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
	TagList: []*backlog.DocumentTag{
		{ID: 11, Name: "tag1"},
		{ID: 12, Name: "tag2"},
	},

	AttachmentJSON: `
{
    "id": 22067,
    "name": "test.png",
    "size": 8718,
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
            "uniqueId": "admin"
        },
        "keyword": "admin admin",
        "lastLoginTime": "2025-12-24T02:10:00Z"
    },
    "created": "2025-12-24T02:19:42Z"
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
			MailAddress:   "eguchi@nulab.example",
			Keyword:       "admin admin",
			LastLoginTime: mustTime("2025-12-24T02:10:00Z"),
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
				Name:     "admin",
				UniqueID: "admin",
			},
		},
		Created: mustTime("2025-12-24T02:19:42Z"),
	},
}
