package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// activityValidOptionTypes are the option types accepted by activity list endpoints.
var activityValidOptionTypes = []option.ParamType{
	option.ParamActivityTypeIDs,
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamCount,
	option.ParamOrder,
}

// activityService holds the requests shared by [ProjectActivityService],
// [SpaceActivityService] and [UserActivityService].
type activityService struct {
	method *client.Method
}

// list returns the activities at spath, requested with query.
func (s *activityService) list(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) ([]*Activity, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Activity{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return activitiesFromModel(v), nil
}

// newActivityService returns a *activityService that sends requests through method.
func newActivityService(method *client.Method) *activityService {
	return &activityService{
		method: method,
	}
}
