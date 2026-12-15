package model

import (
	"encoding/json"
	"time"
)

// Document represents a document page.
//
// Get document and Get document list return the full form, with createdUser,
// updatedUser, attachments and tags. Add, Update and Delete return a shorter
// form with createdUserId and updatedUserId instead.
// json is an object in the responses of Get document, Add document and Update
// document content, and null in the others. The examples of the official
// documentation show it as a JSON-encoded string for Get document and Get
// document list. JSON keeps the raw value so that all of them can be decoded.
type Document struct {
	ID          string          `json:"id,omitempty"`
	ProjectID   int             `json:"projectId,omitempty"`
	Title       string          `json:"title,omitempty"`
	Plain       string          `json:"plain,omitempty"`
	JSON        json.RawMessage `json:"json,omitempty"`
	StatusID    int             `json:"statusId,omitempty"`
	Emoji       string          `json:"emoji,omitempty"`
	Attachments []*Attachment   `json:"attachments,omitempty"`
	Tags        []*Tag          `json:"tags,omitempty"`
	// ChildDocumentIDs is not in the official documentation, but Get document
	// returns it.
	ChildDocumentIDs []string  `json:"childDocumentIds,omitempty"`
	CreatedUser      *User     `json:"createdUser,omitempty"`
	CreatedUserID    int       `json:"createdUserId,omitempty"`
	Created          time.Time `json:"created,omitempty"`
	UpdatedUser      *User     `json:"updatedUser,omitempty"`
	UpdatedUserID    int       `json:"updatedUserId,omitempty"`
	Updated          time.Time `json:"updated,omitempty"`
}

// DocumentContentUpdate represents the response of Update document content.
// Code is "NO_CHANGE" when the content was not changed, and null otherwise.
type DocumentContentUpdate struct {
	Document

	Code string `json:"code,omitempty"`
}

// DocumentTree represents the document tree of a project.
type DocumentTree struct {
	ProjectID  int               `json:"projectId,omitempty"`
	ActiveTree *DocumentTreeNode `json:"activeTree,omitempty"`
	TrashTree  *DocumentTreeNode `json:"trashTree,omitempty"`
}

// DocumentTreeNode represents a node of a document tree.
// The root nodes have the IDs "Active" and "Trash"; the other nodes are documents.
type DocumentTreeNode struct {
	ID       string              `json:"id,omitempty"`
	Name     string              `json:"name,omitempty"`
	Emoji    string              `json:"emoji,omitempty"`
	Children []*DocumentTreeNode `json:"children,omitempty"`
}

// DocumentComment represents a comment on a document.
type DocumentComment struct {
	ID            string                  `json:"id,omitempty"`
	DocumentID    string                  `json:"documentId,omitempty"`
	StatusID      int                     `json:"statusId,omitempty"`
	Content       json.RawMessage         `json:"content,omitempty"`
	Plain         string                  `json:"plain,omitempty"`
	CommentType   string                  `json:"commentType,omitempty"`
	CreatedUserID int                     `json:"createdUserId,omitempty"`
	Created       time.Time               `json:"created,omitempty"`
	UpdatedUserID int                     `json:"updatedUserId,omitempty"`
	Updated       time.Time               `json:"updated,omitempty"`
	CreatedUser   *DocumentCommentUser    `json:"createdUser,omitempty"`
	Replies       []*DocumentCommentReply `json:"replies,omitempty"`
}

// DocumentCommentReply represents a reply to a comment on a document.
type DocumentCommentReply struct {
	ID            string               `json:"id,omitempty"`
	DocumentID    string               `json:"documentId,omitempty"`
	CommentID     string               `json:"commentId,omitempty"`
	Content       json.RawMessage      `json:"content,omitempty"`
	Plain         string               `json:"plain,omitempty"`
	CreatedUserID int                  `json:"createdUserId,omitempty"`
	Created       time.Time            `json:"created,omitempty"`
	UpdatedUserID int                  `json:"updatedUserId,omitempty"`
	Updated       time.Time            `json:"updated,omitempty"`
	CreatedUser   *DocumentCommentUser `json:"createdUser,omitempty"`
}

// DocumentCommentUser represents the user who created a comment or a reply
// on a document. The API returns these users in a different shape from
// User: uniqueId and icon at the top level, and no nulabAccount, keyword
// or lastLoginTime.
type DocumentCommentUser struct {
	ID          int    `json:"id,omitempty"`
	UserID      string `json:"userId,omitempty"`
	Name        string `json:"name,omitempty"`
	RoleType    int    `json:"roleType,omitempty"`
	Lang        string `json:"lang,omitempty"`
	MailAddress string `json:"mailAddress,omitempty"`
	UniqueID    string `json:"uniqueId,omitempty"`
	Icon        string `json:"icon,omitempty"`
}
