package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/star"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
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

// StarService handles communication with the star-related methods of the Backlog API.
type StarService struct {
	base *star.Service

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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star
func (s *StarService) Add(ctx context.Context, option RequestOption) error {
	return convertError(s.base.Add(ctx, toInnerOption(option)))
}

// Remove removes a star by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star
func (s *StarService) Remove(ctx context.Context, starID int) error {
	return convertError(s.base.Remove(ctx, starID))
}

// ──────────────────────────────────────────────────────────────
//  StarOptionService
// ──────────────────────────────────────────────────────────────

// StarOptionService provides a domain-specific set of option builders
// for operations within the StarService.
type StarOptionService struct {
	base *option.OptionService
}

// WithCommentID sets the comment ID to add a star to.
func (s *StarOptionService) WithCommentID(id int) RequestOption {
	return &requestOption{opt: s.base.WithCommentID(id)}
}

// WithIssueID sets the issue ID to add a star to.
func (s *StarOptionService) WithIssueID(id int) RequestOption {
	return &requestOption{opt: s.base.WithIssueID(id)}
}

// WithPullRequestCommentID sets the pull request comment ID to add a star to.
func (s *StarOptionService) WithPullRequestCommentID(id int) RequestOption {
	return &requestOption{opt: s.base.WithPullRequestCommentID(id)}
}

// WithPullRequestID sets the pull request ID to add a star to.
func (s *StarOptionService) WithPullRequestID(id int) RequestOption {
	return &requestOption{opt: s.base.WithPullRequestID(id)}
}

// WithWikiID sets the wiki page ID to add a star to.
func (s *StarOptionService) WithWikiID(id int) RequestOption {
	return &requestOption{opt: s.base.WithWikiID(id)}
}

// ──────────────────────────────────────────────────────────────
//  Constructor
// ──────────────────────────────────────────────────────────────

func newStarService(method *client.Method, option *option.OptionService) *StarService {
	return &StarService{
		base:   star.NewService(method),
		Option: &StarOptionService{base: option},
	}
}

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

func starFromModel(m *model.Star) *Star {
	if m == nil {
		return nil
	}
	return &Star{
		ID:        m.ID,
		Comment:   m.Comment,
		URL:       m.URL,
		Title:     m.Title,
		Presenter: userFromModel(m.Presenter),
		Created:   Timestamp{m.Created},
	}
}

func starsFromModel(ms []*model.Star) []*Star {
	if ms == nil {
		return nil
	}
	result := make([]*Star, len(ms))
	for i, v := range ms {
		result[i] = starFromModel(v)
	}
	return result
}
