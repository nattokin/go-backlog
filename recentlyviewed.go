package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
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

var recentlyViewedListValidTypes = []option.APIParamOptionType{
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
// This method supports options returned by methods in [RecentlyViewedOptionService],
// such as:
//   - [RecentlyViewedOptionService.WithCount]
//   - [RecentlyViewedOptionService.WithOffset]
//   - [RecentlyViewedOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-issues
func (s *RecentlyViewedService) Issues(ctx context.Context, opts ...RequestOption) ([]*RecentlyViewedIssue, error) {
	query := url.Values{}
	if err := option.ApplyOptions(query, recentlyViewedListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "users/myself/recentlyViewedIssues", query)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-recently-viewed-issue
func (s *RecentlyViewedService) AddIssue(ctx context.Context, issueIDOrKey string) (*Issue, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	form := url.Values{}
	form.Set("issueIdOrKey", issueIDOrKey)
	resp, err := s.method.Post(ctx, "users/myself/recentlyViewedIssues", form)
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
// This method supports options returned by methods in [RecentlyViewedOptionService],
// such as:
//   - [RecentlyViewedOptionService.WithCount]
//   - [RecentlyViewedOptionService.WithOffset]
//   - [RecentlyViewedOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-projects
func (s *RecentlyViewedService) Projects(ctx context.Context, opts ...RequestOption) ([]*RecentlyViewedProject, error) {
	query := url.Values{}
	if err := option.ApplyOptions(query, recentlyViewedListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "users/myself/recentlyViewedProjects", query)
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
// This method supports options returned by methods in [RecentlyViewedOptionService],
// such as:
//   - [RecentlyViewedOptionService.WithCount]
//   - [RecentlyViewedOptionService.WithOffset]
//   - [RecentlyViewedOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-wikis
func (s *RecentlyViewedService) Wikis(ctx context.Context, opts ...RequestOption) ([]*RecentlyViewedWiki, error) {
	query := url.Values{}
	if err := option.ApplyOptions(query, recentlyViewedListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "users/myself/recentlyViewedWikis", query)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-recently-viewed-wiki
func (s *RecentlyViewedService) AddWiki(ctx context.Context, wikiID int) (*Wiki, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	form := url.Values{}
	form.Set(option.ParamWikiID.Value(), strconv.Itoa(wikiID))
	resp, err := s.method.Post(ctx, "users/myself/recentlyViewedWikis", form)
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

// RecentlyViewedOptionService provides a domain-specific set of option builders
// for operations within the RecentlyViewedService.
type RecentlyViewedOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of results to return (1-100).
func (s *RecentlyViewedOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithOffset sets the number of items to skip.
func (s *RecentlyViewedOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: s.base.WithOffset(offset)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *RecentlyViewedOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newRecentlyViewedService(method *client.Method, option *option.OptionService) *RecentlyViewedService {
	return &RecentlyViewedService{
		method: method,
		Option: newRecentlyViewedOptionService(option),
	}
}

func newRecentlyViewedOptionService(option *option.OptionService) *RecentlyViewedOptionService {
	return &RecentlyViewedOptionService{
		base: option,
	}
}
