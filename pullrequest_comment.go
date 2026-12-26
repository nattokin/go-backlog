package backlog

import (
	"context"
	"iter"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

var pullRequestCommentAddValidTypes = []option.ParamType{
	option.ParamNotifiedUserIDs,
	option.ParamAttachmentIDs,
}

// PullRequestCommentService handles communication with the pull request comment-related methods of the Backlog API.
type PullRequestCommentService struct {
	base *commentService
	// Option provides the options accepted by [PullRequestCommentService] methods.
	Option *PullRequestCommentOptionService
}

// List returns a list of comments on a pull request.
//
// The API returns up to 20 comments unless
// [PullRequestCommentOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [PullRequestCommentOptionService]:
//   - [PullRequestCommentOptionService.WithIDAfter]
//   - [PullRequestCommentOptionService.WithIDBefore]
//   - [PullRequestCommentOptionService.WithCount]
//   - [PullRequestCommentOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-comment/
func (s *PullRequestCommentService) List(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, opts ...RequestOption) ([]*PullRequestComment, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PRNumber(prNumber); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, commentListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments")
	v, err := s.base.list(ctx, spath, query, cfg)
	return pullRequestCommentsFromModel(v), err
}

// All returns an iterator that lazily fetches all comments on a pull request with
// automatic pagination, along with any validation error encountered at call
// time.
//
// perPage controls how many comments are fetched per API call (1-100).
// Iteration stops automatically when all comments have been returned.
// The caller must not pass WithCount in opts; it is managed internally. If it
// is passed, an error is returned immediately.
//
// Pages are fetched by ID, from the newest comment unless [OrderAsc] is
// passed to [PullRequestCommentOptionService.WithOrder]. Comments added or
// deleted while iterating do not shift later pages. Those added are returned
// only with [OrderAsc].
//
// [PullRequestCommentOptionService.WithIDAfter] and
// [PullRequestCommentOptionService.WithIDBefore] limit the range that is iterated
// over, such as the comments added since the last one that was processed.
//
// This method supports the following options returned by methods in
// [PullRequestCommentOptionService]:
//   - [PullRequestCommentOptionService.WithIDAfter]
//   - [PullRequestCommentOptionService.WithIDBefore]
//   - [PullRequestCommentOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-comment/
func (s *PullRequestCommentService) All(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, perPage int, opts ...RequestOption) (iter.Seq2[*PullRequestComment, error], error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PRNumber(prNumber); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(baseQuery, &cfg, commentFilterValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments")
	id := func(c *PullRequestComment) int { return c.ID }
	return pagination.AllByID(ctx, perPage, baseQuery, id, func(ctx context.Context, query url.Values) ([]*PullRequestComment, error) {
		v, err := s.base.list(ctx, spath, query, cfg)
		return pullRequestCommentsFromModel(v), err
	}), nil
}

// Add adds a comment to a pull request.
//
// This method supports the following options returned by methods in
// [PullRequestCommentOptionService]:
//   - [PullRequestCommentOptionService.WithNotifiedUserIDs]
//   - [PullRequestCommentOptionService.WithAttachmentIDs]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-pull-request-comment/
func (s *PullRequestCommentService) Add(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, content string, opts ...RequestOption) (*PullRequestComment, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithContent("content", content)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PRNumber(prNumber); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, pullRequestCommentAddValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments")
	v, err := s.base.add(ctx, spath, form, cfg)
	return pullRequestCommentFromModel(v), err
}

// Count returns the number of comments on a pull request.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-number-of-pull-request-comments/
func (s *PullRequestCommentService) Count(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, opts ...RequestOption) (int, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PRNumber(prNumber); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments", "count")
	return s.base.count(ctx, spath, query, cfg)
}

// Update updates a comment on a pull request.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-pull-request-comment-information/
func (s *PullRequestCommentService) Update(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, commentID int, content string, opts ...RequestOption) (*PullRequestComment, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithContent("content", content)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PRNumber(prNumber); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CommentID(commentID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments", strconv.Itoa(commentID))
	v, err := s.base.update(ctx, spath, form, cfg)
	return pullRequestCommentFromModel(v), err
}

// PullRequestCommentOptionService provides the option builders for the methods of
// PullRequestCommentService.
type PullRequestCommentOptionService struct{}

// WithCount sets the number of comments to retrieve (1-100). The API returns
// up to 20 if this option is not passed.
func (s *PullRequestCommentOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithIDAfter filters to the comments whose ID is greater than id. The
// comment with this ID is not returned. The value must be at least 1. It sets
// the minId parameter of the API.
func (s *PullRequestCommentOptionService) WithIDAfter(id int) RequestOption {
	return &requestOption{opt: option.WithMinID("id", id).SetName("WithIDAfter")}
}

// WithIDBefore filters to the comments whose ID is less than id. The comment
// with this ID is not returned. The value must be at least 1. It sets the
// maxId parameter of the API.
func (s *PullRequestCommentOptionService) WithIDBefore(id int) RequestOption {
	return &requestOption{opt: option.WithMaxID("id", id).SetName("WithIDBefore")}
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the comment.
func (s *PullRequestCommentOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithNotifiedUserIDs("ids", ids).SetName("WithNotifiedUserIDs")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *PullRequestCommentOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// WithAttachmentIDs sets the IDs of the attachments to add with the comment.
// The files are attached to the pull request, and the API ignores an ID that
// does not exist.
func (s *PullRequestCommentOptionService) WithAttachmentIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithAttachmentIDs("ids", ids).SetName("WithAttachmentIDs")}
}

func newPullRequestCommentService(method *client.Method) *PullRequestCommentService {
	return &PullRequestCommentService{
		base:   newCommentService(method),
		Option: &PullRequestCommentOptionService{},
	}
}
