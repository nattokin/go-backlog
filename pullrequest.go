package backlog

import (
	"context"
	"iter"
	"maps"
	"net/url"
	"slices"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  PullRequest models
// ──────────────────────────────────────────────────────────────

// PullRequest represents a pull request.
type PullRequest struct {
	ID           int
	ProjectID    int
	RepositoryID int
	Number       int
	Summary      string
	Description  string
	Base         string
	Branch       string
	Status       *PullRequestStatus
	Assignee     *User
	Issue        *Issue
	BaseCommit   string
	BranchCommit string
	MergeCommit  string
	CloseAt      Timestamp
	MergeAt      Timestamp
	CreatedUser  *User
	Created      Timestamp
	UpdatedUser  *User
	Updated      Timestamp
	Attachments  []*Attachment
	Stars        []*Star
}

// PullRequestStatus represents the status of a pull request.
type PullRequestStatus struct {
	ID   int
	Name string
}

// Is reports whether the status is t. It returns false if s is nil.
func (s *PullRequestStatus) Is(t PullRequestStatusType) bool {
	return s != nil && s.ID == int(t)
}

// ──────────────────────────────────────────────────────────────
//  PullRequestService
// ──────────────────────────────────────────────────────────────

var pullRequestFilterValidTypes = []option.APIParamOptionType{
	option.ParamStatusIDs,
	option.ParamAssigneeIDs,
	option.ParamIssueIDs,
	option.ParamCreatedUserIDs,
}

var pullRequestListValidTypes = slices.Concat(pullRequestFilterValidTypes,
	[]option.APIParamOptionType{
		option.ParamOffset,
		option.ParamCount,
	})

var pullRequestCountValidTypes = []option.APIParamOptionType{
	option.ParamStatusIDs,
	option.ParamAssigneeIDs,
	option.ParamIssueIDs,
	option.ParamCreatedUserIDs,
}

var pullRequestCreateValidTypes = []option.APIParamOptionType{
	option.ParamSummary,
	option.ParamDescription,
	option.ParamBase,
	option.ParamBranch,
	option.ParamIssueID,
	option.ParamAssigneeID,
	option.ParamNotifiedUserIDs,
	option.ParamAttachmentIDs,
}

var pullRequestUpdateValidTypes = []option.APIParamOptionType{
	option.ParamSummary,
	option.ParamDescription,
	option.ParamIssueID,
	option.ParamAssigneeID,
	option.ParamNotifiedUserIDs,
	option.ParamComment,
}

// PullRequestService handles communication with the pull request-related methods of the Backlog API.
type PullRequestService struct {
	method *client.Method

	// Attachment provides access to pull request attachment-related API endpoints.
	Attachment *PullRequestAttachmentService
	// Comment provides access to pull request comment-related API endpoints.
	Comment *PullRequestCommentService
	// Star provides access to pull request star-related API endpoints.
	Star *PullRequestStarService

	// Option provides the options accepted by [PullRequestService] methods.
	Option *PullRequestOptionService
}

// List returns a list of pull requests.
//
// This method supports options returned by methods in [PullRequestOptionService],
// such as:
//   - [PullRequestOptionService.WithStatusIDs]
//   - [PullRequestOptionService.WithAssigneeIDs]
//   - [PullRequestOptionService.WithIssueIDs]
//   - [PullRequestOptionService.WithCreatedUserIDs]
//   - [PullRequestOptionService.WithOffset]
//   - [PullRequestOptionService.WithCount]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-list
func (s *PullRequestService) List(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, opts ...RequestOption) ([]*PullRequest, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, pullRequestListValidTypes, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, projectIDOrKey, repositoryIDOrName, query)
}

// All returns an iterator that lazily fetches all pull requests with automatic
// pagination, along with any validation error encountered at call time.
//
// perPage controls how many pull requests are fetched per API call (1-100).
// Iteration stops automatically when all pull requests have been returned.
// The caller must not pass WithCount or WithOffset in opts; those are managed
// internally. If they are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the pull requests. If pull requests are created, deleted or
// updated while iterating, later pages shift, and a pull request can be
// skipped or returned more than once. When consistency matters, de-duplicate
// the results by their ID field.
//
// This method supports filter options returned by methods in [PullRequestOptionService],
// such as:
//   - [PullRequestOptionService.WithStatusIDs]
//   - [PullRequestOptionService.WithAssigneeIDs]
//   - [PullRequestOptionService.WithIssueIDs]
//   - [PullRequestOptionService.WithCreatedUserIDs]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-list
func (s *PullRequestService) All(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, perPage int, opts ...RequestOption) (iter.Seq2[*PullRequest, error], error) {
	optSvc := &option.OptionService{}

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}

	countOpt := optSvc.WithCount(perPage)
	if ve := countOpt.Check(); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	countOpt.Set(baseQuery)
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(baseQuery, pullRequestFilterValidTypes, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*PullRequest, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.list(ctx, projectIDOrKey, repositoryIDOrName, q)
	}), nil
}

// Count returns the number of pull requests.
//
// This method supports options returned by methods in [PullRequestOptionService],
// such as:
//   - [PullRequestOptionService.WithStatusIDs]
//   - [PullRequestOptionService.WithAssigneeIDs]
//   - [PullRequestOptionService.WithIssueIDs]
//   - [PullRequestOptionService.WithCreatedUserIDs]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-number-of-pull-requests
func (s *PullRequestService) Count(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, opts ...RequestOption) (int, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, pullRequestCountValidTypes, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", "count")
	resp, err := s.method.Get(ctx, spath, query)
	if err != nil {
		return 0, convertError(err)
	}

	v := map[string]int{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return 0, convertError(err)
	}

	return v["count"], nil
}

// One returns a single pull request by its number.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request
func (s *PullRequestService) One(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int) (*PullRequest, error) {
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
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber))
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.PullRequest{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return pullRequestFromModel(&v), nil
}

// Create creates a new pull request.
//
// This method supports options returned by methods in [PullRequestOptionService],
// such as:
//   - [PullRequestOptionService.WithIssueID]
//   - [PullRequestOptionService.WithAssigneeID]
//   - [PullRequestOptionService.WithNotifiedUserIDs]
//   - [PullRequestOptionService.WithAttachmentIDs]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-pull-request
func (s *PullRequestService) Create(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, summary string, description string, base string, branch string, opts ...RequestOption) (*PullRequest, error) {
	optSvc := &option.OptionService{}
	form := url.Values{}
	options := append(
		[]*option.APIParamOption{
			optSvc.WithSummary(summary),
			optSvc.WithDescription(description),
			optSvc.WithBase(base),
			optSvc.WithBranch(branch),
		},
		toInnerOptions(opts)...,
	)

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, pullRequestCreateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests")
	resp, err := s.method.Post(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.PullRequest{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return pullRequestFromModel(&v), nil
}

// Update updates an existing pull request.
//
// At least one option is required. This method supports options returned by
// methods in [PullRequestOptionService], such as:
//   - [PullRequestOptionService.WithSummary]
//   - [PullRequestOptionService.WithDescription]
//   - [PullRequestOptionService.WithIssueID]
//   - [PullRequestOptionService.WithAssigneeID]
//   - [PullRequestOptionService.WithNotifiedUserIDs]
//   - [PullRequestOptionService.WithComment]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-pull-request
func (s *PullRequestService) Update(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, opt RequestOption, opts ...RequestOption) (*PullRequest, error) {
	form := url.Values{}
	options := append([]*option.APIParamOption{toInnerOption(opt)}, toInnerOptions(opts)...)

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
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, pullRequestUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber))
	resp, err := s.method.Patch(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.PullRequest{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return pullRequestFromModel(&v), nil
}

// list returns the pull requests of the repository that match query.
func (s *PullRequestService) list(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, query url.Values) ([]*PullRequest, error) {
	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests")
	resp, err := s.method.Get(ctx, spath, query)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.PullRequest{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return pullRequestsFromModel(v), nil
}

// ──────────────────────────────────────────────────────────────
//  PullRequestStarService
// ──────────────────────────────────────────────────────────────

// PullRequestStarService handles communication with the pull request star-related methods of the Backlog API.
type PullRequestStarService struct {
	star *StarService
}

// Add adds a star to the pull request.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star
func (s *PullRequestStarService) Add(ctx context.Context, pullRequestID int) error {
	return s.star.Add(ctx, s.star.Option.WithPullRequestID(pullRequestID))
}

// Remove removes a star by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star
func (s *PullRequestStarService) Remove(ctx context.Context, starID int) error {
	return s.star.Remove(ctx, starID)
}

// ──────────────────────────────────────────────────────────────
//  PullRequestOptionService
// ──────────────────────────────────────────────────────────────

// PullRequestOptionService provides a domain-specific set of option builders
// for operations within the PullRequestService.
type PullRequestOptionService struct {
	base *option.OptionService
}

// WithAssigneeID sets the ID of the user assigned to the pull request.
func (s *PullRequestOptionService) WithAssigneeID(id int) RequestOption {
	return &requestOption{opt: s.base.WithAssigneeID(id)}
}

// WithAssigneeIDs filters pull requests by assignee user IDs.
func (s *PullRequestOptionService) WithAssigneeIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithAssigneeIDs(ids)}
}

// WithAttachmentIDs sets the IDs of the attachments to attach to the pull request.
func (s *PullRequestOptionService) WithAttachmentIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithAttachmentIDs(ids)}
}

// WithComment sets the comment added along with the pull request update.
func (s *PullRequestOptionService) WithComment(comment string) RequestOption {
	return &requestOption{opt: s.base.WithComment(comment)}
}

// WithCount sets the number of pull requests to retrieve (1-100).
func (s *PullRequestOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithCreatedUserIDs filters pull requests by created user IDs.
func (s *PullRequestOptionService) WithCreatedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithCreatedUserIDs(ids)}
}

// WithDescription sets the description of the pull request.
func (s *PullRequestOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: s.base.WithDescription(description)}
}

// WithIssueID sets the ID of the issue related to the pull request.
func (s *PullRequestOptionService) WithIssueID(id int) RequestOption {
	return &requestOption{opt: s.base.WithIssueID(id)}
}

// WithIssueIDs filters pull requests by issue IDs.
func (s *PullRequestOptionService) WithIssueIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithIssueIDs(ids)}
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the pull request.
func (s *PullRequestOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithNotifiedUserIDs(ids)}
}

// WithOffset sets the number of pull requests to skip.
func (s *PullRequestOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: s.base.WithOffset(offset)}
}

// WithStatusIDs filters pull requests by status.
// Use the [PullRequestStatusType] constants; other positive values are sent to the API as is.
func (s *PullRequestOptionService) WithStatusIDs(statuses []PullRequestStatusType) RequestOption {
	return &requestOption{opt: s.base.WithStatusIDs(toInts(statuses))}
}

// WithSummary sets the summary of the pull request.
func (s *PullRequestOptionService) WithSummary(summary string) RequestOption {
	return &requestOption{opt: s.base.WithSummary(summary)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newPullRequestService(method *client.Method, option *option.OptionService) *PullRequestService {
	return &PullRequestService{
		method: method,

		Attachment: newPullRequestAttachmentService(method),
		Comment:    newPullRequestCommentService(method, option),
		Star:       newPullRequestStarService(method, option),

		Option: newPullRequestOptionService(option),
	}
}

func newPullRequestStarService(method *client.Method, option *option.OptionService) *PullRequestStarService {
	return &PullRequestStarService{star: newStarService(method, option)}
}

func newPullRequestOptionService(option *option.OptionService) *PullRequestOptionService {
	return &PullRequestOptionService{
		base: option,
	}
}
