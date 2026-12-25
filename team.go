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
//  Team models
// ──────────────────────────────────────────────────────────────

// Team represents a team within a space.
type Team struct {
	ID           int
	Name         string
	Members      []*User
	DisplayOrder int
	CreatedUser  *User
	Created      time.Time
	UpdatedUser  *User
	Updated      time.Time
}

// ──────────────────────────────────────────────────────────────
//  TeamService
// ──────────────────────────────────────────────────────────────

var teamFilterValidTypes = []option.ParamType{
	option.ParamOrder,
}

var teamListValidTypes = slices.Concat(teamFilterValidTypes,
	[]option.ParamType{
		option.ParamOffset,
		option.ParamCount,
	})

// TeamService handles communication with the team-related methods of the Backlog API.
type TeamService struct {
	method *client.Method

	// Option provides the options accepted by [TeamService] methods.
	Option *TeamOptionService
}

// List returns a list of teams in your space.
//
// Only administrators and project administrators can use this method.
//
// The API returns up to 20 teams unless [TeamOptionService.WithCount] is
// passed.
//
// This method supports the following options returned by methods in
// [TeamOptionService]:
//   - [TeamOptionService.WithCount]
//   - [TeamOptionService.WithOffset]
//   - [TeamOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-teams/
func (s *TeamService) List(ctx context.Context, opts ...RequestOption) ([]*Team, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, teamListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, query, cfg)
}

// All returns an iterator that lazily fetches all teams in your space with
// automatic pagination, along with any validation error encountered at call
// time.
//
// Only administrators and project administrators can use this method.
//
// perPage controls how many teams are fetched per API call (1-100). Iteration
// stops automatically when all teams have been returned. The caller must not
// pass WithCount or WithOffset in opts; those are managed internally. If they
// are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the teams. If teams are created, deleted or updated while
// iterating, later pages shift, and a team can be skipped or returned more
// than once. When consistency matters, de-duplicate the results by their ID
// field.
//
// This method supports the following options returned by methods in
// [TeamOptionService]:
//   - [TeamOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-teams/
func (s *TeamService) All(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*Team, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.Apply(baseQuery, &cfg, teamFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*Team, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.list(ctx, q, cfg)
	}), nil
}

func (s *TeamService) list(ctx context.Context, query url.Values, cfg option.CallConfig) ([]*Team, error) {
	resp, err := s.method.Get(ctx, "teams", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Team{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return teamsFromModel(v), nil
}

// One returns a team in your space.
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-team/
func (s *TeamService) One(ctx context.Context, teamID int, opts ...RequestOption) (*Team, error) {
	var ves validation.Errors
	if ve := validation.TeamID(teamID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("teams", strconv.Itoa(teamID))
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Team{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return teamFromModel(&v), nil
}

// Icon returns the icon image of a team.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-team-icon/
func (s *TeamService) Icon(ctx context.Context, teamID int, opts ...RequestOption) (*FileData, error) {
	var ves validation.Errors
	if ve := validation.TeamID(teamID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("teams", strconv.Itoa(teamID), "icon")
	resp, err := s.method.Download(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v, err := client.DownloadResponse(resp)
	return fileDataFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  TeamOptionService
// ──────────────────────────────────────────────────────────────

// TeamOptionService provides the option builders for the methods of
// TeamService.
type TeamOptionService struct{}

// WithCount sets the number of teams to retrieve (1-100). The API returns up
// to 20 if this option is not passed.
func (s *TeamOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithOffset sets the number of teams to skip.
func (s *TeamOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: option.WithOffset("offset", offset).SetName("WithOffset")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *TeamOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newTeamService(method *client.Method) *TeamService {
	return &TeamService{
		method: method,

		Option: newTeamOptionService(),
	}
}

func newTeamOptionService() *TeamOptionService {
	return &TeamOptionService{}
}
