package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  Star models
// ──────────────────────────────────────────────────────────────

// Star represents a star added to an issue, wiki page, or pull request.
type Star struct {
	ID        int
	Comment   string
	URL       string
	Title     string
	Presenter *User
	Created   Timestamp
}

// ──────────────────────────────────────────────────────────────
//  StarService
// ──────────────────────────────────────────────────────────────

var starAddValidTypes = []option.ParamType{
	option.ParamIssueID,
	option.ParamCommentID,
	option.ParamWikiID,
	option.ParamPullRequestID,
	option.ParamPullRequestCommentID,
}

// StarService handles communication with the star-related methods of the Backlog API.
type StarService struct {
	method *client.Method

	// Option provides the options accepted by [StarService] methods.
	Option *StarOptionService
}

// Add adds a star to a resource.
//
// Exactly one of the following options returned by methods in [StarOptionService]
// must be provided:
//   - [StarOptionService.WithIssueID]
//   - [StarOptionService.WithCommentID]
//   - [StarOptionService.WithWikiID]
//   - [StarOptionService.WithPullRequestID]
//   - [StarOptionService.WithPullRequestCommentID]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star/
func (s *StarService) Add(ctx context.Context, opt RequestOption) error {
	form := url.Values{}
	if err := option.Apply(form, starAddValidTypes, nil, toInnerOption(opt)); err != nil {
		return convertError(err)
	}

	resp, err := s.method.Post(ctx, "stars", form)
	if err != nil {
		return convertError(err)
	}
	client.DiscardResponse(resp)

	return nil
}

// Remove removes a star by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star/
func (s *StarService) Remove(ctx context.Context, starID int) error {
	var ves validation.Errors
	if ve := validation.StarID(starID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return convertError(ves)
	}

	spath := client.PathJoin("stars", strconv.Itoa(starID))
	resp, err := s.method.Delete(ctx, spath, nil)
	if err != nil {
		return convertError(err)
	}
	client.DiscardResponse(resp)

	return nil
}

// ──────────────────────────────────────────────────────────────
//  StarOptionService
// ──────────────────────────────────────────────────────────────

// StarOptionService provides the option builders for the methods of
// StarService.
type StarOptionService struct{}

// WithCommentID sets the comment ID to add a star to.
func (s *StarOptionService) WithCommentID(id int) RequestOption {
	return newOption("WithCommentID", "id", option.WithCommentID(id))
}

// WithIssueID sets the issue ID to add a star to.
func (s *StarOptionService) WithIssueID(id int) RequestOption {
	return newOption("WithIssueID", "id", option.WithIssueID(id))
}

// WithPullRequestCommentID sets the pull request comment ID to add a star to.
func (s *StarOptionService) WithPullRequestCommentID(id int) RequestOption {
	return newOption("WithPullRequestCommentID", "id", option.WithPullRequestCommentID(id))
}

// WithPullRequestID sets the pull request ID to add a star to.
func (s *StarOptionService) WithPullRequestID(id int) RequestOption {
	return newOption("WithPullRequestID", "id", option.WithPullRequestID(id))
}

// WithWikiID sets the wiki page ID to add a star to.
func (s *StarOptionService) WithWikiID(id int) RequestOption {
	return newOption("WithWikiID", "id", option.WithWikiID(id))
}

// ──────────────────────────────────────────────────────────────
//  Constructor
// ──────────────────────────────────────────────────────────────

func newStarService(method *client.Method) *StarService {
	return &StarService{
		method: method,
		Option: &StarOptionService{},
	}
}
