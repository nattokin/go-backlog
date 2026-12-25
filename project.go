package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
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
	TextFormattingRule                TextFormattingRule
	Archived                          bool
	UseResolvedForChart               bool
	UseWiki                           bool
	UseDocument                       bool
	UseFileSharing                    bool
	UseWikiTreeView                   bool
	UseGit                            bool
	UseOriginalImageSizeAtWiki        bool
	DisplayOrder                      int
	UseDevAttributes                  bool
	GrandchildIssueEnabled            bool
}

// ──────────────────────────────────────────────────────────────
//  ProjectService
// ──────────────────────────────────────────────────────────────

var projectListValidTypes = []option.ParamType{
	option.ParamAll,
	option.ParamArchived,
}

var projectCreateValidTypes = []option.ParamType{
	option.ParamChartEnabled,
	option.ParamSubtaskingEnabled,
	option.ParamProjectLeaderCanEditProjectLeader,
	option.ParamTextFormattingRule,
	option.ParamGrandchildIssueEnabled,
	option.ParamUseDevAttributes,
	option.ParamUseDocument,
	option.ParamUseFileSharing,
	option.ParamUseGit,
	option.ParamUseOriginalImageSizeAtWiki,
	option.ParamUseResolvedForChart,
	option.ParamUseWikiTreeView,
}

var projectUpdateValidTypes = []option.ParamType{
	option.ParamKey,
	option.ParamName,
	option.ParamChartEnabled,
	option.ParamSubtaskingEnabled,
	option.ParamProjectLeaderCanEditProjectLeader,
	option.ParamTextFormattingRule,
	option.ParamArchived,
	option.ParamGrandchildIssueEnabled,
	option.ParamUseDevAttributes,
	option.ParamUseDocument,
	option.ParamUseFileSharing,
	option.ParamUseGit,
	option.ParamUseOriginalImageSizeAtWiki,
	option.ParamUseResolvedForChart,
	option.ParamUseWiki,
	option.ParamUseWikiTreeView,
}

// ProjectService handles communication with the project-related methods of the Backlog API.
type ProjectService struct {
	method *client.Method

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
	// Team provides access to project team-related API endpoints.
	Team *ProjectTeamService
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
// This method supports the following options returned by methods in
// [ProjectOptionService]:
//   - [ProjectOptionService.WithAll]
//   - [ProjectOptionService.WithArchived]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-list/
func (s *ProjectService) List(ctx context.Context, opts ...RequestOption) ([]*Project, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, projectListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "projects", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Project{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return projectsFromModel(v), nil
}

// One returns one of the projects searched by ID or key.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project/
func (s *ProjectService) One(ctx context.Context, projectIDOrKey string, opts ...RequestOption) (*Project, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey)
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Project{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return projectFromModel(&v), nil
}

// Create creates a new project.
//
// Only administrators can use this method.
//
// This method supports the following options returned by methods in
// [ProjectOptionService]:
//   - [ProjectOptionService.WithChartEnabled]
//   - [ProjectOptionService.WithGrandchildIssueEnabled]
//   - [ProjectOptionService.WithProjectLeaderCanEditProjectLeader]
//   - [ProjectOptionService.WithSubtaskingEnabled]
//   - [ProjectOptionService.WithTextFormattingRule]
//   - [ProjectOptionService.WithUseDevAttributes]
//   - [ProjectOptionService.WithUseDocument]
//   - [ProjectOptionService.WithUseFileSharing]
//   - [ProjectOptionService.WithUseGit]
//   - [ProjectOptionService.WithUseOriginalImageSizeAtWiki]
//   - [ProjectOptionService.WithUseResolvedForChart]
//   - [ProjectOptionService.WithUseWikiTreeView]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-project/
func (s *ProjectService) Create(ctx context.Context, key, name string, opts ...RequestOption) (*Project, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithKey("key", key), option.WithName("name", name)}
	var cfg option.CallConfig
	if err := option.Apply(form, &cfg, projectCreateValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Post(ctx, "projects", form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Project{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return projectFromModel(&v), nil
}

// Update updates a project.
//
// Only administrators and project administrators can use this method.
//
// At least one option that sets a parameter is required.
//
// This method supports the following options returned by methods in
// [ProjectOptionService]:
//   - [ProjectOptionService.WithArchived]
//   - [ProjectOptionService.WithChartEnabled]
//   - [ProjectOptionService.WithGrandchildIssueEnabled]
//   - [ProjectOptionService.WithKey]
//   - [ProjectOptionService.WithName]
//   - [ProjectOptionService.WithProjectLeaderCanEditProjectLeader]
//   - [ProjectOptionService.WithSubtaskingEnabled]
//   - [ProjectOptionService.WithTextFormattingRule]
//   - [ProjectOptionService.WithUseDevAttributes]
//   - [ProjectOptionService.WithUseDocument]
//   - [ProjectOptionService.WithUseFileSharing]
//   - [ProjectOptionService.WithUseGit]
//   - [ProjectOptionService.WithUseOriginalImageSizeAtWiki]
//   - [ProjectOptionService.WithUseResolvedForChart]
//   - [ProjectOptionService.WithUseWiki]
//   - [ProjectOptionService.WithUseWikiTreeView]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-project/
func (s *ProjectService) Update(ctx context.Context, projectIDOrKey string, opt RequestOption, opts ...RequestOption) (*Project, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.ApplyRequired(form, &cfg, projectUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey)
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Project{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return projectFromModel(&v), nil
}

// Delete deletes a project.
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-project/
func (s *ProjectService) Delete(ctx context.Context, projectIDOrKey string, opts ...RequestOption) (*Project, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey)
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Project{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return projectFromModel(&v), nil
}

// DiskUsage returns information about the disk usage of your project.
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-disk-usage/
func (s *ProjectService) DiskUsage(ctx context.Context, projectIDOrKey string, opts ...RequestOption) (*ProjectDiskUsage, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "diskUsage")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.ProjectDiskUsage{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return projectDiskUsageFromModel(&v), nil
}

// Icon returns the icon image of a project.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-icon/
func (s *ProjectService) Icon(ctx context.Context, projectIDOrKey string, opts ...RequestOption) (*FileData, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "image")
	resp, err := s.method.Download(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v, err := client.DownloadResponse(resp)
	return fileDataFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  ProjectOptionService
// ──────────────────────────────────────────────────────────────

// ProjectOptionService provides the option builders for the methods of
// ProjectService.
type ProjectOptionService struct{}

// WithAll sets whether to list all the projects of the space (true) or only the
// projects that the user has joined (false). It applies only to administrators.
// The API uses false if this option is not passed.
func (s *ProjectOptionService) WithAll(enabled bool) RequestOption {
	return &requestOption{opt: option.WithAll(enabled).SetName("WithAll")}
}

// WithArchived has a different meaning for each method:
//   - [ProjectService.List] returns only archived projects (true) or only
//     unarchived projects (false). It returns both if this option is not passed.
//   - [ProjectService.Update] sets whether the project is archived.
func (s *ProjectOptionService) WithArchived(enabled bool) RequestOption {
	return &requestOption{opt: option.WithArchived(enabled).SetName("WithArchived")}
}

// WithChartEnabled sets whether the project uses a chart.
func (s *ProjectOptionService) WithChartEnabled(enabled bool) RequestOption {
	return &requestOption{opt: option.WithChartEnabled(enabled).SetName("WithChartEnabled")}
}

// WithGrandchildIssueEnabled sets whether issues can have a third level of subtasks
// (grandchild issues). It takes effect only when subtasking is enabled.
func (s *ProjectOptionService) WithGrandchildIssueEnabled(enabled bool) RequestOption {
	return &requestOption{opt: option.WithGrandchildIssueEnabled(enabled).SetName("WithGrandchildIssueEnabled")}
}

// WithKey sets the project key.
func (s *ProjectOptionService) WithKey(key string) RequestOption {
	return &requestOption{opt: option.WithKey("key", key).SetName("WithKey")}
}

// WithName sets the project name.
func (s *ProjectOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: option.WithName("name", name).SetName("WithName")}
}

// WithProjectLeaderCanEditProjectLeader sets whether a project leader can edit other project leaders.
func (s *ProjectOptionService) WithProjectLeaderCanEditProjectLeader(enabled bool) RequestOption {
	return &requestOption{opt: option.WithProjectLeaderCanEditProjectLeader(enabled).SetName("WithProjectLeaderCanEditProjectLeader")}
}

// WithSubtaskingEnabled sets whether subtasking is enabled.
func (s *ProjectOptionService) WithSubtaskingEnabled(enabled bool) RequestOption {
	return &requestOption{opt: option.WithSubtaskingEnabled(enabled).SetName("WithSubtaskingEnabled")}
}

// WithTextFormattingRule sets the text formatting rule.
// Use the [TextFormattingRule] constants; other non-empty values are sent to the API as is.
func (s *ProjectOptionService) WithTextFormattingRule(format TextFormattingRule) RequestOption {
	return &requestOption{opt: option.WithTextFormattingRule("format", string(format)).SetName("WithTextFormattingRule")}
}

// WithUseDevAttributes sets whether issues have the priority, version and
// milestone attributes.
func (s *ProjectOptionService) WithUseDevAttributes(enabled bool) RequestOption {
	return &requestOption{opt: option.WithUseDevAttributes(enabled).SetName("WithUseDevAttributes")}
}

// WithUseDocument sets whether the project uses documents.
func (s *ProjectOptionService) WithUseDocument(enabled bool) RequestOption {
	return &requestOption{opt: option.WithUseDocument(enabled).SetName("WithUseDocument")}
}

// WithUseFileSharing sets whether the project uses shared files.
func (s *ProjectOptionService) WithUseFileSharing(enabled bool) RequestOption {
	return &requestOption{opt: option.WithUseFileSharing(enabled).SetName("WithUseFileSharing")}
}

// WithUseGit sets whether the project uses Git.
func (s *ProjectOptionService) WithUseGit(enabled bool) RequestOption {
	return &requestOption{opt: option.WithUseGit(enabled).SetName("WithUseGit")}
}

// WithUseOriginalImageSizeAtWiki sets whether images in Wiki pages are displayed in
// their original size.
func (s *ProjectOptionService) WithUseOriginalImageSizeAtWiki(enabled bool) RequestOption {
	return &requestOption{opt: option.WithUseOriginalImageSizeAtWiki(enabled).SetName("WithUseOriginalImageSizeAtWiki")}
}

// WithUseResolvedForChart sets whether the chart counts issues in the Resolved
// status, or in a status after it, as closed.
func (s *ProjectOptionService) WithUseResolvedForChart(enabled bool) RequestOption {
	return &requestOption{opt: option.WithUseResolvedForChart(enabled).SetName("WithUseResolvedForChart")}
}

// WithUseWiki sets whether the project uses the Wiki.
//
// Only [ProjectService.Update] supports it, because the API ignores it when
// creating a project.
func (s *ProjectOptionService) WithUseWiki(enabled bool) RequestOption {
	return &requestOption{opt: option.WithUseWiki(enabled).SetName("WithUseWiki")}
}

// WithUseWikiTreeView sets whether the Wiki pages are displayed as a tree.
func (s *ProjectOptionService) WithUseWikiTreeView(enabled bool) RequestOption {
	return &requestOption{opt: option.WithUseWikiTreeView(enabled).SetName("WithUseWikiTreeView")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectService(method *client.Method) *ProjectService {
	return &ProjectService{
		method: method,

		Activity:    newProjectActivityService(method),
		Category:    newProjectCategoryService(method),
		CustomField: newProjectCustomFieldService(method),
		IssueType:   newProjectIssueTypeService(method),
		Status:      newProjectStatusService(method),
		Team:        newProjectTeamService(method),
		User:        newProjectUserService(method),
		SharedFile:  newProjectSharedFileService(method),
		Webhook:     newProjectWebhookService(method),
		Version:     newProjectVersionService(method),
		Option:      newProjectOptionService(),
	}
}

func newProjectOptionService() *ProjectOptionService {
	return &ProjectOptionService{}
}
