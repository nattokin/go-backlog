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
//  Issue models
// ──────────────────────────────────────────────────────────────

// Issue represents an issue in Backlog.
//
// StartDate and DueDate hold midnight of the date in the space's time zone, expressed in UTC
// (e.g. 2024-01-14T15:00:00Z is 2024-01-15 in Asia/Tokyo).
// Use t.In(loc).Format(time.DateOnly) to get the date, where loc is the space's time zone.
//
// Fields the issue has no value for hold their zero value: StartDate and DueDate
// are the zero [Timestamp], and ParentIssueID is 0 for an issue without a parent.
// EstimatedHours and ActualHours are 0 both when they are not set and when they
// are set to 0, so the two cases cannot be told apart.
type Issue struct {
	ID             int
	ProjectID      int
	IssueKey       string
	KeyID          int
	IssueType      *IssueType
	Summary        string
	Description    string
	Resolution     *Resolution
	Priority       *Priority
	Status         *Status
	Assignee       *User
	Category       []*Category
	Versions       []*Version
	Milestone      []*Version
	StartDate      Timestamp
	DueDate        Timestamp
	EstimatedHours float64
	ActualHours    float64
	ParentIssueID  int
	CreatedUser    *User
	Created        Timestamp
	UpdatedUser    *User
	Updated        Timestamp
	CustomFields   []*CustomField
	Attachments    []*Attachment
	SharedFiles    []*SharedFile
	Stars          []*Star

	// ChildIssueSummary is set only when the issue or issue list is requested
	// with [IssueOptionService.WithExpand] and [IssueExpandChildIssueSummary].
	// It is nil otherwise.
	ChildIssueSummary *ChildIssueSummary
}

// ChildIssueSummary counts the direct child issues of an issue.
type ChildIssueSummary struct {
	// Total is the number of direct child issues.
	Total int
	// Closed is the number of direct child issues that are closed.
	Closed int
}

// IssueType represents an issue type defined in a project.
type IssueType struct {
	ID           int
	ProjectID    int
	Name         string
	Color        string
	DisplayOrder int

	TemplateSummary     string
	TemplateDescription string
}

// Priority represents a priority.
type Priority struct {
	ID   int
	Name string
}

// Resolution represents a resolution.
type Resolution struct {
	ID   int
	Name string
}

// ──────────────────────────────────────────────────────────────
//  IssueService
// ──────────────────────────────────────────────────────────────

var issueCountValidTypes = []option.APIParamOptionType{
	option.ParamProjectIDs,
	option.ParamIssueTypeIDs,
	option.ParamCategoryIDs,
	option.ParamVersionIDs,
	option.ParamMilestoneIDs,
	option.ParamStatusIDs,
	option.ParamPriorityIDs,
	option.ParamAssigneeIDs,
	option.ParamCreatedUserIDs,
	option.ParamResolutionIDs,
	option.ParamParentChild,
	option.ParamAttachment,
	option.ParamSharedFile,
	option.ParamCreatedSince,
	option.ParamCreatedUntil,
	option.ParamUpdatedSince,
	option.ParamUpdatedUntil,
	option.ParamStartDateSince,
	option.ParamStartDateUntil,
	option.ParamDueDateSince,
	option.ParamDueDateUntil,
	option.ParamHasDueDate,
	option.ParamIDs,
	option.ParamParentIssueIDs,
	option.ParamKeyword,
}

var issueFilterValidTypes = slices.Concat(issueCountValidTypes,
	[]option.APIParamOptionType{
		option.ParamSort,
		option.ParamOrder,
		option.ParamExpand,
	})

var issueListValidTypes = slices.Concat(issueFilterValidTypes,
	[]option.APIParamOptionType{
		option.ParamOffset,
		option.ParamCount,
	})

var issueOneValidTypes = []option.APIParamOptionType{
	option.ParamExpand,
}

var issueCreateValidTypes = []option.APIParamOptionType{
	option.ParamSummary,
	option.ParamIssueTypeID,
	option.ParamPriorityID,
	option.ParamDescription,
	option.ParamStartDate,
	option.ParamDueDate,
	option.ParamEstimatedHours,
	option.ParamActualHours,
	option.ParamCategoryIDs,
	option.ParamVersionIDs,
	option.ParamMilestoneIDs,
	option.ParamAssigneeID,
	option.ParamParentIssueID,
	option.ParamNotifiedUserIDs,
	option.ParamAttachmentIDs,
	option.ParamCustomField,
}

var issueUpdateValidTypes = slices.Concat(issueCreateValidTypes,
	[]option.APIParamOptionType{
		option.ParamStatusID,
		option.ParamResolutionID,
		option.ParamComment,
	})

// IssueService handles communication with the issue-related methods of the Backlog API.
type IssueService struct {
	method *client.Method

	// Attachment provides access to issue attachment-related API endpoints.
	Attachment *IssueAttachmentService
	// Comment provides access to issue comment-related API endpoints.
	Comment *IssueCommentService
	// SharedFile provides access to issue shared file-related API endpoints.
	SharedFile *IssueSharedFileService
	// Star provides access to issue star-related API endpoints.
	Star *IssueStarService

	// Option provides the options accepted by [IssueService] methods.
	Option *IssueOptionService
}

// List returns a list of issues.
//
// This method supports options returned by methods in [IssueOptionService],
// such as:
//   - [IssueOptionService.WithProjectIDs]
//   - [IssueOptionService.WithIssueTypeIDs]
//   - [IssueOptionService.WithCategoryIDs]
//   - [IssueOptionService.WithVersionIDs]
//   - [IssueOptionService.WithMilestoneIDs]
//   - [IssueOptionService.WithStatusIDs]
//   - [IssueOptionService.WithPriorityIDs]
//   - [IssueOptionService.WithAssigneeIDs]
//   - [IssueOptionService.WithCreatedUserIDs]
//   - [IssueOptionService.WithResolutionIDs]
//   - [IssueOptionService.WithParentChild]
//   - [IssueOptionService.WithAttachment]
//   - [IssueOptionService.WithSharedFile]
//   - [IssueOptionService.WithExpand]
//   - [IssueOptionService.WithSort]
//   - [IssueOptionService.WithOrder]
//   - [IssueOptionService.WithOffset]
//   - [IssueOptionService.WithCount]
//   - [IssueOptionService.WithCreatedSince]
//   - [IssueOptionService.WithCreatedUntil]
//   - [IssueOptionService.WithUpdatedSince]
//   - [IssueOptionService.WithUpdatedUntil]
//   - [IssueOptionService.WithStartDateSince]
//   - [IssueOptionService.WithStartDateUntil]
//   - [IssueOptionService.WithDueDateSince]
//   - [IssueOptionService.WithDueDateUntil]
//   - [IssueOptionService.WithHasDueDate]
//   - [IssueOptionService.WithIDs]
//   - [IssueOptionService.WithParentIssueIDs]
//   - [IssueOptionService.WithKeyword]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-list
func (s *IssueService) List(ctx context.Context, opts ...RequestOption) ([]*Issue, error) {
	query := url.Values{}
	if err := option.ApplyOptions(query, issueListValidTypes, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}
	return s.list(ctx, query)
}

// All returns an iterator that lazily fetches all issues with automatic
// pagination, along with any validation error encountered at call time.
//
// perPage controls how many issues are fetched per API call (1-100).
// Iteration stops automatically when all issues have been returned.
// The caller must not pass WithCount or WithOffset in opts; those are managed
// internally. If they are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the issues. If issues are created, deleted or updated while
// iterating, later pages shift, and an issue can be skipped or returned more
// than once; an updated issue can also move to a page that has already been
// fetched. When consistency matters, sort by a field that does not change,
// such as [IssueSortCreated] with [IssueOptionService.WithSort], and
// de-duplicate the results by their ID field.
//
// This method supports filter options returned by methods in [IssueOptionService],
// such as:
//   - [IssueOptionService.WithProjectIDs]
//   - [IssueOptionService.WithIssueTypeIDs]
//   - [IssueOptionService.WithCategoryIDs]
//   - [IssueOptionService.WithVersionIDs]
//   - [IssueOptionService.WithMilestoneIDs]
//   - [IssueOptionService.WithStatusIDs]
//   - [IssueOptionService.WithPriorityIDs]
//   - [IssueOptionService.WithAssigneeIDs]
//   - [IssueOptionService.WithCreatedUserIDs]
//   - [IssueOptionService.WithResolutionIDs]
//   - [IssueOptionService.WithParentChild]
//   - [IssueOptionService.WithAttachment]
//   - [IssueOptionService.WithSharedFile]
//   - [IssueOptionService.WithExpand]
//   - [IssueOptionService.WithSort]
//   - [IssueOptionService.WithOrder]
//   - [IssueOptionService.WithCreatedSince]
//   - [IssueOptionService.WithCreatedUntil]
//   - [IssueOptionService.WithUpdatedSince]
//   - [IssueOptionService.WithUpdatedUntil]
//   - [IssueOptionService.WithStartDateSince]
//   - [IssueOptionService.WithStartDateUntil]
//   - [IssueOptionService.WithDueDateSince]
//   - [IssueOptionService.WithDueDateUntil]
//   - [IssueOptionService.WithHasDueDate]
//   - [IssueOptionService.WithIDs]
//   - [IssueOptionService.WithParentIssueIDs]
//   - [IssueOptionService.WithKeyword]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-list
func (s *IssueService) All(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*Issue, error], error) {
	optSvc := &option.OptionService{}

	var ves validation.Errors
	countOpt := optSvc.WithCount(perPage)
	if ve := countOpt.Check(); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	countOpt.Set(baseQuery)
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(baseQuery, issueFilterValidTypes, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*Issue, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.list(ctx, q)
	}), nil
}

// Count returns the total count of issues matching the given filters.
//
// This method supports the same filter options as [IssueService.All], except
// [IssueOptionService.WithSort], [IssueOptionService.WithOrder] and
// [IssueOptionService.WithExpand].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-issue
func (s *IssueService) Count(ctx context.Context, opts ...RequestOption) (int, error) {
	query := url.Values{}
	if err := option.ApplyOptions(query, issueCountValidTypes, toInnerOptions(opts)...); err != nil {
		return 0, convertError(err)
	}

	resp, err := s.method.Get(ctx, "issues/count", query)
	if err != nil {
		return 0, convertError(err)
	}

	v := map[string]int{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return 0, convertError(err)
	}

	return v["count"], nil
}

// One returns a single issue by its ID or key.
//
// This method supports options returned by methods in [IssueOptionService],
// such as:
//   - [IssueOptionService.WithExpand]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue
func (s *IssueService) One(ctx context.Context, issueIDOrKey string, opts ...RequestOption) (*Issue, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, issueOneValidTypes, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey)
	resp, err := s.method.Get(ctx, spath, query)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Issue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueFromModel(&v), nil
}

// Create creates a new issue.
//
// This method supports options returned by methods in [IssueOptionService],
// such as:
//   - [IssueOptionService.WithDescription]
//   - [IssueOptionService.WithStartDate]
//   - [IssueOptionService.WithDueDate]
//   - [IssueOptionService.WithEstimatedHours]
//   - [IssueOptionService.WithActualHours]
//   - [IssueOptionService.WithCategoryIDs]
//   - [IssueOptionService.WithVersionIDs]
//   - [IssueOptionService.WithMilestoneIDs]
//   - [IssueOptionService.WithAssigneeID]
//   - [IssueOptionService.WithParentIssueID]
//   - [IssueOptionService.WithNotifiedUserIDs]
//   - [IssueOptionService.WithAttachmentIDs]
//   - [IssueOptionService.WithCustomFieldNum]
//   - [IssueOptionService.WithCustomFieldString]
//   - [IssueOptionService.WithCustomFieldDate]
//   - [IssueOptionService.WithCustomFieldItems]
//   - [IssueOptionService.WithCustomFieldOther]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-issue
func (s *IssueService) Create(ctx context.Context, projectID int, summary string, issueTypeID int, priorityID int, opts ...RequestOption) (*Issue, error) {
	optSvc := &option.OptionService{}
	form := url.Values{}
	options := append(
		[]*option.APIParamOption{
			optSvc.WithSummary(summary),
			optSvc.WithIssueTypeID(issueTypeID),
			optSvc.WithPriorityID(priorityID),
		},
		toInnerOptions(opts)...,
	)

	var ves validation.Errors
	if ve := validate.ValidateProjectID(projectID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, issueCreateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("projectId", strconv.Itoa(projectID))

	resp, err := s.method.Post(ctx, "issues", form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Issue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueFromModel(&v), nil
}

// Update updates an existing issue.
//
// At least one option is required. This method supports options returned by
// methods in [IssueOptionService], such as:
//   - [IssueOptionService.WithSummary]
//   - [IssueOptionService.WithDescription]
//   - [IssueOptionService.WithIssueTypeID]
//   - [IssueOptionService.WithCategoryIDs]
//   - [IssueOptionService.WithVersionIDs]
//   - [IssueOptionService.WithMilestoneIDs]
//   - [IssueOptionService.WithStartDate]
//   - [IssueOptionService.WithDueDate]
//   - [IssueOptionService.WithEstimatedHours]
//   - [IssueOptionService.WithActualHours]
//   - [IssueOptionService.WithAssigneeID]
//   - [IssueOptionService.WithParentIssueID]
//   - [IssueOptionService.WithPriorityID]
//   - [IssueOptionService.WithStatusID]
//   - [IssueOptionService.WithResolutionID]
//   - [IssueOptionService.WithNotifiedUserIDs]
//   - [IssueOptionService.WithAttachmentIDs]
//   - [IssueOptionService.WithComment]
//   - [IssueOptionService.WithCustomFieldNum]
//   - [IssueOptionService.WithCustomFieldString]
//   - [IssueOptionService.WithCustomFieldDate]
//   - [IssueOptionService.WithCustomFieldItems]
//   - [IssueOptionService.WithCustomFieldOther]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-issue
func (s *IssueService) Update(ctx context.Context, issueIDOrKey string, opt RequestOption, opts ...RequestOption) (*Issue, error) {
	form := url.Values{}
	options := append([]*option.APIParamOption{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, issueUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey)
	resp, err := s.method.Patch(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Issue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueFromModel(&v), nil
}

// Delete deletes an issue by its ID or key.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-issue
func (s *IssueService) Delete(ctx context.Context, issueIDOrKey string) (*Issue, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey)
	resp, err := s.method.Delete(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Issue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueFromModel(&v), nil
}

// Participants returns a list of participants on an issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-participant-list
func (s *IssueService) Participants(ctx context.Context, issueIDOrKey string) ([]*User, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		// usersFromModel returns an empty slice for nil (#755).
		return usersFromModel(nil), convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "participants")
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return usersFromModel(nil), convertError(err)
	}

	v := []*model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return usersFromModel(nil), convertError(err)
	}

	return usersFromModel(v), nil
}

func (s *IssueService) list(ctx context.Context, query url.Values) ([]*Issue, error) {
	resp, err := s.method.Get(ctx, "issues", query)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Issue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issuesFromModel(v), nil
}

// ──────────────────────────────────────────────────────────────
//  IssueStarService
// ──────────────────────────────────────────────────────────────

// IssueStarService handles communication with the issue star-related methods of the Backlog API.
type IssueStarService struct {
	star *StarService
}

// Add adds a star to the issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star
func (s *IssueStarService) Add(ctx context.Context, issueID int) error {
	return s.star.Add(ctx, s.star.Option.WithIssueID(issueID))
}

// Remove removes a star by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star
func (s *IssueStarService) Remove(ctx context.Context, starID int) error {
	return s.star.Remove(ctx, starID)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newIssueService(method *client.Method, option *option.OptionService) *IssueService {
	return &IssueService{
		method: method,

		Attachment: newIssueAttachmentService(method),
		Comment:    newIssueCommentService(method, option),
		SharedFile: newIssueSharedFileService(method),
		Star:       newIssueStarService(method, option),

		Option: newIssueOptionService(option),
	}
}

func newIssueStarService(method *client.Method, option *option.OptionService) *IssueStarService {
	return &IssueStarService{star: newStarService(method, option)}
}
