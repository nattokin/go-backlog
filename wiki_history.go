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

var wikiHistoryListValidTypes = []option.APIParamOptionType{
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
// This method supports options returned by methods in [WikiHistoryOptionService],
// such as:
//   - [WikiHistoryOptionService.WithCount]
//   - [WikiHistoryOptionService.WithMaxID]
//   - [WikiHistoryOptionService.WithMinID]
//   - [WikiHistoryOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-history/
func (s *WikiHistoryService) List(ctx context.Context, wikiID int, opts ...RequestOption) ([]*WikiHistory, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, wikiHistoryListValidTypes, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "history")
	resp, err := s.method.Get(ctx, spath, query)
	if err != nil {
		// wikiHistoriesFromModel returns an empty slice for nil (#755).
		return wikiHistoriesFromModel(nil), convertError(err)
	}

	v := []*model.WikiHistory{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return wikiHistoriesFromModel(nil), convertError(err)
	}

	return wikiHistoriesFromModel(v), nil
}

// WikiHistoryOptionService provides a domain-specific set of option builders
// for operations within the WikiHistoryService.
type WikiHistoryOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of history entries to retrieve (1-100).
func (s *WikiHistoryOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithMaxID sets the maximum ID to filter results.
func (s *WikiHistoryOptionService) WithMaxID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMaxID(id)}
}

// WithMinID sets the minimum ID to filter results.
func (s *WikiHistoryOptionService) WithMinID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMinID(id)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *WikiHistoryOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiHistoryService(method *client.Method, option *option.OptionService) *WikiHistoryService {
	return &WikiHistoryService{
		method: method,
		Option: newWikiHistoryOptionService(option),
	}
}

func newWikiHistoryOptionService(option *option.OptionService) *WikiHistoryOptionService {
	return &WikiHistoryOptionService{
		base: option,
	}
}
