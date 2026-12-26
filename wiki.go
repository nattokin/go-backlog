package backlog

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  Wiki models
// ──────────────────────────────────────────────────────────────

// Wiki represents a wiki page in a project.
type Wiki struct {
	ID          int
	ProjectID   int
	Name        string
	Content     string
	Tags        []*WikiTag
	Attachments []*Attachment
	SharedFiles []*SharedFile
	Stars       []*Star
	// Migration is set once the migration of the project's wiki to documents has
	// started, and is nil before that. The official documentation does not
	// describe it.
	Migration   *WikiMigration
	CreatedUser *User
	Created     time.Time
	UpdatedUser *User
	Updated     time.Time
}

// WikiMigration represents the migration of a wiki page to a document.
type WikiMigration struct {
	// DocumentID is the ID of the document that the page is migrated to. It can
	// be passed to [DocumentService.One].
	DocumentID string
	// Status is the status of the migration of the page.
	Status WikiMigrationStatus
}

// ──────────────────────────────────────────────────────────────
//  WikiService
// ──────────────────────────────────────────────────────────────

var wikiListValidTypes = []option.ParamType{
	option.ParamKeyword,
}

var wikiCreateValidTypes = []option.ParamType{
	option.ParamMailNotify,
}

var wikiUpdateValidTypes = []option.ParamType{
	option.ParamName,
	option.ParamContent,
	option.ParamMailNotify,
}

var wikiDeleteValidTypes = []option.ParamType{
	option.ParamMailNotify,
}

// WikiService handles communication with the wiki-related methods of the Backlog API.
type WikiService struct {
	method *client.Method

	// Attachment provides access to wiki attachment-related API endpoints.
	Attachment *WikiAttachmentService
	// History provides access to wiki history-related API endpoints.
	History *WikiHistoryService
	// SharedFile provides access to wiki shared file-related API endpoints.
	SharedFile *WikiSharedFileService
	// Star provides access to wiki star-related API endpoints.
	Star *WikiStarService

	// Option provides the options accepted by [WikiService] methods.
	Option *WikiOptionService
}

// List returns a list of all wiki pages in the project.
//
// This method supports the following options returned by methods in
// [WikiOptionService]:
//   - [WikiOptionService.WithKeyword]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-list/
func (s *WikiService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*Wiki, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, wikiListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	query.Set("projectIdOrKey", projectIDOrKey)

	resp, err := s.method.Get(ctx, "wikis", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Wiki{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return wikisFromModel(v), nil
}

// Count returns the number of wiki pages in the project.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-wiki-page/
func (s *WikiService) Count(ctx context.Context, projectIDOrKey string, opts ...RequestOption) (int, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	query.Set("projectIdOrKey", projectIDOrKey)

	resp, err := s.method.Get(ctx, "wikis/count", query, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// Tags returns a list of tags used in the project's wiki pages.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-tag-list/
func (s *WikiService) Tags(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*WikiTag, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	query.Set("projectIdOrKey", projectIDOrKey)

	resp, err := s.method.Get(ctx, "wikis/tags", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Tag{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return wikiTagsFromModel(v), nil
}

// One returns a wiki page.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page/
func (s *WikiService) One(ctx context.Context, wikiID int, opts ...RequestOption) (*Wiki, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID))
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Wiki{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return wikiFromModel(&v), nil
}

// Create creates a new wiki page.
//
// This method supports the following options returned by methods in
// [WikiOptionService]:
//   - [WikiOptionService.WithMailNotify]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-wiki-page/
func (s *WikiService) Create(ctx context.Context, projectID int, name, content string, opts ...RequestOption) (*Wiki, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithName("name", name), option.WithContent("content", content)}

	var ves validation.Errors
	if ve := validation.ProjectID(projectID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, wikiCreateValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("projectId", strconv.Itoa(projectID))

	resp, err := s.method.Post(ctx, "wikis", form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Wiki{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return wikiFromModel(&v), nil
}

// Update updates a wiki page.
//
// The options must include [WikiOptionService.WithName] or
// [WikiOptionService.WithContent].
//
// This method supports the following options returned by methods in
// [WikiOptionService]:
//   - [WikiOptionService.WithContent]
//   - [WikiOptionService.WithMailNotify]
//   - [WikiOptionService.WithName]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-wiki-page/
func (s *WikiService) Update(ctx context.Context, wikiID int, opt RequestOption, opts ...RequestOption) (*Wiki, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	optErr := option.Apply(form, &cfg, wikiUpdateValidTypes, nil, options...)
	// Check that name or content is set only when the options are valid.
	if optErr == nil && !form.Has(option.ParamName.Value()) && !form.Has(option.ParamContent.Value()) {
		optErr = validation.Errors{validation.Invalid("opt", "must include WithName or WithContent")}
	}
	if err := option.MergeValidationErrors(ves, optErr); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Wiki{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return wikiFromModel(&v), nil
}

// Delete deletes a wiki page.
//
// This method supports the following options returned by methods in
// [WikiOptionService]:
//   - [WikiOptionService.WithMailNotify]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-wiki-page/
func (s *WikiService) Delete(ctx context.Context, wikiID int, opts ...RequestOption) (*Wiki, error) {
	form := url.Values{}

	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, wikiDeleteValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Wiki{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return wikiFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  WikiOptionService
// ──────────────────────────────────────────────────────────────

// WikiOptionService provides the option builders for the methods of
// WikiService.
type WikiOptionService struct{}

// WithKeyword filters wiki pages by keyword.
func (s *WikiOptionService) WithKeyword(keyword string) RequestOption {
	return &requestOption{opt: option.WithKeyword(keyword).SetName("WithKeyword")}
}

// WithContent sets the content of a wiki page.
func (s *WikiOptionService) WithContent(content string) RequestOption {
	return &requestOption{opt: option.WithContent("content", content).SetName("WithContent")}
}

// WithMailNotify sets whether to send a mail notification. No mail is sent if
// this option is not passed. [WikiService.Delete] accepts it, but sends no mail
// even if enabled is true.
func (s *WikiOptionService) WithMailNotify(enabled bool) RequestOption {
	return &requestOption{opt: option.WithMailNotify(enabled).SetName("WithMailNotify")}
}

// WithName sets the name of a wiki page.
func (s *WikiOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: option.WithName("name", name).SetName("WithName")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiService(method *client.Method) *WikiService {
	return &WikiService{
		method:     method,
		Attachment: newWikiAttachmentService(method),
		History:    newWikiHistoryService(method),
		Option:     newWikiOptionService(),
		SharedFile: newWikiSharedFileService(method),
		Star:       newWikiStarService(method),
	}
}

func newWikiOptionService() *WikiOptionService {
	return &WikiOptionService{}
}
