package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  ResolutionService
// ──────────────────────────────────────────────────────────────

// ResolutionService handles communication with the resolution-related methods of the Backlog API.
type ResolutionService struct {
	method *client.Method
}

// List returns a list of resolutions.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-resolution-list/
func (s *ResolutionService) List(ctx context.Context) ([]*Resolution, error) {
	resp, err := s.method.Get(ctx, "resolutions", nil, option.CallConfig{})
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Resolution{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return resolutionsFromModel(v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newResolutionService(method *client.Method) *ResolutionService {
	return &ResolutionService{
		method: method,
	}
}
