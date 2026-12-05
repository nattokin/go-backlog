package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
)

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
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectActivityService(method *client.Method, option *option.OptionService) *ProjectActivityService {
	return &ProjectActivityService{
		base:   project.NewActivityService(method),
		Option: newActivityOptionService(option),
	}
}
