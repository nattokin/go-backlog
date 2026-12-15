package backlog

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  DocumentComment models
// ──────────────────────────────────────────────────────────────

// DocumentComment represents a comment on a document.
type DocumentComment struct {
	// ID is the comment ID. Like document IDs, it is a string.
	ID         string
	DocumentID string
	// Status is whether the comment is resolved and hidden.
	Status DocumentCommentStatus
	// Content is the comment as a ProseMirror document in JSON.
	// Unmarshal it with [encoding/json] to read the document.
	Content json.RawMessage
	// Plain is the text of the comment.
	Plain         string
	Type          DocumentCommentType
	CreatedUser   *DocumentCommentUser
	CreatedUserID int
	Created       Timestamp
	UpdatedUserID int
	Updated       Timestamp
	Replies       []*DocumentCommentReply
}

// DocumentCommentReply represents a reply to a comment on a document.
// Unlike a comment, a reply has no status and no type.
type DocumentCommentReply struct {
	ID         string
	DocumentID string
	// CommentID is the ID of the comment replied to.
	CommentID string
	// Content is the reply as a ProseMirror document in JSON.
	// Unmarshal it with [encoding/json] to read the document.
	Content json.RawMessage
	// Plain is the text of the reply.
	Plain         string
	CreatedUser   *DocumentCommentUser
	CreatedUserID int
	Created       Timestamp
	UpdatedUserID int
	Updated       Timestamp
}

// DocumentCommentUser represents the user who created a comment or a reply
// on a document.
//
// The API returns these users in a different shape from [User]: they have
// UniqueID and Icon, but no Nulab account, keyword or last login time.
type DocumentCommentUser struct {
	ID          int
	UserID      string
	Name        string
	RoleType    Role
	Lang        string
	MailAddress string
	UniqueID    string
	// Icon is the path of the icon image relative to the space URL,
	// such as "icons/person_168.gif".
	Icon string
}

// ──────────────────────────────────────────────────────────────
//  DocumentCommentService
// ──────────────────────────────────────────────────────────────

// DocumentCommentService handles communication with the document comment-related methods of the Backlog API.
type DocumentCommentService struct {
	method *client.Method
}

// List returns the comments on a document, each with its replies.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-document-comment/
func (s *DocumentCommentService) List(ctx context.Context, documentID string, opts ...RequestOption) ([]*DocumentComment, error) {
	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("documents", documentID, "comments")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.DocumentComment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return documentCommentsFromModel(v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newDocumentCommentService(method *client.Method) *DocumentCommentService {
	return &DocumentCommentService{
		method: method,
	}
}
