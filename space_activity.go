package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/space"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  SpaceActivityService
// ──────────────────────────────────────────────────────────────

// SpaceActivityService handles communication with the space activities-related methods of the Backlog API.
type SpaceActivityService struct {
	base *space.ActivityService

	// Option provides the options accepted by [SpaceActivityService] methods.
	Option *ActivityOptionService
}

// List returns a list of activities in your space.
//
// This method supports options returned by methods in [ActivityOptionService],
// such as:
//   - [ActivityOptionService.WithActivityTypeIDs]
//   - [ActivityOptionService.WithCount]
//   - [ActivityOptionService.WithMaxID]
//   - [ActivityOptionService.WithMinID]
//   - [ActivityOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-recent-updates
func (s *SpaceActivityService) List(ctx context.Context, opts ...RequestOption) ([]*Activity, error) {
	v, err := s.base.List(ctx, toInnerOptions(opts)...)
	return activitiesFromModel(v), convertError(err)
}

// One returns a single activity by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-activity
func (s *SpaceActivityService) One(ctx context.Context, activityID int) (*Activity, error) {
	v, err := s.base.One(ctx, activityID)
	return activityFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newSpaceActivityService(method *client.Method, option *option.OptionService) *SpaceActivityService {
	return &SpaceActivityService{
		base:   space.NewActivityService(method),
		Option: newActivityOptionService(option),
	}
}
