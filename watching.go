package backlog

import (
	"context"
	"iter"
	"maps"
	"net/url"
	"slices"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  WatchingService
// ──────────────────────────────────────────────────────────────

var watchingFilterValidTypes = []option.ParamType{
	option.ParamOrder,
	option.ParamSort,
	option.ParamResourceAlreadyRead,
	option.ParamIssueIDs,
}

var watchingListValidTypes = slices.Concat(watchingFilterValidTypes,
	[]option.ParamType{
		option.ParamOffset,
		option.ParamCount,
	})

var watchingCountValidTypes = []option.ParamType{
	option.ParamResourceAlreadyRead,
	option.ParamAlreadyRead,
}

var watchingAddValidTypes = []option.ParamType{
	option.ParamNote,
}

// WatchingService handles communication with the watching-related methods of the Backlog API.
type WatchingService struct {
	method *client.Method

	// Option provides the options accepted by [WatchingService] methods.
	Option *WatchingOptionService
}

// List returns a list of watchings of the user with the given ID.
//
// The API returns up to 20 watchings unless [WatchingOptionService.WithCount]
// is passed.
//
// This method supports the following options returned by methods in
// [WatchingOptionService]:
//   - [WatchingOptionService.WithCount]
//   - [WatchingOptionService.WithIssueIDs]
//   - [WatchingOptionService.WithOffset]
//   - [WatchingOptionService.WithOrder]
//   - [WatchingOptionService.WithResourceAlreadyRead]
//   - [WatchingOptionService.WithSort]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-watching-list/
func (s *WatchingService) List(ctx context.Context, userID int, opts ...RequestOption) ([]*Watching, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, watchingListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, userID, query, cfg)
}

// All returns an iterator that lazily fetches all watchings of the user with
// the given ID with automatic pagination, along with any validation error
// encountered at call time.
//
// perPage controls how many watchings are fetched per API call (1-100).
// Iteration stops automatically when all watchings have been returned. The
// caller must not pass WithCount or WithOffset in opts; those are managed
// internally. If they are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the watchings. If watchings are added, deleted or updated while
// iterating, later pages shift, and a watching can be skipped or returned more
// than once. When consistency matters, sort by a field that does not change,
// such as [WatchingSortCreated] with [WatchingOptionService.WithSort], and
// de-duplicate the results by their ID field.
//
// This method supports the following options returned by methods in
// [WatchingOptionService]:
//   - [WatchingOptionService.WithIssueIDs]
//   - [WatchingOptionService.WithOrder]
//   - [WatchingOptionService.WithResourceAlreadyRead]
//   - [WatchingOptionService.WithSort]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-watching-list/
func (s *WatchingService) All(ctx context.Context, userID int, perPage int, opts ...RequestOption) (iter.Seq2[*Watching, error], error) {
	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(baseQuery, &cfg, watchingFilterValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*Watching, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.list(ctx, userID, q, cfg)
	}), nil
}

func (s *WatchingService) list(ctx context.Context, userID int, query url.Values, cfg option.CallConfig) ([]*Watching, error) {
	spath := client.PathJoin("users", strconv.Itoa(userID), "watchings")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Watching{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return watchingsFromModel(v), nil
}

// Count returns the number of watchings of the user with the given ID.
//
// This method supports the following options returned by methods in
// [WatchingOptionService]:
//   - [WatchingOptionService.WithAlreadyRead]
//   - [WatchingOptionService.WithResourceAlreadyRead]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// If both options are given, the API ignores
// [WatchingOptionService.WithResourceAlreadyRead].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-watching/
func (s *WatchingService) Count(ctx context.Context, userID int, opts ...RequestOption) (int, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, watchingCountValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "watchings", "count")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// One returns the watching with the given ID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-watching/
func (s *WatchingService) One(ctx context.Context, watchingID int, opts ...RequestOption) (*Watching, error) {
	var ves validation.Errors
	if ve := validation.WatchingID(watchingID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("watchings", strconv.Itoa(watchingID))
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Watching{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return watchingFromModel(&v), nil
}

// Add adds a watching to an issue.
// issueIDOrKey can be an issue ID or an issue key.
//
// This method supports the following options returned by methods in
// [WatchingOptionService]:
//   - [WatchingOptionService.WithNote]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-watching/
func (s *WatchingService) Add(ctx context.Context, issueIDOrKey string, opts ...RequestOption) (*Watching, error) {
	form := url.Values{}

	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, watchingAddValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("issueIdOrKey", issueIDOrKey)
	resp, err := s.method.Post(ctx, "watchings", form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Watching{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return watchingFromModel(&v), nil
}

// Update updates the note of the watching with the given ID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-watching/
func (s *WatchingService) Update(ctx context.Context, watchingID int, note string, opts ...RequestOption) (*Watching, error) {
	var ves validation.Errors
	if ve := validation.WatchingID(watchingID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set(option.ParamNote.Value(), note)
	spath := client.PathJoin("watchings", strconv.Itoa(watchingID))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Watching{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return watchingFromModel(&v), nil
}

// Delete deletes the watching with the given ID.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-watching/
func (s *WatchingService) Delete(ctx context.Context, watchingID int, opts ...RequestOption) (*Watching, error) {
	var ves validation.Errors
	if ve := validation.WatchingID(watchingID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("watchings", strconv.Itoa(watchingID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Watching{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return watchingFromModel(&v), nil
}

// MarkAsRead marks the watching with the given ID as read.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/mark-watching-as-read/
func (s *WatchingService) MarkAsRead(ctx context.Context, watchingID int, opts ...RequestOption) error {
	var ves validation.Errors
	if ve := validation.WatchingID(watchingID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return convertError(err)
	}

	spath := client.PathJoin("watchings", strconv.Itoa(watchingID), "markAsRead")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return convertError(err)
	}
	client.DiscardResponse(resp)

	return nil
}

// ──────────────────────────────────────────────────────────────
//  WatchingOptionService
// ──────────────────────────────────────────────────────────────

// WatchingOptionService provides the option builders for the methods of
// WatchingService.
type WatchingOptionService struct{}

// WithAlreadyRead counts only watchings that are read (true) or unread (false)
// since the user last checked them.
func (s *WatchingOptionService) WithAlreadyRead(enabled bool) RequestOption {
	return &requestOption{opt: option.WithAlreadyRead(enabled).SetName("WithAlreadyRead")}
}

// WithCount sets the number of watchings to retrieve (1-100). The API returns
// up to 20 if this option is not passed.
func (s *WatchingOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithIssueIDs filters results by issue IDs.
// ids must not be empty.
func (s *WatchingOptionService) WithIssueIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithIssueIDs("ids", ids).SetName("WithIssueIDs")}
}

// WithNote sets the note of the watching.
func (s *WatchingOptionService) WithNote(note string) RequestOption {
	return &requestOption{opt: option.WithNote(note).SetName("WithNote")}
}

// WithOffset sets the number of watchings to skip.
func (s *WatchingOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: option.WithOffset("offset", offset).SetName("WithOffset")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *WatchingOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// WithResourceAlreadyRead filters results to watchings whose issue is read
// (true) or unread (false).
func (s *WatchingOptionService) WithResourceAlreadyRead(enabled bool) RequestOption {
	return &requestOption{opt: option.WithResourceAlreadyRead(enabled).SetName("WithResourceAlreadyRead")}
}

// WithSort sets the field to sort watching list results by.
// Use the [WatchingSort] constants; other non-empty values are sent to the API as is.
func (s *WatchingOptionService) WithSort(sort WatchingSort) RequestOption {
	return &requestOption{opt: option.WithWatchingSort("sort", string(sort)).SetName("WithSort")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWatchingService(method *client.Method) *WatchingService {
	return &WatchingService{
		method: method,
		Option: newWatchingOptionService(),
	}
}

func newWatchingOptionService() *WatchingOptionService {
	return &WatchingOptionService{}
}
