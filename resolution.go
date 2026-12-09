package backlog

import (
	"context"
	"net/url"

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
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-resolution-list/
func (s *ResolutionService) List(ctx context.Context, opts ...RequestOption) ([]*Resolution, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "resolutions", query, cfg)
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
