package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  Category models
// ──────────────────────────────────────────────────────────────

// Category represents a project category.
type Category struct {
	ID           int
	Name         string
	DisplayOrder int

	ProjectID int
}

// ──────────────────────────────────────────────────────────────
//  ProjectCategoryService
// ──────────────────────────────────────────────────────────────

// ProjectCategoryService handles communication with the project category-related methods of the Backlog API.
type ProjectCategoryService struct {
	base *project.CategoryService
}

// List returns a list of categories in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-category-list
func (s *ProjectCategoryService) List(ctx context.Context, projectIDOrKey string) ([]*Category, error) {
	v, err := s.base.List(ctx, projectIDOrKey)
	return categoriesFromModel(v), convertError(err)
}

// Create creates a new category in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-category
func (s *ProjectCategoryService) Create(ctx context.Context, projectIDOrKey string, name string) (*Category, error) {
	v, err := s.base.Create(ctx, projectIDOrKey, name)
	return categoryFromModel(v), convertError(err)
}

// Update updates a category in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-category
func (s *ProjectCategoryService) Update(ctx context.Context, projectIDOrKey string, categoryID int, name string) (*Category, error) {
	v, err := s.base.Update(ctx, projectIDOrKey, categoryID, name)
	return categoryFromModel(v), convertError(err)
}

// Delete deletes a category from a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-category
func (s *ProjectCategoryService) Delete(ctx context.Context, projectIDOrKey string, categoryID int) (*Category, error) {
	v, err := s.base.Delete(ctx, projectIDOrKey, categoryID)
	return categoryFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  ProjectSharedFileService
// ──────────────────────────────────────────────────────────────

// ProjectSharedFileService handles communication with the project shared-file-related methods of the Backlog API.
type ProjectSharedFileService struct {
	base *project.SharedFileService

	// Option provides the options accepted by [ProjectSharedFileService] methods.
	Option *ProjectSharedFileOptionService
}

// List returns a list of shared files in the directory of the project.
//
// dirPath is the directory path shown in the project's file tree, e.g. "/design/".
// Use "/" to list the project root. The path is always sent with a trailing
// slash, so "/design" and "/design/" are equivalent.
//
// This method supports options returned by methods in [ProjectSharedFileOptionService],
// such as:
//   - [ProjectSharedFileOptionService.WithCount]
//   - [ProjectSharedFileOptionService.WithOffset]
//   - [ProjectSharedFileOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files
func (s *ProjectSharedFileService) List(ctx context.Context, projectIDOrKey, dirPath string, opts ...RequestOption) ([]*SharedFile, error) {
	v, err := s.base.List(ctx, projectIDOrKey, dirPath, toInnerOptions(opts)...)
	return sharedFilesFromModel(v), convertError(err)
}

// Download downloads a shared file from the project.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-file
func (s *ProjectSharedFileService) Download(ctx context.Context, projectIDOrKey string, sharedFileID int) (*FileData, error) {
	v, err := s.base.Download(ctx, projectIDOrKey, sharedFileID)
	return fileDataFromModel(v), convertError(err)
}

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
//  ProjectSharedFileOptionService
// ──────────────────────────────────────────────────────────────

// ProjectSharedFileOptionService provides a domain-specific set of option builders
// for operations within the ProjectSharedFileService.
type ProjectSharedFileOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of shared files to retrieve (1-1000).
func (s *ProjectSharedFileOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithSharedFileCount(count)}
}

// WithOffset sets the number of shared files to skip.
func (s *ProjectSharedFileOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: s.base.WithOffset(offset)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *ProjectSharedFileOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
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

func newProjectCategoryService(method *client.Method) *ProjectCategoryService {
	return &ProjectCategoryService{
		base: project.NewCategoryService(method),
	}
}

func newProjectSharedFileService(method *client.Method, option *option.OptionService) *ProjectSharedFileService {
	return &ProjectSharedFileService{
		base:   project.NewSharedFileService(method),
		Option: newProjectSharedFileOptionService(option),
	}
}

func newProjectUserService(method *client.Method, option *option.OptionService) *ProjectUserService {
	return &ProjectUserService{
		base:   project.NewUserService(method),
		Option: newProjectUserOptionService(option),
	}
}

func newProjectSharedFileOptionService(option *option.OptionService) *ProjectSharedFileOptionService {
	return &ProjectSharedFileOptionService{
		base: option,
	}
}

func newProjectUserOptionService(option *option.OptionService) *ProjectUserOptionService {
	return &ProjectUserOptionService{
		base: option,
	}
}

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

func categoryFromModel(m *model.Category) *Category {
	if m == nil {
		return nil
	}
	return &Category{
		ID:           m.ID,
		Name:         m.Name,
		DisplayOrder: m.DisplayOrder,

		ProjectID: m.ProjectID,
	}
}

func categoriesFromModel(ms []*model.Category) []*Category {
	if ms == nil {
		return nil
	}
	result := make([]*Category, len(ms))
	for i, v := range ms {
		result[i] = categoryFromModel(v)
	}
	return result
}
