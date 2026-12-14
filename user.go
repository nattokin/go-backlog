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

// User represents a user in a Backlog space.
type User struct {
	ID          int
	UserID      string
	Name        string
	RoleType    Role
	Lang        string
	MailAddress string

	// NulabAccount is the Nulab account linked to the user,
	// or nil if the user has no Nulab account.
	NulabAccount *NulabAccount

	// Keyword is not described by the official API documentation.
	// It is returned on a real space, for example for the users of documents,
	// and is empty when the API does not return it.
	Keyword string

	// UniqueID and Icon are not described by the official API documentation.
	// They are returned on a real space for the users of document comments,
	// which have no NulabAccount, and are empty otherwise.
	UniqueID string
	Icon     string

	LastLoginTime Timestamp
}

// NulabAccount represents the Nulab account linked to a Backlog user.
type NulabAccount struct {
	NulabID  string
	Name     string
	UniqueID string

	// IconURL is not described by the official API documentation.
	// It is returned on a real space, for example for the users of documents,
	// and is empty when the API does not return it.
	IconURL string
}

// ──────────────────────────────────────────────────────────────
//  UserService
// ──────────────────────────────────────────────────────────────

// UserService handles communication with the user-related methods of the Backlog API.
type UserService struct {
	method *client.Method

	// Activity provides access to user activity-related API endpoints.
	Activity *UserActivityService
	// Star provides access to user star-related API endpoints.
	Star *UserStarService
}

// List returns all users in your space.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-list/
func (s *UserService) List(ctx context.Context, opts ...RequestOption) ([]*User, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "users", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return usersFromModel(v), nil
}

// One returns a user in your space.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user/
func (s *UserService) One(ctx context.Context, userID int, opts ...RequestOption) (*User, error) {
	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID))
	return s.get(ctx, spath, query, cfg)
}

// Me returns your own user.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-own-user/
func (s *UserService) Me(ctx context.Context, opts ...RequestOption) (*User, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return s.get(ctx, "users/myself", query, cfg)
}

// Icon returns the icon image of a user.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-icon/
func (s *UserService) Icon(ctx context.Context, userID int, opts ...RequestOption) (*FileData, error) {
	var ves validation.Errors
	if ve := validation.UserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "icon")
	resp, err := s.method.Download(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v, err := client.DownloadResponse(resp)
	return fileDataFromModel(v), convertError(err)
}

// get returns the user at spath.
func (s *UserService) get(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*User, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return userFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newUserService(method *client.Method) *UserService {
	return &UserService{
		method: method,

		Activity: newUserActivityService(method),
		Star:     newUserStarService(method),
	}
}
