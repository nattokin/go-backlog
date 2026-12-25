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
//  WikiHistory models
// ──────────────────────────────────────────────────────────────

// WikiHistory represents a version history entry for a wiki page.
type WikiHistory struct {
	PageID      int
	Version     int
	Name        string
	Content     string
	CreatedUser *User
	Created     Timestamp
}

// ──────────────────────────────────────────────────────────────
//  WikiHistoryService
// ──────────────────────────────────────────────────────────────

var wikiHistoryListValidTypes = []option.ParamType{
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamCount,
	option.ParamOrder,
}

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
