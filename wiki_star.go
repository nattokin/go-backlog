package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/wiki"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  WikiStarService
// ──────────────────────────────────────────────────────────────

// WikiStarService handles communication with the wiki star-related methods of the Backlog API.
type WikiStarService struct {
	base *wiki.StarService
	star *StarService
}

// List returns a list of stars on the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-star
func (s *WikiStarService) List(ctx context.Context, wikiID int) ([]*Star, error) {
	v, err := s.base.List(ctx, wikiID)
	return starsFromModel(v), convertError(err)
}

// Add adds a star to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star
func (s *WikiStarService) Add(ctx context.Context, wikiID int) error {
	return s.star.Add(ctx, s.star.Option.WithWikiID(wikiID))
}

// Remove removes a star by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star
func (s *WikiStarService) Remove(ctx context.Context, starID int) error {
	return s.star.Remove(ctx, starID)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiStarService(method *client.Method, option *option.OptionService) *WikiStarService {
	return &WikiStarService{
		base: wiki.NewStarService(method),
		star: newStarService(method, option),
	}
}
