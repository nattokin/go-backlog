package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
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
//  ProjectActivityService
// ──────────────────────────────────────────────────────────────

// ProjectActivityService handles communication with the project activities-related methods of the Backlog API.
type ProjectActivityService struct {
	base *project.ActivityService

	// Option provides the options accepted by [ProjectActivityService] methods.
	Option *ActivityOptionService
}

// List returns a list of activities in the project.
//
// This method supports options returned by methods in [ActivityOptionService],
// such as:
//   - [ActivityOptionService.WithActivityTypeIDs]
//   - [ActivityOptionService.WithCount]
//   - [ActivityOptionService.WithMaxID]
//   - [ActivityOptionService.WithMinID]
//   - [ActivityOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-recent-updates
func (s *ProjectActivityService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*Activity, error) {
	v, err := s.base.List(ctx, projectIDOrKey, toInnerOptions(opts)...)
	return activitiesFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  ProjectWebhookService
// ──────────────────────────────────────────────────────────────

// ProjectWebhookService handles communication with the project webhook-related methods of the Backlog API.
type ProjectWebhookService struct {
	base *project.WebhookService
	// Option provides the options accepted by [ProjectWebhookService] methods.
	Option *ProjectWebhookOptionService
}

// List returns a list of webhooks in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-webhooks
func (s *ProjectWebhookService) List(ctx context.Context, projectIDOrKey string) ([]*Webhook, error) {
	v, err := s.base.List(ctx, projectIDOrKey)
	return webhooksFromModel(v), convertError(err)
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
	v, err := s.base.Add(ctx, projectIDOrKey, name, hookURL, toInnerOptions(opts)...)
	return webhookFromModel(v), convertError(err)
}

// One returns a webhook in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-webhook
func (s *ProjectWebhookService) One(ctx context.Context, projectIDOrKey string, webhookID int) (*Webhook, error) {
	v, err := s.base.One(ctx, projectIDOrKey, webhookID)
	return webhookFromModel(v), convertError(err)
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
func (s *ProjectWebhookService) Update(ctx context.Context, projectIDOrKey string, webhookID int, option RequestOption, opts ...RequestOption) (*Webhook, error) {
	v, err := s.base.Update(ctx, projectIDOrKey, webhookID, toInnerOption(option), toInnerOptions(opts)...)
	return webhookFromModel(v), convertError(err)
}

// Delete deletes a webhook.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-webhook
func (s *ProjectWebhookService) Delete(ctx context.Context, projectIDOrKey string, webhookID int) (*Webhook, error) {
	v, err := s.base.Delete(ctx, projectIDOrKey, webhookID)
	return webhookFromModel(v), convertError(err)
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
	ids := make([]int, len(activityTypes))
	for i, activityType := range activityTypes {
		ids[i] = int(activityType)
	}
	return &requestOption{opt: s.base.WithWebhookActivityTypeIDs(ids)}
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

func newProjectActivityService(method *client.Method, option *option.OptionService) *ProjectActivityService {
	return &ProjectActivityService{
		base:   project.NewActivityService(method),
		Option: newActivityOptionService(option),
	}
}

func newProjectWebhookService(method *client.Method, option *option.OptionService) *ProjectWebhookService {
	return &ProjectWebhookService{
		base:   project.NewWebhookService(method),
		Option: newWebhookOptionService(option),
	}
}

func newWebhookOptionService(option *option.OptionService) *ProjectWebhookOptionService {
	return &ProjectWebhookOptionService{base: option}
}

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

func webhookFromModel(m *model.Webhook) *Webhook {
	if m == nil {
		return nil
	}

	return &Webhook{
		ID:              m.ID,
		Name:            m.Name,
		Description:     m.Description,
		HookURL:         m.HookURL,
		AllEvent:        m.AllEvent,
		ActivityTypeIDs: activityTypesFromModel(m.ActivityTypeIDs),
		CreatedUser:     userFromModel(m.CreatedUser),
		Created:         Timestamp{m.Created},
		UpdatedUser:     userFromModel(m.UpdatedUser),
		Updated:         Timestamp{m.Updated},
	}
}

func activityTypesFromModel(ids []int) []ActivityType {
	if ids == nil {
		return nil
	}

	result := make([]ActivityType, len(ids))
	for i, v := range ids {
		result[i] = ActivityType(v)
	}
	return result
}

func webhooksFromModel(ms []*model.Webhook) []*Webhook {
	if ms == nil {
		return nil
	}

	result := make([]*Webhook, len(ms))
	for i, v := range ms {
		result[i] = webhookFromModel(v)
	}
	return result
}
