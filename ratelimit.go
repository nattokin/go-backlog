package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  RateLimit models
// ──────────────────────────────────────────────────────────────

// RateLimit represents the rate limits currently applied to you, one for each
// request type. A field is nil when the response does not include that
// request type.
type RateLimit struct {
	Read   *RateLimitStatus
	Update *RateLimitStatus
	Search *RateLimitStatus
	Icon   *RateLimitStatus
}

// ──────────────────────────────────────────────────────────────
//  RateLimitService
// ──────────────────────────────────────────────────────────────

// RateLimitService handles communication with the rate limit-related methods of the Backlog API.
type RateLimitService struct {
	method *client.Method
}

// Info returns the rate limits currently applied to you.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-rate-limit/
func (s *RateLimitService) Info(ctx context.Context, opts ...RequestOption) (*RateLimit, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "rateLimit", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.RateLimitInfo{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return rateLimitFromModel(&v.RateLimit), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newRateLimitService(method *client.Method) *RateLimitService {
	return &RateLimitService{
		method: method,
	}
}
