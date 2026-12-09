package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  PriorityService
// ──────────────────────────────────────────────────────────────

// PriorityService handles communication with the priority-related methods of the Backlog API.
type PriorityService struct {
	method *client.Method
}

// List returns a list of priorities.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-priority-list/
func (s *PriorityService) List(ctx context.Context, opts ...RequestOption) ([]*Priority, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "priorities", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Priority{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return prioritiesFromModel(v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newPriorityService(method *client.Method) *PriorityService {
	return &PriorityService{
		method: method,
	}
}
