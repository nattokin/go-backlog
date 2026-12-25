package fixture

import backlog "github.com/nattokin/go-backlog"

type issueFixtures struct {
	// SingleJSON has the keys that Get, Add, Update and Delete Issue returned on
	// a real space, with made-up values. The values of startDate, estimatedHours,
	// actualHours and parentIssueId were null there and follow the official
	// documentation. The external file link follows the keys that Get Issue
	// returned on a real space with a link to a file on Google Drive. The custom
	// fields follow the shape that Get Issue returned on a real space for each
	// type.
	SingleJSON string
	Single     backlog.Issue
	// ListJSON has the keys that Get Issue List returned on a real space, with
	// made-up values. childIssueSummary is returned only with
	// expand[]=childIssueSummary.
	ListJSON string
	List     []*backlog.Issue

	// LastPageJSON is a single-element array used to simulate
	// the last page of a paginated response in All tests. It has the same keys
	// as ListJSON.
	LastPageJSON string
}

// Issue provides test fixtures for Issue-related tests.
var Issue = issueFixtures{
	SingleJSON: `
{
    "id": 1,
    "projectId": 10,
    "issueKey": "PRJ-1",
    "keyId": 1,
    "issueType": {
        "id": 2,
        "projectId": 10,
        "name": "Bug",
        "color": "#990000",
        "displayOrder": 0
    },
    "summary": "First issue",
    "description": "Description of first issue",
    "resolution": {
        "id": 0,
        "name": "Fixed"
    },
    "priority": {
        "id": 3,
        "name": "Normal"
    },
    "status": {
        "id": 1,
        "projectId": 10,
        "name": "Open",
        "color": "#ed8077",
        "displayOrder": 1000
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
    "category": [
        {
            "id": 12,
            "projectId": 10,
            "name": "API",
            "displayOrder": 0
        }
    ],
    "versions": [
        {
            "id": 30,
            "projectId": 10,
            "name": "v1.0.0",
            "description": null,
            "startDate": "2024-01-01T00:00:00Z",
            "releaseDueDate": "2024-01-31T00:00:00Z",
            "archived": false,
            "displayOrder": 0
        }
    ],
    "milestone": [
        {
            "id": 31,
            "projectId": 10,
            "name": "v1.1.0",
            "description": null,
            "startDate": "2024-01-01T00:00:00Z",
            "releaseDueDate": "2024-01-31T00:00:00Z",
            "archived": false,
            "displayOrder": 1
        }
    ],
    "startDate": "2024-01-14T15:00:00Z",
    "dueDate": "2024-01-30T15:00:00Z",
    "estimatedHours": 8.5,
    "actualHours": 6.25,
    "parentIssueId": 100,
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
    "customFields": [
        {
            "id": 101,
            "fieldTypeId": 1,
            "name": "Text",
            "value": "sample text"
        },
        {
            "id": 102,
            "fieldTypeId": 2,
            "name": "Sentence",
            "value": "line 1\nline 2"
        },
        {
            "id": 103,
            "fieldTypeId": 3,
            "name": "Number",
            "value": 12.5
        },
        {
            "id": 104,
            "fieldTypeId": 4,
            "name": "Date",
            "value": "2024-02-01T00:00:00Z"
        },
        {
            "id": 105,
            "fieldTypeId": 5,
            "name": "Single list",
            "value": {
                "id": 1,
                "name": "Item A",
                "displayOrder": 0
            }
        },
        {
            "id": 106,
            "fieldTypeId": 6,
            "name": "Multiple list",
            "value": [
                {
                    "id": 1,
                    "name": "Item A",
                    "displayOrder": 0
                },
                {
                    "id": 2,
                    "name": "Item B",
                    "displayOrder": 1
                }
            ]
        },
        {
            "id": 107,
            "fieldTypeId": 7,
            "name": "Checkbox",
            "value": [
                {
                    "id": 1,
                    "name": "Item A",
                    "displayOrder": 0
                }
            ],
            "otherValue": "other text"
        },
        {
            "id": 108,
            "fieldTypeId": 8,
            "name": "Radio",
            "value": {
                "id": 2,
                "name": "Item B",
                "displayOrder": 1
            },
            "otherValue": null
        }
    ],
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
    "sharedFiles": [],
    "externalFileLinks": [
        {
            "id": 3,
            "serviceType": "google-drive",
            "name": "Design.pdf",
            "url": "https://drive.example.com/file/d/1a2b3c/view",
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
            "created": "2024-01-10T09:40:00Z",
            "updatedUser": {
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
            "updated": "2024-01-10T09:40:00Z"
        }
    ],
    "stars": [
        {
            "id": 75,
            "comment": null,
            "url": "https://example.backlog.com/view/PRJ-1",
            "title": "[PRJ-1] First issue",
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
	Single: backlog.Issue{
		ID:        1,
		ProjectID: 10,
		IssueKey:  "PRJ-1",
		KeyID:     1,
		IssueType: &backlog.IssueType{
			ID:           2,
			ProjectID:    10,
			Name:         "Bug",
			Color:        "#990000",
			DisplayOrder: 0,
		},
		Summary:     "First issue",
		Description: "Description of first issue",
		Resolution:  &backlog.Resolution{ID: 0, Name: "Fixed"},
		Priority:    &backlog.Priority{ID: 3, Name: "Normal"},
		Status: &backlog.Status{
			ID:           1,
			ProjectID:    10,
			Name:         "Open",
			Color:        "#ed8077",
			DisplayOrder: 1000,
		},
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
		Categories: []*backlog.Category{
			{ID: 12, ProjectID: 10, Name: "API", DisplayOrder: 0},
		},
		Versions: []*backlog.Version{
			{
				ID:             30,
				ProjectID:      10,
				Name:           "v1.0.0",
				StartDate:      mustTimestamp("2024-01-01T00:00:00Z"),
				ReleaseDueDate: mustTimestamp("2024-01-31T00:00:00Z"),
				DisplayOrder:   0,
			},
		},
		Milestones: []*backlog.Version{
			{
				ID:             31,
				ProjectID:      10,
				Name:           "v1.1.0",
				StartDate:      mustTimestamp("2024-01-01T00:00:00Z"),
				ReleaseDueDate: mustTimestamp("2024-01-31T00:00:00Z"),
				DisplayOrder:   1,
			},
		},
		StartDate:      mustTimestamp("2024-01-14T15:00:00Z"),
		DueDate:        mustTimestamp("2024-01-30T15:00:00Z"),
		EstimatedHours: ptrFloat64(8.5),
		ActualHours:    ptrFloat64(6.25),
		ParentIssueID:  100,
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
		CustomFields: []*backlog.IssueCustomField{
			{
				ID:   101,
				Type: backlog.CustomFieldTypeText,
				Name: "Text",
				Text: "sample text",
			},
			{
				ID:   102,
				Type: backlog.CustomFieldTypeSentence,
				Name: "Sentence",
				Text: "line 1\nline 2",
			},
			{
				ID:     103,
				Type:   backlog.CustomFieldTypeNumber,
				Name:   "Number",
				Number: ptrFloat64(12.5),
			},
			{
				ID:   104,
				Type: backlog.CustomFieldTypeDate,
				Name: "Date",
				Date: mustTimestamp("2024-02-01T00:00:00Z"),
			},
			{
				ID:   105,
				Type: backlog.CustomFieldTypeSingleList,
				Name: "Single list",
				Items: []*backlog.CustomFieldItem{
					{ID: 1, Name: "Item A", DisplayOrder: 0},
				},
			},
			{
				ID:   106,
				Type: backlog.CustomFieldTypeMultipleList,
				Name: "Multiple list",
				Items: []*backlog.CustomFieldItem{
					{ID: 1, Name: "Item A", DisplayOrder: 0},
					{ID: 2, Name: "Item B", DisplayOrder: 1},
				},
			},
			{
				ID:   107,
				Type: backlog.CustomFieldTypeCheckbox,
				Name: "Checkbox",
				Items: []*backlog.CustomFieldItem{
					{ID: 1, Name: "Item A", DisplayOrder: 0},
				},
				OtherValue: "other text",
			},
			{
				ID:   108,
				Type: backlog.CustomFieldTypeRadio,
				Name: "Radio",
				Items: []*backlog.CustomFieldItem{
					{ID: 2, Name: "Item B", DisplayOrder: 1},
				},
			},
		},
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
		SharedFiles: []*backlog.SharedFile{},
		ExternalFileLinks: []*backlog.ExternalFileLink{
			{
				ID:          3,
				ServiceType: "google-drive",
				Name:        "Design.pdf",
				URL:         "https://drive.example.com/file/d/1a2b3c/view",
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
				Created: mustTimestamp("2024-01-10T09:40:00Z"),
				UpdatedUser: &backlog.User{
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
				Updated: mustTimestamp("2024-01-10T09:40:00Z"),
			},
		},
		Stars: []*backlog.Star{
			{
				ID:    75,
				URL:   "https://example.backlog.com/view/PRJ-1",
				Title: "[PRJ-1] First issue",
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
        "id": 1,
        "projectId": 10,
        "issueKey": "PRJ-1",
        "keyId": 1,
        "issueType": {
            "id": 2,
            "projectId": 10,
            "name": "Bug",
            "color": "#990000",
            "displayOrder": 0
        },
        "summary": "First issue",
        "description": "Description of first issue",
        "resolution": null,
        "priority": {
            "id": 3,
            "name": "Normal"
        },
        "status": {
            "id": 1,
            "projectId": 10,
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
        "childIssueSummary": {
            "total": 3,
            "closed": 1
        },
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
        "customFields": [],
        "attachments": [],
        "sharedFiles": [],
        "externalFileLinks": [],
        "stars": []
    },
    {
        "id": 2,
        "projectId": 10,
        "issueKey": "PRJ-2",
        "keyId": 2,
        "issueType": {
            "id": 3,
            "projectId": 10,
            "name": "Task",
            "color": "#7ea800",
            "displayOrder": 1
        },
        "summary": "Second issue",
        "description": "",
        "resolution": null,
        "priority": {
            "id": 2,
            "name": "High"
        },
        "status": {
            "id": 2,
            "projectId": 10,
            "name": "In Progress",
            "color": "#4488c5",
            "displayOrder": 2000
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
        "created": "2024-01-11T10:00:00Z",
        "updatedUser": {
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
        "updated": "2024-01-15T14:30:00Z",
        "customFields": [],
        "attachments": [],
        "sharedFiles": [],
        "externalFileLinks": [],
        "stars": []
    }
]
`,
	List: []*backlog.Issue{
		{
			ID:        1,
			ProjectID: 10,
			IssueKey:  "PRJ-1",
			KeyID:     1,
			IssueType: &backlog.IssueType{
				ID:           2,
				ProjectID:    10,
				Name:         "Bug",
				Color:        "#990000",
				DisplayOrder: 0,
			},
			Summary:     "First issue",
			Description: "Description of first issue",
			Priority:    &backlog.Priority{ID: 3, Name: "Normal"},
			Status: &backlog.Status{
				ID:           1,
				ProjectID:    10,
				Name:         "Open",
				Color:        "#ed8077",
				DisplayOrder: 1000,
			},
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
			Updated:           mustTimestamp("2024-01-10T09:00:00Z"),
			CustomFields:      []*backlog.IssueCustomField{},
			Attachments:       []*backlog.Attachment{},
			SharedFiles:       []*backlog.SharedFile{},
			ExternalFileLinks: []*backlog.ExternalFileLink{},
			Stars:             []*backlog.Star{},

			ChildIssueSummary: &backlog.ChildIssueSummary{Total: 3, Closed: 1},
		},
		{
			ID:        2,
			ProjectID: 10,
			IssueKey:  "PRJ-2",
			KeyID:     2,
			IssueType: &backlog.IssueType{
				ID:           3,
				ProjectID:    10,
				Name:         "Task",
				Color:        "#7ea800",
				DisplayOrder: 1,
			},
			Summary:  "Second issue",
			Priority: &backlog.Priority{ID: 2, Name: "High"},
			Status: &backlog.Status{
				ID:           2,
				ProjectID:    10,
				Name:         "In Progress",
				Color:        "#4488c5",
				DisplayOrder: 2000,
			},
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
			Created: mustTimestamp("2024-01-11T10:00:00Z"),
			UpdatedUser: &backlog.User{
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
			Updated:           mustTimestamp("2024-01-15T14:30:00Z"),
			CustomFields:      []*backlog.IssueCustomField{},
			Attachments:       []*backlog.Attachment{},
			SharedFiles:       []*backlog.SharedFile{},
			ExternalFileLinks: []*backlog.ExternalFileLink{},
			Stars:             []*backlog.Star{},
		},
	},
	LastPageJSON: `
[
    {
        "id": 3,
        "projectId": 10,
        "issueKey": "PRJ-3",
        "keyId": 3,
        "issueType": {
            "id": 2,
            "projectId": 10,
            "name": "Bug",
            "color": "#990000",
            "displayOrder": 0
        },
        "summary": "last issue",
        "description": "",
        "resolution": null,
        "priority": {
            "id": 3,
            "name": "Normal"
        },
        "status": {
            "id": 1,
            "projectId": 10,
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
        "customFields": [],
        "attachments": [],
        "sharedFiles": [],
        "externalFileLinks": [],
        "stars": []
    }
]
`,
}
