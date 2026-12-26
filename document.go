package backlog

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  Document models
// ──────────────────────────────────────────────────────────────

// Document represents a document page.
//
// The API returns a document in two forms. [DocumentService.One] and
// [DocumentService.List] return the full form. [DocumentService.Create],
// [DocumentService.Update], [DocumentService.UpdateContent] and
// [DocumentService.Delete] return a shorter form, in which Attachments, Tags,
// CreatedUser and UpdatedUser are nil. CreatedUserID and UpdatedUserID are
// set in both forms.
//
// JSON is nil in the results of [DocumentService.List],
// [DocumentService.Update] and [DocumentService.Delete], which do not return
// the content as JSON. [DocumentService.Update] and [DocumentService.Delete]
// also leave Plain empty.
type Document struct {
	// ID is the document ID. Unlike most IDs in the API, it is a string.
	ID        string
	ProjectID int
	Title     string
	// Plain is the content as Markdown. To update the content, edit it and
	// pass it to [DocumentService.UpdateContent].
	Plain string
	// JSON is the content as a ProseMirror document in JSON.
	// Unmarshal it with [encoding/json] to read the document.
	JSON json.RawMessage
	// Status is the status of the document. Its values are not described in
	// the official documentation.
	Status DocumentStatus
	// Emoji is the emoji shown before the title, or "" if there is none.
	Emoji       string
	Attachments []*Attachment
	Tags        []*DocumentTag
	// ChildDocumentIDs are the IDs of the child documents in the document
	// tree. The official documentation does not describe it, but
	// [DocumentService.One] returns it.
	ChildDocumentIDs []string
	CreatedUser      *User
	CreatedUserID    int
	Created          time.Time
	UpdatedUser      *User
	UpdatedUserID    int
	Updated          time.Time
}

// DocumentContentUpdate represents the result of [DocumentService.UpdateContent].
// It has the fields of [Document] in the shorter form.
type DocumentContentUpdate struct {
	Document

	// Code is "NO_CHANGE" when the content was the same as the current content
	// and the document was not updated, and "" when the document was updated.
	Code string
}

// DocumentTree represents the document tree of a project.
type DocumentTree struct {
	ProjectID int
	// ActiveTree is the root of the documents in use. Its ID is "Active".
	ActiveTree *DocumentTreeNode
	// TrashTree is the root of the documents in the trash. Its ID is "Trash".
	TrashTree *DocumentTreeNode
}

// DocumentTreeNode represents a node of a document tree.
// Except for the roots of [DocumentTree], each node is a document, and ID is
// the document ID.
type DocumentTreeNode struct {
	ID       string
	Name     string
	Emoji    string
	Children []*DocumentTreeNode
}

// DocumentTag represents a tag attached to a document.
//
// The tags of documents are separate from the tags of wiki pages, and their
// IDs do not refer to the same tags.
type DocumentTag struct {
	ID   int
	Name string
}

// ──────────────────────────────────────────────────────────────
//  DocumentService
// ──────────────────────────────────────────────────────────────

var (
	documentFilterValidTypes = []option.ParamType{
		option.ParamProjectIDs,
		option.ParamKeyword,
		option.ParamSort,
		option.ParamOrder,
	}
	documentListValidTypes = slices.Concat(documentFilterValidTypes,
		[]option.ParamType{
			option.ParamOffset,
			option.ParamCount,
		})
	documentCreateValidTypes = []option.ParamType{
		option.ParamTitle,
		option.ParamContent,
		option.ParamEmoji,
		option.ParamParentID,
		option.ParamAddLast,
	}
	documentUpdateValidTypes = []option.ParamType{
		option.ParamTitle,
		option.ParamEmoji,
		option.ClearEmoji,
	}
)

// DocumentService handles communication with the document-related methods of the Backlog API.
type DocumentService struct {
	method *client.Method

	// Attachment provides access to document attachment-related API endpoints.
	Attachment *DocumentAttachmentService
	// Comment provides access to document comment-related API endpoints.
	Comment *DocumentCommentService
	// Tag provides access to document tag-related API endpoints.
	Tag *DocumentTagService

	// Option provides the options accepted by [DocumentService] methods.
	Option *DocumentOptionService
}

// List returns a list of documents.
//
// The API returns up to 20 documents unless [DocumentOptionService.WithCount]
// is passed. The documents are not limited to one project unless
// [DocumentOptionService.WithProjectIDs] is passed.
//
// This method supports the following options returned by methods in
// [DocumentOptionService]:
//   - [DocumentOptionService.WithProjectIDs]
//   - [DocumentOptionService.WithKeyword]
//   - [DocumentOptionService.WithSort]
//   - [DocumentOptionService.WithOrder]
//   - [DocumentOptionService.WithOffset]
//   - [DocumentOptionService.WithCount]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-document-list/
func (s *DocumentService) List(ctx context.Context, opts ...RequestOption) ([]*Document, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, documentListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, query, cfg)
}

// All returns an iterator that lazily fetches all documents with automatic
// pagination, along with any validation error encountered at call time.
//
// perPage controls how many documents are fetched per API call (1-100).
// Iteration stops automatically when all documents have been returned. The
// caller must not pass WithCount or WithOffset in opts; those are managed
// internally. If they are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the documents. If documents are created, deleted or updated
// while iterating, later pages shift, and a document can be skipped or
// returned more than once. When consistency matters, sort by a field that does
// not change, such as [DocumentSortCreated] with
// [DocumentOptionService.WithSort], and de-duplicate the results by their ID
// field. The API ignores the sort when a keyword is given, so only the
// de-duplication helps then.
//
// This method supports the following options returned by methods in
// [DocumentOptionService]:
//   - [DocumentOptionService.WithProjectIDs]
//   - [DocumentOptionService.WithKeyword]
//   - [DocumentOptionService.WithSort]
//   - [DocumentOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-document-list/
func (s *DocumentService) All(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*Document, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.Apply(baseQuery, &cfg, documentFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*Document, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		docs, err := s.list(ctx, q, cfg)
		if offset > 0 && q.Has(option.ParamKeyword.Value()) && isPastLastMatch(err) {
			return nil, nil
		}
		return docs, err
	}), nil
}

// isPastLastMatch reports whether err is the error that the API returns when a
// list of documents filtered by keyword is requested with an offset past the
// last match: 400 with code 1 and no message. Without a keyword, the API
// returns an empty list instead.
//
// This works around what looks like a bug of Backlog. Remove it when the API
// returns an empty list here too (#1196).
func isPastLastMatch(err error) bool {
	var apiErr *APIResponseError
	if !errors.As(err, &apiErr) || apiErr.StatusCode() != http.StatusBadRequest {
		return false
	}
	errs := apiErr.Errors()
	return len(errs) == 1 && errs[0].Code == 1 && errs[0].Message == ""
}

func (s *DocumentService) list(ctx context.Context, query url.Values, cfg option.CallConfig) ([]*Document, error) {
	resp, err := s.method.Get(ctx, "documents", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Document{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return documentsFromModel(v), nil
}

// Count returns the number of documents in the project.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-document/
func (s *DocumentService) Count(ctx context.Context, projectIDOrKey string, opts ...RequestOption) (int, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	query.Set("projectIdOrKey", projectIDOrKey)
	resp, err := s.method.Get(ctx, "documents/count", query, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// Tree returns the document tree of the project.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-document-tree/
func (s *DocumentService) Tree(ctx context.Context, projectIDOrKey string, opts ...RequestOption) (*DocumentTree, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	query.Set("projectIdOrKey", projectIDOrKey)
	resp, err := s.method.Get(ctx, "documents/tree", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.DocumentTree{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return documentTreeFromModel(&v), nil
}

// One returns a document.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-document/
func (s *DocumentService) One(ctx context.Context, documentID string, opts ...RequestOption) (*Document, error) {
	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("documents", documentID)
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Document{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return documentFromModel(&v), nil
}

// Create creates a document in the project.
// The returned [Document] is in the shorter form.
//
// This method supports the following options returned by methods in
// [DocumentOptionService]:
//   - [DocumentOptionService.WithTitle]
//   - [DocumentOptionService.WithContent]
//   - [DocumentOptionService.WithEmoji]
//   - [DocumentOptionService.WithParentID]
//   - [DocumentOptionService.WithAddLast]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-document/
func (s *DocumentService) Create(ctx context.Context, projectID int, opts ...RequestOption) (*Document, error) {
	var ves validation.Errors
	if ve := validation.ProjectID(projectID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, documentCreateValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("projectId", strconv.Itoa(projectID))
	resp, err := s.method.Post(ctx, "documents", form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Document{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return documentFromModel(&v), nil
}

// Update updates the title or the emoji of a document.
// To update the content, use [DocumentService.UpdateContent].
// The returned [Document] is in the shorter form.
//
// The options must include [DocumentOptionService.WithTitle],
// [DocumentOptionService.WithEmoji] or [DocumentOptionService.WithoutEmoji].
//
// This method supports the following options returned by methods in
// [DocumentOptionService]:
//   - [DocumentOptionService.WithTitle]
//   - [DocumentOptionService.WithEmoji]
//   - [DocumentOptionService.WithoutEmoji]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-document-title-and-emoji/
func (s *DocumentService) Update(ctx context.Context, documentID string, opt RequestOption, opts ...RequestOption) (*Document, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	optErr := option.Apply(form, &cfg, documentUpdateValidTypes, nil, options...)
	// Check that title or emoji is set only when the options are valid.
	if optErr == nil && !form.Has(option.ParamTitle.Value()) && !form.Has(option.ParamEmoji.Value()) {
		optErr = validation.Errors{validation.Invalid("opt", "must include WithTitle, WithEmoji or WithoutEmoji")}
	}
	if err := option.MergeValidationErrors(ves, optErr); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("documents", documentID)
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Document{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return documentFromModel(&v), nil
}

// UpdateContent replaces the content of a document with content, which is
// parsed as Markdown. To update the title or the emoji, use
// [DocumentService.Update].
//
// The intended use is to edit [Document.Plain] of a document and pass it as
// content, which must not be empty. If the Markdown cannot be converted
// without losing content, the API rejects the update and leaves the document
// unchanged.
// The Plain of the result is the content converted back to Markdown, which may
// differ from content.
//
// In Plain, text with an inline comment is in square brackets, followed by
// {.inlineComment comment="..."}. Keep this notation to keep the comment on
// the text. If it is removed, the comment is no longer attached to the text,
// but it is not deleted.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-document-content/
func (s *DocumentService) UpdateContent(ctx context.Context, documentID string, content string, opts ...RequestOption) (*DocumentContentUpdate, error) {
	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.NonEmptyString("content", content); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("content", content)
	spath := client.PathJoin("documents", documentID, "content")
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.DocumentContentUpdate{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return documentContentUpdateFromModel(&v), nil
}

// Delete deletes a document. The document is deleted permanently; it is not
// moved to the trash of the document tree.
// The returned [Document] is in the shorter form.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-document/
func (s *DocumentService) Delete(ctx context.Context, documentID string, opts ...RequestOption) (*Document, error) {
	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("documents", documentID)
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Document{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return documentFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  DocumentOptionService
// ──────────────────────────────────────────────────────────────

// DocumentOptionService provides the option builders for the methods of
// DocumentService.
type DocumentOptionService struct{}

// WithAddLast sets whether to add the document as the last of its siblings in
// the tree. By default, it is added as the first.
func (s *DocumentOptionService) WithAddLast(enabled bool) RequestOption {
	return &requestOption{opt: option.WithAddLast(enabled).SetName("WithAddLast")}
}

// WithContent sets the content of the document, which is parsed as Markdown.
// Text in the form of an HTML tag, such as <name>, is removed from the content
// without an error.
func (s *DocumentOptionService) WithContent(content string) RequestOption {
	return &requestOption{opt: option.WithContent("content", content).SetName("WithContent")}
}

// WithCount sets the number of documents to retrieve (1-100). The API returns
// up to 20 if this option is not passed.
func (s *DocumentOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithEmoji sets the emoji shown before the title of the document.
// To remove the emoji on update, use [DocumentOptionService.WithoutEmoji].
func (s *DocumentOptionService) WithEmoji(emoji string) RequestOption {
	return &requestOption{opt: option.WithEmoji("emoji", emoji).SetName("WithEmoji")}
}

// WithKeyword filters documents by keyword.
func (s *DocumentOptionService) WithKeyword(keyword string) RequestOption {
	return &requestOption{opt: option.WithKeyword(keyword).SetName("WithKeyword")}
}

// WithOffset sets the number of documents to skip. The default is 0.
func (s *DocumentOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: option.WithOffset("offset", offset).SetName("WithOffset")}
}

// WithOrder sets the sort order of results.
// It has no effect together with [DocumentOptionService.WithKeyword].
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *DocumentOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// WithParentID sets the ID of the parent document. The document is added as
// a child of it in the tree. The parent must be in the same project.
func (s *DocumentOptionService) WithParentID(parentID string) RequestOption {
	return &requestOption{opt: option.WithParentID("parentID", parentID).SetName("WithParentID")}
}

// WithProjectIDs filters documents by project IDs.
// ids must not be empty.
func (s *DocumentOptionService) WithProjectIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithProjectIDs("ids", ids).SetName("WithProjectIDs")}
}

// WithSort sets the field to sort results by.
// It has no effect together with [DocumentOptionService.WithKeyword].
// Use the [DocumentSort] constants; other non-empty values are sent to the API as is.
func (s *DocumentOptionService) WithSort(sort DocumentSort) RequestOption {
	return &requestOption{opt: option.WithDocumentSort("sort", string(sort)).SetName("WithSort")}
}

// WithTitle sets the title of the document.
// In [DocumentService.Update], an empty value clears the title.
func (s *DocumentOptionService) WithTitle(title string) RequestOption {
	return &requestOption{opt: option.WithTitle(title).SetName("WithTitle")}
}

// WithoutEmoji removes the emoji of the document.
func (s *DocumentOptionService) WithoutEmoji() RequestOption {
	return &requestOption{opt: option.WithoutEmoji().SetName("WithoutEmoji")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newDocumentService(method *client.Method) *DocumentService {
	return &DocumentService{
		method: method,

		Attachment: newDocumentAttachmentService(method),
		Comment:    newDocumentCommentService(method),
		Tag:        newDocumentTagService(method),

		Option: newDocumentOptionService(),
	}
}

func newDocumentOptionService() *DocumentOptionService {
	return &DocumentOptionService{}
}
