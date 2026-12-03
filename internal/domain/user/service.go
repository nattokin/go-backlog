// Package user implements the Backlog User API service.
package user

import (
	"context"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// getUser is a shared helper that fetches a single user from the given spath.
func getUser(ctx context.Context, m *client.Method, spath string) (*model.User, error) {
	resp, err := m.Get(ctx, spath, nil)
	if err != nil {
		return nil, err
	}

	v := model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return &v, nil
}

// Service handles user-related Backlog API calls.
type Service struct {
	method *client.Method
}

// List returns a list of all users in the space.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-list
func (s *Service) List(ctx context.Context) ([]*model.User, error) {
	resp, err := s.method.Get(ctx, "users", nil)
	if err != nil {
		return nil, err
	}

	v := []*model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return v, nil
}

// One returns a single user by ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user
func (s *Service) One(ctx context.Context, userID int) (*model.User, error) {
	var ves validation.Errors
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, ves
	}

	spath := client.PathJoin("users", strconv.Itoa(userID))
	return getUser(ctx, s.method, spath)
}

// Me returns the currently authenticated user.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-own-user
func (s *Service) Me(ctx context.Context) (*model.User, error) {
	return getUser(ctx, s.method, "users/myself")
}

// Icon downloads the icon image of the user.
// The caller is responsible for closing FileData.Body after use.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-icon
func (s *Service) Icon(ctx context.Context, userID int) (*model.FileData, error) {
	var ves validation.Errors
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, ves
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "icon")
	resp, err := s.method.Download(ctx, spath, nil)
	if err != nil {
		return nil, err
	}

	return client.DownloadResponse(resp)
}

// NewService returns a *Service that sends requests through method.
func NewService(method *client.Method) *Service {
	return &Service{
		method: method,
	}
}
