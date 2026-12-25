package backlog

import (
	"context"
	"iter"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

var issueCommentAddValidTypes = []option.ParamType{
	option.ParamNotifiedUserIDs,
	option.ParamAttachmentIDs,
}

// IssueCommentService handles communication with the issue comment-related methods of the Backlog API.
type IssueCommentService struct {
	base   *commentService
	method *client.Method
	// Option provides the options accepted by [IssueCommentService] methods.
	Option *IssueCommentOptionService
}

// List returns a list of comments on an issue.
//
// The API returns up to 20 comments unless
// [IssueCommentOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [IssueCommentOptionService]:
//   - [IssueCommentOptionService.WithIDAfter]
//   - [IssueCommentOptionService.WithIDBefore]
//   - [IssueCommentOptionService.WithCount]
//   - [IssueCommentOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-comment-list/
func (s *IssueCommentService) List(ctx context.Context, issueIDOrKey string, opts ...RequestOption) ([]*IssueComment, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, commentListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments")
	v, err := s.base.list(ctx, spath, query, cfg)
	return issueCommentsFromModel(v), err
}

// All returns an iterator that lazily fetches all comments on an issue with
// automatic pagination, along with any validation error encountered at call
// time.
//
// perPage controls how many comments are fetched per API call (1-100).
// Iteration stops automatically when all comments have been returned.
// The caller must not pass WithCount in opts; it is managed internally. If it
// is passed, an error is returned immediately.
//
// Pages are fetched by ID, from the newest comment unless [OrderAsc] is
// passed to [IssueCommentOptionService.WithOrder]. Comments added or
// deleted while iterating do not shift later pages. Those added are returned
// only with [OrderAsc].
//
// [IssueCommentOptionService.WithIDAfter] and
// [IssueCommentOptionService.WithIDBefore] limit the range that is iterated
// over, such as the comments added since the last one that was processed.
//
// This method supports the following options returned by methods in
// [IssueCommentOptionService]:
//   - [IssueCommentOptionService.WithIDAfter]
//   - [IssueCommentOptionService.WithIDBefore]
//   - [IssueCommentOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-comment-list/
func (s *IssueCommentService) All(ctx context.Context, issueIDOrKey string, perPage int, opts ...RequestOption) (iter.Seq2[*IssueComment, error], error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(baseQuery, &cfg, commentFilterValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments")
	id := func(c *IssueComment) int { return c.ID }
	return pagination.AllByID(ctx, perPage, baseQuery, id, func(ctx context.Context, query url.Values) ([]*IssueComment, error) {
		v, err := s.base.list(ctx, spath, query, cfg)
		return issueCommentsFromModel(v), err
	}), nil
}

// Add adds a comment to an issue.
//
// This method supports the following options returned by methods in
// [IssueCommentOptionService]:
//   - [IssueCommentOptionService.WithNotifiedUserIDs]
//   - [IssueCommentOptionService.WithAttachmentIDs]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-comment/
func (s *IssueCommentService) Add(ctx context.Context, issueIDOrKey string, content string, opts ...RequestOption) (*IssueComment, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithContent("content", content)}

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, issueCommentAddValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments")
	v, err := s.base.add(ctx, spath, form, cfg)
	return issueCommentFromModel(v), err
}

// Count returns the number of comments on an issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-comment/
func (s *IssueCommentService) Count(ctx context.Context, issueIDOrKey string, opts ...RequestOption) (int, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", "count")
	return s.base.count(ctx, spath, query, cfg)
}

// One returns information about a specific comment.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-comment/
func (s *IssueCommentService) One(ctx context.Context, issueIDOrKey string, commentID int, opts ...RequestOption) (*IssueComment, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID))
	v, err := s.base.one(ctx, spath, query, cfg)
	return issueCommentFromModel(v), err
}

// Delete deletes a comment from an issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-comment/
func (s *IssueCommentService) Delete(ctx context.Context, issueIDOrKey string, commentID int, opts ...RequestOption) (*IssueComment, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueCommentFromModel(&v), nil
}

// Update updates a comment on an issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-comment/
func (s *IssueCommentService) Update(ctx context.Context, issueIDOrKey string, commentID int, content string, opts ...RequestOption) (*IssueComment, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithContent("content", content)}

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID))
	v, err := s.base.update(ctx, spath, form, cfg)
	return issueCommentFromModel(v), err
}

// Notifications returns a list of notifications on a comment.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-comment-notifications/
func (s *IssueCommentService) Notifications(ctx context.Context, issueIDOrKey string, commentID int, opts ...RequestOption) ([]*Notification, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID), "notifications")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Notification{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return notificationsFromModel(v), nil
}

// Notify sends notifications for a comment to the users with the given IDs.
// userIDs must not be empty.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-comment-notification/
func (s *IssueCommentService) Notify(ctx context.Context, issueIDOrKey string, commentID int, userIDs []int, opts ...RequestOption) (*IssueComment, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithNotifiedUserIDs("userIDs", userIDs)}

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.NonEmptyInts("userIDs", userIDs); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID), "notifications")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueCommentFromModel(&v), nil
}

// IssueCommentOptionService provides the option builders for the methods of
// IssueCommentService.
type IssueCommentOptionService struct{}

// WithCount sets the number of comments to retrieve (1-100). The API returns
// up to 20 if this option is not passed.
func (s *IssueCommentOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithIDAfter filters to the comments whose ID is greater than id. The
// comment with this ID is not returned. The value must be at least 1. It sets
// the minId parameter of the API.
func (s *IssueCommentOptionService) WithIDAfter(id int) RequestOption {
	return &requestOption{opt: option.WithMinID("id", id).SetName("WithIDAfter")}
}

// WithIDBefore filters to the comments whose ID is less than id. The comment
// with this ID is not returned. The value must be at least 1. It sets the
// maxId parameter of the API.
func (s *IssueCommentOptionService) WithIDBefore(id int) RequestOption {
	return &requestOption{opt: option.WithMaxID("id", id).SetName("WithIDBefore")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *IssueCommentOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the comment.
func (s *IssueCommentOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithNotifiedUserIDs("ids", ids).SetName("WithNotifiedUserIDs")}
}

// WithAttachmentIDs sets the IDs of the attachments to attach to the comment.
func (s *IssueCommentOptionService) WithAttachmentIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithAttachmentIDs("ids", ids).SetName("WithAttachmentIDs")}
}

func newIssueCommentService(method *client.Method) *IssueCommentService {
	return &IssueCommentService{
		base:   newCommentService(method),
		method: method,
		Option: &IssueCommentOptionService{},
	}
}
