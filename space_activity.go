package backlog

import (
	"context"
	"iter"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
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

// All returns an iterator that lazily fetches all activities in your space with
// automatic pagination, along with any validation error encountered at call
// time.
//
// perPage controls how many activities are fetched per API call (1-100).
// Iteration stops automatically when all activities have been returned.
// The caller must not pass WithCount in opts; it is managed internally. If it
// is passed, an error is returned immediately.
//
// Pages are fetched by ID, from the newest activity unless [OrderAsc] is
// passed to [ActivityOptionService.WithOrder]. Activities added or
// deleted while iterating do not shift later pages. Those added are returned
// only with [OrderAsc].
//
// [ActivityOptionService.WithIDAfter] and
// [ActivityOptionService.WithIDBefore] limit the range that is iterated
// over, such as the activities added since the last one that was processed.
//
// This method supports the following options returned by methods in
// [ActivityOptionService]:
//   - [ActivityOptionService.WithActivityTypeIDs]
//   - [ActivityOptionService.WithIDAfter]
//   - [ActivityOptionService.WithIDBefore]
//   - [ActivityOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-recent-updates/
func (s *SpaceActivityService) All(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*Activity, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.Apply(baseQuery, &cfg, activityFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	id := func(a *Activity) int { return a.ID }
	return pagination.AllByID(ctx, perPage, baseQuery, id, func(ctx context.Context, query url.Values) ([]*Activity, error) {
		return s.base.list(ctx, "space/activities", query, cfg)
	}), nil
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
