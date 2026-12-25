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
//  ProjectUserService
// ──────────────────────────────────────────────────────────────

var projectUserListValidTypes = []option.ParamType{
	option.ParamExcludeGroupMembers,
}

// ProjectUserService handles communication with the project user-related methods of the Backlog API.
type ProjectUserService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectUserService] methods.
	Option *ProjectUserOptionService
}

// List returns all users in the project.
//
// This method supports the following options returned by methods in
// [ProjectUserOptionService]:
//   - [ProjectUserOptionService.WithExcludeGroupMembers]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-user-list/
func (s *ProjectUserService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*User, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, projectUserListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return s.list(ctx, spath, query, cfg)
}

// Add adds a user to the project.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project-user/
func (s *ProjectUserService) Add(ctx context.Context, projectIDOrKey string, userID int, opts ...RequestOption) (*User, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return s.add(ctx, spath, form, userID, cfg)
}

// Remove removes a user from the project.
// The user itself is not deleted from the space.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project-user/
func (s *ProjectUserService) Remove(ctx context.Context, projectIDOrKey string, userID int, opts ...RequestOption) (*User, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return s.delete(ctx, spath, form, userID, cfg)
}

// AddAdmin gives the project administrator role to a user.
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project-administrator/
func (s *ProjectUserService) AddAdmin(ctx context.Context, projectIDOrKey string, userID int, opts ...RequestOption) (*User, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return s.add(ctx, spath, form, userID, cfg)
}

// Admins returns a list of all admin users in the project.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-project-administrators/
func (s *ProjectUserService) Admins(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*User, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return s.list(ctx, spath, query, cfg)
}

// list returns the users at spath.
func (s *ProjectUserService) list(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) ([]*User, error) {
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

// add sends userID in form to spath with POST and returns the user in the
// response.
func (s *ProjectUserService) add(ctx context.Context, spath string, form url.Values, userID int, cfg option.CallConfig) (*User, error) {
	form.Set("userId", strconv.Itoa(userID))
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return userFromModel(&v), nil
}

// delete sends userID in form to spath with DELETE and returns the user in the
// response.
func (s *ProjectUserService) delete(ctx context.Context, spath string, form url.Values, userID int, cfg option.CallConfig) (*User, error) {
	form.Set("userId", strconv.Itoa(userID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return userFromModel(&v), nil
}

// RemoveAdmin removes the project administrator role from a user.
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project-administrator/
func (s *ProjectUserService) RemoveAdmin(ctx context.Context, projectIDOrKey string, userID int, opts ...RequestOption) (*User, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return s.delete(ctx, spath, form, userID, cfg)
}

// ──────────────────────────────────────────────────────────────
//  ProjectUserOptionService
// ──────────────────────────────────────────────────────────────

// ProjectUserOptionService provides the option builders for the methods of
// ProjectUserService.
type ProjectUserOptionService struct{}

// WithExcludeGroupMembers sets whether to exclude users who joined only via group membership.
func (s *ProjectUserOptionService) WithExcludeGroupMembers(enabled bool) RequestOption {
	return &requestOption{opt: option.WithExcludeGroupMembers(enabled).SetName("WithExcludeGroupMembers")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectUserService(method *client.Method) *ProjectUserService {
	return &ProjectUserService{
		method: method,

		Option: newProjectUserOptionService(),
	}
}

func newProjectUserOptionService() *ProjectUserOptionService {
	return &ProjectUserOptionService{}
}
