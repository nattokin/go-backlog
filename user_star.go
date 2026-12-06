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

var userStarListValidTypes = []option.APIParamOptionType{
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamCount,
	option.ParamOrder,
}

var userStarCountValidTypes = []option.APIParamOptionType{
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
// This method supports options returned by methods in [UserStarOptionService],
// such as:
//   - [UserStarOptionService.WithCount]
//   - [UserStarOptionService.WithMaxID]
//   - [UserStarOptionService.WithMinID]
//   - [UserStarOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-received-star-list
func (s *UserStarService) List(ctx context.Context, userID int, opts ...RequestOption) ([]*Star, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, userStarListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "stars")
	resp, err := s.method.Get(ctx, spath, query)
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
// This method supports options returned by methods in [UserStarOptionService],
// such as:
//   - [UserStarOptionService.WithSince]
//   - [UserStarOptionService.WithUntil]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-user-received-stars
func (s *UserStarService) Count(ctx context.Context, userID int, opts ...RequestOption) (int, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, userStarCountValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return 0, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "stars", "count")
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

// UserStarOptionService provides a domain-specific set of option builders
// for operations within the UserStarService.
type UserStarOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of stars to retrieve (1-100).
func (s *UserStarOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithMaxID sets the maximum ID to filter results.
func (s *UserStarOptionService) WithMaxID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMaxID(id)}
}

// WithMinID sets the minimum ID to filter results.
func (s *UserStarOptionService) WithMinID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMinID(id)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *UserStarOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// WithSince counts only stars received on or after the given date.
// The date must be in "yyyy-MM-dd" format.
func (s *UserStarOptionService) WithSince(date string) RequestOption {
	return &requestOption{opt: s.base.WithSince(date)}
}

// WithUntil counts only stars received on or before the given date.
// The date must be in "yyyy-MM-dd" format.
func (s *UserStarOptionService) WithUntil(date string) RequestOption {
	return &requestOption{opt: s.base.WithUntil(date)}
}

func newUserStarService(method *client.Method, option *option.OptionService) *UserStarService {
	return &UserStarService{
		method: method,
		Option: newUserStarOptionService(option),
	}
}

func newUserStarOptionService(option *option.OptionService) *UserStarOptionService {
	return &UserStarOptionService{
		base: option,
	}
}
