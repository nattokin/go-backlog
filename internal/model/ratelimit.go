package model

// RateLimitInfo represents the response of the rate limit endpoint.
type RateLimitInfo struct {
	RateLimit RateLimit `json:"rateLimit"`
}

// RateLimit represents the rate limit of each request type.
type RateLimit struct {
	Read   *RateLimitTypeStatus `json:"read,omitempty"`
	Update *RateLimitTypeStatus `json:"update,omitempty"`
	Search *RateLimitTypeStatus `json:"search,omitempty"`
	Icon   *RateLimitTypeStatus `json:"icon,omitempty"`
}

// RateLimitTypeStatus represents the rate limit status of one request type.
// Reset is in UTC epoch seconds.
type RateLimitTypeStatus struct {
	Limit     int   `json:"limit,omitempty"`
	Remaining int   `json:"remaining,omitempty"`
	Reset     int64 `json:"reset,omitempty"`
}
