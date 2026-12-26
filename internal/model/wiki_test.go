package model

import (
	"testing"
	"time"
)

func TestWiki_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "projectId": 2,
    "name": "Home",
    "content": "content",
    "tags": [{"id": 3}],
    "attachments": [{"id": 4}],
    "sharedFiles": [{"id": 5}],
    "stars": [{"id": 6}],
    "migration": {"documentId": "019d46599c2d7e19adfa562d5b9019a6", "status": 3},
    "createdUser": {"id": 7},
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {"id": 8},
    "updated": "2024-01-02T00:00:00Z"
}`, Wiki{
		ID:          1,
		ProjectID:   2,
		Name:        "Home",
		Content:     "content",
		Tags:        []*Tag{{ID: 3}},
		Attachments: []*Attachment{{ID: 4}},
		SharedFiles: []*SharedFile{{ID: 5}},
		Stars:       []*Star{{ID: 6}},
		Migration:   &WikiMigration{DocumentID: "019d46599c2d7e19adfa562d5b9019a6", Status: 3},
		CreatedUser: &User{ID: 7},
		Created:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUser: &User{ID: 8},
		Updated:     time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	})
}

func TestWikiHistory_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "pageId": 1,
    "version": 2,
    "name": "Home",
    "content": "content",
    "createdUser": {"id": 3},
    "created": "2024-01-01T00:00:00Z"
}`, WikiHistory{
		PageID:      1,
		Version:     2,
		Name:        "Home",
		Content:     "content",
		CreatedUser: &User{ID: 3},
		Created:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}
