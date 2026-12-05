package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

var issueCommentAddValidTypes = []option.APIParamOptionType{
	option.ParamContent,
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
// This method supports options returned by methods in [IssueCommentOptionService],
// such as:
//   - [IssueCommentOptionService.WithMinID]
//   - [IssueCommentOptionService.WithMaxID]
//   - [IssueCommentOptionService.WithCount]
//   - [IssueCommentOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-comment-list
func (s *IssueCommentService) List(ctx context.Context, issueIDOrKey string, opts ...RequestOption) ([]*Comment, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, s.base.ApplyListOptions(query, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments")
	v, err := s.base.FetchList(ctx, spath, query)
	return commentsFromModel(v), convertError(err)
}

// Add adds a comment to an issue.
//
// This method supports options returned by methods in [IssueCommentOptionService],
// such as:
//   - [IssueCommentOptionService.WithNotifiedUserIDs]
//   - [IssueCommentOptionService.WithAttachmentIDs]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-comment
func (s *IssueCommentService) Add(ctx context.Context, issueIDOrKey string, content string, opts ...RequestOption) (*Comment, error) {
	form := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, s.base.ApplyAddOptions(form, issueCommentAddValidTypes, content, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments")
	v, err := s.base.FetchAdd(ctx, spath, form)
	return commentFromModel(v), convertError(err)
}

// Count returns the number of comments on an issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-comment
func (s *IssueCommentService) Count(ctx context.Context, issueIDOrKey string) (int, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return 0, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", "count")
	count, err := s.base.Count(ctx, spath)
	return count, convertError(err)
}

// One returns information about a specific comment.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-comment
func (s *IssueCommentService) One(ctx context.Context, issueIDOrKey string, commentID int) (*Comment, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateCommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID))
	v, err := s.base.One(ctx, spath)
	return commentFromModel(v), convertError(err)
}

// Delete deletes a comment from an issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-comment
func (s *IssueCommentService) Delete(ctx context.Context, issueIDOrKey string, commentID int) (*Comment, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateCommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID))
	resp, err := s.method.Delete(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return commentFromModel(&v), nil
}

// Update updates a comment on an issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-comment
func (s *IssueCommentService) Update(ctx context.Context, issueIDOrKey string, commentID int, content string) (*Comment, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateCommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}

	form := url.Values{}
	if ve := s.base.ApplyUpdateOptions(form, content); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID))
	v, err := s.base.FetchUpdate(ctx, spath, form)
	return commentFromModel(v), convertError(err)
}

// Notifications returns a list of notifications on a comment.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-comment-notifications
func (s *IssueCommentService) Notifications(ctx context.Context, issueIDOrKey string, commentID int) ([]*Notification, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateCommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID), "notifications")
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Notification{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return notificationsFromModel(v), nil
}

// Notify sends notifications for a comment.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-comment-notification
func (s *IssueCommentService) Notify(ctx context.Context, issueIDOrKey string, commentID int, userIDs []int) (*Comment, error) {
	optSvc := &option.OptionService{}
	form := url.Values{}
	validTypes := []option.APIParamOptionType{
		option.ParamNotifiedUserIDs,
	}

	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateCommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, validTypes, optSvc.WithNotifiedUserIDs(userIDs))); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "comments", strconv.Itoa(commentID), "notifications")
	resp, err := s.method.Post(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return commentFromModel(&v), nil
}

// IssueCommentOptionService provides a domain-specific set of option builders
// for operations within the IssueCommentService.
type IssueCommentOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of comments to retrieve (1-100).
func (s *IssueCommentOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithMaxID filters comments with ID at or below the given value.
func (s *IssueCommentOptionService) WithMaxID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMaxID(id)}
}

// WithMinID filters comments with ID at or above the given value.
func (s *IssueCommentOptionService) WithMinID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMinID(id)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *IssueCommentOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the comment.
func (s *IssueCommentOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithNotifiedUserIDs(ids)}
}

// WithAttachmentIDs sets the IDs of the attachments to attach to the comment.
func (s *IssueCommentOptionService) WithAttachmentIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithAttachmentIDs(ids)}
}

func newIssueCommentService(method *client.Method, option *option.OptionService) *IssueCommentService {
	return &IssueCommentService{
		base:   newCommentService(method),
		method: method,
		Option: &IssueCommentOptionService{base: option},
	}
}
