package backlog

import (
	"context"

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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-priority-list/
func (s *PriorityService) List(ctx context.Context) ([]*Priority, error) {
	resp, err := s.method.Get(ctx, "priorities", nil, option.CallConfig{})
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
