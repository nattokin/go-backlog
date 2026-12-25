package fixture

import backlog "github.com/nattokin/go-backlog"

type pullRequestFixtures struct {
	// SingleJSON has the keys that Get, Add and Update Pull Request returned on a
	// real space, with made-up values. It is a pull request merged on the web.
	SingleJSON string
	Single     backlog.PullRequest
	// ListJSON has the keys that Get Pull Request List returned on a real space,
	// with made-up values. The first pull request is open and the second is
	// closed.
	ListJSON string
	List     []*backlog.PullRequest

	// LastPageJSON is a single-element array used to simulate
	// the last page of a paginated response in All tests. It has the same keys
	// as ListJSON.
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
        "id": 3,
        "name": "Merged"
    },
    "assignee": {
        "id": 2,
        "userId": "user1",
        "name": "User One",
        "roleType": 2,
        "lang": "en",
        "mailAddress": "user1@example.com",
        "nulabAccount": {
            "nulabId": "Xk4TnB7cVq2LwYz8RfHs5JmDpGa9EuCt3NbKe6WxQy1AoZiUv0",
            "name": "User One",
            "uniqueId": "user1",
            "iconUrl": "https://example.com/icons/user1.png"
        },
        "keyword": "User One USER ONE",
        "lastLoginTime": "2022-09-02T08:15:20Z"
    },
    "issue": {
        "id": 31,
        "projectId": 3,
        "issueKey": "TEST-1",
        "keyId": 1,
        "issueType": {
            "id": 2,
            "projectId": 3,
            "name": "Bug",
            "color": "#990000",
            "displayOrder": 0
        },
        "summary": "related issue",
        "description": "",
        "resolution": null,
        "priority": {
            "id": 3,
            "name": "Normal"
        },
        "status": {
            "id": 1,
            "projectId": 3,
            "name": "Open",
            "color": "#ed8077",
            "displayOrder": 1000
        },
        "assignee": null,
        "category": [],
        "versions": [],
        "milestone": [],
        "startDate": null,
        "dueDate": null,
        "estimatedHours": null,
        "actualHours": null,
        "parentIssueId": null,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2024-01-09T09:00:00Z",
        "updatedUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "updated": "2024-01-09T09:00:00Z",
        "customFields": [],
        "attachments": [],
        "sharedFiles": [],
        "externalFileLinks": [],
        "stars": []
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
        "mailAddress": "admin@example.com",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "created": "2024-01-10T09:00:00Z",
    "updatedUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "admin@example.com",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "updated": "2024-01-10T09:00:00Z",
    "attachments": [
        {
            "id": 8,
            "name": "screenshot.png",
            "size": 5563,
            "createdUser": {
                "id": 2,
                "userId": "user1",
                "name": "User One",
                "roleType": 2,
                "lang": "en",
                "mailAddress": "user1@example.com",
                "nulabAccount": {
                    "nulabId": "Xk4TnB7cVq2LwYz8RfHs5JmDpGa9EuCt3NbKe6WxQy1AoZiUv0",
                    "name": "User One",
                    "uniqueId": "user1",
                    "iconUrl": "https://example.com/icons/user1.png"
                },
                "keyword": "User One USER ONE",
                "lastLoginTime": "2022-09-02T08:15:20Z"
            },
            "created": "2024-01-10T09:30:00Z"
        }
    ],
    "stars": [
        {
            "id": 75,
            "comment": null,
            "url": "https://example.backlog.com/git/TEST/repo/pullRequests/1",
            "title": "[TEST/repo#1] test PR",
            "presenter": {
                "id": 2,
                "userId": "user1",
                "name": "User One",
                "roleType": 2,
                "lang": "en",
                "mailAddress": "user1@example.com",
                "nulabAccount": {
                    "nulabId": "Xk4TnB7cVq2LwYz8RfHs5JmDpGa9EuCt3NbKe6WxQy1AoZiUv0",
                    "name": "User One",
                    "uniqueId": "user1",
                    "iconUrl": "https://example.com/icons/user1.png"
                },
                "keyword": "User One USER ONE",
                "lastLoginTime": "2022-09-02T08:15:20Z"
            },
            "created": "2024-01-10T10:00:00Z"
        }
    ]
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
		Status:       &backlog.PullRequestStatus{ID: 3, Name: "Merged"},
		Assignee: &backlog.User{
			ID:          2,
			UserID:      "user1",
			Name:        "User One",
			RoleType:    backlog.RoleNoRestriction,
			Lang:        "en",
			MailAddress: "user1@example.com",
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Xk4TnB7cVq2LwYz8RfHs5JmDpGa9EuCt3NbKe6WxQy1AoZiUv0",
				Name:     "User One",
				UniqueID: "user1",
				IconURL:  "https://example.com/icons/user1.png",
			},
			Keyword:       "User One USER ONE",
			LastLoginTime: mustTimestamp("2022-09-02T08:15:20Z"),
		},
		Issue: &backlog.Issue{
			ID:         31,
			ProjectID:  3,
			IssueKey:   "TEST-1",
			KeyID:      1,
			IssueType:  &backlog.IssueType{ID: 2, ProjectID: 3, Name: "Bug", Color: "#990000"},
			Summary:    "related issue",
			Priority:   &backlog.Priority{ID: 3, Name: "Normal"},
			Status:     &backlog.Status{ID: 1, ProjectID: 3, Name: "Open", Color: "#ed8077", DisplayOrder: 1000},
			Categories: []*backlog.Category{},
			Versions:   []*backlog.Version{},
			Milestones: []*backlog.Version{},
			CreatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2024-01-09T09:00:00Z"),
			UpdatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Updated:           mustTimestamp("2024-01-09T09:00:00Z"),
			CustomFields:      []*backlog.IssueCustomField{},
			Attachments:       []*backlog.Attachment{},
			SharedFiles:       []*backlog.SharedFile{},
			ExternalFileLinks: []*backlog.ExternalFileLink{},
			Stars:             []*backlog.Star{},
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
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
				Name:     "admin",
				UniqueID: "admin",
				IconURL:  "https://example.com/icons/admin.png",
			},
			Keyword:       "admin ADMIN",
			LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
		},
		Created: mustTimestamp("2024-01-10T09:00:00Z"),
		UpdatedUser: &backlog.User{
			ID:          1,
			UserID:      "admin",
			Name:        "admin",
			RoleType:    backlog.RoleAdministrator,
			Lang:        "ja",
			MailAddress: "admin@example.com",
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
				Name:     "admin",
				UniqueID: "admin",
				IconURL:  "https://example.com/icons/admin.png",
			},
			Keyword:       "admin ADMIN",
			LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
		},
		Updated: mustTimestamp("2024-01-10T09:00:00Z"),
		Attachments: []*backlog.Attachment{
			{
				ID:   8,
				Name: "screenshot.png",
				Size: 5563,
				CreatedUser: &backlog.User{
					ID:          2,
					UserID:      "user1",
					Name:        "User One",
					RoleType:    backlog.RoleNoRestriction,
					Lang:        "en",
					MailAddress: "user1@example.com",
					NulabAccount: &backlog.NulabAccount{
						NulabID:  "Xk4TnB7cVq2LwYz8RfHs5JmDpGa9EuCt3NbKe6WxQy1AoZiUv0",
						Name:     "User One",
						UniqueID: "user1",
						IconURL:  "https://example.com/icons/user1.png",
					},
					Keyword:       "User One USER ONE",
					LastLoginTime: mustTimestamp("2022-09-02T08:15:20Z"),
				},
				Created: mustTimestamp("2024-01-10T09:30:00Z"),
			},
		},
		Stars: []*backlog.Star{
			{
				ID:    75,
				URL:   "https://example.backlog.com/git/TEST/repo/pullRequests/1",
				Title: "[TEST/repo#1] test PR",
				Presenter: &backlog.User{
					ID:          2,
					UserID:      "user1",
					Name:        "User One",
					RoleType:    backlog.RoleNoRestriction,
					Lang:        "en",
					MailAddress: "user1@example.com",
					NulabAccount: &backlog.NulabAccount{
						NulabID:  "Xk4TnB7cVq2LwYz8RfHs5JmDpGa9EuCt3NbKe6WxQy1AoZiUv0",
						Name:     "User One",
						UniqueID: "user1",
						IconURL:  "https://example.com/icons/user1.png",
					},
					Keyword:       "User One USER ONE",
					LastLoginTime: mustTimestamp("2022-09-02T08:15:20Z"),
				},
				Created: mustTimestamp("2024-01-10T10:00:00Z"),
			},
		},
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
        "mergeCommit": null,
        "closeAt": null,
        "mergeAt": null,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2024-01-10T09:00:00Z",
        "updatedUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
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
        "mergeCommit": null,
        "closeAt": "2024-01-11T10:00:00Z",
        "mergeAt": null,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2024-01-11T10:00:00Z",
        "updatedUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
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
			CreatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2024-01-10T09:00:00Z"),
			UpdatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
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
			CloseAt:      mustTimestamp("2024-01-11T10:00:00Z"),
			CreatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2024-01-11T10:00:00Z"),
			UpdatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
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
            "mailAddress": "admin@example.com",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2024-01-12T10:00:00Z",
        "updatedUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "admin@example.com",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "updated": "2024-01-12T10:00:00Z",
        "attachments": [],
        "stars": []
    }
]
`,
}
