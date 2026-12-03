package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/user"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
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
	base *user.Service

	// Activity provides access to user activity-related API endpoints.
	Activity *UserActivityService
	// Star provides access to user star-related API endpoints.
	Star *UserStarService
}

// List returns all users in your space.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-list
func (s *UserService) List(ctx context.Context) ([]*User, error) {
	v, err := s.base.List(ctx)
	return usersFromModel(v), convertError(err)
}

// One returns a user in your space.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user
func (s *UserService) One(ctx context.Context, userID int) (*User, error) {
	v, err := s.base.One(ctx, userID)
	return userFromModel(v), convertError(err)
}

// Me returns your own user.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-own-user
func (s *UserService) Me(ctx context.Context) (*User, error) {
	v, err := s.base.Me(ctx)
	return userFromModel(v), convertError(err)
}

// Icon returns the icon image of a user.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-icon
func (s *UserService) Icon(ctx context.Context, userID int) (*FileData, error) {
	v, err := s.base.Icon(ctx, userID)
	return fileDataFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  UserActivityService
// ──────────────────────────────────────────────────────────────

// UserActivityService handles communication with the user activities-related methods of the Backlog API.
type UserActivityService struct {
	base *user.ActivityService

	// Option provides the options accepted by [UserActivityService] methods.
	Option *ActivityOptionService
}

// List returns a list of user activities.
//
// This method supports options returned by methods in [ActivityOptionService],
// such as:
//   - [ActivityOptionService.WithActivityTypeIDs]
//   - [ActivityOptionService.WithCount]
//   - [ActivityOptionService.WithMaxID]
//   - [ActivityOptionService.WithMinID]
//   - [ActivityOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-user-recent-updates
func (s *UserActivityService) List(ctx context.Context, userID int, opts ...RequestOption) ([]*Activity, error) {
	v, err := s.base.List(ctx, userID, toInnerOptions(opts)...)
	return activitiesFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newUserService(method *client.Method, option *option.OptionService) *UserService {
	return &UserService{
		base: user.NewService(method),

		Activity: newUserActivityService(method, option),
		Star:     newUserStarService(method, option),
	}
}

func newUserActivityService(method *client.Method, option *option.OptionService) *UserActivityService {
	return &UserActivityService{
		base:   user.NewActivityService(method),
		Option: newActivityOptionService(option),
	}
}

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

func userFromModel(m *model.User) *User {
	if m == nil {
		return nil
	}
	return &User{
		ID:          m.ID,
		UserID:      m.UserID,
		Name:        m.Name,
		RoleType:    Role(m.RoleType),
		Lang:        m.Lang,
		MailAddress: m.MailAddress,

		LastLoginTime: Timestamp{m.LastLoginTime},
	}
}

func usersFromModel(ms []*model.User) []*User {
	result := make([]*User, len(ms))
	for i, v := range ms {
		result[i] = userFromModel(v)
	}
	return result
}
