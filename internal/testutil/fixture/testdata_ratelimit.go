package fixture

import backlog "github.com/nattokin/go-backlog"

type rateLimitFixtures struct {
	// RateLimitJSON has the keys that Get Rate Limit returned on a real space,
	// with made-up values.
	RateLimitJSON string
	RateLimit     *backlog.RateLimit
}

// RateLimit provides test fixtures for RateLimit-related tests.
var RateLimit = rateLimitFixtures{
	RateLimitJSON: `
{
    "rateLimit": {
        "read": {
            "limit": 600,
            "remaining": 599,
            "reset": 1603881873
        },
        "update": {
            "limit": 150,
            "remaining": 149,
            "reset": 1603881873
        },
        "search": {
            "limit": 150,
            "remaining": 148,
            "reset": 1603881873
        },
        "icon": {
            "limit": 60,
            "remaining": 60,
            "reset": 1603881873
        }
    }
}
`,
	RateLimit: &backlog.RateLimit{
		Read:   &backlog.RateLimitStatus{Limit: 600, Remaining: 599, Reset: mustTimestamp("2020-10-28T10:44:33Z")},
		Update: &backlog.RateLimitStatus{Limit: 150, Remaining: 149, Reset: mustTimestamp("2020-10-28T10:44:33Z")},
		Search: &backlog.RateLimitStatus{Limit: 150, Remaining: 148, Reset: mustTimestamp("2020-10-28T10:44:33Z")},
		Icon:   &backlog.RateLimitStatus{Limit: 60, Remaining: 60, Reset: mustTimestamp("2020-10-28T10:44:33Z")},
	},
}
