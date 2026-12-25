package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  ProjectIssueTypeService
// ──────────────────────────────────────────────────────────────

var projectIssueTypeCreateValidTypes = []option.ParamType{
	option.ParamTemplateSummary,
	option.ParamTemplateDescription,
}

var projectIssueTypeUpdateValidTypes = []option.ParamType{
	option.ParamName,
	option.ParamColor,
	option.ParamTemplateSummary,
	option.ParamTemplateDescription,
	option.ClearTemplateSummary,
	option.ClearTemplateDescription,
}

// ProjectIssueTypeService handles communication with the project issue-type-related methods of the Backlog API.
type ProjectIssueTypeService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectIssueTypeService] methods.
	Option *ProjectIssueTypeOptionService
}

// List returns a list of issue types in a project.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-type-list/
func (s *ProjectIssueTypeService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*IssueType, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "issueTypes")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.IssueType{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueTypesFromModel(v), nil
}

// Create creates a new issue type in the project.
// See [ProjectIssueTypeOptionService.WithColor] for the available colors.
//
// This method supports the following options returned by methods in
// [ProjectIssueTypeOptionService]:
//   - [ProjectIssueTypeOptionService.WithTemplateDescription]
//   - [ProjectIssueTypeOptionService.WithTemplateSummary]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-issue-type/
func (s *ProjectIssueTypeService) Create(ctx context.Context, projectIDOrKey, name, color string, opts ...RequestOption) (*IssueType, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithName("name", name), option.WithColor("color", color)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, projectIssueTypeCreateValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "issueTypes")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.IssueType{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueTypeFromModel(&v), nil
}

// Update updates an issue type in a project.
//
// At least one option that sets a parameter is required.
//
// This method supports the following options returned by methods in
// [ProjectIssueTypeOptionService]:
//   - [ProjectIssueTypeOptionService.WithColor]
//   - [ProjectIssueTypeOptionService.WithName]
//   - [ProjectIssueTypeOptionService.WithTemplateDescription]
//   - [ProjectIssueTypeOptionService.WithTemplateSummary]
//   - [ProjectIssueTypeOptionService.WithoutTemplateDescription]
//   - [ProjectIssueTypeOptionService.WithoutTemplateSummary]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-issue-type/
func (s *ProjectIssueTypeService) Update(ctx context.Context, projectIDOrKey string, issueTypeID int, opt RequestOption, opts ...RequestOption) (*IssueType, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.IssueTypeID(issueTypeID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.ApplyRequired(form, &cfg, projectIssueTypeUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "issueTypes", strconv.Itoa(issueTypeID))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.IssueType{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueTypeFromModel(&v), nil
}

// Delete deletes an issue type from a project. The issues with the deleted issue
// type are changed to the issue type with substituteIssueTypeID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-issue-type/
func (s *ProjectIssueTypeService) Delete(ctx context.Context, projectIDOrKey string, issueTypeID, substituteIssueTypeID int, opts ...RequestOption) (*IssueType, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.IssueTypeID(issueTypeID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PositiveInt("substituteIssueTypeID", substituteIssueTypeID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("substituteIssueTypeId", strconv.Itoa(substituteIssueTypeID))

	spath := client.PathJoin("projects", projectIDOrKey, "issueTypes", strconv.Itoa(issueTypeID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.IssueType{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueTypeFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  ProjectIssueTypeOptionService
// ──────────────────────────────────────────────────────────────

// ProjectIssueTypeOptionService provides the option builders for the methods of
// ProjectIssueTypeService.
type ProjectIssueTypeOptionService struct{}

// WithColor sets the issue type color. The available colors are "#e30000",
// "#990000", "#934981", "#814fbc", "#2779ca", "#007e9a", "#7ea800",
// "#ff9200", "#ff3265" and "#666665".
func (s *ProjectIssueTypeOptionService) WithColor(color string) RequestOption {
	return &requestOption{opt: option.WithColor("color", color).SetName("WithColor")}
}

// WithName sets the issue type name.
func (s *ProjectIssueTypeOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: option.WithName("name", name).SetName("WithName")}
}

// WithTemplateDescription sets the default description template for new issues of this type.
// The value must not be empty. To remove the template on update, use
// [ProjectIssueTypeOptionService.WithoutTemplateDescription].
func (s *ProjectIssueTypeOptionService) WithTemplateDescription(description string) RequestOption {
	return &requestOption{opt: option.WithTemplateDescription("description", description).SetName("WithTemplateDescription")}
}

// WithTemplateSummary sets the default summary template for new issues of this type.
// The value must not be empty. To remove the template on update, use
// [ProjectIssueTypeOptionService.WithoutTemplateSummary].
func (s *ProjectIssueTypeOptionService) WithTemplateSummary(summary string) RequestOption {
	return &requestOption{opt: option.WithTemplateSummary("summary", summary).SetName("WithTemplateSummary")}
}

// WithoutTemplateDescription removes the default description template of the issue type.
func (s *ProjectIssueTypeOptionService) WithoutTemplateDescription() RequestOption {
	return &requestOption{opt: option.WithoutTemplateDescription().SetName("WithoutTemplateDescription")}
}

// WithoutTemplateSummary removes the default summary template of the issue type.
func (s *ProjectIssueTypeOptionService) WithoutTemplateSummary() RequestOption {
	return &requestOption{opt: option.WithoutTemplateSummary().SetName("WithoutTemplateSummary")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectIssueTypeService(method *client.Method) *ProjectIssueTypeService {
	return &ProjectIssueTypeService{
		method: method,

		Option: &ProjectIssueTypeOptionService{},
	}
}
