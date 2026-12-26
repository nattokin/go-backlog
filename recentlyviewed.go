package backlog

import (
	"context"
	"iter"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  RecentlyViewed models
// ──────────────────────────────────────────────────────────────

// RecentlyViewedIssue represents an entry in the recently viewed issues list.
// Updated is the time the issue was last viewed.
type RecentlyViewedIssue struct {
	Issue   *Issue
	Updated time.Time
}

// RecentlyViewedProject represents an entry in the recently viewed projects list.
// Updated is the time the project was last viewed.
type RecentlyViewedProject struct {
	Project *Project
	Updated time.Time
}

// RecentlyViewedWiki represents an entry in the recently viewed wikis list.
// Updated is the time the Wiki page was last viewed.
type RecentlyViewedWiki struct {
	Wiki    *Wiki
	Updated time.Time
}

// ──────────────────────────────────────────────────────────────
//  RecentlyViewedService
// ──────────────────────────────────────────────────────────────

var recentlyViewedFilterValidTypes = []option.ParamType{
	option.ParamOrder,
}

var recentlyViewedListValidTypes = slices.Concat(recentlyViewedFilterValidTypes,
	[]option.ParamType{
		option.ParamOffset,
		option.ParamCount,
	})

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

	return s.listIssues(ctx, query, cfg)
}

// AllIssues returns an iterator that lazily fetches all issues recently viewed
// by the authenticated user with automatic pagination, along with any
// validation error encountered at call time.
//
// perPage controls how many issues are fetched per API call (1-100). Iteration
// stops automatically when all issues have been returned. The caller must not
// pass WithCount or WithOffset in opts; those are managed internally. If they
// are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the issues. If an issue is viewed while iterating, it moves to
// another position and later pages shift, so an entry can be skipped or
// returned more than once. When consistency matters, de-duplicate the results.
//
// This method supports the following options returned by methods in
// [RecentlyViewedOptionService]:
//   - [RecentlyViewedOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-issues/
func (s *RecentlyViewedService) AllIssues(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*RecentlyViewedIssue, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.Apply(baseQuery, &cfg, recentlyViewedFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*RecentlyViewedIssue, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.listIssues(ctx, q, cfg)
	}), nil
}

func (s *RecentlyViewedService) listIssues(ctx context.Context, query url.Values, cfg option.CallConfig) ([]*RecentlyViewedIssue, error) {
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

	return s.listProjects(ctx, query, cfg)
}

// AllProjects returns an iterator that lazily fetches all projects recently
// viewed by the authenticated user with automatic pagination, along with any
// validation error encountered at call time.
//
// perPage controls how many projects are fetched per API call (1-100).
// Iteration stops automatically when all projects have been returned. The
// caller must not pass WithCount or WithOffset in opts; those are managed
// internally. If they are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the projects. If a project is viewed while iterating, it moves
// to another position and later pages shift, so an entry can be skipped or
// returned more than once. When consistency matters, de-duplicate the results.
//
// This method supports the following options returned by methods in
// [RecentlyViewedOptionService]:
//   - [RecentlyViewedOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-projects/
func (s *RecentlyViewedService) AllProjects(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*RecentlyViewedProject, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.Apply(baseQuery, &cfg, recentlyViewedFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*RecentlyViewedProject, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.listProjects(ctx, q, cfg)
	}), nil
}

func (s *RecentlyViewedService) listProjects(ctx context.Context, query url.Values, cfg option.CallConfig) ([]*RecentlyViewedProject, error) {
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

	return s.listWikis(ctx, query, cfg)
}

// AllWikis returns an iterator that lazily fetches all Wiki pages recently
// viewed by the authenticated user with automatic pagination, along with any
// validation error encountered at call time.
//
// perPage controls how many wiki pages are fetched per API call (1-100).
// Iteration stops automatically when all wiki pages have been returned. The
// caller must not pass WithCount or WithOffset in opts; those are managed
// internally. If they are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the wiki pages. If a wiki page is viewed while iterating, it
// moves to another position and later pages shift, so an entry can be skipped
// or returned more than once. When consistency matters, de-duplicate the
// results.
//
// This method supports the following options returned by methods in
// [RecentlyViewedOptionService]:
//   - [RecentlyViewedOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-wikis/
func (s *RecentlyViewedService) AllWikis(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*RecentlyViewedWiki, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.Apply(baseQuery, &cfg, recentlyViewedFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*RecentlyViewedWiki, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.listWikis(ctx, q, cfg)
	}), nil
}

func (s *RecentlyViewedService) listWikis(ctx context.Context, query url.Values, cfg option.CallConfig) ([]*RecentlyViewedWiki, error) {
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
