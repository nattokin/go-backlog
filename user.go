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

	// Option provides the options accepted by [UserService] methods.
	Option *UserOptionService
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

// Create creates a user in your space.
//
// roleType specifies the role of the user. Use the [Role] constants; other positive
// values are sent to the API as is.
//
// This endpoint is not listed in the Backlog API documentation, although
// the official Backlog client libraries (backlog-js and backlog4j) still
// implement it. Whether it is still available is unverified and may depend
// on the space.
func (s *UserService) Create(ctx context.Context, userID, password, name, mailAddress string, roleType Role) (*User, error) {
	v, err := s.base.Create(ctx, userID, password, name, mailAddress, int(roleType))
	return userFromModel(v), convertError(err)
}

// Update updates a user in your space.
//
// At least one option is required. This method supports options returned by
// methods in [UserOptionService], such as:
//   - [UserOptionService.WithMailAddress]
//   - [UserOptionService.WithName]
//   - [UserOptionService.WithPassword]
//   - [UserOptionService.WithRoleType]
//
// This endpoint is not listed in the Backlog API documentation, although
// the official Backlog JavaScript client library (backlog-js) still
// implements it. Whether it is still available is unverified and may depend
// on the space.
func (s *UserService) Update(ctx context.Context, userID int, option RequestOption, opts ...RequestOption) (*User, error) {
	v, err := s.base.Update(ctx, userID, toInnerOption(option), toInnerOptions(opts)...)
	return userFromModel(v), convertError(err)
}

// Delete deletes a user from your space.
//
// This endpoint is not listed in the Backlog API documentation, although
// the official Backlog client libraries (backlog-js and backlog4j) still
// implement it. Whether it is still available is unverified and may depend
// on the space.
func (s *UserService) Delete(ctx context.Context, userID int) (*User, error) {
	v, err := s.base.Delete(ctx, userID)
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
//  UserOptionService
// ──────────────────────────────────────────────────────────────

// UserOptionService provides a domain-specific set of option builders
// for operations within the UserService.
type UserOptionService struct {
	base *option.OptionService
}

// WithMailAddress sets the mail address of a user.
func (s *UserOptionService) WithMailAddress(mail string) RequestOption {
	return &requestOption{opt: s.base.WithMailAddress(mail)}
}

// WithName sets the name of a user.
func (s *UserOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: s.base.WithName(name)}
}

// WithPassword sets the password of a user.
func (s *UserOptionService) WithPassword(password string) RequestOption {
	return &requestOption{opt: s.base.WithPassword(password)}
}

// WithRoleType sets the role type of a user.
// Use the [Role] constants; other positive values are sent to the API as is.
func (s *UserOptionService) WithRoleType(role Role) RequestOption {
	return &requestOption{opt: s.base.WithRoleType(int(role))}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newUserService(method *client.Method, option *option.OptionService) *UserService {
	return &UserService{
		base: user.NewService(method),

		Activity: newUserActivityService(method, option),
		Star:     newUserStarService(method, option),

		Option: newUserOptionService(option),
	}
}

func newUserActivityService(method *client.Method, option *option.OptionService) *UserActivityService {
	return &UserActivityService{
		base:   user.NewActivityService(method),
		Option: newActivityOptionService(option),
	}
}

func newUserOptionService(option *option.OptionService) *UserOptionService {
	return &UserOptionService{
		base: option,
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
