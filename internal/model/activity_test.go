package model

import (
	"testing"
	"time"
)

func TestActivity_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "project": {"id": 2},
    "type": 3,
    "content": {"id": 4},
    "notifications": [{"id": 5}],
    "createdUser": {"id": 6},
    "created": "2024-01-01T00:00:00Z"
}`, Activity{
		ID:            1,
		Project:       &Project{ID: 2},
		Type:          3,
		Content:       &ActivityContent{ID: 4},
		Notifications: []*Notification{{ID: 5}},
		CreatedUser:   &User{ID: 6},
		Created:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}

func TestActivityContent_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "key_id": 2,
    "summary": "summary",
    "description": "description",
    "comment": {"id": 3}
}`, ActivityContent{
		ID:          1,
		KeyID:       2,
		Summary:     "summary",
		Description: "description",
		Comment:     &Comment{ID: 3},
	})
}
