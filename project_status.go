package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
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

// ProjectStatusService handles communication with the project status-related methods of the Backlog API.
type ProjectStatusService struct {
	base *project.StatusService
	// Option provides the options accepted by [ProjectStatusService] methods.
	Option *ProjectStatusOptionService
}

// List returns a list of statuses in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-status-list-of-project
func (s *ProjectStatusService) List(ctx context.Context, projectIDOrKey string) ([]*Status, error) {
	v, err := s.base.List(ctx, projectIDOrKey)
	return statusesFromModel(v), convertError(err)
}

// Create creates a new status in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-status
func (s *ProjectStatusService) Create(ctx context.Context, projectIDOrKey, name, color string) (*Status, error) {
	v, err := s.base.Create(ctx, projectIDOrKey, name, color)
	return statusFromModel(v), convertError(err)
}

// Update updates a status in a project.
//
// At least one option is required. This method supports options returned by
// methods in [ProjectStatusOptionService], such as:
//   - [ProjectStatusOptionService.WithColor]
//   - [ProjectStatusOptionService.WithName]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-status
func (s *ProjectStatusService) Update(ctx context.Context, projectIDOrKey string, statusID int, option RequestOption, opts ...RequestOption) (*Status, error) {
	v, err := s.base.Update(ctx, projectIDOrKey, statusID, toInnerOption(option), toInnerOptions(opts)...)
	return statusFromModel(v), convertError(err)
}

// Delete deletes a status from a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-status
func (s *ProjectStatusService) Delete(ctx context.Context, projectIDOrKey string, statusID, substituteStatusID int) (*Status, error) {
	v, err := s.base.Delete(ctx, projectIDOrKey, statusID, substituteStatusID)
	return statusFromModel(v), convertError(err)
}

// UpdateOrder updates the display order of statuses in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-order-of-status
func (s *ProjectStatusService) UpdateOrder(ctx context.Context, projectIDOrKey string, statusIDs []int) ([]*Status, error) {
	v, err := s.base.UpdateOrder(ctx, projectIDOrKey, statusIDs)
	return statusesFromModel(v), convertError(err)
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
		base:   project.NewStatusService(method),
		Option: newProjectStatusOptionService(option),
	}
}

func newProjectStatusOptionService(option *option.OptionService) *ProjectStatusOptionService {
	return &ProjectStatusOptionService{base: option}
}
