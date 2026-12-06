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
//  SpaceActivityService
// ──────────────────────────────────────────────────────────────

// SpaceActivityService handles communication with the space activities-related methods of the Backlog API.
type SpaceActivityService struct {
	base   *activityService
	method *client.Method

	// Option provides the options accepted by [SpaceActivityService] methods.
	Option *ActivityOptionService
}

// List returns a list of activities in your space.
//
// This method supports options returned by methods in [ActivityOptionService],
// such as:
//   - [ActivityOptionService.WithActivityTypeIDs]
//   - [ActivityOptionService.WithCount]
//   - [ActivityOptionService.WithMaxID]
//   - [ActivityOptionService.WithMinID]
//   - [ActivityOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-recent-updates
func (s *SpaceActivityService) List(ctx context.Context, opts ...RequestOption) ([]*Activity, error) {
	query := url.Values{}
	if err := s.base.ApplyOptions(query, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	v, err := s.base.Fetch(ctx, "space/activities", query)
	return activitiesFromModel(v), convertError(err)
}

// One returns a single activity by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-activity
func (s *SpaceActivityService) One(ctx context.Context, activityID int) (*Activity, error) {
	var ves validation.Errors
	if ve := validate.ValidateActivityID(activityID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("activities", strconv.Itoa(activityID))
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Activity{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return activityFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newSpaceActivityService(method *client.Method, option *option.OptionService) *SpaceActivityService {
	return &SpaceActivityService{
		base:   newActivityService(method),
		method: method,
		Option: newActivityOptionService(option),
	}
}
