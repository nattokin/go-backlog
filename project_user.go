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
//  ProjectUserService
// ──────────────────────────────────────────────────────────────

var projectUserListValidTypes = []option.APIParamOptionType{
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
// This method supports options returned by methods in [ProjectUserOptionService],
// such as:
//   - [ProjectUserOptionService.WithExcludeGroupMembers]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-user-list
func (s *ProjectUserService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*User, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, projectUserListValidTypes, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return s.list(ctx, spath, query)
}

// Add adds a user to the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project-user
func (s *ProjectUserService) Add(ctx context.Context, projectIDOrKey string, userID int) (*User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return s.add(ctx, spath, userID)
}

// Remove removes a user from the project.
// The user itself is not deleted from the space.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project-user
func (s *ProjectUserService) Remove(ctx context.Context, projectIDOrKey string, userID int) (*User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return s.delete(ctx, spath, userID)
}

// AddAdmin adds an admin user to the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project-administrator
func (s *ProjectUserService) AddAdmin(ctx context.Context, projectIDOrKey string, userID int) (*User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return s.add(ctx, spath, userID)
}

// Admins returns a list of all admin users in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-project-administrators
func (s *ProjectUserService) Admins(ctx context.Context, projectIDOrKey string) ([]*User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return s.list(ctx, spath, nil)
}

// list returns the users at spath.
func (s *ProjectUserService) list(ctx context.Context, spath string, query url.Values) ([]*User, error) {
	resp, err := s.method.Get(ctx, spath, query)
	if err != nil {
		// usersFromModel returns an empty slice for nil (#755).
		return usersFromModel(nil), convertError(err)
	}

	v := []*model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return usersFromModel(nil), convertError(err)
	}

	return usersFromModel(v), nil
}

// add sends userID to spath with POST and returns the user in the response.
func (s *ProjectUserService) add(ctx context.Context, spath string, userID int) (*User, error) {
	form := url.Values{}
	form.Set("userId", strconv.Itoa(userID))
	resp, err := s.method.Post(ctx, spath, form)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return userFromModel(&v), nil
}

// delete sends userID to spath with DELETE and returns the user in the response.
func (s *ProjectUserService) delete(ctx context.Context, spath string, userID int) (*User, error) {
	form := url.Values{}
	form.Set("userId", strconv.Itoa(userID))
	resp, err := s.method.Delete(ctx, spath, form)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project-administrator
func (s *ProjectUserService) RemoveAdmin(ctx context.Context, projectIDOrKey string, userID int) (*User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return s.delete(ctx, spath, userID)
}

// ──────────────────────────────────────────────────────────────
//  ProjectUserOptionService
// ──────────────────────────────────────────────────────────────

// ProjectUserOptionService provides a domain-specific set of option builders
// for operations within the ProjectUserService.
type ProjectUserOptionService struct {
	base *option.OptionService
}

// WithExcludeGroupMembers sets whether to exclude users who joined only via group membership.
func (s *ProjectUserOptionService) WithExcludeGroupMembers(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithExcludeGroupMembers(enabled)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectUserService(method *client.Method, option *option.OptionService) *ProjectUserService {
	return &ProjectUserService{
		method: method,

		Option: newProjectUserOptionService(option),
	}
}

func newProjectUserOptionService(option *option.OptionService) *ProjectUserOptionService {
	return &ProjectUserOptionService{
		base: option,
	}
}
