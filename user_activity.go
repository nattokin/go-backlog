package backlog

import (
	"context"
	"iter"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  UserActivityService
// ──────────────────────────────────────────────────────────────

// UserActivityService handles communication with the user activities-related methods of the Backlog API.
type UserActivityService struct {
	base *activityService

	// Option provides the options accepted by [UserActivityService] methods.
	Option *ActivityOptionService
}

// List returns a list of user activities.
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-recent-updates/
func (s *UserActivityService) List(ctx context.Context, userID int, opts ...RequestOption) ([]*Activity, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, activityValidOptionTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "activities")
	return s.base.list(ctx, spath, query, cfg)
}

// All returns an iterator that lazily fetches all activities of a user with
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-recent-updates/
func (s *UserActivityService) All(ctx context.Context, userID int, perPage int, opts ...RequestOption) (iter.Seq2[*Activity, error], error) {
	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(baseQuery, &cfg, activityFilterValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "activities")
	id := func(a *Activity) int { return a.ID }
	return pagination.AllByID(ctx, perPage, baseQuery, id, func(ctx context.Context, query url.Values) ([]*Activity, error) {
		return s.base.list(ctx, spath, query, cfg)
	}), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newUserActivityService(method *client.Method) *UserActivityService {
	return &UserActivityService{
		base:   newActivityService(method),
		Option: newActivityOptionService(),
	}
}
