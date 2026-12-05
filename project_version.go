package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  ProjectVersionService
// ──────────────────────────────────────────────────────────────

// ProjectVersionService handles communication with the project version/milestone-related methods of the Backlog API.
type ProjectVersionService struct {
	base *project.VersionService
	// Option provides the options accepted by [ProjectVersionService] methods.
	Option *ProjectVersionOptionService
}

// List returns a list of versions/milestones in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-version-milestone-list/
func (s *ProjectVersionService) List(ctx context.Context, projectIDOrKey string) ([]*Version, error) {
	v, err := s.base.List(ctx, projectIDOrKey)
	return versionsFromModel(v), convertError(err)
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
	v, err := s.base.Add(ctx, projectIDOrKey, name, toInnerOptions(opts)...)
	return versionFromModel(v), convertError(err)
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
func (s *ProjectVersionService) Update(ctx context.Context, projectIDOrKey string, versionID int, option RequestOption, opts ...RequestOption) (*Version, error) {
	v, err := s.base.Update(ctx, projectIDOrKey, versionID, toInnerOption(option), toInnerOptions(opts)...)
	return versionFromModel(v), convertError(err)
}

// Delete deletes a version/milestone.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-version/
func (s *ProjectVersionService) Delete(ctx context.Context, projectIDOrKey string, versionID int) (*Version, error) {
	v, err := s.base.Delete(ctx, projectIDOrKey, versionID)
	return versionFromModel(v), convertError(err)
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
		base:   project.NewVersionService(method),
		Option: newVersionOptionService(option),
	}
}

func newVersionOptionService(option *option.OptionService) *ProjectVersionOptionService {
	return &ProjectVersionOptionService{base: option}
}
