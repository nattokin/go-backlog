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
// The API returns up to 20 activities unless
// [ActivityOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [ActivityOptionService]:
//   - [ActivityOptionService.WithActivityTypeIDs]
//   - [ActivityOptionService.WithCount]
//   - [ActivityOptionService.WithIDAfter]
//   - [ActivityOptionService.WithIDBefore]
//   - [ActivityOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-recent-updates/
func (s *SpaceActivityService) List(ctx context.Context, opts ...RequestOption) ([]*Activity, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, activityValidOptionTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return s.base.list(ctx, "space/activities", query, cfg)
}

// One returns a single activity by its ID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-activity/
func (s *SpaceActivityService) One(ctx context.Context, activityID int, opts ...RequestOption) (*Activity, error) {
	var ves validation.Errors
	if ve := validation.ActivityID(activityID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("activities", strconv.Itoa(activityID))
	resp, err := s.method.Get(ctx, spath, query, cfg)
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

func newSpaceActivityService(method *client.Method) *SpaceActivityService {
	return &SpaceActivityService{
		base:   newActivityService(method),
		method: method,
		Option: newActivityOptionService(),
	}
}
