package model

// RateLimit represents the response of the rate limit endpoint.
type RateLimit struct {
	RateLimit RateLimitInfo `json:"rateLimit"`
}

// RateLimitInfo represents the rate limit of each request type.
type RateLimitInfo struct {
	Read   *RateLimitTypeInfo `json:"read,omitempty"`
	Update *RateLimitTypeInfo `json:"update,omitempty"`
	Search *RateLimitTypeInfo `json:"search,omitempty"`
	Icon   *RateLimitTypeInfo `json:"icon,omitempty"`
}

// RateLimitTypeInfo represents the rate limit of one request type.
// Reset is in UTC epoch seconds.
type RateLimitTypeInfo struct {
	Limit     int   `json:"limit,omitempty"`
	Remaining int   `json:"remaining,omitempty"`
	Reset     int64 `json:"reset,omitempty"`
}
