package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

var pullRequestCommentAddValidTypes = []option.APIParamOptionType{
	option.ParamContent,
	option.ParamNotifiedUserIDs,
}

// PullRequestCommentService handles communication with the pull request comment-related methods of the Backlog API.
type PullRequestCommentService struct {
	base *commentService
	// Option provides the options accepted by [PullRequestCommentService] methods.
	Option *PullRequestCommentOptionService
}

// List returns a list of comments on a pull request.
//
// This method supports options returned by methods in [PullRequestCommentOptionService],
// such as:
//   - [PullRequestCommentOptionService.WithMinID]
//   - [PullRequestCommentOptionService.WithMaxID]
//   - [PullRequestCommentOptionService.WithCount]
//   - [PullRequestCommentOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-comment
func (s *PullRequestCommentService) List(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, opts ...RequestOption) ([]*Comment, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidatePRNumber(prNumber); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, s.base.ApplyListOptions(query, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments")
	v, err := s.base.FetchList(ctx, spath, query)
	return commentsFromModel(v), convertError(err)
}

// Add adds a comment to a pull request.
//
// This method supports options returned by methods in [PullRequestCommentOptionService],
// such as:
//   - [PullRequestCommentOptionService.WithNotifiedUserIDs]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-pull-request-comment
func (s *PullRequestCommentService) Add(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, content string, opts ...RequestOption) (*Comment, error) {
	form := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidatePRNumber(prNumber); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, s.base.ApplyAddOptions(form, pullRequestCommentAddValidTypes, content, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments")
	v, err := s.base.FetchAdd(ctx, spath, form)
	return commentFromModel(v), convertError(err)
}

// Count returns the number of comments on a pull request.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-number-of-pull-request-comments
func (s *PullRequestCommentService) Count(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int) (int, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidatePRNumber(prNumber); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return 0, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments", "count")
	count, err := s.base.Count(ctx, spath)
	return count, convertError(err)
}

// Update updates a comment on a pull request.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-pull-request-comment-information
func (s *PullRequestCommentService) Update(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, commentID int, content string) (*Comment, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidatePRNumber(prNumber); ve != nil {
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

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber), "comments", strconv.Itoa(commentID))
	v, err := s.base.FetchUpdate(ctx, spath, form)
	return commentFromModel(v), convertError(err)
}

// PullRequestCommentOptionService provides a domain-specific set of option builders
// for operations within the PullRequestCommentService.
type PullRequestCommentOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of comments to retrieve (1-100).
func (s *PullRequestCommentOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithMaxID filters comments with ID at or below the given value.
func (s *PullRequestCommentOptionService) WithMaxID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMaxID(id)}
}

// WithMinID filters comments with ID at or above the given value.
func (s *PullRequestCommentOptionService) WithMinID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMinID(id)}
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the comment.
func (s *PullRequestCommentOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithNotifiedUserIDs(ids)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *PullRequestCommentOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

func newPullRequestCommentService(method *client.Method, option *option.OptionService) *PullRequestCommentService {
	return &PullRequestCommentService{
		base:   newCommentService(method),
		Option: &PullRequestCommentOptionService{base: option},
	}
}
