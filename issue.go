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
//  Issue models
// ──────────────────────────────────────────────────────────────

// Issue represents an issue in Backlog.
//
// StartDate and DueDate hold midnight UTC of the date
// (e.g. 2024-01-15T00:00:00Z is 2024-01-15).
// Use t.Format(time.DateOnly) to get the date.
//
// Fields the issue has no value for hold their zero value: StartDate and DueDate
// are the zero [time.Time], and ParentIssueID is 0 for an issue without a parent.
// EstimatedHours and ActualHours are nil when they are not set, since 0 is a
// valid value.
type Issue struct {
	ID             int                 `json:"id"`
	ProjectID      int                 `json:"projectId"`
	IssueKey       string              `json:"issueKey"`
	KeyID          int                 `json:"keyId"`
	IssueType      *IssueType          `json:"issueType"`
	Summary        string              `json:"summary"`
	Description    string              `json:"description"`
	Resolution     *Resolution         `json:"resolution"`
	Priority       *Priority           `json:"priority"`
	Status         *Status             `json:"status"`
	Assignee       *User               `json:"assignee"`
	Categories     []*Category         `json:"category"`
	Versions       []*Version          `json:"versions"`
	Milestones     []*Version          `json:"milestone"`
	StartDate      time.Time           `json:"startDate"`
	DueDate        time.Time           `json:"dueDate"`
	EstimatedHours *float64            `json:"estimatedHours"`
	ActualHours    *float64            `json:"actualHours"`
	ParentIssueID  int                 `json:"parentIssueId"`
	CreatedUser    *User               `json:"createdUser"`
	Created        time.Time           `json:"created"`
	UpdatedUser    *User               `json:"updatedUser"`
	Updated        time.Time           `json:"updated"`
	CustomFields   []*IssueCustomField `json:"customFields"`
	Attachments    []*Attachment       `json:"attachments"`
	SharedFiles    []*SharedFile       `json:"sharedFiles"`
	// ExternalFileLinks is the links to external files, such as files on Google
	// Drive, added from the web UI.
	ExternalFileLinks []*ExternalFileLink `json:"externalFileLinks"`
	Stars             []*Star             `json:"stars"`

	// ChildIssueSummary is set only when the issue or issue list is requested
	// with [IssueOptionService.WithExpand] and [IssueExpandChildIssueSummary].
	// It is nil otherwise.
	ChildIssueSummary *ChildIssueSummary `json:"childIssueSummary"`
}

// MarshalJSON encodes the issue in the format of the Backlog API. A time
// without a value, and ParentIssueID when it is 0, are null.
func (i Issue) MarshalJSON() ([]byte, error) {
	return marshalModel(i, "parentIssueId")
}

// IssueCustomField represents the value that an issue has for a custom field.
// The custom field itself is defined in the project as a [CustomField].
//
// The value is set in the field that matches Type, and the other fields hold
// their zero value:
//   - Text: [CustomFieldTypeText] and [CustomFieldTypeSentence]
//   - Number: [CustomFieldTypeNumber]. It is a pointer because 0 is a valid value
//   - Date: [CustomFieldTypeDate]. It holds midnight UTC of the date, in the same way as
//     the StartDate field of [Issue]
//   - Items: the list types. It has at most one item for [CustomFieldTypeSingleList]
//     and [CustomFieldTypeRadio]
//   - OtherValue: [CustomFieldTypeCheckbox] and [CustomFieldTypeRadio], the text entered
//     for the "other" choice
//
// A value that is not set, or that does not have the expected shape, is left empty
// instead of making the call fail. The raw JSON can be read with [OptionService.CaptureRawJSON].
type IssueCustomField struct {
	ID   int             `json:"id"`
	Type CustomFieldType `json:"fieldTypeId"`
	Name string          `json:"name"`

	// Text, Number, Date and Items have no tag, since MarshalJSON writes the one
	// that matches Type as value.

	Text       string
	Number     *float64
	Date       time.Time
	Items      []*CustomFieldItem
	OtherValue string `json:"otherValue"`
}

// MarshalJSON encodes the custom field in the format of the Backlog API: the
// field that matches Type is written as value. A value that is not set is null,
// except that it is an empty string for the text types, and an empty array for
// [CustomFieldTypeMultipleList] and [CustomFieldTypeCheckbox].
func (f IssueCustomField) MarshalJSON() ([]byte, error) {
	return marshalModel(struct {
		ID         int             `json:"id"`
		Type       CustomFieldType `json:"fieldTypeId"`
		Name       string          `json:"name"`
		Value      any             `json:"value"`
		OtherValue string          `json:"otherValue"`
	}{f.ID, f.Type, f.Name, f.jsonValue(), f.OtherValue}, "otherValue")
}

// jsonValue returns the value of the custom field in the shape that the API
// uses for its type, or nil if it has none.
func (f IssueCustomField) jsonValue() any {
	switch f.Type {
	case CustomFieldTypeText, CustomFieldTypeSentence:
		return f.Text
	case CustomFieldTypeNumber:
		return f.Number
	case CustomFieldTypeDate:
		if !f.Date.IsZero() {
			return f.Date
		}
	case CustomFieldTypeSingleList, CustomFieldTypeRadio:
		if len(f.Items) > 0 {
			return f.Items[0]
		}
	case CustomFieldTypeMultipleList, CustomFieldTypeCheckbox:
		if f.Items == nil {
			return []*CustomFieldItem{}
		}
		return f.Items
	}
	return nil
}

// ExternalFileLink represents a link from an issue to an external file.
type ExternalFileLink struct {
	ID int `json:"id"`
	// ServiceType is the service that has the file, such as "google-drive".
	ServiceType string    `json:"serviceType"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	CreatedUser *User     `json:"createdUser"`
	Created     time.Time `json:"created"`
	UpdatedUser *User     `json:"updatedUser"`
	Updated     time.Time `json:"updated"`
}

// MarshalJSON encodes the link in the format of the Backlog API. A time
// without a value is null.
func (l ExternalFileLink) MarshalJSON() ([]byte, error) {
	return marshalModel(l)
}

// ChildIssueSummary counts the direct child issues of an issue.
type ChildIssueSummary struct {
	// Total is the number of direct child issues.
	Total int `json:"total"`
	// Closed is the number of direct child issues that are closed.
	Closed int `json:"closed"`
}

// IssueType represents an issue type defined in a project.
type IssueType struct {
	ID           int    `json:"id"`
	ProjectID    int    `json:"projectId"`
	Name         string `json:"name"`
	Color        string `json:"color"`
	DisplayOrder int    `json:"displayOrder"`

	TemplateSummary     string `json:"templateSummary"`
	TemplateDescription string `json:"templateDescription"`
}

// Priority represents a priority.
type Priority struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Resolution represents a resolution.
type Resolution struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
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
	option.FilterCustomField,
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
		option.ClearActualHours,
		option.ClearAssigneeID,
		option.ClearCategoryIDs,
		option.ClearCustomField,
		option.ClearDueDate,
		option.ClearEstimatedHours,
		option.ClearMilestoneIDs,
		option.ClearParentIssueID,
		option.ClearResolutionID,
		option.ClearStartDate,
		option.ClearVersionIDs,
	})

// IssueService handles communication with the issue-related methods of the Backlog API.
type IssueService struct {
	method *client.Method

	// Attachment provides access to issue attachment-related API endpoints.
	Attachment *IssueAttachmentService
	// Comment provides access to issue comment-related API endpoints.
	Comment *IssueCommentService
	// RelatedIssue provides access to related issue-related API endpoints.
	RelatedIssue *IssueRelatedIssueService
	// SharedFile provides access to issue shared file-related API endpoints.
	SharedFile *IssueSharedFileService
	// Star provides access to issue star-related API endpoints.
	Star *IssueStarService

	// Option provides the options accepted by [IssueService] methods.
	Option *IssueOptionService
}

// List returns a list of issues.
//
// The API returns up to 20 issues unless [IssueOptionService.WithCount] is
// passed.
//
// This method supports the following options returned by methods in
// [IssueOptionService]:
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
//   - [IssueOptionService.WithHasAttachment]
//   - [IssueOptionService.WithHasSharedFile]
//   - [IssueOptionService.WithExpand]
//   - [IssueOptionService.WithSort]
//   - [IssueOptionService.WithCustomFieldSort]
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
//   - [IssueOptionService.WithHasNoDueDate]
//   - [IssueOptionService.WithIDs]
//   - [IssueOptionService.WithParentIssueIDs]
//   - [IssueOptionService.WithKeyword]
//   - [IssueOptionService.WithCustomFieldFilterKeyword]
//   - [IssueOptionService.WithCustomFieldFilterNumberMin]
//   - [IssueOptionService.WithCustomFieldFilterNumberMax]
//   - [IssueOptionService.WithCustomFieldFilterDateSince]
//   - [IssueOptionService.WithCustomFieldFilterDateUntil]
//   - [IssueOptionService.WithCustomFieldFilterItems]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-list/
func (s *IssueService) List(ctx context.Context, opts ...RequestOption) ([]*Issue, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, issueListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}
	return s.list(ctx, query, cfg)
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
// This method supports the following filter options returned by methods
// in [IssueOptionService]:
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
//   - [IssueOptionService.WithHasAttachment]
//   - [IssueOptionService.WithHasSharedFile]
//   - [IssueOptionService.WithExpand]
//   - [IssueOptionService.WithSort]
//   - [IssueOptionService.WithCustomFieldSort]
//   - [IssueOptionService.WithOrder]
//   - [IssueOptionService.WithCreatedSince]
//   - [IssueOptionService.WithCreatedUntil]
//   - [IssueOptionService.WithUpdatedSince]
//   - [IssueOptionService.WithUpdatedUntil]
//   - [IssueOptionService.WithStartDateSince]
//   - [IssueOptionService.WithStartDateUntil]
//   - [IssueOptionService.WithDueDateSince]
//   - [IssueOptionService.WithDueDateUntil]
//   - [IssueOptionService.WithHasNoDueDate]
//   - [IssueOptionService.WithIDs]
//   - [IssueOptionService.WithParentIssueIDs]
//   - [IssueOptionService.WithKeyword]
//   - [IssueOptionService.WithCustomFieldFilterKeyword]
//   - [IssueOptionService.WithCustomFieldFilterNumberMin]
//   - [IssueOptionService.WithCustomFieldFilterNumberMax]
//   - [IssueOptionService.WithCustomFieldFilterDateSince]
//   - [IssueOptionService.WithCustomFieldFilterDateUntil]
//   - [IssueOptionService.WithCustomFieldFilterItems]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-list/
func (s *IssueService) All(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*Issue, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.Apply(baseQuery, &cfg, issueFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*Issue, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.list(ctx, q, cfg)
	}), nil
}

// Count returns the total count of issues matching the given filters.
//
// This method supports the following options returned by methods in
// [IssueOptionService]:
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
//   - [IssueOptionService.WithHasAttachment]
//   - [IssueOptionService.WithHasSharedFile]
//   - [IssueOptionService.WithCreatedSince]
//   - [IssueOptionService.WithCreatedUntil]
//   - [IssueOptionService.WithUpdatedSince]
//   - [IssueOptionService.WithUpdatedUntil]
//   - [IssueOptionService.WithStartDateSince]
//   - [IssueOptionService.WithStartDateUntil]
//   - [IssueOptionService.WithDueDateSince]
//   - [IssueOptionService.WithDueDateUntil]
//   - [IssueOptionService.WithHasNoDueDate]
//   - [IssueOptionService.WithIDs]
//   - [IssueOptionService.WithParentIssueIDs]
//   - [IssueOptionService.WithKeyword]
//   - [IssueOptionService.WithCustomFieldFilterKeyword]
//   - [IssueOptionService.WithCustomFieldFilterNumberMin]
//   - [IssueOptionService.WithCustomFieldFilterNumberMax]
//   - [IssueOptionService.WithCustomFieldFilterDateSince]
//   - [IssueOptionService.WithCustomFieldFilterDateUntil]
//   - [IssueOptionService.WithCustomFieldFilterItems]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-issue/
func (s *IssueService) Count(ctx context.Context, opts ...RequestOption) (int, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, issueCountValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return 0, convertError(err)
	}

	resp, err := s.method.Get(ctx, "issues/count", query, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// One returns a single issue by its ID or key.
//
// This method supports the following options returned by methods in
// [IssueOptionService]:
//   - [IssueOptionService.WithExpand]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue/
func (s *IssueService) One(ctx context.Context, issueIDOrKey string, opts ...RequestOption) (*Issue, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, issueOneValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey)
	resp, err := s.method.Get(ctx, spath, query, cfg)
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
// This method supports the following options returned by methods in
// [IssueOptionService]:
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
//   - [IssueOptionService.WithCustomFieldNumber]
//   - [IssueOptionService.WithCustomFieldText]
//   - [IssueOptionService.WithCustomFieldDate]
//   - [IssueOptionService.WithCustomFieldItems]
//   - [IssueOptionService.WithCustomFieldOtherValue]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-issue/
func (s *IssueService) Create(ctx context.Context, projectID int, summary string, issueTypeID int, priorityID int, opts ...RequestOption) (*Issue, error) {
	form := url.Values{}
	fixed := []*option.Option{
		option.WithSummary("summary", summary),
		option.WithIssueTypeID("issueTypeID", issueTypeID),
		option.WithPriorityID("priorityID", priorityID),
	}

	var ves validation.Errors
	if ve := validation.ProjectID(projectID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, issueCreateValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("projectId", strconv.Itoa(projectID))

	resp, err := s.method.Post(ctx, "issues", form, cfg)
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
// At least one option that sets a parameter is required.
//
// This method supports the following options returned by methods in
// [IssueOptionService]:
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
//   - [IssueOptionService.WithCustomFieldNumber]
//   - [IssueOptionService.WithCustomFieldText]
//   - [IssueOptionService.WithCustomFieldDate]
//   - [IssueOptionService.WithCustomFieldItems]
//   - [IssueOptionService.WithCustomFieldOtherValue]
//   - [IssueOptionService.WithoutActualHours]
//   - [IssueOptionService.WithoutAssignee]
//   - [IssueOptionService.WithoutCategories]
//   - [IssueOptionService.WithoutCustomField]
//   - [IssueOptionService.WithoutDueDate]
//   - [IssueOptionService.WithoutEstimatedHours]
//   - [IssueOptionService.WithoutMilestones]
//   - [IssueOptionService.WithoutParentIssue]
//   - [IssueOptionService.WithoutResolution]
//   - [IssueOptionService.WithoutStartDate]
//   - [IssueOptionService.WithoutVersions]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-issue/
func (s *IssueService) Update(ctx context.Context, issueIDOrKey string, opt RequestOption, opts ...RequestOption) (*Issue, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.ApplyRequired(form, &cfg, issueUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey)
	resp, err := s.method.Patch(ctx, spath, form, cfg)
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
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-issue/
func (s *IssueService) Delete(ctx context.Context, issueIDOrKey string, opts ...RequestOption) (*Issue, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey)
	resp, err := s.method.Delete(ctx, spath, form, cfg)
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
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-participant-list/
func (s *IssueService) Participants(ctx context.Context, issueIDOrKey string, opts ...RequestOption) ([]*User, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "participants")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return usersFromModel(v), nil
}

func (s *IssueService) list(ctx context.Context, query url.Values, cfg option.CallConfig) ([]*Issue, error) {
	resp, err := s.method.Get(ctx, "issues", query, cfg)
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
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star/
func (s *IssueStarService) Add(ctx context.Context, issueID int, opts ...RequestOption) error {
	return s.star.Add(ctx, s.star.Option.WithIssueID(issueID), opts...)
}

// Remove removes a star by its ID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star/
func (s *IssueStarService) Remove(ctx context.Context, starID int, opts ...RequestOption) error {
	return s.star.Remove(ctx, starID, opts...)
}

// ──────────────────────────────────────────────────────────────
//  IssueOptionService
// ──────────────────────────────────────────────────────────────

// IssueOptionService provides the option builders for the methods of
// IssueService.
type IssueOptionService struct{}

// WithActualHours sets the actual hours of the issue. 0 is a valid value.
// To clear the actual hours on update, use [IssueOptionService.WithoutActualHours].
//
// Returns an error if hours is negative, NaN or infinite.
func (s *IssueOptionService) WithActualHours(hours float64) RequestOption {
	return &requestOption{opt: option.WithActualHours("hours", hours).SetName("WithActualHours")}
}

// WithAssigneeID sets the ID of the user assigned to the issue.
// To remove the assignee on update, use [IssueOptionService.WithoutAssignee].
func (s *IssueOptionService) WithAssigneeID(id int) RequestOption {
	return &requestOption{opt: option.WithAssigneeID("id", id).SetName("WithAssigneeID")}
}

// WithAssigneeIDs filters issues by assignee user IDs.
// ids must not be empty.
func (s *IssueOptionService) WithAssigneeIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithAssigneeIDs("ids", ids).SetName("WithAssigneeIDs")}
}

// WithAttachmentIDs sets the IDs of the attachments to attach to the issue.
func (s *IssueOptionService) WithAttachmentIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithAttachmentIDs("ids", ids).SetName("WithAttachmentIDs")}
}

// WithCategoryIDs sets the categories of the issue, or filters issues by category IDs.
// ids must not be empty. On update, ids replace all the current categories.
// To clear the categories on update, use [IssueOptionService.WithoutCategories].
func (s *IssueOptionService) WithCategoryIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithCategoryIDs("ids", ids).SetName("WithCategoryIDs")}
}

// WithComment sets the comment added along with the issue update.
func (s *IssueOptionService) WithComment(comment string) RequestOption {
	return &requestOption{opt: option.WithComment(comment).SetName("WithComment")}
}

// WithCount sets the number of issues to retrieve (1-100). The API returns up
// to 20 if this option is not passed.
func (s *IssueOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithCreatedSince filters issues created on or after the given date, in the
// time zone of the user who makes the request.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithCreatedSince(date string) RequestOption {
	return &requestOption{opt: option.WithCreatedSince("date", date).SetName("WithCreatedSince")}
}

// WithCreatedUntil filters issues created on or before the given date, in the
// time zone of the user who makes the request.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithCreatedUntil(date string) RequestOption {
	return &requestOption{opt: option.WithCreatedUntil("date", date).SetName("WithCreatedUntil")}
}

// WithCreatedUserIDs filters issues by created user IDs.
// ids must not be empty.
func (s *IssueOptionService) WithCreatedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithCreatedUserIDs("ids", ids).SetName("WithCreatedUserIDs")}
}

// WithCustomFieldDate sets the value of a Date type custom field.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// The parameter name is dynamically generated as "customField_{id}".
//
// To clear the field on update, use [IssueOptionService.WithoutCustomField].
//
// Returns an error if id is less than 1 or date is not formatted as "yyyy-MM-dd".
func (s *IssueOptionService) WithCustomFieldDate(id int, date string) RequestOption {
	return &requestOption{opt: option.WithCustomFieldDate(id, date).SetName("WithCustomFieldDate")}
}

// WithCustomFieldFilterDateSince filters issues by a Date type custom field, with a
// value on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// The parameter name is dynamically generated as "customField_{id}_min".
//
// Returns an error if id is less than 1 or date is not formatted as "yyyy-MM-dd".
func (s *IssueOptionService) WithCustomFieldFilterDateSince(id int, date string) RequestOption {
	return &requestOption{opt: option.WithCustomFieldFilterDateSince(id, date).SetName("WithCustomFieldFilterDateSince")}
}

// WithCustomFieldFilterDateUntil filters issues by a Date type custom field, with a
// value on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// The parameter name is dynamically generated as "customField_{id}_max".
//
// Returns an error if id is less than 1 or date is not formatted as "yyyy-MM-dd".
func (s *IssueOptionService) WithCustomFieldFilterDateUntil(id int, date string) RequestOption {
	return &requestOption{opt: option.WithCustomFieldFilterDateUntil(id, date).SetName("WithCustomFieldFilterDateUntil")}
}

// WithCustomFieldFilterItems filters issues by the items of a list-type custom
// field (Single list, Multiple list, Checkbox, Radio). It filters to the issues
// that have any of the items. To set the items of an issue, use
// [IssueOptionService.WithCustomFieldItems].
//
// The parameter name is dynamically generated as "customField_{id}" followed by
// a pair of square brackets.
//
// Returns an error if itemIDs is empty, or if id or any of itemIDs is less than 1.
func (s *IssueOptionService) WithCustomFieldFilterItems(id int, itemIDs []int) RequestOption {
	return &requestOption{opt: option.WithCustomFieldFilterItems(id, itemIDs).SetName("WithCustomFieldFilterItems")}
}

// WithCustomFieldFilterKeyword filters issues by a keyword in a Text or Sentence type
// custom field. The keyword matches a part of the value, and is case-insensitive.
// To set the value of an issue, use [IssueOptionService.WithCustomFieldText].
//
// The parameter name is dynamically generated as "customField_{id}".
//
// Returns an error if id is less than 1 or keyword is empty or whitespace-only.
func (s *IssueOptionService) WithCustomFieldFilterKeyword(id int, keyword string) RequestOption {
	return &requestOption{opt: option.WithCustomFieldFilterKeyword(id, keyword).SetName("WithCustomFieldFilterKeyword")}
}

// WithCustomFieldFilterNumberMax filters issues by a Number type custom field, with a
// value less than or equal to max.
//
// The parameter name is dynamically generated as "customField_{id}_max".
//
// Returns an error if id is less than 1 or max is NaN or infinite.
func (s *IssueOptionService) WithCustomFieldFilterNumberMax(id int, max float64) RequestOption {
	return &requestOption{opt: option.WithCustomFieldFilterNumberMax(id, max).SetName("WithCustomFieldFilterNumberMax")}
}

// WithCustomFieldFilterNumberMin filters issues by a Number type custom field, with a
// value greater than or equal to min.
//
// The parameter name is dynamically generated as "customField_{id}_min".
//
// Returns an error if id is less than 1 or min is NaN or infinite.
func (s *IssueOptionService) WithCustomFieldFilterNumberMin(id int, min float64) RequestOption {
	return &requestOption{opt: option.WithCustomFieldFilterNumberMin(id, min).SetName("WithCustomFieldFilterNumberMin")}
}

// WithCustomFieldItems sets the selected items of a list-type custom field
// (Single list, Multiple list, Checkbox, Radio).
//
// The parameter name is dynamically generated as "customField_{id}". Multiple
// item IDs are sent as repeated values under the same key, which the Backlog API
// interprets as a list.
//
// On update, itemIDs replace all the current items. For a field with an "Other"
// value, itemIDs and the value set with [IssueOptionService.WithCustomFieldOtherValue]
// make up one selection, so passing only one of the two options clears the other.
// To clear the field on update, use [IssueOptionService.WithoutCustomField].
//
// Returns an error if itemIDs is empty, or if id or any of itemIDs is less than 1.
func (s *IssueOptionService) WithCustomFieldItems(id int, itemIDs []int) RequestOption {
	return &requestOption{opt: option.WithCustomFieldItems(id, itemIDs).SetName("WithCustomFieldItems")}
}

// WithCustomFieldNumber sets the value of a Number type custom field.
//
// The parameter name is dynamically generated as "customField_{id}".
// Both integer and fractional values are supported (e.g. 1.0, -3.5).
// 0 is a valid value.
//
// To clear the field on update, use [IssueOptionService.WithoutCustomField].
//
// Returns an error if id is less than 1 or value is NaN or infinite.
func (s *IssueOptionService) WithCustomFieldNumber(id int, value float64) RequestOption {
	return &requestOption{opt: option.WithCustomFieldNumber(id, value).SetName("WithCustomFieldNumber")}
}

// WithCustomFieldOtherValue sets the free-text "Other" value of a list-type custom
// field where allowInput is enabled.
//
// The parameter name is dynamically generated as "customField_{id}_otherValue".
//
// The value and the items set with [IssueOptionService.WithCustomFieldItems] make
// up one selection, so on update, passing only one of the two options clears the
// other.
// To clear the field on update, use [IssueOptionService.WithoutCustomField].
//
// Returns an error if id is less than 1 or value is empty or whitespace-only.
func (s *IssueOptionService) WithCustomFieldOtherValue(id int, value string) RequestOption {
	return &requestOption{opt: option.WithCustomFieldOtherValue(id, value).SetName("WithCustomFieldOtherValue")}
}

// WithCustomFieldSort sorts issue list results by a custom field. It sets the
// same parameter as [IssueOptionService.WithSort], so only one of the two can be
// passed. Issues without a value come first in ascending order and last in
// descending order.
//
// Returns an error if id is less than 1.
func (s *IssueOptionService) WithCustomFieldSort(id int) RequestOption {
	return &requestOption{opt: option.WithCustomFieldSort(id).SetName("WithCustomFieldSort")}
}

// WithCustomFieldText sets the value of a Text or Sentence type custom field.
//
// The parameter name is dynamically generated as "customField_{id}".
//
// To clear the field on update, use [IssueOptionService.WithoutCustomField].
//
// Returns an error if id is less than 1 or value is empty or whitespace-only.
func (s *IssueOptionService) WithCustomFieldText(id int, value string) RequestOption {
	return &requestOption{opt: option.WithCustomFieldText(id, value).SetName("WithCustomFieldText")}
}

// WithDescription sets the description of the issue.
func (s *IssueOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: option.WithDescription(description).SetName("WithDescription")}
}

// WithDueDate sets the due date of the issue.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
// To clear the due date on update, use [IssueOptionService.WithoutDueDate].
func (s *IssueOptionService) WithDueDate(date string) RequestOption {
	return &requestOption{opt: option.WithDueDate("date", date).SetName("WithDueDate")}
}

// WithDueDateSince filters issues with a due date on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithDueDateSince(date string) RequestOption {
	return &requestOption{opt: option.WithDueDateSince("date", date).SetName("WithDueDateSince")}
}

// WithDueDateUntil filters issues with a due date on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithDueDateUntil(date string) RequestOption {
	return &requestOption{opt: option.WithDueDateUntil("date", date).SetName("WithDueDateUntil")}
}

// WithEstimatedHours sets the estimated hours of the issue. 0 is a valid value.
// To clear the estimated hours on update, use [IssueOptionService.WithoutEstimatedHours].
//
// Returns an error if hours is negative, NaN or infinite.
func (s *IssueOptionService) WithEstimatedHours(hours float64) RequestOption {
	return &requestOption{opt: option.WithEstimatedHours("hours", hours).SetName("WithEstimatedHours")}
}

// WithExpand adds extra fields to the returned issues,
// such as [IssueExpandChildIssueSummary].
// Use the [IssueExpand] constants; other non-empty values are sent to the API as is.
func (s *IssueOptionService) WithExpand(expands []IssueExpand) RequestOption {
	values := make([]string, len(expands))
	for i, v := range expands {
		values[i] = string(v)
	}
	return &requestOption{opt: option.WithIssueExpand("expands", values).SetName("WithExpand")}
}

// WithHasAttachment filters to the issues that have attachments if enabled is
// true, or to the issues that have none if it is false.
func (s *IssueOptionService) WithHasAttachment(enabled bool) RequestOption {
	return &requestOption{opt: option.WithAttachment(enabled).SetName("WithHasAttachment")}
}

// WithHasNoDueDate filters to the issues that have no due date.
//
// To get only the issues that have a due date, use
// [IssueOptionService.WithDueDateSince] with a date earlier than any due date
// instead.
func (s *IssueOptionService) WithHasNoDueDate() RequestOption {
	return &requestOption{opt: option.WithHasDueDate(false).SetName("WithHasNoDueDate")}
}

// WithHasSharedFile filters to the issues that have shared files if enabled is
// true, or to the issues that have none if it is false.
func (s *IssueOptionService) WithHasSharedFile(enabled bool) RequestOption {
	return &requestOption{opt: option.WithSharedFile(enabled).SetName("WithHasSharedFile")}
}

// WithIDs filters issues by issue IDs.
// ids must not be empty.
func (s *IssueOptionService) WithIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithIDs("ids", ids).SetName("WithIDs")}
}

// WithIssueTypeID sets the issue type ID of the issue.
func (s *IssueOptionService) WithIssueTypeID(id int) RequestOption {
	return &requestOption{opt: option.WithIssueTypeID("id", id).SetName("WithIssueTypeID")}
}

// WithIssueTypeIDs filters issues by issue type IDs.
// ids must not be empty.
func (s *IssueOptionService) WithIssueTypeIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithIssueTypeIDs("ids", ids).SetName("WithIssueTypeIDs")}
}

// WithKeyword filters issues by keyword.
func (s *IssueOptionService) WithKeyword(keyword string) RequestOption {
	return &requestOption{opt: option.WithKeyword(keyword).SetName("WithKeyword")}
}

// WithMilestoneIDs sets the milestones of the issue, or filters issues by milestone IDs.
// ids must not be empty. On update, ids replace all the current milestones.
// To clear the milestones on update, use [IssueOptionService.WithoutMilestones].
func (s *IssueOptionService) WithMilestoneIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithMilestoneIDs("ids", ids).SetName("WithMilestoneIDs")}
}

// WithNotifiedUserIDs sets the IDs of the users to notify of the issue.
func (s *IssueOptionService) WithNotifiedUserIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithNotifiedUserIDs("ids", ids).SetName("WithNotifiedUserIDs")}
}

// WithOffset sets the number of issues to skip.
func (s *IssueOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: option.WithOffset("offset", offset).SetName("WithOffset")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *IssueOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// WithParentChild filters issues by parent/child (subtask) relationship.
// Use the [IssueParentChild] constants; other non-negative values are sent to the API as is.
func (s *IssueOptionService) WithParentChild(parentChild IssueParentChild) RequestOption {
	return &requestOption{opt: option.WithParentChild("parentChild", int(parentChild)).SetName("WithParentChild")}
}

// WithParentIssueID sets the ID of the parent issue.
// To remove the parent issue on update, use [IssueOptionService.WithoutParentIssue].
func (s *IssueOptionService) WithParentIssueID(id int) RequestOption {
	return &requestOption{opt: option.WithParentIssueID("id", id).SetName("WithParentIssueID")}
}

// WithParentIssueIDs filters issues by parent issue IDs.
// ids must not be empty.
func (s *IssueOptionService) WithParentIssueIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithParentIssueIDs("ids", ids).SetName("WithParentIssueIDs")}
}

// WithPriorityID sets the priority ID of the issue.
func (s *IssueOptionService) WithPriorityID(id int) RequestOption {
	return &requestOption{opt: option.WithPriorityID("id", id).SetName("WithPriorityID")}
}

// WithPriorityIDs filters issues by priority IDs.
// ids must not be empty.
func (s *IssueOptionService) WithPriorityIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithPriorityIDs("ids", ids).SetName("WithPriorityIDs")}
}

// WithProjectIDs filters issues by project IDs.
// ids must not be empty.
func (s *IssueOptionService) WithProjectIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithProjectIDs("ids", ids).SetName("WithProjectIDs")}
}

// WithResolutionID sets the resolution ID of the issue.
// To clear the resolution on update, use [IssueOptionService.WithoutResolution].
func (s *IssueOptionService) WithResolutionID(id int) RequestOption {
	return &requestOption{opt: option.WithResolutionID("id", id).SetName("WithResolutionID")}
}

// WithResolutionIDs filters issues by resolution IDs.
// ids must not be empty.
func (s *IssueOptionService) WithResolutionIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithResolutionIDs("ids", ids).SetName("WithResolutionIDs")}
}

// WithSort sets the field to sort issue list results by.
// Use the [IssueSort] constants; other non-empty values are sent to the API as is.
// To sort by a custom field, use [IssueOptionService.WithCustomFieldSort].
func (s *IssueOptionService) WithSort(sort IssueSort) RequestOption {
	return &requestOption{opt: option.WithIssueSort("sort", string(sort)).SetName("WithSort")}
}

// WithStartDate sets the start date of the issue.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
// To clear the start date on update, use [IssueOptionService.WithoutStartDate].
func (s *IssueOptionService) WithStartDate(date string) RequestOption {
	return &requestOption{opt: option.WithStartDate("date", date).SetName("WithStartDate")}
}

// WithStartDateSince filters issues with a start date on or after the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithStartDateSince(date string) RequestOption {
	return &requestOption{opt: option.WithStartDateSince("date", date).SetName("WithStartDateSince")}
}

// WithStartDateUntil filters issues with a start date on or before the given date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithStartDateUntil(date string) RequestOption {
	return &requestOption{opt: option.WithStartDateUntil("date", date).SetName("WithStartDateUntil")}
}

// WithStatusID sets the status ID of the issue.
func (s *IssueOptionService) WithStatusID(id int) RequestOption {
	return &requestOption{opt: option.WithStatusID("id", id).SetName("WithStatusID")}
}

// WithStatusIDs filters issues by status IDs.
// ids must not be empty.
func (s *IssueOptionService) WithStatusIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithStatusIDs("ids", ids).SetName("WithStatusIDs")}
}

// WithSummary sets the summary of the issue.
func (s *IssueOptionService) WithSummary(summary string) RequestOption {
	return &requestOption{opt: option.WithSummary("summary", summary).SetName("WithSummary")}
}

// WithUpdatedSince filters issues updated on or after the given date, in the
// time zone of the user who makes the request.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithUpdatedSince(date string) RequestOption {
	return &requestOption{opt: option.WithUpdatedSince("date", date).SetName("WithUpdatedSince")}
}

// WithUpdatedUntil filters issues updated on or before the given date, in the
// time zone of the user who makes the request.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
func (s *IssueOptionService) WithUpdatedUntil(date string) RequestOption {
	return &requestOption{opt: option.WithUpdatedUntil("date", date).SetName("WithUpdatedUntil")}
}

// WithVersionIDs sets the versions of the issue, or filters issues by version IDs.
// ids must not be empty. On update, ids replace all the current versions.
// To clear the versions on update, use [IssueOptionService.WithoutVersions].
func (s *IssueOptionService) WithVersionIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithVersionIDs("ids", ids).SetName("WithVersionIDs")}
}

// WithoutActualHours clears the actual hours of the issue.
func (s *IssueOptionService) WithoutActualHours() RequestOption {
	return &requestOption{opt: option.WithoutActualHours().SetName("WithoutActualHours")}
}

// WithoutAssignee removes the assignee of the issue.
func (s *IssueOptionService) WithoutAssignee() RequestOption {
	return &requestOption{opt: option.WithoutAssignee().SetName("WithoutAssignee")}
}

// WithoutCategories removes all the categories of the issue.
func (s *IssueOptionService) WithoutCategories() RequestOption {
	return &requestOption{opt: option.WithoutCategories().SetName("WithoutCategories")}
}

// WithoutCustomField clears the value of a custom field of any type, including
// the "Other" value of a list-type custom field.
//
// The parameter name is dynamically generated as "customField_{id}".
//
// Returns an error if id is less than 1.
func (s *IssueOptionService) WithoutCustomField(id int) RequestOption {
	return &requestOption{opt: option.WithoutCustomField(id).SetName("WithoutCustomField")}
}

// WithoutDueDate clears the due date of the issue.
func (s *IssueOptionService) WithoutDueDate() RequestOption {
	return &requestOption{opt: option.WithoutDueDate().SetName("WithoutDueDate")}
}

// WithoutEstimatedHours clears the estimated hours of the issue.
func (s *IssueOptionService) WithoutEstimatedHours() RequestOption {
	return &requestOption{opt: option.WithoutEstimatedHours().SetName("WithoutEstimatedHours")}
}

// WithoutMilestones removes all the milestones of the issue.
func (s *IssueOptionService) WithoutMilestones() RequestOption {
	return &requestOption{opt: option.WithoutMilestones().SetName("WithoutMilestones")}
}

// WithoutParentIssue removes the parent issue, so that the issue is no longer a child issue.
func (s *IssueOptionService) WithoutParentIssue() RequestOption {
	return &requestOption{opt: option.WithoutParentIssue().SetName("WithoutParentIssue")}
}

// WithoutResolution clears the resolution of the issue.
func (s *IssueOptionService) WithoutResolution() RequestOption {
	return &requestOption{opt: option.WithoutResolution().SetName("WithoutResolution")}
}

// WithoutStartDate clears the start date of the issue.
func (s *IssueOptionService) WithoutStartDate() RequestOption {
	return &requestOption{opt: option.WithoutStartDate().SetName("WithoutStartDate")}
}

// WithoutVersions removes all the versions of the issue.
func (s *IssueOptionService) WithoutVersions() RequestOption {
	return &requestOption{opt: option.WithoutVersions().SetName("WithoutVersions")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newIssueService(method *client.Method) *IssueService {
	return &IssueService{
		method: method,

		Attachment:   newIssueAttachmentService(method),
		Comment:      newIssueCommentService(method),
		RelatedIssue: newIssueRelatedIssueService(method),
		SharedFile:   newIssueSharedFileService(method),
		Star:         newIssueStarService(method),

		Option: newIssueOptionService(),
	}
}

func newIssueStarService(method *client.Method) *IssueStarService {
	return &IssueStarService{star: newStarService(method)}
}

func newIssueOptionService() *IssueOptionService {
	return &IssueOptionService{}
}
