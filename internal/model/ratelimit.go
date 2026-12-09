package model

// RateLimit represents the response of the rate limit endpoint.
type RateLimit struct {
	RateLimit APIRateLimits `json:"rateLimit"`
}

// APIRateLimits represents the rate limit of each request type.
type APIRateLimits struct {
	Read   *APIRateLimit `json:"read,omitempty"`
	Update *APIRateLimit `json:"update,omitempty"`
	Search *APIRateLimit `json:"search,omitempty"`
	Icon   *APIRateLimit `json:"icon,omitempty"`
}

// APIRateLimit represents the rate limit of one request type.
// Reset is in UTC epoch seconds.
type APIRateLimit struct {
	Limit     int   `json:"limit,omitempty"`
	Remaining int   `json:"remaining,omitempty"`
	Reset     int64 `json:"reset,omitempty"`
}
