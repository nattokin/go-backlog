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
//  WatchingService
// ──────────────────────────────────────────────────────────────

var watchingListValidTypes = []option.APIParamOptionType{
	option.ParamOrder,
	option.ParamSort,
	option.ParamCount,
	option.ParamOffset,
	option.ParamResourceAlreadyRead,
	option.ParamIssueIDs,
}

var watchingCountValidTypes = []option.APIParamOptionType{
	option.ParamResourceAlreadyRead,
	option.ParamAlreadyRead,
}

var watchingAddValidTypes = []option.APIParamOptionType{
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
// This method supports options returned by methods in [WatchingOptionService],
// such as:
//   - [WatchingOptionService.WithCount]
//   - [WatchingOptionService.WithIssueIDs]
//   - [WatchingOptionService.WithOffset]
//   - [WatchingOptionService.WithOrder]
//   - [WatchingOptionService.WithResourceAlreadyRead]
//   - [WatchingOptionService.WithSort]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-watching-list
func (s *WatchingService) List(ctx context.Context, userID int, opts ...RequestOption) ([]*Watching, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, watchingListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "watchings")
	resp, err := s.method.Get(ctx, spath, query)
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
// This method supports options returned by methods in [WatchingOptionService],
// such as:
//   - [WatchingOptionService.WithAlreadyRead]
//   - [WatchingOptionService.WithResourceAlreadyRead]
//
// If both options are given, the API ignores
// [WatchingOptionService.WithResourceAlreadyRead].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-watching
func (s *WatchingService) Count(ctx context.Context, userID int, opts ...RequestOption) (int, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, watchingCountValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "watchings", "count")
	resp, err := s.method.Get(ctx, spath, query)
	if err != nil {
		return 0, convertError(err)
	}

	var v struct {
		Count int `json:"count"`
	}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return 0, convertError(err)
	}

	return v.Count, nil
}

// One returns the watching with the given ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-watching
func (s *WatchingService) One(ctx context.Context, watchingID int) (*Watching, error) {
	var ves validation.Errors
	if ve := validate.ValidateWatchingID(watchingID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("watchings", strconv.Itoa(watchingID))
	resp, err := s.method.Get(ctx, spath, nil)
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
// This method supports options returned by methods in [WatchingOptionService],
// such as:
//   - [WatchingOptionService.WithNote]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-watching
func (s *WatchingService) Add(ctx context.Context, issueIDOrKey string, opts ...RequestOption) (*Watching, error) {
	form := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, watchingAddValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("issueIdOrKey", issueIDOrKey)
	resp, err := s.method.Post(ctx, "watchings", form)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-watching
func (s *WatchingService) Update(ctx context.Context, watchingID int, note string) (*Watching, error) {
	var ves validation.Errors
	if ve := validate.ValidateWatchingID(watchingID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	form := url.Values{}
	form.Set("note", note)
	spath := client.PathJoin("watchings", strconv.Itoa(watchingID))
	resp, err := s.method.Patch(ctx, spath, form)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-watching
func (s *WatchingService) Delete(ctx context.Context, watchingID int) (*Watching, error) {
	var ves validation.Errors
	if ve := validate.ValidateWatchingID(watchingID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("watchings", strconv.Itoa(watchingID))
	resp, err := s.method.Delete(ctx, spath, nil)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/mark-watching-as-read
func (s *WatchingService) MarkAsRead(ctx context.Context, watchingID int) error {
	var ves validation.Errors
	if ve := validate.ValidateWatchingID(watchingID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return convertError(ves)
	}

	spath := client.PathJoin("watchings", strconv.Itoa(watchingID), "markAsRead")
	resp, err := s.method.Post(ctx, spath, nil)
	if err != nil {
		return convertError(err)
	}
	client.DiscardResponse(resp)

	return nil
}

// ──────────────────────────────────────────────────────────────
//  WatchingOptionService
// ──────────────────────────────────────────────────────────────

// WatchingOptionService provides a domain-specific set of option builders
// for operations within the WatchingService.
type WatchingOptionService struct {
	base *option.OptionService
}

// WithAlreadyRead counts only watchings that are read (true) or unread (false)
// since the user last checked them.
func (s *WatchingOptionService) WithAlreadyRead(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithAlreadyRead(enabled)}
}

// WithCount sets the number of watchings to retrieve (1-100).
func (s *WatchingOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithIssueIDs filters results by issue IDs.
func (s *WatchingOptionService) WithIssueIDs(ids []int) RequestOption {
	return &requestOption{opt: s.base.WithIssueIDs(ids)}
}

// WithNote sets the note of the watching.
func (s *WatchingOptionService) WithNote(note string) RequestOption {
	return &requestOption{opt: s.base.WithNote(note)}
}

// WithOffset sets the number of watchings to skip.
func (s *WatchingOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: s.base.WithOffset(offset)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *WatchingOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// WithResourceAlreadyRead filters results to watchings whose issue is read
// (true) or unread (false).
func (s *WatchingOptionService) WithResourceAlreadyRead(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithResourceAlreadyRead(enabled)}
}

// WithSort sets the field to sort watching list results by.
// Use the [WatchingSort] constants; other non-empty values are sent to the API as is.
func (s *WatchingOptionService) WithSort(sort WatchingSort) RequestOption {
	return &requestOption{opt: s.base.WithWatchingSort(string(sort))}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWatchingService(method *client.Method, option *option.OptionService) *WatchingService {
	return &WatchingService{
		method: method,
		Option: newWatchingOptionService(option),
	}
}

func newWatchingOptionService(option *option.OptionService) *WatchingOptionService {
	return &WatchingOptionService{
		base: option,
	}
}
