package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  RecentlyViewed models
// ──────────────────────────────────────────────────────────────

// RecentlyViewedIssue represents an entry in the recently viewed issues list.
// Updated is the time the issue was last viewed.
type RecentlyViewedIssue struct {
	Issue   *Issue
	Updated Timestamp
}

// RecentlyViewedProject represents an entry in the recently viewed projects list.
// Updated is the time the project was last viewed.
type RecentlyViewedProject struct {
	Project *Project
	Updated Timestamp
}

// RecentlyViewedWiki represents an entry in the recently viewed wikis list.
// Updated is the time the Wiki page was last viewed.
type RecentlyViewedWiki struct {
	Page    *Wiki
	Updated Timestamp
}

// ──────────────────────────────────────────────────────────────
//  RecentlyViewedService
// ──────────────────────────────────────────────────────────────

var recentlyViewedListValidTypes = []option.ParamType{
	option.ParamCount,
	option.ParamOffset,
	option.ParamOrder,
}

// RecentlyViewedService handles communication with the recently-viewed methods of the Backlog API.
// All endpoints are scoped to the authenticated user (myself), so no userID argument is needed.
type RecentlyViewedService struct {
	method *client.Method

	// Option provides the options accepted by [RecentlyViewedService] methods.
	Option *RecentlyViewedOptionService
}

// Issues returns a list of issues recently viewed by the authenticated user.
//
// The API returns up to 20 issues unless
// [RecentlyViewedOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [RecentlyViewedOptionService]:
//   - [RecentlyViewedOptionService.WithCount]
//   - [RecentlyViewedOptionService.WithOffset]
//   - [RecentlyViewedOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-issues/
func (s *RecentlyViewedService) Issues(ctx context.Context, opts ...RequestOption) ([]*RecentlyViewedIssue, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, recentlyViewedListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "users/myself/recentlyViewedIssues", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.RecentlyViewedIssue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return recentlyViewedIssuesFromModel(v), nil
}

// AddIssue adds an issue to the recently viewed list of the authenticated user.
// issueIDOrKey can be an issue ID or an issue key.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-recently-viewed-issue/
func (s *RecentlyViewedService) AddIssue(ctx context.Context, issueIDOrKey string, opts ...RequestOption) (*Issue, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("issueIdOrKey", issueIDOrKey)
	resp, err := s.method.Post(ctx, "users/myself/recentlyViewedIssues", form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Issue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return issueFromModel(&v), nil
}

// Projects returns a list of projects recently viewed by the authenticated user.
//
// The API returns up to 20 projects unless
// [RecentlyViewedOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [RecentlyViewedOptionService]:
//   - [RecentlyViewedOptionService.WithCount]
//   - [RecentlyViewedOptionService.WithOffset]
//   - [RecentlyViewedOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-projects/
func (s *RecentlyViewedService) Projects(ctx context.Context, opts ...RequestOption) ([]*RecentlyViewedProject, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, recentlyViewedListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "users/myself/recentlyViewedProjects", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.RecentlyViewedProject{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return recentlyViewedProjectsFromModel(v), nil
}

// Wikis returns a list of Wiki pages recently viewed by the authenticated user.
//
// The API returns up to 20 wiki pages unless
// [RecentlyViewedOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [RecentlyViewedOptionService]:
//   - [RecentlyViewedOptionService.WithCount]
//   - [RecentlyViewedOptionService.WithOffset]
//   - [RecentlyViewedOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-wikis/
func (s *RecentlyViewedService) Wikis(ctx context.Context, opts ...RequestOption) ([]*RecentlyViewedWiki, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, recentlyViewedListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "users/myself/recentlyViewedWikis", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.RecentlyViewedWiki{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return recentlyViewedWikisFromModel(v), nil
}

// AddWiki adds a Wiki page to the recently viewed list of the authenticated user.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-recently-viewed-wiki/
func (s *RecentlyViewedService) AddWiki(ctx context.Context, wikiID int, opts ...RequestOption) (*Wiki, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set(option.ParamWikiID.Value(), strconv.Itoa(wikiID))
	resp, err := s.method.Post(ctx, "users/myself/recentlyViewedWikis", form, cfg)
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
//  RecentlyViewedOptionService
// ──────────────────────────────────────────────────────────────

// RecentlyViewedOptionService provides the option builders for the methods of
// RecentlyViewedService.
type RecentlyViewedOptionService struct{}

// WithCount sets the number of results to return (1-100). The API returns up
// to 20 if this option is not passed.
func (s *RecentlyViewedOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithOffset sets the number of items to skip.
func (s *RecentlyViewedOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: option.WithOffset("offset", offset).SetName("WithOffset")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *RecentlyViewedOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newRecentlyViewedService(method *client.Method) *RecentlyViewedService {
	return &RecentlyViewedService{
		method: method,
		Option: newRecentlyViewedOptionService(),
	}
}

func newRecentlyViewedOptionService() *RecentlyViewedOptionService {
	return &RecentlyViewedOptionService{}
}
