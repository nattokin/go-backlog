package model

import (
	"testing"
	"time"
)

func TestRecentlyViewedIssue_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "issue": {"id": 1},
    "updated": "2024-01-01T00:00:00Z"
}`, RecentlyViewedIssue{
		Issue:   &Issue{ID: 1},
		Updated: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}

func TestRecentlyViewedProject_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "project": {"id": 1},
    "updated": "2024-01-01T00:00:00Z"
}`, RecentlyViewedProject{
		Project: &Project{ID: 1},
		Updated: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}

func TestRecentlyViewedWiki_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "page": {"id": 1},
    "updated": "2024-01-01T00:00:00Z"
}`, RecentlyViewedWiki{
		Page:    &Wiki{ID: 1},
		Updated: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}
