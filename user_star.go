package backlog

import (
	"context"
	"iter"
	"net/url"
	"slices"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

var userStarFilterValidTypes = []option.ParamType{
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamOrder,
}

var userStarListValidTypes = slices.Concat(userStarFilterValidTypes,
	[]option.ParamType{
		option.ParamCount,
	})

var userStarCountValidTypes = []option.ParamType{
	option.ParamSince,
	option.ParamUntil,
}

// UserStarService handles communication with the user star-related methods of the Backlog API.
type UserStarService struct {
	method *client.Method

	// Option provides the options accepted by [UserStarService] methods.
	Option *UserStarOptionService
}

// List returns a list of stars received by the user with the given ID.
//
// The API returns up to 20 stars unless [UserStarOptionService.WithCount] is
// passed.
//
// This method supports the following options returned by methods in
// [UserStarOptionService]:
//   - [UserStarOptionService.WithCount]
//   - [UserStarOptionService.WithIDAfter]
//   - [UserStarOptionService.WithIDBefore]
//   - [UserStarOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-received-star-list/
func (s *UserStarService) List(ctx context.Context, userID int, opts ...RequestOption) ([]*Star, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, userStarListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, userID, query, cfg)
}

// All returns an iterator that lazily fetches all stars received by the user
// with the given ID with automatic pagination, along with any validation error
// encountered at call time.
//
// perPage controls how many stars are fetched per API call (1-100).
// Iteration stops automatically when all stars have been returned.
// The caller must not pass WithCount in opts; it is managed internally. If it
// is passed, an error is returned immediately.
//
// Pages are fetched by ID, from the newest star unless [OrderAsc] is
// passed to [UserStarOptionService.WithOrder]. Stars added or
// deleted while iterating do not shift later pages. Those added are returned
// only with [OrderAsc].
//
// [UserStarOptionService.WithIDAfter] and
// [UserStarOptionService.WithIDBefore] limit the range that is iterated
// over, such as the stars added since the last one that was processed.
//
// This method supports the following options returned by methods in
// [UserStarOptionService]:
//   - [UserStarOptionService.WithIDAfter]
//   - [UserStarOptionService.WithIDBefore]
//   - [UserStarOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-received-star-list/
func (s *UserStarService) All(ctx context.Context, userID int, perPage int, opts ...RequestOption) (iter.Seq2[*Star, error], error) {
	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(baseQuery, &cfg, userStarFilterValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	id := func(star *Star) int { return star.ID }
	return pagination.AllByID(ctx, perPage, baseQuery, id, func(ctx context.Context, query url.Values) ([]*Star, error) {
		return s.list(ctx, userID, query, cfg)
	}), nil
}

func (s *UserStarService) list(ctx context.Context, userID int, query url.Values, cfg option.CallConfig) ([]*Star, error) {
	spath := client.PathJoin("users", strconv.Itoa(userID), "stars")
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

// Count returns the number of stars received by the user with the given ID.
//
// This method supports the following options returned by methods in
// [UserStarOptionService]:
//   - [UserStarOptionService.WithSince]
//   - [UserStarOptionService.WithUntil]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-user-received-stars/
func (s *UserStarService) Count(ctx context.Context, userID int, opts ...RequestOption) (int, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, userStarCountValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "stars", "count")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// UserStarOptionService provides the option builders for the methods of
// UserStarService.
type UserStarOptionService struct{}

// WithCount sets the number of stars to retrieve (1-100). The API returns up
// to 20 if this option is not passed.
func (s *UserStarOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithIDAfter filters to the stars whose ID is greater than id. The star with
// this ID is not returned. The value must be at least 1. It sets the minId
// parameter of the API.
func (s *UserStarOptionService) WithIDAfter(id int) RequestOption {
	return &requestOption{opt: option.WithMinID("id", id).SetName("WithIDAfter")}
}

// WithIDBefore filters to the stars whose ID is less than id. The star with
// this ID is not returned. The value must be at least 1. It sets the maxId
// parameter of the API.
func (s *UserStarOptionService) WithIDBefore(id int) RequestOption {
	return &requestOption{opt: option.WithMaxID("id", id).SetName("WithIDBefore")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *UserStarOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// WithSince counts only stars received on or after the given date, in the time
// zone of the space.
// The date must be in "yyyy-MM-dd" format.
func (s *UserStarOptionService) WithSince(date string) RequestOption {
	return &requestOption{opt: option.WithSince("date", date).SetName("WithSince")}
}

// WithUntil counts only stars received before the given date, in the time zone
// of the space. Stars received on the date are not counted.
// The date must be in "yyyy-MM-dd" format.
func (s *UserStarOptionService) WithUntil(date string) RequestOption {
	return &requestOption{opt: option.WithUntil("date", date).SetName("WithUntil")}
}

func newUserStarService(method *client.Method) *UserStarService {
	return &UserStarService{
		method: method,
		Option: newUserStarOptionService(),
	}
}

func newUserStarOptionService() *UserStarOptionService {
	return &UserStarOptionService{}
}
