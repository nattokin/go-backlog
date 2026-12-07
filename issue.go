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

var issueCountValidTypes = []option.ParamType{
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
	[]option.ParamType{
		option.ParamSort,
		option.ParamOrder,
		option.ParamExpand,
	})

var issueListValidTypes = slices.Concat(issueFilterValidTypes,
	[]option.ParamType{
		option.ParamOffset,
		option.ParamCount,
	})

var issueOneValidTypes = []option.ParamType{
	option.ParamExpand,
}

var issueCreateValidTypes = []option.ParamType{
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

var issueUpdateValidTypes = slices.Concat(
	[]option.ParamType{
		option.ParamSummary,
		option.ParamIssueTypeID,
		option.ParamPriorityID,
	},
	issueCreateValidTypes,
	[]option.ParamType{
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
//   - [IssueOptionService.WithNoDueDate]
//   - [IssueOptionService.WithIDs]
//   - [IssueOptionService.WithParentIssueIDs]
//   - [IssueOptionService.WithKeyword]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-list/
func (s *IssueService) List(ctx context.Context, opts ...RequestOption) ([]*Issue, error) {
	query := url.Values{}
	if err := option.Apply(query, issueListValidTypes, nil, toInnerOptions(opts)...); err != nil {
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
//   - [IssueOptionService.WithNoDueDate]
//   - [IssueOptionService.WithIDs]
//   - [IssueOptionService.WithParentIssueIDs]
//   - [IssueOptionService.WithKeyword]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-list/
func (s *IssueService) All(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*Issue, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{argOption("perPage", option.WithCount(perPage))}
	if err := option.Apply(baseQuery, issueFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-issue/
func (s *IssueService) Count(ctx context.Context, opts ...RequestOption) (int, error) {
	query := url.Values{}
	if err := option.Apply(query, issueCountValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return 0, convertError(err)
	}

	resp, err := s.method.Get(ctx, "issues/count", query)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// One returns a single issue by its ID or key.
//
// This method supports options returned by methods in [IssueOptionService],
// such as:
//   - [IssueOptionService.WithExpand]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue/
func (s *IssueService) One(ctx context.Context, issueIDOrKey string, opts ...RequestOption) (*Issue, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.Apply(query, issueOneValidTypes, nil, toInnerOptions(opts)...)); err != nil {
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-issue/
func (s *IssueService) Create(ctx context.Context, projectID int, summary string, issueTypeID int, priorityID int, opts ...RequestOption) (*Issue, error) {
	form := url.Values{}
	fixed := []*option.Option{
		argOption("summary", option.WithSummary(summary)),
		argOption("issueTypeID", option.WithIssueTypeID(issueTypeID)),
		argOption("priorityID", option.WithPriorityID(priorityID)),
	}

	var ves validation.Errors
	if ve := validation.ProjectID(projectID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.Apply(form, issueCreateValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-issue/
func (s *IssueService) Update(ctx context.Context, issueIDOrKey string, opt RequestOption, opts ...RequestOption) (*Issue, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.Apply(form, issueUpdateValidTypes, nil, options...)); err != nil {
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-issue/
func (s *IssueService) Delete(ctx context.Context, issueIDOrKey string) (*Issue, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-participant-list/
func (s *IssueService) Participants(ctx context.Context, issueIDOrKey string) ([]*User, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "participants")
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star/
func (s *IssueStarService) Add(ctx context.Context, issueID int) error {
	return s.star.Add(ctx, s.star.Option.WithIssueID(issueID))
}

// Remove removes a star by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star/
func (s *IssueStarService) Remove(ctx context.Context, starID int) error {
	return s.star.Remove(ctx, starID)
}

// ──────────────────────────────────────────────────────────────
//  IssueOptionService
// ──────────────────────────────────────────────────────────────

// IssueOptionService provides the option builders for the methods of
// IssueService.
type IssueOptionService struct{}

// WithActualHours sets the actual hours of the issue.
func (s *IssueOptionService) WithActualHours(hours float64) RequestOption {
	return newOption("WithActualHours", "hours", option.WithActualHours(hours))
}

// WithAssigneeID sets the ID of the user assigned to the issue.
func (s *IssueOptionService) WithAssigneeID(id int) RequestOption {
	return newOption("WithAssigneeID", "id", option.WithAssigneeID(id))
}

// WithAssigneeIDs filters issues by assignee user IDs.
func (s *IssueOptionService) WithAssigneeIDs(ids []int) RequestOption {
	return newOption("WithAssigneeIDs", "ids", option.WithAssigneeIDs(ids))
}

// WithAttachment filters to include only issues with attachments.
func (s *IssueOptionService) WithAttachment(enabled bool) RequestOption {
	return newOption("WithAttachment", "enabled", option.WithAttachment(enabled))
}

// WithAttachmentIDs sets the IDs of the attachments to attach to the issue.
func (s *IssueOptionService) WithAttachmentIDs(ids []int) RequestOption {
	return newOption("WithAttachmentIDs", "ids", option.WithAttachmentIDs(ids))
}

// WithCategoryIDs filters issues by category IDs.
func (s *IssueOptionService) WithCategoryIDs(ids []int) RequestOption {
	return newOption("WithCategoryIDs", "ids", option.WithCategoryIDs(ids))
}

// WithComment sets the comment added along with the issue update.
func (s *IssueOptionService) WithComment(comment string) RequestOption {
	return newOption("WithComment", "comment", option.WithComment(comment))
}

// WithCount sets the number of issues to retrieve (1-100).
func (s *IssueOptionService) WithCount(count int) RequestOption {
	return newOption("WithCount", "count", option.WithCount(count))
}

// WithCreatedSince filters issues created on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithCreatedSince(date string) RequestOption {
	return newOption("WithCreatedSince", "date", option.WithCreatedSince(date))
}

// WithCreatedUntil filters issues created on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithCreatedUntil(date string) RequestOption {
	return newOption("WithCreatedUntil", "date", option.WithCreatedUntil(date))
}

// WithCreatedUserIDs filters issues by created user IDs.
func (s *IssueOptionService) WithCreatedUserIDs(ids []int) RequestOption {
	return newOption("WithCreatedUserIDs", "ids", option.WithCreatedUserIDs(ids))
}

// WithCustomFieldDate sets the value of a Date type custom field.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// The parameter name is dynamically generated as "customField_{id}".
//
// Returns an error if id is less than 1 or date is not formatted as "yyyy-MM-dd".
func (s *IssueOptionService) WithCustomFieldDate(id int, date string) RequestOption {
	return newOption("WithCustomFieldDate", "", option.WithCustomFieldDate(id, date))
}

// WithCustomFieldItems sets the selected items of a list-type custom field
// (Single list, Multiple list, Checkbox, Radio).
//
// The parameter name is dynamically generated as "customField_{id}". Multiple
// item IDs are sent as repeated values under the same key, which the Backlog API
// interprets as a list.
//
// Returns an error if id or any of itemIDs is less than 1.
func (s *IssueOptionService) WithCustomFieldItems(id int, itemIDs []int) RequestOption {
	return newOption("WithCustomFieldItems", "", option.WithCustomFieldItems(id, itemIDs))
}

// WithCustomFieldNum sets the value of a Number type custom field.
//
// The parameter name is dynamically generated as "customField_{id}".
// Both integer and fractional values are supported (e.g. 1.0, -3.5).
//
// Returns an error if id is less than 1.
func (s *IssueOptionService) WithCustomFieldNum(id int, value float64) RequestOption {
	return newOption("WithCustomFieldNum", "", option.WithCustomFieldNum(id, value))
}

// WithCustomFieldOther sets the free-text "Other" value of a list-type custom
// field where allowInput is enabled.
//
// The parameter name is dynamically generated as "customField_{id}_otherValue".
//
// Returns an error if id is less than 1.
func (s *IssueOptionService) WithCustomFieldOther(id int, value string) RequestOption {
	return newOption("WithCustomFieldOther", "", option.WithCustomFieldOther(id, value))
}

// WithCustomFieldString sets the value of a Text or Sentence type custom field.
//
// The parameter name is dynamically generated as "customField_{id}".
//
// Returns an error if id is less than 1 or value is empty or whitespace-only.
func (s *IssueOptionService) WithCustomFieldString(id int, value string) RequestOption {
	return newOption("WithCustomFieldString", "", option.WithCustomFieldString(id, value))
}

// WithDescription sets the description of the issue.
func (s *IssueOptionService) WithDescription(description string) RequestOption {
	return newOption("WithDescription", "description", option.WithDescription(description))
}

// WithDueDate sets the due date of the issue.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// On update, passing an empty string clears the due date. On create, an empty
// string is equivalent to leaving the due date unset.
func (s *IssueOptionService) WithDueDate(date string) RequestOption {
	return newOption("WithDueDate", "date", option.WithDueDate(date))
}

// WithDueDateSince filters issues with a due date on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithDueDateSince(date string) RequestOption {
	return newOption("WithDueDateSince", "date", option.WithDueDateSince(date))
}

// WithDueDateUntil filters issues with a due date on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithDueDateUntil(date string) RequestOption {
	return newOption("WithDueDateUntil", "date", option.WithDueDateUntil(date))
}

// WithEstimatedHours sets the estimated hours of the issue.
func (s *IssueOptionService) WithEstimatedHours(hours float64) RequestOption {
	return newOption("WithEstimatedHours", "hours", option.WithEstimatedHours(hours))
}

// WithExpand adds extra fields to the returned issues,
// such as [IssueExpandChildIssueSummary].
// Use the [IssueExpand] constants; other non-empty values are sent to the API as is.
func (s *IssueOptionService) WithExpand(expands []IssueExpand) RequestOption {
	values := make([]string, len(expands))
	for i, v := range expands {
		values[i] = string(v)
	}
	return newOption("WithExpand", "expands", option.WithIssueExpand(values))
}

// WithIDs filters issues by issue IDs.
func (s *IssueOptionService) WithIDs(ids []int) RequestOption {
	return newOption("WithIDs", "ids", option.WithIDs(ids))
}

// WithIssueTypeID sets the issue type ID of the issue.
func (s *IssueOptionService) WithIssueTypeID(id int) RequestOption {
	return newOption("WithIssueTypeID", "id", option.WithIssueTypeID(id))
}

// WithIssueTypeIDs filters issues by issue type IDs.
func (s *IssueOptionService) WithIssueTypeIDs(ids []int) RequestOption {
	return newOption("WithIssueTypeIDs", "ids", option.WithIssueTypeIDs(ids))
}

// WithKeyword filters issues by keyword.
func (s *IssueOptionService) WithKeyword(keyword string) RequestOption {
	return newOption("WithKeyword", "keyword", option.WithKeyword(keyword))
}

// WithMilestoneIDs filters issues by milestone IDs.
func (s *IssueOptionService) WithMilestoneIDs(ids []int) RequestOption {
	return newOption("WithMilestoneIDs", "ids", option.WithMilestoneIDs(ids))
}

// WithNoDueDate filters to the issues that have no due date.
//
// To get only the issues that have a due date, use
// [IssueOptionService.WithDueDateSince] with a date earlier than any due date
// instead.
func (s *IssueOptionService) WithNoDueDate() RequestOption {
	return newOption("WithNoDueDate", "", option.WithHasDueDate(false))
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the issue.
func (s *IssueOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return newOption("WithNotifiedUserIDs", "ids", option.WithNotifiedUserIDs(ids))
}

// WithOffset sets the number of issues to skip.
func (s *IssueOptionService) WithOffset(offset int) RequestOption {
	return newOption("WithOffset", "offset", option.WithOffset(offset))
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *IssueOptionService) WithOrder(order Order) RequestOption {
	return newOption("WithOrder", "order", option.WithOrder(string(order)))
}

// WithParentChild filters issues by parent/child (subtask) relationship.
// Use the [IssueParentChild] constants; other non-negative values are sent to the API as is.
func (s *IssueOptionService) WithParentChild(parentChild IssueParentChild) RequestOption {
	return newOption("WithParentChild", "parentChild", option.WithParentChild(int(parentChild)))
}

// WithParentIssueID sets the ID of the parent issue.
func (s *IssueOptionService) WithParentIssueID(id int) RequestOption {
	return newOption("WithParentIssueID", "id", option.WithParentIssueID(id))
}

// WithParentIssueIDs filters issues by parent issue IDs.
func (s *IssueOptionService) WithParentIssueIDs(ids []int) RequestOption {
	return newOption("WithParentIssueIDs", "ids", option.WithParentIssueIDs(ids))
}

// WithPriorityID sets the priority ID of the issue.
func (s *IssueOptionService) WithPriorityID(id int) RequestOption {
	return newOption("WithPriorityID", "id", option.WithPriorityID(id))
}

// WithPriorityIDs filters issues by priority IDs.
func (s *IssueOptionService) WithPriorityIDs(ids []int) RequestOption {
	return newOption("WithPriorityIDs", "ids", option.WithPriorityIDs(ids))
}

// WithProjectIDs filters issues by project IDs.
func (s *IssueOptionService) WithProjectIDs(ids []int) RequestOption {
	return newOption("WithProjectIDs", "ids", option.WithProjectIDs(ids))
}

// WithResolutionID sets the resolution ID of the issue.
func (s *IssueOptionService) WithResolutionID(id int) RequestOption {
	return newOption("WithResolutionID", "id", option.WithResolutionID(id))
}

// WithResolutionIDs filters issues by resolution IDs.
func (s *IssueOptionService) WithResolutionIDs(ids []int) RequestOption {
	return newOption("WithResolutionIDs", "ids", option.WithResolutionIDs(ids))
}

// WithSharedFile filters to include only issues with shared files.
func (s *IssueOptionService) WithSharedFile(enabled bool) RequestOption {
	return newOption("WithSharedFile", "enabled", option.WithSharedFile(enabled))
}

// WithSort sets the field to sort issue list results by.
// Use the [IssueSort] constants; other non-empty values are sent to the API as is.
func (s *IssueOptionService) WithSort(sort IssueSort) RequestOption {
	return newOption("WithSort", "sort", option.WithIssueSort(string(sort)))
}

// WithStartDate sets the start date of the issue.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// On update, passing an empty string clears the start date. On create, an empty
// string is equivalent to leaving the start date unset.
func (s *IssueOptionService) WithStartDate(date string) RequestOption {
	return newOption("WithStartDate", "date", option.WithStartDate(date))
}

// WithStartDateSince filters issues with a start date on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithStartDateSince(date string) RequestOption {
	return newOption("WithStartDateSince", "date", option.WithStartDateSince(date))
}

// WithStartDateUntil filters issues with a start date on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithStartDateUntil(date string) RequestOption {
	return newOption("WithStartDateUntil", "date", option.WithStartDateUntil(date))
}

// WithStatusID sets the status ID of the issue.
func (s *IssueOptionService) WithStatusID(id int) RequestOption {
	return newOption("WithStatusID", "id", option.WithStatusID(id))
}

// WithStatusIDs filters issues by status IDs.
func (s *IssueOptionService) WithStatusIDs(ids []int) RequestOption {
	return newOption("WithStatusIDs", "ids", option.WithStatusIDs(ids))
}

// WithSummary sets the summary of the issue.
func (s *IssueOptionService) WithSummary(summary string) RequestOption {
	return newOption("WithSummary", "summary", option.WithSummary(summary))
}

// WithUpdatedSince filters issues updated on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithUpdatedSince(date string) RequestOption {
	return newOption("WithUpdatedSince", "date", option.WithUpdatedSince(date))
}

// WithUpdatedUntil filters issues updated on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithUpdatedUntil(date string) RequestOption {
	return newOption("WithUpdatedUntil", "date", option.WithUpdatedUntil(date))
}

// WithVersionIDs filters issues by version IDs.
func (s *IssueOptionService) WithVersionIDs(ids []int) RequestOption {
	return newOption("WithVersionIDs", "ids", option.WithVersionIDs(ids))
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newIssueService(method *client.Method) *IssueService {
	return &IssueService{
		method: method,

		Attachment: newIssueAttachmentService(method),
		Comment:    newIssueCommentService(method),
		SharedFile: newIssueSharedFileService(method),
		Star:       newIssueStarService(method),

		Option: newIssueOptionService(),
	}
}

func newIssueStarService(method *client.Method) *IssueStarService {
	return &IssueStarService{star: newStarService(method)}
}

func newIssueOptionService() *IssueOptionService {
	return &IssueOptionService{}
}
