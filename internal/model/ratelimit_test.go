package model

import "testing"

func TestRateLimit_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "rateLimit": {
        "read": {"limit": 600}
    }
}`, RateLimit{
		RateLimit: RateLimitInfo{Read: &RateLimitTypeInfo{Limit: 600}},
	})
}

func TestRateLimitInfo_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "read": {"limit": 1},
    "update": {"limit": 2},
    "search": {"limit": 3},
    "icon": {"limit": 4}
}`, RateLimitInfo{
		Read:   &RateLimitTypeInfo{Limit: 1},
		Update: &RateLimitTypeInfo{Limit: 2},
		Search: &RateLimitTypeInfo{Limit: 3},
		Icon:   &RateLimitTypeInfo{Limit: 4},
	})
}

func TestRateLimitTypeInfo_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "limit": 600,
    "remaining": 599,
    "reset": 1603881873
}`, RateLimitTypeInfo{
		Limit:     600,
		Remaining: 599,
		Reset:     1603881873,
	})
}
