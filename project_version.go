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
//  ProjectVersionService
// ──────────────────────────────────────────────────────────────

var projectVersionCreateValidTypes = []option.ParamType{
	option.ParamDescription,
	option.ParamStartDate,
	option.ParamReleaseDueDate,
}

var projectVersionUpdateValidTypes = []option.ParamType{
	option.ParamName,
	option.ParamDescription,
	option.ParamStartDate,
	option.ParamReleaseDueDate,
	option.ParamArchived,
	option.ClearReleaseDueDate,
	option.ClearStartDate,
}

// ProjectVersionService handles communication with the project version/milestone-related methods of the Backlog API.
type ProjectVersionService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectVersionService] methods.
	Option *ProjectVersionOptionService
}

// List returns a list of versions/milestones in the project.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-version-milestone-list/
func (s *ProjectVersionService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*Version, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "versions")
	resp, err := s.method.Get(ctx, spath, query, cfg)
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
// This method supports the following options returned by methods in
// [ProjectVersionOptionService]:
//   - [ProjectVersionOptionService.WithDescription]
//   - [ProjectVersionOptionService.WithReleaseDueDate]
//   - [ProjectVersionOptionService.WithStartDate]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-version-milestone/
func (s *ProjectVersionService) Create(ctx context.Context, projectIDOrKey, name string, opts ...RequestOption) (*Version, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithName("name", name)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, projectVersionCreateValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "versions")
	resp, err := s.method.Post(ctx, spath, form, cfg)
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
// At least one option that sets a parameter is required.
//
// This method supports the following options returned by methods in
// [ProjectVersionOptionService]:
//   - [ProjectVersionOptionService.WithArchived]
//   - [ProjectVersionOptionService.WithDescription]
//   - [ProjectVersionOptionService.WithName]
//   - [ProjectVersionOptionService.WithReleaseDueDate]
//   - [ProjectVersionOptionService.WithStartDate]
//   - [ProjectVersionOptionService.WithoutReleaseDueDate]
//   - [ProjectVersionOptionService.WithoutStartDate]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-version-milestone/
func (s *ProjectVersionService) Update(ctx context.Context, projectIDOrKey string, versionID int, opt RequestOption, opts ...RequestOption) (*Version, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.VersionID(versionID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.ApplyRequired(form, &cfg, projectVersionUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "versions", strconv.Itoa(versionID))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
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
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-version/
func (s *ProjectVersionService) Delete(ctx context.Context, projectIDOrKey string, versionID int, opts ...RequestOption) (*Version, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.VersionID(versionID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "versions", strconv.Itoa(versionID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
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

// ProjectVersionOptionService provides the option builders for the methods of
// ProjectVersionService.
type ProjectVersionOptionService struct{}

// WithArchived sets whether the version is archived.
func (s *ProjectVersionOptionService) WithArchived(enabled bool) RequestOption {
	return &requestOption{opt: option.WithArchived(enabled).SetName("WithArchived")}
}

// WithDescription sets the version description.
func (s *ProjectVersionOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: option.WithDescription(description).SetName("WithDescription")}
}

// WithName sets the version name.
func (s *ProjectVersionOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: option.WithName("name", name).SetName("WithName")}
}

// WithReleaseDueDate sets the release due date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
// To clear the release due date on update, use
// [ProjectVersionOptionService.WithoutReleaseDueDate].
func (s *ProjectVersionOptionService) WithReleaseDueDate(date string) RequestOption {
	return &requestOption{opt: option.WithReleaseDueDate("date", date).SetName("WithReleaseDueDate")}
}

// WithStartDate sets the version start date.
// The date must be formatted as "yyyy-MM-dd" (e.g. "2024-01-20").
// To clear the start date on update, use
// [ProjectVersionOptionService.WithoutStartDate].
func (s *ProjectVersionOptionService) WithStartDate(date string) RequestOption {
	return &requestOption{opt: option.WithStartDate("date", date).SetName("WithStartDate")}
}

// WithoutReleaseDueDate clears the release due date.
func (s *ProjectVersionOptionService) WithoutReleaseDueDate() RequestOption {
	return &requestOption{opt: option.WithoutReleaseDueDate().SetName("WithoutReleaseDueDate")}
}

// WithoutStartDate clears the version start date.
func (s *ProjectVersionOptionService) WithoutStartDate() RequestOption {
	return &requestOption{opt: option.WithoutStartDate().SetName("WithoutStartDate")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectVersionService(method *client.Method) *ProjectVersionService {
	return &ProjectVersionService{
		method: method,

		Option: newVersionOptionService(),
	}
}

func newVersionOptionService() *ProjectVersionOptionService {
	return &ProjectVersionOptionService{}
}
