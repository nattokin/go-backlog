package backlog

import (
	"context"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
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

	LastLoginTime Timestamp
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-list
func (s *UserService) List(ctx context.Context) ([]*User, error) {
	resp, err := s.method.Get(ctx, "users", nil)
	if err != nil {
		// usersFromModel returns an empty slice for nil (#755).
		return usersFromModel(nil), convertError(err)
	}

	v := []*model.User{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return usersFromModel(nil), convertError(err)
	}

	return usersFromModel(v), nil
}

// One returns a user in your space.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user
func (s *UserService) One(ctx context.Context, userID int) (*User, error) {
	var ves validation.Errors
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID))
	return s.get(ctx, spath)
}

// Me returns your own user.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-own-user
func (s *UserService) Me(ctx context.Context) (*User, error) {
	return s.get(ctx, "users/myself")
}

// Icon returns the icon image of a user.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-icon
func (s *UserService) Icon(ctx context.Context, userID int) (*FileData, error) {
	var ves validation.Errors
	if ve := validate.ValidateUserID(userID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("users", strconv.Itoa(userID), "icon")
	resp, err := s.method.Download(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v, err := client.DownloadResponse(resp)
	return fileDataFromModel(v), convertError(err)
}

// get returns the user at spath.
func (s *UserService) get(ctx context.Context, spath string) (*User, error) {
	resp, err := s.method.Get(ctx, spath, nil)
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

func newUserService(method *client.Method, option *option.OptionService) *UserService {
	return &UserService{
		method: method,

		Activity: newUserActivityService(method, option),
		Star:     newUserStarService(method, option),
	}
}
