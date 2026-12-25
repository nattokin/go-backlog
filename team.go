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
//  Team models
// ──────────────────────────────────────────────────────────────

// Team represents a team within a space.
type Team struct {
	ID           int
	Name         string
	Members      []*User
	DisplayOrder int
	CreatedUser  *User
	Created      Timestamp
	UpdatedUser  *User
	Updated      Timestamp
}

// ──────────────────────────────────────────────────────────────
//  TeamService
// ──────────────────────────────────────────────────────────────

var teamListValidTypes = []option.ParamType{
	option.ParamCount,
	option.ParamOffset,
	option.ParamOrder,
}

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
