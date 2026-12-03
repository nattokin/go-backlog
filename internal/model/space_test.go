package model

import (
	"testing"
	"time"
)

func TestDiskUsageSpace_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "capacity": 1,
    "issue": 2,
    "details": [{"projectId": 3}]
}`, DiskUsageSpace{
		DiskUsageBase: DiskUsageBase{Issue: 2},
		Capacity:      1,
		Details:       []*DiskUsageProject{{ProjectID: 3}},
	})
}

func TestSpace_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "spaceKey": "example",
    "name": "Example",
    "ownerId": 1,
    "lang": "ja",
    "timezone": "Asia/Tokyo",
    "reportSendTime": "08:00:00",
    "textFormattingRule": "markdown",
    "created": "2024-01-01T00:00:00Z",
    "updated": "2024-01-02T00:00:00Z"
}`, Space{
		SpaceKey:           "example",
		Name:               "Example",
		OwnerID:            1,
		Lang:               "ja",
		Timezone:           "Asia/Tokyo",
		ReportSendTime:     "08:00:00",
		TextFormattingRule: "markdown",
		Created:            time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Updated:            time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	})
}

func TestSpaceNotification_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "content": "notification",
    "updated": "2024-01-01T00:00:00Z"
}`, SpaceNotification{
		Content: "notification",
		Updated: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}
