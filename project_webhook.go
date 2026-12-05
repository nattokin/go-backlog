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

// Webhook represents a webhook registered in a project.
type Webhook struct {
	ID              int
	Name            string
	Description     string
	HookURL         string
	AllEvent        bool
	ActivityTypeIDs []ActivityType
	CreatedUser     *User
	Created         Timestamp
	UpdatedUser     *User
	Updated         Timestamp
}

// ──────────────────────────────────────────────────────────────
//  ProjectWebhookService
// ──────────────────────────────────────────────────────────────

var projectWebhookCreateValidTypes = []option.APIParamOptionType{
	option.ParamName,
	option.ParamDescription,
	option.ParamHookURL,
	option.ParamAllEvent,
	option.ParamWebhookActivityTypeIDs,
}

var projectWebhookUpdateValidTypes = []option.APIParamOptionType{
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-webhooks
func (s *ProjectWebhookService) List(ctx context.Context, projectIDOrKey string) ([]*Webhook, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks")
	resp, err := s.method.Get(ctx, spath, nil)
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
// This method supports options returned by methods in [ProjectWebhookOptionService],
// such as:
//   - [ProjectWebhookOptionService.WithActivityTypeIDs]
//   - [ProjectWebhookOptionService.WithAllEvent]
//   - [ProjectWebhookOptionService.WithDescription]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-webhook
func (s *ProjectWebhookService) Create(ctx context.Context, projectIDOrKey, name, hookURL string, opts ...RequestOption) (*Webhook, error) {
	optSvc := &option.OptionService{}
	form := url.Values{}
	options := append([]*option.APIParamOption{optSvc.WithName(name), optSvc.WithHookURL(hookURL)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, projectWebhookCreateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks")
	resp, err := s.method.Post(ctx, spath, form)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-webhook
func (s *ProjectWebhookService) One(ctx context.Context, projectIDOrKey string, webhookID int) (*Webhook, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateWebhookID(webhookID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks", strconv.Itoa(webhookID))
	resp, err := s.method.Get(ctx, spath, nil)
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
// At least one option is required. This method supports options returned by
// methods in [ProjectWebhookOptionService], such as:
//   - [ProjectWebhookOptionService.WithActivityTypeIDs]
//   - [ProjectWebhookOptionService.WithAllEvent]
//   - [ProjectWebhookOptionService.WithDescription]
//   - [ProjectWebhookOptionService.WithHookURL]
//   - [ProjectWebhookOptionService.WithName]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-webhook
func (s *ProjectWebhookService) Update(ctx context.Context, projectIDOrKey string, webhookID int, opt RequestOption, opts ...RequestOption) (*Webhook, error) {
	form := url.Values{}
	options := append([]*option.APIParamOption{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateWebhookID(webhookID); ve != nil {
		ves = append(ves, ve)
	}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(form, projectWebhookUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks", strconv.Itoa(webhookID))
	resp, err := s.method.Patch(ctx, spath, form)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-webhook
func (s *ProjectWebhookService) Delete(ctx context.Context, projectIDOrKey string, webhookID int) (*Webhook, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateWebhookID(webhookID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "webhooks", strconv.Itoa(webhookID))
	resp, err := s.method.Delete(ctx, spath, nil)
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

// ProjectWebhookOptionService provides a domain-specific set of option builders
// for operations within the ProjectWebhookService.
type ProjectWebhookOptionService struct {
	base *option.OptionService
}

// WithActivityTypeIDs sets the activity types for webhook events.
// Use the [ActivityType] constants; other positive values are sent to the API as is.
func (s *ProjectWebhookOptionService) WithActivityTypeIDs(activityTypes []ActivityType) RequestOption {
	return &requestOption{opt: s.base.WithWebhookActivityTypeIDs(toInts(activityTypes))}
}

// WithAllEvent sets whether the webhook receives all events.
func (s *ProjectWebhookOptionService) WithAllEvent(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithAllEvent(enabled)}
}

// WithDescription sets the webhook description.
func (s *ProjectWebhookOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: s.base.WithDescription(description)}
}

// WithHookURL sets the webhook URL.
func (s *ProjectWebhookOptionService) WithHookURL(hookURL string) RequestOption {
	return &requestOption{opt: s.base.WithHookURL(hookURL)}
}

// WithName sets the webhook name.
func (s *ProjectWebhookOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: s.base.WithName(name)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectWebhookService(method *client.Method, option *option.OptionService) *ProjectWebhookService {
	return &ProjectWebhookService{
		method: method,

		Option: newWebhookOptionService(option),
	}
}

func newWebhookOptionService(option *option.OptionService) *ProjectWebhookOptionService {
	return &ProjectWebhookOptionService{base: option}
}
