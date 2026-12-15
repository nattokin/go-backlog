package model

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDocument_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": "0193b335c62173de9547bab5dd0b5324",
    "projectId": 1,
    "title": "top",
    "plain": "hello",
    "json": "{}",
    "statusId": 1,
    "emoji": "📝",
    "attachments": [{"id": 2}],
    "tags": [{"id": 3, "name": "Backlog"}],
    "childDocumentIds": ["019347fc760c7b0abff04b44628c94d7"],
    "createdUser": {"id": 4},
    "createdUserId": 4,
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {"id": 5},
    "updatedUserId": 5,
    "updated": "2024-01-02T00:00:00Z"
}`, Document{
		ID:               "0193b335c62173de9547bab5dd0b5324",
		ProjectID:        1,
		Title:            "top",
		Plain:            "hello",
		JSON:             json.RawMessage(`"{}"`),
		StatusID:         1,
		Emoji:            "📝",
		Attachments:      []*Attachment{{ID: 2}},
		Tags:             []*Tag{{ID: 3, Name: "Backlog"}},
		ChildDocumentIDs: []string{"019347fc760c7b0abff04b44628c94d7"},
		CreatedUser:      &User{ID: 4},
		CreatedUserID:    4,
		Created:          time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUser:      &User{ID: 5},
		UpdatedUserID:    5,
		Updated:          time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	})
}

func TestDocumentContentUpdate_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": "019b4e27b88b7cc4ae16d72c3de62299",
    "json": {"type": "doc"},
    "code": "NO_CHANGE"
}`, DocumentContentUpdate{
		Document: Document{
			ID:   "019b4e27b88b7cc4ae16d72c3de62299",
			JSON: json.RawMessage(`{"type": "doc"}`),
		},
		Code: "NO_CHANGE",
	})
}

func TestDocumentTree_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "projectId": 1,
    "activeTree": {"id": "Active"},
    "trashTree": {"id": "Trash"}
}`, DocumentTree{
		ProjectID:  1,
		ActiveTree: &DocumentTreeNode{ID: "Active"},
		TrashTree:  &DocumentTreeNode{ID: "Trash"},
	})
}

func TestDocumentTreeNode_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": "01934345404771adb2113d7792bb4351",
    "name": "local test",
    "emoji": "📝",
    "children": [{"id": "019347fc760c7b0abff04b44628c94d7"}]
}`, DocumentTreeNode{
		ID:       "01934345404771adb2113d7792bb4351",
		Name:     "local test",
		Emoji:    "📝",
		Children: []*DocumentTreeNode{{ID: "019347fc760c7b0abff04b44628c94d7"}},
	})
}

func TestDocumentComment_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": "019d465a795177e3a63069a79bbfe0e8",
    "documentId": "019d46599c2d7e19adfa562d5b9019a6",
    "statusId": 1,
    "content": "{}",
    "plain": "What's this?",
    "commentType": "comment",
    "createdUserId": 2,
    "created": "2024-01-01T00:00:00Z",
    "updatedUserId": 3,
    "updated": "2024-01-02T00:00:00Z",
    "createdUser": {"id": 2},
    "replies": [{"id": "019d4661a4cc781ba6d94ac1d73e3af6"}]
}`, DocumentComment{
		ID:            "019d465a795177e3a63069a79bbfe0e8",
		DocumentID:    "019d46599c2d7e19adfa562d5b9019a6",
		StatusID:      1,
		Content:       json.RawMessage(`"{}"`),
		Plain:         "What's this?",
		CommentType:   "comment",
		CreatedUserID: 2,
		Created:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUserID: 3,
		Updated:       time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		CreatedUser:   &DocumentCommentUser{ID: 2},
		Replies:       []*DocumentCommentReply{{ID: "019d4661a4cc781ba6d94ac1d73e3af6"}},
	})
}

func TestDocumentCommentReply_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": "019d4661a4cc781ba6d94ac1d73e3af6",
    "documentId": "019d46599c2d7e19adfa562d5b9019a6",
    "commentId": "019d465a795177e3a63069a79bbfe0e8",
    "content": "{}",
    "plain": "This is the one we talked about before.",
    "createdUserId": 5,
    "created": "2024-01-01T00:00:00Z",
    "updatedUserId": 6,
    "updated": "2024-01-02T00:00:00Z",
    "createdUser": {"id": 5}
}`, DocumentCommentReply{
		ID:            "019d4661a4cc781ba6d94ac1d73e3af6",
		DocumentID:    "019d46599c2d7e19adfa562d5b9019a6",
		CommentID:     "019d465a795177e3a63069a79bbfe0e8",
		Content:       json.RawMessage(`"{}"`),
		Plain:         "This is the one we talked about before.",
		CreatedUserID: 5,
		Created:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUserID: 6,
		Updated:       time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		CreatedUser:   &DocumentCommentUser{ID: 5},
	})
}

func TestDocumentCommentUser_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 2,
    "userId": "admin",
    "uniqueId": "admin-unique",
    "name": "Admin",
    "mailAddress": "admin@example.com",
    "roleType": 1,
    "lang": "ja",
    "icon": "icons/person_168.gif"
}`, DocumentCommentUser{
		ID:          2,
		UserID:      "admin",
		Name:        "Admin",
		RoleType:    1,
		Lang:        "ja",
		MailAddress: "admin@example.com",
		UniqueID:    "admin-unique",
		Icon:        "icons/person_168.gif",
	})
}
