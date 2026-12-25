package backlog

import (
	"context"
	"iter"
	"net/url"
	"slices"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  NotificationService
// ──────────────────────────────────────────────────────────────

var notificationFilterValidTypes = []option.ParamType{
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamOrder,
	option.ParamSenderID,
}

var notificationListValidTypes = slices.Concat(notificationFilterValidTypes,
	[]option.ParamType{
		option.ParamCount,
	})

var notificationCountValidTypes = []option.ParamType{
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
// The API returns up to 20 notifications unless
// [NotificationOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [NotificationOptionService]:
//   - [NotificationOptionService.WithCount]
//   - [NotificationOptionService.WithIDAfter]
//   - [NotificationOptionService.WithIDBefore]
//   - [NotificationOptionService.WithOrder]
//   - [NotificationOptionService.WithSenderID]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-notification/
func (s *NotificationService) List(ctx context.Context, opts ...RequestOption) ([]*Notification, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, notificationListValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, query, cfg)
}

// All returns an iterator that lazily fetches all notifications for the
// authenticated user with automatic pagination, along with any validation error
// encountered at call time.
//
// perPage controls how many notifications are fetched per API call (1-100).
// Iteration stops automatically when all notifications have been returned.
// The caller must not pass WithCount in opts; it is managed internally. If it
// is passed, an error is returned immediately.
//
// Pages are fetched by ID, from the newest notification unless [OrderAsc] is
// passed to [NotificationOptionService.WithOrder]. Notifications added or
// deleted while iterating do not shift later pages. Those added are returned
// only with [OrderAsc].
//
// [NotificationOptionService.WithIDAfter] and
// [NotificationOptionService.WithIDBefore] limit the range that is iterated
// over, such as the notifications added since the last one that was processed.
//
// This method supports the following options returned by methods in
// [NotificationOptionService]:
//   - [NotificationOptionService.WithIDAfter]
//   - [NotificationOptionService.WithIDBefore]
//   - [NotificationOptionService.WithOrder]
//   - [NotificationOptionService.WithSenderID]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-notification/
func (s *NotificationService) All(ctx context.Context, perPage int, opts ...RequestOption) (iter.Seq2[*Notification, error], error) {
	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.Apply(baseQuery, &cfg, notificationFilterValidTypes, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	id := func(n *Notification) int { return n.ID }
	return pagination.AllByID(ctx, perPage, baseQuery, id, func(ctx context.Context, query url.Values) ([]*Notification, error) {
		return s.list(ctx, query, cfg)
	}), nil
}

func (s *NotificationService) list(ctx context.Context, query url.Values, cfg option.CallConfig) ([]*Notification, error) {
	resp, err := s.method.Get(ctx, "notifications", query, cfg)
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
// This method supports the following options returned by methods in
// [NotificationOptionService]:
//   - [NotificationOptionService.WithAlreadyRead]
//   - [NotificationOptionService.WithResourceAlreadyRead]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-notification/
func (s *NotificationService) Count(ctx context.Context, opts ...RequestOption) (int, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, notificationCountValidTypes, nil, toInnerOptions(opts)...); err != nil {
		return 0, convertError(err)
	}

	resp, err := s.method.Get(ctx, "notifications/count", query, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// ResetUnreadCount marks all unread notifications of the authenticated user
// as read in the notification list (sets alreadyRead to true), and returns
// the number of notifications that were marked.
// It does not change resourceAlreadyRead; use [NotificationService.MarkAsRead] for that.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/reset-unread-notification-count/
func (s *NotificationService) ResetUnreadCount(ctx context.Context, opts ...RequestOption) (int, error) {
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return 0, convertError(err)
	}

	resp, err := s.method.Post(ctx, "notifications/markAsRead", form, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// MarkAsRead marks the target of the notification with the given ID as checked
// (sets resourceAlreadyRead to true).
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/read-notification/
func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID int, opts ...RequestOption) error {
	var ves validation.Errors
	if ve := validation.NotificationID(notificationID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return convertError(err)
	}

	spath := client.PathJoin("notifications", strconv.Itoa(notificationID), "markAsRead")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return convertError(err)
	}
	client.DiscardResponse(resp)

	return nil
}

// ──────────────────────────────────────────────────────────────
//  NotificationOptionService
// ──────────────────────────────────────────────────────────────

// NotificationOptionService provides the option builders for the methods of
// NotificationService.
type NotificationOptionService struct{}

// WithAlreadyRead filters notifications by whether they have been checked
// in the notification list.
func (s *NotificationOptionService) WithAlreadyRead(enabled bool) RequestOption {
	return &requestOption{opt: option.WithAlreadyRead(enabled).SetName("WithAlreadyRead")}
}

// WithCount sets the number of notifications to retrieve (1-100). The API
// returns up to 20 if this option is not passed.
func (s *NotificationOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithCount("count", count).SetName("WithCount")}
}

// WithIDAfter filters to the notifications whose ID is greater than id. The
// notification with this ID is not returned. The value must be at least 1. It
// sets the minId parameter of the API.
func (s *NotificationOptionService) WithIDAfter(id int) RequestOption {
	return &requestOption{opt: option.WithMinID("id", id).SetName("WithIDAfter")}
}

// WithIDBefore filters to the notifications whose ID is less than id. The
// notification with this ID is not returned. The value must be at least 1. It
// sets the maxId parameter of the API.
func (s *NotificationOptionService) WithIDBefore(id int) RequestOption {
	return &requestOption{opt: option.WithMaxID("id", id).SetName("WithIDBefore")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *NotificationOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// WithResourceAlreadyRead filters notifications by whether their target has
// been checked (see [NotificationService.MarkAsRead]).
// When it is set, only notifications in projects the user participates in are counted.
func (s *NotificationOptionService) WithResourceAlreadyRead(enabled bool) RequestOption {
	return &requestOption{opt: option.WithResourceAlreadyRead(enabled).SetName("WithResourceAlreadyRead")}
}

// WithSenderID filters notifications by the ID of the user who sent them.
func (s *NotificationOptionService) WithSenderID(id int) RequestOption {
	return &requestOption{opt: option.WithSenderID("id", id).SetName("WithSenderID")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newNotificationService(method *client.Method) *NotificationService {
	return &NotificationService{
		method: method,
		Option: newNotificationOptionService(),
	}
}

func newNotificationOptionService() *NotificationOptionService {
	return &NotificationOptionService{}
}
