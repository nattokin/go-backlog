package backlog

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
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
	Tags        []*Tag
	Attachments []*Attachment
	SharedFiles []*SharedFile
	Stars       []*Star
	CreatedUser *User
	Created     Timestamp
	UpdatedUser *User
	Updated     Timestamp
}

// ──────────────────────────────────────────────────────────────
//  WikiService
// ──────────────────────────────────────────────────────────────

var wikiListValidTypes = []option.APIParamOptionType{
	option.ParamKeyword,
}

var wikiCreateValidTypes = []option.APIParamOptionType{
	option.ParamName,
	option.ParamContent,
	option.ParamMailNotify,
}

var wikiUpdateValidTypes = []option.APIParamOptionType{
	option.ParamName,
	option.ParamContent,
	option.ParamMailNotify,
}

var wikiDeleteValidTypes = []option.APIParamOptionType{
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
// This method supports options returned by methods in [WikiOptionService],
// such as:
//   - [WikiOptionService.WithKeyword]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-list
func (s *WikiService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*Wiki, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, wikiListValidTypes, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	query.Set("projectIdOrKey", projectIDOrKey)

	resp, err := s.method.Get(ctx, "wikis", query)
	if err != nil {
		// wikisFromModel returns an empty slice for nil (#755).
		return wikisFromModel(nil), convertError(err)
	}

	v := []*model.Wiki{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return wikisFromModel(nil), convertError(err)
	}

	return wikisFromModel(v), nil
}

// Count returns the number of wiki pages in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-wiki-page
func (s *WikiService) Count(ctx context.Context, projectIDOrKey string) (int, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return 0, convertError(ves)
	}

	query := url.Values{}
	query.Set("projectIdOrKey", projectIDOrKey)

	resp, err := s.method.Get(ctx, "wikis/count", query)
	if err != nil {
		return 0, convertError(err)
	}

	v := map[string]int{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return 0, convertError(err)
	}

	return v["count"], nil
}

// Tags returns a list of tags used in the project's wiki pages.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-tag-list
func (s *WikiService) Tags(ctx context.Context, projectIDOrKey string) ([]*Tag, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	query := url.Values{}
	query.Set("projectIdOrKey", projectIDOrKey)

	resp, err := s.method.Get(ctx, "wikis/tags", query)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Tag{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return tagsFromModel(v), nil
}

// One returns a wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page
func (s *WikiService) One(ctx context.Context, wikiID int) (*Wiki, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID))
	resp, err := s.method.Get(ctx, spath, nil)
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
// This method supports options returned by methods in [WikiOptionService],
// such as:
//   - [WikiOptionService.WithMailNotify]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-wiki-page
func (s *WikiService) Create(ctx context.Context, projectID int, name, content string, opts ...RequestOption) (*Wiki, error) {
	optSvc := &option.OptionService{}
	form := url.Values{}
	options := append([]*option.APIParamOption{optSvc.WithName(name), optSvc.WithContent(content)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateProjectID(projectID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, wikiCreateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("projectId", strconv.Itoa(projectID))

	resp, err := s.method.Post(ctx, "wikis", form)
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
// This method supports options returned by methods in [WikiOptionService],
// such as:
//   - [WikiOptionService.WithContent]
//   - [WikiOptionService.WithMailNotify]
//   - [WikiOptionService.WithName]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-wiki-page
func (s *WikiService) Update(ctx context.Context, wikiID int, opt RequestOption, opts ...RequestOption) (*Wiki, error) {
	form := url.Values{}
	options := append([]*option.APIParamOption{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.ApplyOptions(form, wikiUpdateValidTypes, options...); err != nil {
		var optVes validation.Errors
		if !errors.As(err, &optVes) {
			return nil, convertError(err)
		}
		ves = append(ves, optVes...)
	}
	// Only check name/content presence when there are no opt errors.
	if len(ves) == 0 && !form.Has("name") && !form.Has("content") {
		ves = append(ves, validation.NewError("", "requires an opt to modify wiki content or name (WithName or WithContent)"))
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID))
	resp, err := s.method.Patch(ctx, spath, form)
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
// This method supports options returned by methods in [WikiOptionService],
// such as:
//   - [WikiOptionService.WithMailNotify]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-wiki-page
func (s *WikiService) Delete(ctx context.Context, wikiID int, opts ...RequestOption) (*Wiki, error) {
	form := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, wikiDeleteValidTypes, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID))
	resp, err := s.method.Delete(ctx, spath, form)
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

// WikiOptionService provides a domain-specific set of option builders
// for operations within the WikiService.
type WikiOptionService struct {
	base *option.OptionService
}

// WithKeyword filters wiki pages by keyword.
func (s *WikiOptionService) WithKeyword(keyword string) RequestOption {
	return &requestOption{opt: s.base.WithKeyword(keyword)}
}

// WithContent sets the content of a wiki page.
func (s *WikiOptionService) WithContent(content string) RequestOption {
	return &requestOption{opt: s.base.WithContent(content)}
}

// WithMailNotify sets whether to send a mail notification.
func (s *WikiOptionService) WithMailNotify(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithMailNotify(enabled)}
}

// WithName sets the name of a wiki page.
func (s *WikiOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: s.base.WithName(name)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiService(method *client.Method, option *option.OptionService) *WikiService {
	return &WikiService{
		method:     method,
		Attachment: newWikiAttachmentService(method),
		History:    newWikiHistoryService(method, option),
		Option:     newWikiOptionService(option),
		SharedFile: newWikiSharedFileService(method),
		Star:       newWikiStarService(method, option),
	}
}

func newWikiOptionService(option *option.OptionService) *WikiOptionService {
	return &WikiOptionService{
		base: option,
	}
}
