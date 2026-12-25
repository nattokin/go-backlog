package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  ProjectActivityService
// ──────────────────────────────────────────────────────────────

// ProjectActivityService handles communication with the project activities-related methods of the Backlog API.
type ProjectActivityService struct {
	base *activityService

	// Option provides the options accepted by [ProjectActivityService] methods.
	Option *ActivityOptionService
}

// List returns a list of activities in the project.
//
// The API returns up to 20 activities unless
// [ActivityOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [ActivityOptionService]:
//   - [ActivityOptionService.WithActivityTypeIDs]
//   - [ActivityOptionService.WithCount]
//   - [ActivityOptionService.WithIDAfter]
//   - [ActivityOptionService.WithIDBefore]
//   - [ActivityOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-project-recent-updates/
func (s *ProjectActivityService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*Activity, error) {
	query := url.Values{}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, activityValidOptionTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "activities")
	return s.base.list(ctx, spath, query, cfg)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectActivityService(method *client.Method) *ProjectActivityService {
	return &ProjectActivityService{
		base:   newActivityService(method),
		Option: newActivityOptionService(),
	}
}
