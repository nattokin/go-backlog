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
//  WikiStarService
// ──────────────────────────────────────────────────────────────

// WikiStarService handles communication with the wiki star-related methods of the Backlog API.
type WikiStarService struct {
	method *client.Method
	star   *StarService
}

// List returns a list of stars on the wiki page.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-star/
func (s *WikiStarService) List(ctx context.Context, wikiID int, opts ...RequestOption) ([]*Star, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "stars")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Star{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return starsFromModel(v), nil
}

// Add adds a star to the wiki page.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star/
func (s *WikiStarService) Add(ctx context.Context, wikiID int, opts ...RequestOption) error {
	return s.star.Add(ctx, s.star.Option.WithWikiID(wikiID), opts...)
}

// Remove removes a star by its ID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star/
func (s *WikiStarService) Remove(ctx context.Context, starID int, opts ...RequestOption) error {
	return s.star.Remove(ctx, starID, opts...)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiStarService(method *client.Method) *WikiStarService {
	return &WikiStarService{
		method: method,
		star:   newStarService(method),
	}
}
