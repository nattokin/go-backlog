package backlog

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  Star models
// ──────────────────────────────────────────────────────────────

// Star represents a star added to an issue, wiki page, or pull request, or to a
// comment on an issue or pull request.
type Star struct {
	ID        int       `json:"id"`
	Comment   string    `json:"comment"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Presenter *User     `json:"presenter"`
	Created   time.Time `json:"created"`
}

// MarshalJSON encodes the star in the format of the Backlog API. A time
// without a value is null.
func (s Star) MarshalJSON() ([]byte, error) {
	return marshalModel(s)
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
// It also accepts the options of [OptionService], which every method accepts.
//
// The target must be given as opt. opts cannot set another target.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star/
func (s *StarService) Add(ctx context.Context, opt RequestOption, opts ...RequestOption) error {
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.ApplyRequired(form, &cfg, starAddValidTypes, toInnerOption(opt)); err != nil {
		return convertError(err)
	}
	if err := option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return convertError(err)
	}

	resp, err := s.method.Post(ctx, "stars", form, cfg)
	if err != nil {
		return convertError(err)
	}
	client.DiscardResponse(resp)

	return nil
}

// Remove removes a star by its ID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star/
func (s *StarService) Remove(ctx context.Context, starID int, opts ...RequestOption) error {
	var ves validation.Errors
	if ve := validation.StarID(starID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return convertError(err)
	}

	spath := client.PathJoin("stars", strconv.Itoa(starID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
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
	return &requestOption{opt: option.WithCommentID("id", id).SetName("WithCommentID")}
}

// WithIssueID sets the issue ID to add a star to.
func (s *StarOptionService) WithIssueID(id int) RequestOption {
	return &requestOption{opt: option.WithIssueID("id", id).SetName("WithIssueID")}
}

// WithPullRequestCommentID sets the pull request comment ID to add a star to.
func (s *StarOptionService) WithPullRequestCommentID(id int) RequestOption {
	return &requestOption{opt: option.WithPullRequestCommentID("id", id).SetName("WithPullRequestCommentID")}
}

// WithPullRequestID sets the pull request ID to add a star to.
func (s *StarOptionService) WithPullRequestID(id int) RequestOption {
	return &requestOption{opt: option.WithPullRequestID("id", id).SetName("WithPullRequestID")}
}

// WithWikiID sets the wiki page ID to add a star to.
func (s *StarOptionService) WithWikiID(id int) RequestOption {
	return &requestOption{opt: option.WithWikiID("id", id).SetName("WithWikiID")}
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
