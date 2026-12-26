package backlog

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// Webhook represents a webhook registered in a project.
type Webhook struct {
	ID              int
	Name            string
	Description     string
	HookURL         string
	AllEvent        bool
	ActivityTypeIDs []ActivityType
	CreatedUser     *User
	Created         time.Time
	UpdatedUser     *User
	Updated         time.Time
}

// ──────────────────────────────────────────────────────────────
//  ProjectWebhookService
// ──────────────────────────────────────────────────────────────

var projectWebhookCreateValidTypes = []option.ParamType{
	option.ParamDescription,
	option.ParamAllEvent,
	option.ParamWebhookActivityTypeIDs,
}

var projectWebhookUpdateValidTypes = []option.ParamType{
	option.ParamName,
	option.ParamDescription,
	option.ParamHookURL,
	option.ParamAllEvent,
	option.ParamWebhookActivityTypeIDs,
}

// ProjectWebhookService handles communication with the project webhook-related methods of the Backlog API.
type ProjectWebhookService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectWebhookService] methods.
	Option *ProjectWebhookOptionService
}

// List returns a list of webhooks in the project.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-webhooks/
func (s *ProjectWebhookService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*Webhook, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Webhook{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return webhooksFromModel(v), nil
}

// Create creates a webhook in the project.
//
// The webhook needs at least one event: pass true to
// [ProjectWebhookOptionService.WithAllEvent], or the events to
// [ProjectWebhookOptionService.WithActivityTypeIDs]. Without either, the API
// returns an error.
//
// Only administrators and project administrators can use this method.
//
// This method supports the following options returned by methods in
// [ProjectWebhookOptionService]:
//   - [ProjectWebhookOptionService.WithActivityTypeIDs]
//   - [ProjectWebhookOptionService.WithAllEvent]
//   - [ProjectWebhookOptionService.WithDescription]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-webhook/
func (s *ProjectWebhookService) Create(ctx context.Context, projectIDOrKey, name, hookURL string, opts ...RequestOption) (*Webhook, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithName("name", name), option.WithHookURL("hookURL", hookURL)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, projectWebhookCreateValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Webhook{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return webhookFromModel(&v), nil
}

// One returns a webhook in the project.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-webhook/
func (s *ProjectWebhookService) One(ctx context.Context, projectIDOrKey string, webhookID int, opts ...RequestOption) (*Webhook, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.WebhookID(webhookID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks", strconv.Itoa(webhookID))
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Webhook{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return webhookFromModel(&v), nil
}

// Update updates a webhook.
//
// Only administrators and project administrators can use this method.
//
// At least one option that sets a parameter is required.
//
// This method supports the following options returned by methods in
// [ProjectWebhookOptionService]:
//   - [ProjectWebhookOptionService.WithActivityTypeIDs]
//   - [ProjectWebhookOptionService.WithAllEvent]
//   - [ProjectWebhookOptionService.WithDescription]
//   - [ProjectWebhookOptionService.WithHookURL]
//   - [ProjectWebhookOptionService.WithName]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-webhook/
func (s *ProjectWebhookService) Update(ctx context.Context, projectIDOrKey string, webhookID int, opt RequestOption, opts ...RequestOption) (*Webhook, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.WebhookID(webhookID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.ApplyRequired(form, &cfg, projectWebhookUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks", strconv.Itoa(webhookID))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Webhook{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return webhookFromModel(&v), nil
}

// Delete deletes a webhook.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-webhook/
func (s *ProjectWebhookService) Delete(ctx context.Context, projectIDOrKey string, webhookID int, opts ...RequestOption) (*Webhook, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.WebhookID(webhookID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks", strconv.Itoa(webhookID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Webhook{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return webhookFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  ProjectWebhookOptionService
// ──────────────────────────────────────────────────────────────

// ProjectWebhookOptionService provides the option builders for the methods of
// ProjectWebhookService.
type ProjectWebhookOptionService struct{}

// WithActivityTypeIDs sets the activity types for webhook events.
// Use the [ActivityType] constants; other positive values are sent to the API as is.
// activityTypes must not be empty.
func (s *ProjectWebhookOptionService) WithActivityTypeIDs(activityTypes []ActivityType) RequestOption {
	return &requestOption{opt: option.WithWebhookActivityTypeIDs("activityTypes", toInts(activityTypes)).SetName("WithActivityTypeIDs")}
}

// WithAllEvent sets whether the webhook receives all events.
func (s *ProjectWebhookOptionService) WithAllEvent(enabled bool) RequestOption {
	return &requestOption{opt: option.WithAllEvent(enabled).SetName("WithAllEvent")}
}

// WithDescription sets the webhook description.
func (s *ProjectWebhookOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: option.WithDescription(description).SetName("WithDescription")}
}

// WithHookURL sets the webhook URL.
func (s *ProjectWebhookOptionService) WithHookURL(hookURL string) RequestOption {
	return &requestOption{opt: option.WithHookURL("hookURL", hookURL).SetName("WithHookURL")}
}

// WithName sets the webhook name.
func (s *ProjectWebhookOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: option.WithName("name", name).SetName("WithName")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectWebhookService(method *client.Method) *ProjectWebhookService {
	return &ProjectWebhookService{
		method: method,

		Option: newWebhookOptionService(),
	}
}

func newWebhookOptionService() *ProjectWebhookOptionService {
	return &ProjectWebhookOptionService{}
}
