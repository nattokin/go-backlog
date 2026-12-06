package backlog

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  NotificationService
// ──────────────────────────────────────────────────────────────

var notificationListValidTypes = []option.APIParamOptionType{
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamCount,
	option.ParamOrder,
	option.ParamSenderID,
}

var notificationCountValidTypes = []option.APIParamOptionType{
	option.ParamAlreadyRead,
	option.ParamResourceAlreadyRead,
}

// NotificationService handles communication with the notification-related methods of the Backlog API.
// All endpoints are scoped to the authenticated user, so no userID argument is needed.
type NotificationService struct {
	method *client.Method

	// Option provides the options accepted by [NotificationService] methods.
	Option *NotificationOptionService
}

// List returns a list of notifications for the authenticated user.
//
// This method supports options returned by methods in [NotificationOptionService],
// such as:
//   - [NotificationOptionService.WithCount]
//   - [NotificationOptionService.WithMaxID]
//   - [NotificationOptionService.WithMinID]
//   - [NotificationOptionService.WithOrder]
//   - [NotificationOptionService.WithSenderID]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-notification
func (s *NotificationService) List(ctx context.Context, opts ...RequestOption) ([]*Notification, error) {
	query := url.Values{}
	if err := option.ApplyOptions(query, notificationListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "notifications", query)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Notification{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return notificationsFromModel(v), nil
}

// Count returns the number of notifications for the authenticated user.
//
// This method supports options returned by methods in [NotificationOptionService],
// such as:
//   - [NotificationOptionService.WithAlreadyRead]
//   - [NotificationOptionService.WithResourceAlreadyRead]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-notification
func (s *NotificationService) Count(ctx context.Context, opts ...RequestOption) (int, error) {
	query := url.Values{}
	if err := option.ApplyOptions(query, notificationCountValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return 0, convertError(err)
	}

	resp, err := s.method.Get(ctx, "notifications/count", query)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := decodeCount(resp)
	return v, convertError(err)
}

// ResetUnreadCount marks all unread notifications of the authenticated user
// as read in the notification list (sets alreadyRead to true), and returns
// the number of notifications that were marked.
// It does not change resourceAlreadyRead; use [NotificationService.MarkAsRead] for that.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/reset-unread-notification-count
func (s *NotificationService) ResetUnreadCount(ctx context.Context) (int, error) {
	resp, err := s.method.Post(ctx, "notifications/markAsRead", nil)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := decodeCount(resp)
	return v, convertError(err)
}

// MarkAsRead marks the target of the notification with the given ID as checked
// (sets resourceAlreadyRead to true).
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/read-notification
func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID int) error {
	var ves validation.Errors
	if ve := validate.ValidateNotificationID(notificationID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return convertError(ves)
	}

	spath := client.PathJoin("notifications", strconv.Itoa(notificationID), "markAsRead")
	resp, err := s.method.Post(ctx, spath, nil)
	if err != nil {
		return convertError(err)
	}
	client.DiscardResponse(resp)

	return nil
}

// ──────────────────────────────────────────────────────────────
//  NotificationOptionService
// ──────────────────────────────────────────────────────────────

// NotificationOptionService provides a domain-specific set of option builders
// for operations within the NotificationService.
type NotificationOptionService struct {
	base *option.OptionService
}

// WithAlreadyRead filters notifications by whether they have been checked
// in the notification list.
func (s *NotificationOptionService) WithAlreadyRead(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithAlreadyRead(enabled)}
}

// WithCount sets the number of notifications to retrieve (1-100).
func (s *NotificationOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithMaxID sets the maximum notification ID to filter results.
func (s *NotificationOptionService) WithMaxID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMaxID(id)}
}

// WithMinID sets the minimum notification ID to filter results.
func (s *NotificationOptionService) WithMinID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMinID(id)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *NotificationOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// WithResourceAlreadyRead filters notifications by whether their target has
// been checked (see [NotificationService.MarkAsRead]).
// When it is set, only notifications in projects the user participates in are counted.
func (s *NotificationOptionService) WithResourceAlreadyRead(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithResourceAlreadyRead(enabled)}
}

// WithSenderID filters notifications by the ID of the user who sent them.
func (s *NotificationOptionService) WithSenderID(id int) RequestOption {
	return &requestOption{opt: s.base.WithSenderID(id)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newNotificationService(method *client.Method, option *option.OptionService) *NotificationService {
	return &NotificationService{
		method: method,
		Option: newNotificationOptionService(option),
	}
}

func newNotificationOptionService(option *option.OptionService) *NotificationOptionService {
	return &NotificationOptionService{
		base: option,
	}
}

// decodeCount decodes a response of the form {"count": N}.
func decodeCount(resp *http.Response) (int, error) {
	var v struct {
		Count int `json:"count"`
	}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return 0, err
	}

	return v.Count, nil
}
