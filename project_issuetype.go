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

// ──────────────────────────────────────────────────────────────
//  ProjectIssueTypeService
// ──────────────────────────────────────────────────────────────

var projectIssueTypeCreateValidTypes = []option.APIParamOptionType{
	option.ParamName,
	option.ParamColor,
	option.ParamTemplateSummary,
	option.ParamTemplateDescription,
}

var projectIssueTypeUpdateValidTypes = []option.APIParamOptionType{
	option.ParamName,
	option.ParamColor,
	option.ParamTemplateSummary,
	option.ParamTemplateDescription,
}

// ProjectIssueTypeService handles communication with the project issue-type-related methods of the Backlog API.
type ProjectIssueTypeService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectIssueTypeService] methods.
	Option *ProjectIssueTypeOptionService
}

// List returns a list of issue types in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-type-list
func (s *ProjectIssueTypeService) List(ctx context.Context, projectIDOrKey string) ([]*IssueType, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "issueTypes")
	resp, err := s.method.Get(ctx, spath, nil)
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
//
// This method supports options returned by methods in [ProjectIssueTypeOptionService],
// such as:
//   - [ProjectIssueTypeOptionService.WithTemplateDescription]
//   - [ProjectIssueTypeOptionService.WithTemplateSummary]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-issue-type
func (s *ProjectIssueTypeService) Create(ctx context.Context, projectIDOrKey, name, color string, opts ...RequestOption) (*IssueType, error) {
	optSvc := &option.OptionService{}
	form := url.Values{}
	options := append([]*option.APIParamOption{optSvc.WithName(name), optSvc.WithColor(color)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, projectIssueTypeCreateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "issueTypes")
	resp, err := s.method.Post(ctx, spath, form)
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
// This method supports options returned by methods in [ProjectIssueTypeOptionService],
// such as:
//   - [ProjectIssueTypeOptionService.WithColor]
//   - [ProjectIssueTypeOptionService.WithName]
//   - [ProjectIssueTypeOptionService.WithTemplateDescription]
//   - [ProjectIssueTypeOptionService.WithTemplateSummary]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-issue-type
func (s *ProjectIssueTypeService) Update(ctx context.Context, projectIDOrKey string, issueTypeID int, opt RequestOption, opts ...RequestOption) (*IssueType, error) {
	form := url.Values{}
	options := append([]*option.APIParamOption{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if issueTypeID < 1 {
		ves = append(ves, validation.NewError("issueTypeId", "issueTypeId must not be less than 1"))
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, projectIssueTypeUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "issueTypes", strconv.Itoa(issueTypeID))
	resp, err := s.method.Patch(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.IssueType{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueTypeFromModel(&v), nil
}

// Delete deletes an issue type from a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-issue-type
func (s *ProjectIssueTypeService) Delete(ctx context.Context, projectIDOrKey string, issueTypeID, substituteIssueTypeID int) (*IssueType, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if issueTypeID < 1 {
		ves = append(ves, validation.NewError("issueTypeId", "issueTypeId must not be less than 1"))
	}
	if substituteIssueTypeID < 1 {
		ves = append(ves, validation.NewError("substituteIssueTypeId", "substituteIssueTypeId must not be less than 1"))
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	form := url.Values{}
	form.Set("substituteIssueTypeId", strconv.Itoa(substituteIssueTypeID))

	spath := client.PathJoin("projects", projectIDOrKey, "issueTypes", strconv.Itoa(issueTypeID))
	resp, err := s.method.Delete(ctx, spath, form)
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

// ProjectIssueTypeOptionService provides a domain-specific set of option builders
// for operations within the ProjectIssueTypeService.
type ProjectIssueTypeOptionService struct {
	base *option.OptionService
}

// WithColor sets the issue type color.
func (s *ProjectIssueTypeOptionService) WithColor(color string) RequestOption {
	return &requestOption{opt: s.base.WithColor(color)}
}

// WithName sets the issue type name.
func (s *ProjectIssueTypeOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: s.base.WithName(name)}
}

// WithTemplateDescription sets the default description template for new issues of this type.
func (s *ProjectIssueTypeOptionService) WithTemplateDescription(description string) RequestOption {
	return &requestOption{opt: s.base.WithTemplateDescription(description)}
}

// WithTemplateSummary sets the default summary template for new issues of this type.
func (s *ProjectIssueTypeOptionService) WithTemplateSummary(summary string) RequestOption {
	return &requestOption{opt: s.base.WithTemplateSummary(summary)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectIssueTypeService(method *client.Method, option *option.OptionService) *ProjectIssueTypeService {
	return &ProjectIssueTypeService{
		method: method,

		Option: &ProjectIssueTypeOptionService{base: option},
	}
}
