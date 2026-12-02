package backlog

import (
	"context"
	"iter"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/pullrequest"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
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

// PullRequestService handles communication with the pull request-related methods of the Backlog API.
type PullRequestService struct {
	base *pullrequest.Service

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
	v, err := s.base.List(ctx, projectIDOrKey, repositoryIDOrName, toInnerOptions(opts)...)
	return pullRequestsFromModel(v), convertError(err)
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
	seq, err := s.base.All(ctx, projectIDOrKey, repositoryIDOrName, perPage, toInnerOptions(opts)...)
	if err != nil {
		return nil, convertError(err)
	}
	return func(yield func(*PullRequest, error) bool) {
		for v, err := range seq {
			if !yield(pullRequestFromModel(v), convertError(err)) {
				return
			}
		}
	}, nil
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
	count, err := s.base.Count(ctx, projectIDOrKey, repositoryIDOrName, toInnerOptions(opts)...)
	return count, convertError(err)
}

// One returns a single pull request by its number.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-pull-request
func (s *PullRequestService) One(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int) (*PullRequest, error) {
	v, err := s.base.One(ctx, projectIDOrKey, repositoryIDOrName, prNumber)
	return pullRequestFromModel(v), convertError(err)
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
	v, err := s.base.Create(ctx, projectIDOrKey, repositoryIDOrName, summary, description, base, branch, toInnerOptions(opts)...)
	return pullRequestFromModel(v), convertError(err)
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
func (s *PullRequestService) Update(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, option RequestOption, opts ...RequestOption) (*PullRequest, error) {
	v, err := s.base.Update(ctx, projectIDOrKey, repositoryIDOrName, prNumber, toInnerOption(option), toInnerOptions(opts)...)
	return pullRequestFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  PullRequestAttachmentService
// ──────────────────────────────────────────────────────────────

// PullRequestAttachmentService handles communication with the pull request attachment-related methods of the Backlog API.
type PullRequestAttachmentService struct {
	base *pullrequest.AttachmentService
}

// List returns a list of all attachments in the pull request.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-pull-request-attachment
func (s *PullRequestAttachmentService) List(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int) ([]*Attachment, error) {
	v, err := s.base.List(ctx, projectIDOrKey, repositoryIDOrName, prNumber)
	return attachmentsFromModel(v), convertError(err)
}

// Delete deletes a file attached to the pull request.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-pull-request-attachments
func (s *PullRequestAttachmentService) Delete(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, attachmentID int) (*Attachment, error) {
	v, err := s.base.Delete(ctx, projectIDOrKey, repositoryIDOrName, prNumber, attachmentID)
	return attachmentFromModel(v), convertError(err)
}

// Download downloads a file attached to the pull request.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/download-pull-request-attachment
func (s *PullRequestAttachmentService) Download(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, attachmentID int) (*FileData, error) {
	v, err := s.base.Download(ctx, projectIDOrKey, repositoryIDOrName, prNumber, attachmentID)
	return fileDataFromModel(v), convertError(err)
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
	ids := make([]int, len(statuses))
	for i, status := range statuses {
		ids[i] = int(status)
	}
	return &requestOption{opt: s.base.WithStatusIDs(ids)}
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
		base: pullrequest.NewService(method),

		Attachment: newPullRequestAttachmentService(method),
		Comment:    newPullRequestCommentService(method, option),
		Star:       newPullRequestStarService(method, option),

		Option: newPullRequestOptionService(option),
	}
}

func newPullRequestAttachmentService(method *client.Method) *PullRequestAttachmentService {
	return &PullRequestAttachmentService{
		base: pullrequest.NewAttachmentService(method),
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

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

func pullRequestFromModel(m *model.PullRequest) *PullRequest {
	if m == nil {
		return nil
	}
	attachments := make([]*Attachment, len(m.Attachments))
	for i, v := range m.Attachments {
		attachments[i] = attachmentFromModel(v)
	}
	stars := make([]*Star, len(m.Stars))
	for i, v := range m.Stars {
		stars[i] = starFromModel(v)
	}
	return &PullRequest{
		ID:           m.ID,
		ProjectID:    m.ProjectID,
		RepositoryID: m.RepositoryID,
		Number:       m.Number,
		Summary:      m.Summary,
		Description:  m.Description,
		Base:         m.Base,
		Branch:       m.Branch,
		Status:       pullRequestStatusFromModel(m.Status),
		Assignee:     userFromModel(m.Assignee),
		Issue:        issueFromModel(m.Issue),
		BaseCommit:   m.BaseCommit,
		BranchCommit: m.BranchCommit,
		MergeCommit:  m.MergeCommit,
		CloseAt:      Timestamp{m.CloseAt},
		MergeAt:      Timestamp{m.MergeAt},
		CreatedUser:  userFromModel(m.CreatedUser),
		Created:      Timestamp{m.Created},
		UpdatedUser:  userFromModel(m.UpdatedUser),
		Updated:      Timestamp{m.Updated},
		Attachments:  attachmentsFromModel(m.Attachments),
		Stars:        starsFromModel(m.Stars),
	}
}

func pullRequestsFromModel(ms []*model.PullRequest) []*PullRequest {
	if ms == nil {
		return nil
	}
	result := make([]*PullRequest, len(ms))
	for i, v := range ms {
		result[i] = pullRequestFromModel(v)
	}
	return result
}

func pullRequestStatusFromModel(m *model.Status) *PullRequestStatus {
	if m == nil {
		return nil
	}
	return &PullRequestStatus{
		ID:   m.ID,
		Name: m.Name,
	}
}
