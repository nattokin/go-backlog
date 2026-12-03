package model

import (
	"testing"
	"time"
)

func TestStar_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "comment": "comment",
    "url": "https://example.backlog.com/view/TEST-1",
    "title": "title",
    "presenter": {"id": 2},
    "created": "2024-01-01T00:00:00Z"
}`, Star{
		ID:        1,
		Comment:   "comment",
		URL:       "https://example.backlog.com/view/TEST-1",
		Title:     "title",
		Presenter: &User{ID: 2},
		Created:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}
