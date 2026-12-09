package model

import "testing"

func TestRateLimitInfo_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "rateLimit": {
        "read": {"limit": 600}
    }
}`, RateLimitInfo{
		RateLimit: RateLimit{Read: &RateLimitTypeStatus{Limit: 600}},
	})
}

func TestRateLimit_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "read": {"limit": 1},
    "update": {"limit": 2},
    "search": {"limit": 3},
    "icon": {"limit": 4}
}`, RateLimit{
		Read:   &RateLimitTypeStatus{Limit: 1},
		Update: &RateLimitTypeStatus{Limit: 2},
		Search: &RateLimitTypeStatus{Limit: 3},
		Icon:   &RateLimitTypeStatus{Limit: 4},
	})
}

func TestRateLimitTypeStatus_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "limit": 600,
    "remaining": 599,
    "reset": 1603881873
}`, RateLimitTypeStatus{
		Limit:     600,
		Remaining: 599,
		Reset:     1603881873,
	})
}
