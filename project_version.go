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
//  ProjectVersionService
// ──────────────────────────────────────────────────────────────

var projectVersionCreateValidTypes = []option.APIParamOptionType{
	option.ParamName,
	option.ParamDescription,
	option.ParamStartDate,
	option.ParamReleaseDueDate,
}

var projectVersionUpdateValidTypes = []option.APIParamOptionType{
	option.ParamName,
	option.ParamDescription,
	option.ParamStartDate,
	option.ParamReleaseDueDate,
	option.ParamArchived,
}

// ProjectVersionService handles communication with the project version/milestone-related methods of the Backlog API.
type ProjectVersionService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectVersionService] methods.
	Option *ProjectVersionOptionService
}

// List returns a list of versions/milestones in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-version-milestone-list/
func (s *ProjectVersionService) List(ctx context.Context, projectIDOrKey string) ([]*Version, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "versions")
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Version{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return versionsFromModel(v), nil
}

// Create creates a version/milestone in the project.
//
// This method supports options returned by methods in [ProjectVersionOptionService],
// such as:
//   - [ProjectVersionOptionService.WithDescription]
//   - [ProjectVersionOptionService.WithReleaseDueDate]
//   - [ProjectVersionOptionService.WithStartDate]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-version-milestone/
func (s *ProjectVersionService) Create(ctx context.Context, projectIDOrKey, name string, opts ...RequestOption) (*Version, error) {
	optSvc := &option.OptionService{}
	form := url.Values{}
	options := append([]*option.APIParamOption{optSvc.WithName(name)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, projectVersionCreateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "versions")
	resp, err := s.method.Post(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Version{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return versionFromModel(&v), nil
}

// Update updates a version/milestone.
//
// At least one option is required. This method supports options returned by
// methods in [ProjectVersionOptionService], such as:
//   - [ProjectVersionOptionService.WithArchived]
//   - [ProjectVersionOptionService.WithDescription]
//   - [ProjectVersionOptionService.WithName]
//   - [ProjectVersionOptionService.WithReleaseDueDate]
//   - [ProjectVersionOptionService.WithStartDate]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-version-milestone/
func (s *ProjectVersionService) Update(ctx context.Context, projectIDOrKey string, versionID int, opt RequestOption, opts ...RequestOption) (*Version, error) {
	form := url.Values{}
	options := append([]*option.APIParamOption{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateVersionID(versionID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, projectVersionUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "versions", strconv.Itoa(versionID))
	resp, err := s.method.Patch(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Version{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return versionFromModel(&v), nil
}

// Delete deletes a version/milestone.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-version/
func (s *ProjectVersionService) Delete(ctx context.Context, projectIDOrKey string, versionID int) (*Version, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateVersionID(versionID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "versions", strconv.Itoa(versionID))
	resp, err := s.method.Delete(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Version{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return versionFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  ProjectVersionOptionService
// ──────────────────────────────────────────────────────────────

// ProjectVersionOptionService provides a domain-specific set of option builders
// for operations within the ProjectVersionService.
type ProjectVersionOptionService struct {
	base *option.OptionService
}

// WithArchived sets whether the version is archived.
func (s *ProjectVersionOptionService) WithArchived(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithArchived(enabled)}
}

// WithDescription sets the version description.
func (s *ProjectVersionOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: s.base.WithDescription(description)}
}

// WithName sets the version name.
func (s *ProjectVersionOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: s.base.WithName(name)}
}

// WithReleaseDueDate sets the release due date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// On update, passing an empty string clears the release due date. On create, an
// empty string is equivalent to leaving the release due date unset.
func (s *ProjectVersionOptionService) WithReleaseDueDate(date string) RequestOption {
	return &requestOption{opt: s.base.WithReleaseDueDate(date)}
}

// WithStartDate sets the version start date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
//
// On update, passing an empty string clears the start date. On create, an empty
// string is equivalent to leaving the start date unset.
func (s *ProjectVersionOptionService) WithStartDate(date string) RequestOption {
	return &requestOption{opt: s.base.WithStartDate(date)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectVersionService(method *client.Method, option *option.OptionService) *ProjectVersionService {
	return &ProjectVersionService{
		method: method,

		Option: newVersionOptionService(option),
	}
}

func newVersionOptionService(option *option.OptionService) *ProjectVersionOptionService {
	return &ProjectVersionOptionService{base: option}
}
