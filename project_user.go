package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  ProjectUserService
// ──────────────────────────────────────────────────────────────

// ProjectUserService handles communication with the project user-related methods of the Backlog API.
type ProjectUserService struct {
	base *project.UserService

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
	v, err := s.base.List(ctx, projectIDOrKey, toInnerOptions(opts)...)
	return usersFromModel(v), convertError(err)
}

// Add adds a user to the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project-user
func (s *ProjectUserService) Add(ctx context.Context, projectIDOrKey string, userID int) (*User, error) {
	v, err := s.base.Add(ctx, projectIDOrKey, userID)
	return userFromModel(v), convertError(err)
}

// Remove removes a user from the project.
// The user itself is not deleted from the space.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project-user
func (s *ProjectUserService) Remove(ctx context.Context, projectIDOrKey string, userID int) (*User, error) {
	v, err := s.base.Remove(ctx, projectIDOrKey, userID)
	return userFromModel(v), convertError(err)
}

// AddAdmin adds an admin user to the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project-administrator
func (s *ProjectUserService) AddAdmin(ctx context.Context, projectIDOrKey string, userID int) (*User, error) {
	v, err := s.base.AddAdmin(ctx, projectIDOrKey, userID)
	return userFromModel(v), convertError(err)
}

// Admins returns a list of all admin users in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-project-administrators
func (s *ProjectUserService) Admins(ctx context.Context, projectIDOrKey string) ([]*User, error) {
	v, err := s.base.Admins(ctx, projectIDOrKey)
	return usersFromModel(v), convertError(err)
}

// RemoveAdmin removes the project administrator role from a user.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project-administrator
func (s *ProjectUserService) RemoveAdmin(ctx context.Context, projectIDOrKey string, userID int) (*User, error) {
	v, err := s.base.RemoveAdmin(ctx, projectIDOrKey, userID)
	return userFromModel(v), convertError(err)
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
		base:   project.NewUserService(method),
		Option: newProjectUserOptionService(option),
	}
}

func newProjectUserOptionService(option *option.OptionService) *ProjectUserOptionService {
	return &ProjectUserOptionService{
		base: option,
	}
}
