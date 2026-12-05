// Package project implements the Backlog Project API service.
package project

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

var validUserListOptions = []option.APIParamOptionType{
	option.ParamExcludeGroupMembers,
}

// UserService handles project user-related Backlog API calls.
type UserService struct {
	method *client.Method
}

func getUserList(ctx context.Context, m *client.Method, spath string, query url.Values) ([]*model.User, error) {
	resp, err := m.Get(ctx, spath, query)
	if err != nil {
		return nil, err
	}
	v := []*model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}
	return v, nil
}

func addUser(ctx context.Context, m *client.Method, spath string, userID int) (*model.User, error) {
	form := url.Values{}
	form.Set("userId", strconv.Itoa(userID))
	resp, err := m.Post(ctx, spath, form)
	if err != nil {
		return nil, err
	}
	v := model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

func deleteUser(ctx context.Context, m *client.Method, spath string, userID int) (*model.User, error) {
	form := url.Values{}
	form.Set("userId", strconv.Itoa(userID))
	resp, err := m.Delete(ctx, spath, form)
	if err != nil {
		return nil, err
	}
	v := model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// List returns a list of users in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-user-list
func (s *UserService) List(ctx context.Context, projectIDOrKey string, opts ...*option.APIParamOption) ([]*model.User, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, validUserListOptions, opts...)); err != nil {
		return nil, err
	}

	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return getUserList(ctx, s.method, spath, query)
}

// Add adds a user to the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project-user
func (s *UserService) Add(ctx context.Context, projectIDOrKey string, userID int) (*model.User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, ves
	}
	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return addUser(ctx, s.method, spath, userID)
}

// Remove removes a user from the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project-user
func (s *UserService) Remove(ctx context.Context, projectIDOrKey string, userID int) (*model.User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, ves
	}
	spath := client.PathJoin("projects", projectIDOrKey, "users")
	return deleteUser(ctx, s.method, spath, userID)
}

// AddAdmin adds a user as an administrator of the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project-administrator
func (s *UserService) AddAdmin(ctx context.Context, projectIDOrKey string, userID int) (*model.User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, ves
	}
	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return addUser(ctx, s.method, spath, userID)
}

// Admins returns a list of project administrators.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-project-administrators
func (s *UserService) Admins(ctx context.Context, projectIDOrKey string) ([]*model.User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, ves
	}
	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return getUserList(ctx, s.method, spath, nil)
}

// RemoveAdmin removes a user from the project administrators.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project-administrator
func (s *UserService) RemoveAdmin(ctx context.Context, projectIDOrKey string, userID int) (*model.User, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, ves
	}
	spath := client.PathJoin("projects", projectIDOrKey, "administrators")
	return deleteUser(ctx, s.method, spath, userID)
}

// NewUserService returns a *UserService that sends requests through method.
func NewUserService(method *client.Method) *UserService {
	return &UserService{method: method}
}
