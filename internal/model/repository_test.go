package model

import (
	"testing"
	"time"
)

func TestPullRequest_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "projectId": 2,
    "repositoryId": 3,
    "number": 4,
    "summary": "summary",
    "description": "description",
    "base": "main",
    "branch": "feature",
    "status": {"id": 5},
    "assignee": {"id": 6},
    "issue": {"id": 7},
    "baseCommit": "aaaaaaa",
    "branchCommit": "bbbbbbb",
    "mergeCommit": "ccccccc",
    "closeAt": "2024-01-01T00:00:00Z",
    "mergeAt": "2024-01-02T00:00:00Z",
    "createdUser": {"id": 8},
    "created": "2024-01-03T00:00:00Z",
    "updatedUser": {"id": 9},
    "updated": "2024-01-04T00:00:00Z",
    "attachments": [{"id": 10}],
    "stars": [{"id": 11}]
}`, PullRequest{
		ID:           1,
		ProjectID:    2,
		RepositoryID: 3,
		Number:       4,
		Summary:      "summary",
		Description:  "description",
		Base:         "main",
		Branch:       "feature",
		Status:       &Status{ID: 5},
		Assignee:     &User{ID: 6},
		Issue:        &Issue{ID: 7},
		BaseCommit:   "aaaaaaa",
		BranchCommit: "bbbbbbb",
		MergeCommit:  "ccccccc",
		CloseAt:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		MergeAt:      time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		CreatedUser:  &User{ID: 8},
		Created:      time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		UpdatedUser:  &User{ID: 9},
		Updated:      time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
		Attachments:  []*Attachment{{ID: 10}},
		Stars:        []*Star{{ID: 11}},
	})
}

func TestRepository_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "projectId": 2,
    "name": "repo",
    "description": "description",
    "hookUrl": "https://example.com/hook",
    "httpUrl": "https://example.backlog.com/git/TEST/repo.git",
    "sshUrl": "git@example.backlog.com:/TEST/repo.git",
    "displayOrder": 3,
    "pushedAt": "2024-01-01T00:00:00Z",
    "createdUser": {"id": 4},
    "created": "2024-01-02T00:00:00Z",
    "updatedUser": {"id": 5},
    "updated": "2024-01-03T00:00:00Z"
}`, Repository{
		ID:           1,
		ProjectID:    2,
		Name:         "repo",
		Description:  "description",
		HookURL:      "https://example.com/hook",
		HTTPURL:      "https://example.backlog.com/git/TEST/repo.git",
		SSHURL:       "git@example.backlog.com:/TEST/repo.git",
		DisplayOrder: 3,
		PushedAt:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedUser:  &User{ID: 4},
		Created:      time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		UpdatedUser:  &User{ID: 5},
		Updated:      time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
	})
}
