package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// activityValidOptionTypes are the option types accepted by activity list endpoints.
var activityValidOptionTypes = []option.APIParamOptionType{
	option.ParamActivityTypeIDs,
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamCount,
	option.ParamOrder,
}

// activityService holds HTTP logic shared by the activity services of
// projects, spaces and users. It is spath-agnostic: callers supply the full
// sub-path and are responsible for validation and path construction.
type activityService struct {
	method *client.Method
}

// ApplyOptions validates and applies opts to query.
// Callers should call this before Fetch to separate option validation from HTTP.
func (s *activityService) ApplyOptions(query url.Values, opts ...*option.APIParamOption) error {
	return option.ApplyOptions(query, activityValidOptionTypes, nil, opts...)
}

// Fetch executes the GET request with pre-built query values.
func (s *activityService) Fetch(ctx context.Context, spath string, query url.Values) ([]*model.Activity, error) {
	resp, err := s.method.Get(ctx, spath, query)
	if err != nil {
		return nil, err
	}

	v := []*model.Activity{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return v, nil
}

// newActivityService returns a *activityService that sends requests through method.
func newActivityService(method *client.Method) *activityService {
	return &activityService{
		method: method,
	}
}
