package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  Project models
// ──────────────────────────────────────────────────────────────

// Project represents a project in Backlog.
type Project struct {
	ID                                int
	ProjectKey                        string
	Name                              string
	ChartEnabled                      bool
	SubtaskingEnabled                 bool
	ProjectLeaderCanEditProjectLeader bool
	TextFormattingRule                Format
	Archived                          bool
	UseResolvedForChart               bool
	UseWiki                           bool
	UseFileSharing                    bool
	UseWikiTreeView                   bool
	UseSubversion                     bool
	UseGit                            bool
	UseOriginalImageSizeAtWiki        bool
	DisplayOrder                      int
	UseDevAttributes                  bool
	GrandchildIssueEnabled            bool
}

// ──────────────────────────────────────────────────────────────
//  ProjectService
// ──────────────────────────────────────────────────────────────

// ProjectService handles communication with the project-related methods of the Backlog API.
type ProjectService struct {
	base *project.Service

	// Activity provides access to project activity-related API endpoints.
	Activity *ProjectActivityService
	// Category provides access to project category-related API endpoints.
	Category *ProjectCategoryService
	// CustomField provides access to project custom field-related API endpoints.
	CustomField *ProjectCustomFieldService
	// IssueType provides access to project issue type-related API endpoints.
	IssueType *ProjectIssueTypeService
	// Status provides access to project status-related API endpoints.
	Status *ProjectStatusService
	// User provides access to project user-related API endpoints.
	User *ProjectUserService
	// SharedFile provides access to project shared file-related API endpoints.
	SharedFile *ProjectSharedFileService
	// Webhook provides access to project webhook-related API endpoints.
	Webhook *ProjectWebhookService
	// Version provides access to project version-related API endpoints.
	Version *ProjectVersionService

	// Option provides the options accepted by [ProjectService] methods.
	Option *ProjectOptionService
}

// List returns a list of projects.
//
// This method supports options returned by methods in [ProjectOptionService],
// such as:
//   - [ProjectOptionService.WithAll]
//   - [ProjectOptionService.WithArchived]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-list
func (s *ProjectService) List(ctx context.Context, opts ...RequestOption) ([]*Project, error) {
	v, err := s.base.List(ctx, toInnerOptions(opts)...)
	return projectsFromModel(v), convertError(err)
}

// One returns one of the projects searched by ID or key.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project
func (s *ProjectService) One(ctx context.Context, projectIDOrKey string) (*Project, error) {
	v, err := s.base.One(ctx, projectIDOrKey)
	return projectFromModel(v), convertError(err)
}

// Create creates a new project.
//
// This method supports options returned by methods in [ProjectOptionService],
// such as:
//   - [ProjectOptionService.WithChartEnabled]
//   - [ProjectOptionService.WithGrandchildIssueEnabled]
//   - [ProjectOptionService.WithProjectLeaderCanEditProjectLeader]
//   - [ProjectOptionService.WithSubtaskingEnabled]
//   - [ProjectOptionService.WithTextFormattingRule]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project
func (s *ProjectService) Create(ctx context.Context, key, name string, opts ...RequestOption) (*Project, error) {
	v, err := s.base.Create(ctx, key, name, toInnerOptions(opts)...)
	return projectFromModel(v), convertError(err)
}

// Update updates a project.
//
// At least one option is required. This method supports options returned by
// methods in [ProjectOptionService], such as:
//   - [ProjectOptionService.WithArchived]
//   - [ProjectOptionService.WithChartEnabled]
//   - [ProjectOptionService.WithGrandchildIssueEnabled]
//   - [ProjectOptionService.WithKey]
//   - [ProjectOptionService.WithName]
//   - [ProjectOptionService.WithProjectLeaderCanEditProjectLeader]
//   - [ProjectOptionService.WithSubtaskingEnabled]
//   - [ProjectOptionService.WithTextFormattingRule]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-project
func (s *ProjectService) Update(ctx context.Context, projectIDOrKey string, option RequestOption, opts ...RequestOption) (*Project, error) {
	v, err := s.base.Update(ctx, projectIDOrKey, toInnerOption(option), toInnerOptions(opts)...)
	return projectFromModel(v), convertError(err)
}

// Delete deletes a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project
func (s *ProjectService) Delete(ctx context.Context, projectIDOrKey string) (*Project, error) {
	v, err := s.base.Delete(ctx, projectIDOrKey)
	return projectFromModel(v), convertError(err)
}

// DiskUsage returns information about the disk usage of your project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-disk-usage
func (s *ProjectService) DiskUsage(ctx context.Context, projectIDOrKey string) (*DiskUsageProject, error) {
	v, err := s.base.DiskUsage(ctx, projectIDOrKey)
	return diskUsageProjectFromModel(v), convertError(err)
}

// Icon returns the icon image of a project.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-icon
func (s *ProjectService) Icon(ctx context.Context, projectIDOrKey string) (*FileData, error) {
	v, err := s.base.Icon(ctx, projectIDOrKey)
	return fileDataFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  ProjectOptionService
// ──────────────────────────────────────────────────────────────

// ProjectOptionService provides a domain-specific set of option builders
// for operations within the ProjectService.
type ProjectOptionService struct {
	base *option.OptionService
}

// WithAll sets whether to include all projects.
func (s *ProjectOptionService) WithAll(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithAll(enabled)}
}

// WithArchived sets whether to include archived projects.
func (s *ProjectOptionService) WithArchived(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithArchived(enabled)}
}

// WithChartEnabled sets whether the project uses a chart.
func (s *ProjectOptionService) WithChartEnabled(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithChartEnabled(enabled)}
}

// WithGrandchildIssueEnabled sets whether issues can have a third level of subtasks
// (grandchild issues). It takes effect only when subtasking is enabled.
func (s *ProjectOptionService) WithGrandchildIssueEnabled(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithGrandchildIssueEnabled(enabled)}
}

// WithKey sets the project key.
func (s *ProjectOptionService) WithKey(key string) RequestOption {
	return &requestOption{opt: s.base.WithKey(key)}
}

// WithName sets the project name.
func (s *ProjectOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: s.base.WithName(name)}
}

// WithProjectLeaderCanEditProjectLeader sets whether a project leader can edit other project leaders.
func (s *ProjectOptionService) WithProjectLeaderCanEditProjectLeader(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithProjectLeaderCanEditProjectLeader(enabled)}
}

// WithSubtaskingEnabled sets whether subtasking is enabled.
func (s *ProjectOptionService) WithSubtaskingEnabled(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithSubtaskingEnabled(enabled)}
}

// WithTextFormattingRule sets the text formatting rule.
// Use the [Format] constants; other non-empty values are sent to the API as is.
func (s *ProjectOptionService) WithTextFormattingRule(format Format) RequestOption {
	return &requestOption{opt: s.base.WithTextFormattingRule(string(format))}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectService(method *client.Method, option *option.OptionService) *ProjectService {
	return &ProjectService{
		base:        project.NewService(method),
		Activity:    newProjectActivityService(method, option),
		Category:    newProjectCategoryService(method),
		CustomField: newProjectCustomFieldService(method, option),
		IssueType:   newProjectIssueTypeService(method, option),
		Status:      newProjectStatusService(method, option),
		User:        newProjectUserService(method, option),
		SharedFile:  newProjectSharedFileService(method, option),
		Webhook:     newProjectWebhookService(method, option),
		Version:     newProjectVersionService(method, option),
		Option:      newProjectOptionService(option),
	}
}

func newProjectOptionService(option *option.OptionService) *ProjectOptionService {
	return &ProjectOptionService{
		base: option,
	}
}

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

func projectFromModel(m *model.Project) *Project {
	if m == nil {
		return nil
	}
	return &Project{
		ID:                                m.ID,
		ProjectKey:                        m.ProjectKey,
		Name:                              m.Name,
		ChartEnabled:                      m.ChartEnabled,
		SubtaskingEnabled:                 m.SubtaskingEnabled,
		ProjectLeaderCanEditProjectLeader: m.ProjectLeaderCanEditProjectLeader,
		TextFormattingRule:                Format(m.TextFormattingRule),
		Archived:                          m.Archived,
		UseResolvedForChart:               m.UseResolvedForChart,
		UseWiki:                           m.UseWiki,
		UseFileSharing:                    m.UseFileSharing,
		UseWikiTreeView:                   m.UseWikiTreeView,
		UseSubversion:                     m.UseSubversion,
		UseGit:                            m.UseGit,
		UseOriginalImageSizeAtWiki:        m.UseOriginalImageSizeAtWiki,
		DisplayOrder:                      m.DisplayOrder,
		UseDevAttributes:                  m.UseDevAttributes,
		GrandchildIssueEnabled:            m.GrandchildIssueEnabled,
	}
}

func projectsFromModel(ms []*model.Project) []*Project {
	if ms == nil {
		return nil
	}

	result := make([]*Project, len(ms))
	for i, v := range ms {
		result[i] = projectFromModel(v)
	}
	return result
}
