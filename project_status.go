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
//  Status models
// ──────────────────────────────────────────────────────────────

// Status represents a project status that can be assigned to issues.
type Status struct {
	ID           int
	ProjectID    int
	Name         string
	Color        string
	DisplayOrder int
}

// ──────────────────────────────────────────────────────────────
//  ProjectStatusService
// ──────────────────────────────────────────────────────────────

var projectStatusUpdateValidTypes = []option.APIParamOptionType{
	option.ParamName,
	option.ParamColor,
}

// ProjectStatusService handles communication with the project status-related methods of the Backlog API.
type ProjectStatusService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectStatusService] methods.
	Option *ProjectStatusOptionService
}

// List returns a list of statuses in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-status-list-of-project
func (s *ProjectStatusService) List(ctx context.Context, projectIDOrKey string) ([]*Status, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "statuses")
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Status{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return statusesFromModel(v), nil
}

// Create creates a new status in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-status
func (s *ProjectStatusService) Create(ctx context.Context, projectIDOrKey, name, color string) (*Status, error) {
	opt := &option.OptionService{}
	nameOpt := opt.WithName(name)
	colorOpt := opt.WithColor(color)

	var ves validation.Errors
	if ve := nameOpt.Check(); ve != nil {
		ves = append(ves, ve)
	}
	if ve := colorOpt.Check(); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	form := url.Values{}
	nameOpt.Set(form)
	colorOpt.Set(form)

	spath := client.PathJoin("projects", projectIDOrKey, "statuses")
	resp, err := s.method.Post(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Status{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return statusFromModel(&v), nil
}

// Update updates a status in a project.
//
// At least one option is required. This method supports options returned by
// methods in [ProjectStatusOptionService], such as:
//   - [ProjectStatusOptionService.WithColor]
//   - [ProjectStatusOptionService.WithName]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-status
func (s *ProjectStatusService) Update(ctx context.Context, projectIDOrKey string, statusID int, opt RequestOption, opts ...RequestOption) (*Status, error) {
	form := url.Values{}
	options := append([]*option.APIParamOption{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if statusID < 1 {
		ves = append(ves, validation.NewError("statusId", "statusId must not be less than 1"))
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, projectStatusUpdateValidTypes, nil, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "statuses", strconv.Itoa(statusID))
	resp, err := s.method.Patch(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Status{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return statusFromModel(&v), nil
}

// Delete deletes a status from a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-status
func (s *ProjectStatusService) Delete(ctx context.Context, projectIDOrKey string, statusID, substituteStatusID int) (*Status, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if statusID < 1 {
		ves = append(ves, validation.NewError("statusId", "statusId must not be less than 1"))
	}
	if substituteStatusID < 1 {
		ves = append(ves, validation.NewError("substituteStatusId", "substituteStatusId must not be less than 1"))
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	form := url.Values{}
	form.Set("substituteStatusId", strconv.Itoa(substituteStatusID))

	spath := client.PathJoin("projects", projectIDOrKey, "statuses", strconv.Itoa(statusID))
	resp, err := s.method.Delete(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Status{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return statusFromModel(&v), nil
}

// UpdateOrder updates the display order of statuses in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-order-of-status
func (s *ProjectStatusService) UpdateOrder(ctx context.Context, projectIDOrKey string, statusIDs []int) ([]*Status, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(statusIDs) == 0 {
		ves = append(ves, validation.NewError("statusIDs", "statusIDs must not be empty"))
	}
	for _, id := range statusIDs {
		if id < 1 {
			ves = append(ves, validation.NewError("statusId", "each statusId must not be less than 1"))
			break
		}
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	form := url.Values{}
	for _, id := range statusIDs {
		form.Add("statusId[]", strconv.Itoa(id))
	}

	spath := client.PathJoin("projects", projectIDOrKey, "statuses", "updateDisplayOrder")
	resp, err := s.method.Patch(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Status{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return statusesFromModel(v), nil
}

// ──────────────────────────────────────────────────────────────
//  ProjectStatusOptionService
// ──────────────────────────────────────────────────────────────

// ProjectStatusOptionService provides a domain-specific set of option builders
// for operations within the ProjectStatusService.
type ProjectStatusOptionService struct {
	base *option.OptionService
}

// WithColor sets the status color.
func (s *ProjectStatusOptionService) WithColor(color string) RequestOption {
	return &requestOption{opt: s.base.WithColor(color)}
}

// WithName sets the status name.
func (s *ProjectStatusOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: s.base.WithName(name)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectStatusService(method *client.Method, option *option.OptionService) *ProjectStatusService {
	return &ProjectStatusService{
		method: method,

		Option: newProjectStatusOptionService(option),
	}
}

func newProjectStatusOptionService(option *option.OptionService) *ProjectStatusOptionService {
	return &ProjectStatusOptionService{base: option}
}
