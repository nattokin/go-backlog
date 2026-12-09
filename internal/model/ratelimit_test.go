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
		RateLimit: APIRateLimits{Read: &APIRateLimit{Limit: 600}},
	})
}

func TestAPIRateLimits_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "read": {"limit": 1},
    "update": {"limit": 2},
    "search": {"limit": 3},
    "icon": {"limit": 4}
}`, APIRateLimits{
		Read:   &APIRateLimit{Limit: 1},
		Update: &APIRateLimit{Limit: 2},
		Search: &APIRateLimit{Limit: 3},
		Icon:   &APIRateLimit{Limit: 4},
	})
}

func TestAPIRateLimit_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "limit": 600,
    "remaining": 599,
    "reset": 1603881873
}`, APIRateLimit{
		Limit:     600,
		Remaining: 599,
		Reset:     1603881873,
	})
}
