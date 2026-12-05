package fixture

import backlog "github.com/nattokin/go-backlog"

type pullRequestFixtures struct {
	SingleJSON string
	Single     backlog.PullRequest
	ListJSON   string
	List       []*backlog.PullRequest

	// LastPageJSON is a single-element array used to simulate
	// the last page of a paginated response in All tests.
	LastPageJSON string
}

// PullRequest provides test fixtures for PullRequest-related tests.
var PullRequest = pullRequestFixtures{
	SingleJSON: `
{
    "id": 2,
    "projectId": 3,
    "repositoryId": 5,
    "number": 1,
    "summary": "test PR",
    "description": "test description",
    "base": "main",
    "branch": "feature/foo",
    "status": {
        "id": 1,
        "name": "Open"
    },
    "assignee": {
        "id": 2,
        "userId": "user1",
        "name": "User One",
        "roleType": 2,
        "lang": "en",
        "mailAddress": "user1@example.com"
    },
    "issue": {
        "id": 31,
        "projectId": 3,
        "issueKey": "TEST-1",
        "keyId": 1,
        "summary": "related issue"
    },
    "baseCommit": "0123456789abcdef",
    "branchCommit": "fedcba9876543210",
    "mergeCommit": "abc123def456",
    "closeAt": "2024-01-12T09:00:00Z",
    "mergeAt": "2024-01-12T09:00:00Z",
    "createdUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "admin@example.com"
    },
    "created": "2024-01-10T09:00:00Z",
    "updatedUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "admin@example.com"
    },
    "updated": "2024-01-10T09:00:00Z",
    "attachments": [],
    "stars": []
}
`,
	Single: backlog.PullRequest{
		ID:           2,
		ProjectID:    3,
		RepositoryID: 5,
		Number:       1,
		Summary:      "test PR",
		Description:  "test description",
		Base:         "main",
		Branch:       "feature/foo",
		Status:       &backlog.PullRequestStatus{ID: 1, Name: "Open"},
		Assignee: &backlog.User{
			ID:          2,
			UserID:      "user1",
			Name:        "User One",
			RoleType:    backlog.RoleNormalUser,
			Lang:        "en",
			MailAddress: "user1@example.com",
		},
		Issue: &backlog.Issue{
			ID:        31,
			ProjectID: 3,
			IssueKey:  "TEST-1",
			KeyID:     1,
			Summary:   "related issue",
		},
		BaseCommit:   "0123456789abcdef",
		BranchCommit: "fedcba9876543210",
		MergeCommit:  "abc123def456",
		CloseAt:      mustTimestamp("2024-01-12T09:00:00Z"),
		MergeAt:      mustTimestamp("2024-01-12T09:00:00Z"),
		CreatedUser: &backlog.User{
			ID:          1,
			UserID:      "admin",
			Name:        "admin",
			RoleType:    backlog.RoleAdministrator,
			Lang:        "ja",
			MailAddress: "admin@example.com",
		},
		Created: mustTimestamp("2024-01-10T09:00:00Z"),
		UpdatedUser: &backlog.User{
			ID:          1,
			UserID:      "admin",
			Name:        "admin",
			RoleType:    backlog.RoleAdministrator,
			Lang:        "ja",
			MailAddress: "admin@example.com",
		},
		Updated:     mustTimestamp("2024-01-10T09:00:00Z"),
		Attachments: []*backlog.Attachment{},
		Stars:       []*backlog.Star{},
	},
	ListJSON: `
[
    {
        "id": 2,
        "projectId": 3,
        "repositoryId": 5,
        "number": 1,
        "summary": "test PR",
        "description": "test description",
        "base": "main",
        "branch": "feature/foo",
        "status": {
            "id": 1,
            "name": "Open"
        },
        "assignee": null,
        "issue": null,
        "baseCommit": null,
        "branchCommit": null,
        "mergeCommit": "abc123def456",
        "closeAt": null,
        "mergeAt": null,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com"
        },
        "created": "2024-01-10T09:00:00Z",
        "updatedUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com"
        },
        "updated": "2024-01-10T09:00:00Z",
        "attachments": [],
        "stars": []
    },
    {
        "id": 3,
        "projectId": 3,
        "repositoryId": 5,
        "number": 2,
        "summary": "second PR",
        "description": "",
        "base": "main",
        "branch": "feature/bar",
        "status": {
            "id": 2,
            "name": "Closed"
        },
        "assignee": null,
        "issue": null,
        "baseCommit": null,
        "branchCommit": null,
        "closeAt": null,
        "mergeAt": null,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com"
        },
        "created": "2024-01-11T10:00:00Z",
        "updatedUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com"
        },
        "updated": "2024-01-11T10:00:00Z",
        "attachments": [],
        "stars": []
    }
]
`,
	List: []*backlog.PullRequest{
		{
			ID:           2,
			ProjectID:    3,
			RepositoryID: 5,
			Number:       1,
			Summary:      "test PR",
			Description:  "test description",
			Base:         "main",
			Branch:       "feature/foo",
			Status:       &backlog.PullRequestStatus{ID: 1, Name: "Open"},
			MergeCommit:  "abc123def456",
			CreatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
			},
			Created: mustTimestamp("2024-01-10T09:00:00Z"),
			UpdatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
			},
			Updated:     mustTimestamp("2024-01-10T09:00:00Z"),
			Attachments: []*backlog.Attachment{},
			Stars:       []*backlog.Star{},
		},
		{
			ID:           3,
			ProjectID:    3,
			RepositoryID: 5,
			Number:       2,
			Summary:      "second PR",
			Base:         "main",
			Branch:       "feature/bar",
			Status:       &backlog.PullRequestStatus{ID: 2, Name: "Closed"},
			CreatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
			},
			Created: mustTimestamp("2024-01-11T10:00:00Z"),
			UpdatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
			},
			Updated:     mustTimestamp("2024-01-11T10:00:00Z"),
			Attachments: []*backlog.Attachment{},
			Stars:       []*backlog.Star{},
		},
	},
	LastPageJSON: `
[
    {
        "id": 4,
        "projectId": 3,
        "repositoryId": 5,
        "number": 3,
        "summary": "last PR",
        "description": "",
        "base": "main",
        "branch": "feature/baz",
        "status": {
            "id": 1,
            "name": "Open"
        },
        "assignee": null,
        "issue": null,
        "baseCommit": null,
        "branchCommit": null,
        "mergeCommit": null,
        "closeAt": null,
        "mergeAt": null,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com"
        },
        "created": "2024-01-12T10:00:00Z",
        "updatedUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com"
        },
        "updated": "2024-01-12T10:00:00Z",
        "attachments": [],
        "stars": []
    }
]
`,
}
