package model

import (
	"testing"
	"time"
)

func TestTeam_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "team",
    "members": [{"id": 2}],
    "displayOrder": 3,
    "createdUser": {"id": 4},
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {"id": 5},
    "updated": "2024-01-02T00:00:00Z"
}`, Team{
		ID:           1,
		Name:         "team",
		Members:      []*User{{ID: 2}},
		DisplayOrder: 3,
		CreatedUser:  &User{ID: 4},
		Created:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUser:  &User{ID: 5},
		Updated:      time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	})
}
