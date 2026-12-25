package backlog

import (
	"context"
	"iter"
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
//  WikiHistory models
// ──────────────────────────────────────────────────────────────

// WikiHistory represents a version history entry for a wiki page.
type WikiHistory struct {
	PageID      int
	Version     int
	Name        string
	Content     string
	CreatedUser *User
	Created     time.Time
}

// ──────────────────────────────────────────────────────────────
//  WikiHistoryService
// ──────────────────────────────────────────────────────────────

var wikiHistoryFilterValidTypes = []option.ParamType{
	option.ParamMinID,
	option.ParamMaxID,
}

var wikiHistoryListValidTypes = slices.Concat(wikiHistoryFilterValidTypes,
	[]option.ParamType{
		option.ParamCount,
		option.ParamOrder,
	})

// WikiHistoryService handles communication with the wiki history-related methods of the Backlog API.
type WikiHistoryService struct {
	method *client.Method

	// Option provides the options accepted by [WikiHistoryService] methods.
	Option *WikiHistoryOptionService
}

// List returns the version history of a wiki page.
//
// The API returns up to 20 history entries unless
// [WikiHistoryOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [WikiHistoryOptionService]:
//   - [WikiHistoryOptionService.WithCount]
//   - [WikiHistoryOptionService.WithOrder]
//   - [WikiHistoryOptionService.WithVersionAfter]
//   - [WikiHistoryOptionService.WithVersionBefore]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-history/
func (s *WikiHistoryService) List(ctx context.Context, wikiID int, opts ...RequestOption) ([]*WikiHistory, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, wikiHistoryListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, wikiID, query, cfg)
}

// All returns an iterator that lazily fetches all history entries of a wiki
// page with automatic pagination, along with any validation error encountered
// at call time.
//
// perPage controls how many history entries are fetched per API call (1-100).
// Iteration stops automatically when all history entries have been returned.
// The caller must not pass WithCount in opts; it is managed internally. If it
// is passed, an error is returned immediately.
//
// Pages are fetched by version, from the oldest history entry. WithOrder is not
// accepted: in descending order, the API returns the entries created in the
// same second in ascending order, so some could be skipped between pages.
//
// [WikiHistoryOptionService.WithVersionAfter] and
// [WikiHistoryOptionService.WithVersionBefore] limit the range that is
// iterated over, such as the history entries added since the last one that was
// processed.
//
// This method supports the following options returned by methods in
// [WikiHistoryOptionService]:
//   - [WikiHistoryOptionService.WithVersionAfter]
//   - [WikiHistoryOptionService.WithVersionBefore]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-history/
func (s *WikiHistoryService) All(ctx context.Context, wikiID int, perPage int, opts ...RequestOption) (iter.Seq2[*WikiHistory, error], error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	fixed := []*option.Option{
		option.WithCount("perPage", perPage),
		option.WithOrder("order", string(OrderAsc)),
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(baseQuery, &cfg, wikiHistoryFilterValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	version := func(h *WikiHistory) int { return h.Version }
	return pagination.AllByID(ctx, perPage, baseQuery, version, func(ctx context.Context, query url.Values) ([]*WikiHistory, error) {
		return s.list(ctx, wikiID, query, cfg)
	}), nil
}

func (s *WikiHistoryService) list(ctx context.Context, wikiID int, query url.Values, cfg option.CallConfig) ([]*WikiHistory, error) {
	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "history")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.WikiHistory{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return wikiHistoriesFromModel(v), nil
}

// WikiHistoryOptionService provides the option builders for the methods of
// WikiHistoryService.
type WikiHistoryOptionService struct{}

// WithCount sets the number of history entries to retrieve (1-100). The API
// returns up to 20 if this option is not passed.
func (s *WikiHistoryOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *WikiHistoryOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// WithVersionAfter filters to the history entries whose Version is greater
// than version. The entry with this version is not returned. The value must
// be at least 1.
func (s *WikiHistoryOptionService) WithVersionAfter(version int) RequestOption {
	return &requestOption{opt: option.WithMinID("version", version).SetName("WithVersionAfter")}
}

// WithVersionBefore filters to the history entries whose Version is less than
// version. The entry with this version is not returned. The value must be at
// least 1.
func (s *WikiHistoryOptionService) WithVersionBefore(version int) RequestOption {
	return &requestOption{opt: option.WithMaxID("version", version).SetName("WithVersionBefore")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiHistoryService(method *client.Method) *WikiHistoryService {
	return &WikiHistoryService{
		method: method,
		Option: newWikiHistoryOptionService(),
	}
}

func newWikiHistoryOptionService() *WikiHistoryOptionService {
	return &WikiHistoryOptionService{}
}
