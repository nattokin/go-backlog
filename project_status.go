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
//  Status models
// ──────────────────────────────────────────────────────────────

// Status represents a project status that can be assigned to issues.
type Status struct {
	ID           int    `json:"id"`
	ProjectID    int    `json:"projectId"`
	Name         string `json:"name"`
	Color        string `json:"color"`
	DisplayOrder int    `json:"displayOrder"`
}

// ──────────────────────────────────────────────────────────────
//  ProjectStatusService
// ──────────────────────────────────────────────────────────────

var projectStatusUpdateValidTypes = []option.ParamType{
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
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-status-list-of-project/
func (s *ProjectStatusService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*Status, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "statuses")
	resp, err := s.method.Get(ctx, spath, query, cfg)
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
// The available colors are listed at the WithColor option of
// [ProjectStatusOptionService].
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-status/
func (s *ProjectStatusService) Create(ctx context.Context, projectIDOrKey, name, color string, opts ...RequestOption) (*Status, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithName("name", name), option.WithColor("color", color)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "statuses")
	resp, err := s.method.Post(ctx, spath, form, cfg)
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
// Only administrators can use this method.
//
// At least one option that sets a parameter is required.
//
// This method supports the following options returned by methods in
// [ProjectStatusOptionService]:
//   - [ProjectStatusOptionService.WithColor]
//   - [ProjectStatusOptionService.WithName]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-status/
func (s *ProjectStatusService) Update(ctx context.Context, projectIDOrKey string, statusID int, opt RequestOption, opts ...RequestOption) (*Status, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.StatusID(statusID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.ApplyRequired(form, &cfg, projectStatusUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "statuses", strconv.Itoa(statusID))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Status{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return statusFromModel(&v), nil
}

// Delete deletes a status from a project. The issues with the deleted status are
// changed to the status with substituteStatusID.
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-status/
func (s *ProjectStatusService) Delete(ctx context.Context, projectIDOrKey string, statusID, substituteStatusID int, opts ...RequestOption) (*Status, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.StatusID(statusID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PositiveInt("substituteStatusID", substituteStatusID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("substituteStatusId", strconv.Itoa(substituteStatusID))

	spath := client.PathJoin("projects", projectIDOrKey, "statuses", strconv.Itoa(statusID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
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
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-order-of-status/
func (s *ProjectStatusService) UpdateOrder(ctx context.Context, projectIDOrKey string, statusIDs []int, opts ...RequestOption) ([]*Status, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.NonEmptyInts("statusIDs", statusIDs); ve != nil {
		ves = append(ves, ve)
	}
	for _, id := range statusIDs {
		if ve := validation.StatusID(id); ve != nil {
			ves = append(ves, ve)
			break
		}
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	for _, id := range statusIDs {
		form.Add(option.ParamStatusIDs.Value(), strconv.Itoa(id))
	}

	spath := client.PathJoin("projects", projectIDOrKey, "statuses", "updateDisplayOrder")
	resp, err := s.method.Patch(ctx, spath, form, cfg)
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

// ProjectStatusOptionService provides the option builders for the methods of
// ProjectStatusService.
type ProjectStatusOptionService struct{}

// WithColor sets the status color. The available colors are "#ea2c00",
// "#e87758", "#e07b9a", "#868cb7", "#3b9dbd", "#4caf93", "#b0be3c",
// "#eda62a", "#f42858" and "#393939".
func (s *ProjectStatusOptionService) WithColor(color string) RequestOption {
	return &requestOption{opt: option.WithColor("color", color).SetName("WithColor")}
}

// WithName sets the status name.
func (s *ProjectStatusOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: option.WithName("name", name).SetName("WithName")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectStatusService(method *client.Method) *ProjectStatusService {
	return &ProjectStatusService{
		method: method,

		Option: newProjectStatusOptionService(),
	}
}

func newProjectStatusOptionService() *ProjectStatusOptionService {
	return &ProjectStatusOptionService{}
}
