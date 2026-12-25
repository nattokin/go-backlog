package backlog

import (
	"context"
	"iter"
	"maps"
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
	CloseAt      time.Time
	MergeAt      time.Time
	CreatedUser  *User
	Created      time.Time
	UpdatedUser  *User
	Updated      time.Time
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

var pullRequestFilterValidTypes = []option.ParamType{
	option.ParamStatusIDs,
	option.ParamAssigneeIDs,
	option.ParamIssueIDs,
	option.ParamCreatedUserIDs,
}

var pullRequestListValidTypes = slices.Concat(pullRequestFilterValidTypes,
	[]option.ParamType{
		option.ParamOffset,
		option.ParamCount,
	})

var pullRequestCreateValidTypes = []option.ParamType{
	option.ParamIssueID,
	option.ParamAssigneeID,
	option.ParamNotifiedUserIDs,
	option.ParamAttachmentIDs,
}

var pullRequestUpdateValidTypes = []option.ParamType{
	option.ParamSummary,
	option.ParamDescription,
	option.ParamIssueID,
	option.ParamAssigneeID,
	option.ParamNotifiedUserIDs,
	option.ParamComment,
	option.ClearAssigneeID,
	option.ClearIssueID,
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
// The API returns up to 20 pull requests unless
// [PullRequestOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [PullRequestOptionService]:
//   - [PullRequestOptionService.WithStatusIDs]
//   - [PullRequestOptionService.WithAssigneeIDs]
//   - [PullRequestOptionService.WithIssueIDs]
//   - [PullRequestOptionService.WithCreatedUserIDs]
//   - [PullRequestOptionService.WithOffset]
//   - [PullRequestOptionService.WithCount]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-list/
func (s *PullRequestService) List(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, opts ...RequestOption) ([]*PullRequest, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, pullRequestListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, projectIDOrKey, repositoryIDOrName, query, cfg)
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
// This method supports the following filter options returned by methods
// in [PullRequestOptionService]:
//   - [PullRequestOptionService.WithStatusIDs]
//   - [PullRequestOptionService.WithAssigneeIDs]
//   - [PullRequestOptionService.WithIssueIDs]
//   - [PullRequestOptionService.WithCreatedUserIDs]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-list/
func (s *PullRequestService) All(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, perPage int, opts ...RequestOption) (iter.Seq2[*PullRequest, error], error) {

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(baseQuery, &cfg, pullRequestFilterValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*PullRequest, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.list(ctx, projectIDOrKey, repositoryIDOrName, q, cfg)
	}), nil
}

// Count returns the number of pull requests.
//
// This method supports the following options returned by methods in
// [PullRequestOptionService]:
//   - [PullRequestOptionService.WithStatusIDs]
//   - [PullRequestOptionService.WithAssigneeIDs]
//   - [PullRequestOptionService.WithIssueIDs]
//   - [PullRequestOptionService.WithCreatedUserIDs]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-number-of-pull-requests/
func (s *PullRequestService) Count(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, opts ...RequestOption) (int, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, pullRequestFilterValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", "count")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// One returns a single pull request by its number.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request/
func (s *PullRequestService) One(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, opts ...RequestOption) (*PullRequest, error) {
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
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber))
	resp, err := s.method.Get(ctx, spath, query, cfg)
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
// This method supports the following options returned by methods in
// [PullRequestOptionService]:
//   - [PullRequestOptionService.WithIssueID]
//   - [PullRequestOptionService.WithAssigneeID]
//   - [PullRequestOptionService.WithNotifiedUserIDs]
//   - [PullRequestOptionService.WithAttachmentIDs]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-pull-request/
func (s *PullRequestService) Create(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, summary string, description string, base string, branch string, opts ...RequestOption) (*PullRequest, error) {
	form := url.Values{}
	fixed := []*option.Option{
		option.WithSummary("summary", summary),
		option.WithDescription(description),
		option.WithBase("base", base),
		option.WithBranch("branch", branch),
	}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, pullRequestCreateValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests")
	resp, err := s.method.Post(ctx, spath, form, cfg)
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
// At least one option that sets a parameter is required.
//
// This method supports the following options returned by methods in
// [PullRequestOptionService]:
//   - [PullRequestOptionService.WithSummary]
//   - [PullRequestOptionService.WithDescription]
//   - [PullRequestOptionService.WithIssueID]
//   - [PullRequestOptionService.WithAssigneeID]
//   - [PullRequestOptionService.WithNotifiedUserIDs]
//   - [PullRequestOptionService.WithComment]
//   - [PullRequestOptionService.WithoutAssignee]
//   - [PullRequestOptionService.WithoutIssue]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-pull-request/
func (s *PullRequestService) Update(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, opt RequestOption, opts ...RequestOption) (*PullRequest, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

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
	if err := option.MergeValidationErrors(ves, option.ApplyRequired(form, &cfg, pullRequestUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests", strconv.Itoa(prNumber))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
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
func (s *PullRequestService) list(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, query url.Values, cfg option.CallConfig) ([]*PullRequest, error) {
	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName, "pullRequests")
	resp, err := s.method.Get(ctx, spath, query, cfg)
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
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star/
func (s *PullRequestStarService) Add(ctx context.Context, pullRequestID int, opts ...RequestOption) error {
	return s.star.Add(ctx, s.star.Option.WithPullRequestID(pullRequestID), opts...)
}

// Remove removes a star by its ID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star/
func (s *PullRequestStarService) Remove(ctx context.Context, starID int, opts ...RequestOption) error {
	return s.star.Remove(ctx, starID, opts...)
}

// ──────────────────────────────────────────────────────────────
//  PullRequestOptionService
// ──────────────────────────────────────────────────────────────

// PullRequestOptionService provides the option builders for the methods of
// PullRequestService.
type PullRequestOptionService struct{}

// WithAssigneeID sets the ID of the user assigned to the pull request.
// To remove the assignee on update, use [PullRequestOptionService.WithoutAssignee].
func (s *PullRequestOptionService) WithAssigneeID(id int) RequestOption {
	return &requestOption{opt: option.WithAssigneeID("id", id).SetName("WithAssigneeID")}
}

// WithAssigneeIDs filters pull requests by assignee user IDs.
// ids must not be empty.
func (s *PullRequestOptionService) WithAssigneeIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithAssigneeIDs("ids", ids).SetName("WithAssigneeIDs")}
}

// WithAttachmentIDs sets the IDs of the attachments to attach to the pull request.
func (s *PullRequestOptionService) WithAttachmentIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithAttachmentIDs("ids", ids).SetName("WithAttachmentIDs")}
}

// WithComment sets the comment added along with the pull request update.
func (s *PullRequestOptionService) WithComment(comment string) RequestOption {
	return &requestOption{opt: option.WithComment(comment).SetName("WithComment")}
}

// WithCount sets the number of pull requests to retrieve (1-100). The API
// returns up to 20 if this option is not passed.
func (s *PullRequestOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithCreatedUserIDs filters pull requests by created user IDs.
// ids must not be empty.
func (s *PullRequestOptionService) WithCreatedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithCreatedUserIDs("ids", ids).SetName("WithCreatedUserIDs")}
}

// WithDescription sets the description of the pull request.
func (s *PullRequestOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: option.WithDescription(description).SetName("WithDescription")}
}

// WithIssueID sets the ID of the issue related to the pull request.
// To remove the link on update, use [PullRequestOptionService.WithoutIssue].
func (s *PullRequestOptionService) WithIssueID(id int) RequestOption {
	return &requestOption{opt: option.WithIssueID("id", id).SetName("WithIssueID")}
}

// WithIssueIDs filters pull requests by issue IDs.
// ids must not be empty.
func (s *PullRequestOptionService) WithIssueIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithIssueIDs("ids", ids).SetName("WithIssueIDs")}
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the pull request.
func (s *PullRequestOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithNotifiedUserIDs("ids", ids).SetName("WithNotifiedUserIDs")}
}

// WithOffset sets the number of pull requests to skip.
func (s *PullRequestOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: option.WithOffset("offset", offset).SetName("WithOffset")}
}

// WithStatusIDs filters pull requests by status.
// Use the [PullRequestStatusType] constants; other positive values are sent to the API as is.
// statuses must not be empty.
func (s *PullRequestOptionService) WithStatusIDs(statuses []PullRequestStatusType) RequestOption {
	return &requestOption{opt: option.WithStatusIDs("statuses", toInts(statuses)).SetName("WithStatusIDs")}
}

// WithSummary sets the summary of the pull request.
func (s *PullRequestOptionService) WithSummary(summary string) RequestOption {
	return &requestOption{opt: option.WithSummary("summary", summary).SetName("WithSummary")}
}

// WithoutAssignee removes the assignee of the pull request.
func (s *PullRequestOptionService) WithoutAssignee() RequestOption {
	return &requestOption{opt: option.WithoutAssignee().SetName("WithoutAssignee")}
}

// WithoutIssue removes the link from the pull request to its related issue.
func (s *PullRequestOptionService) WithoutIssue() RequestOption {
	return &requestOption{opt: option.WithoutIssue().SetName("WithoutIssue")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newPullRequestService(method *client.Method) *PullRequestService {
	return &PullRequestService{
		method: method,

		Attachment: newPullRequestAttachmentService(method),
		Comment:    newPullRequestCommentService(method),
		Star:       newPullRequestStarService(method),

		Option: newPullRequestOptionService(),
	}
}

func newPullRequestStarService(method *client.Method) *PullRequestStarService {
	return &PullRequestStarService{star: newStarService(method)}
}

func newPullRequestOptionService() *PullRequestOptionService {
	return &PullRequestOptionService{}
}
