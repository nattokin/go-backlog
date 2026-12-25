package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type sharedFileFixtures struct {
	// SingleJSON has the keys that Remove Link to Shared File from Issue and
	// from Wiki returned on a real space, with made-up values.
	SingleJSON string
	Single     *backlog.SharedFile
	// SingleListJSON has the keys that Link Shared Files to Issue and to Wiki
	// returned on a real space, with made-up values.
	SingleListJSON string
	SingleList     []*backlog.SharedFile
	// ListJSON has the keys that Get List of Shared Files, Get List of Linked
	// Shared Files and Get List of Shared Files on Wiki returned on a real space,
	// with made-up values. updatedUser was null in Get List of Shared Files, as in
	// the second file; its object in the first follows the official documentation.
	ListJSON string
	List     []*backlog.SharedFile
}

// SharedFile provides test fixtures for SharedFile-related tests.
var SharedFile = sharedFileFixtures{
	SingleJSON: `
{
    "id": 454403,
    "projectId": 1,
    "type": "file",
    "dir": "/icon/",
    "name": "01_buz.png",
    "size": 2735,
    "createdUser": {
        "id": 5686,
        "userId": "takada",
        "name": "takada",
        "roleType": 2,
        "lang": "ja",
        "mailAddress": "takada@nulab.example",
        "nulabAccount": {
            "nulabId": "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
            "name": "takada",
            "uniqueId": "takada",
            "iconUrl": "https://example.com/icons/takada.png"
        },
        "keyword": "takada TAKADA",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "created": "2009-02-27T03:26:15Z",
    "updatedUser": {
        "id": 5686,
        "userId": "takada",
        "name": "takada",
        "roleType": 2,
        "lang": "ja",
        "mailAddress": "takada@nulab.example",
        "nulabAccount": {
            "nulabId": "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
            "name": "takada",
            "uniqueId": "takada",
            "iconUrl": "https://example.com/icons/takada.png"
        },
        "keyword": "takada TAKADA",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "updated": "2009-03-03T16:57:47Z"
}
`,
	Single: &backlog.SharedFile{
		ID:   454403,
		Type: backlog.SharedFileTypeFile,
		Dir:  "/icon/",
		Name: "01_buz.png",
		Size: 2735,
		CreatedUser: &backlog.User{
			ID:          5686,
			UserID:      "takada",
			Name:        "takada",
			RoleType:    backlog.RoleNoRestriction,
			Lang:        "ja",
			MailAddress: "takada@nulab.example",
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
				Name:     "takada",
				UniqueID: "takada",
				IconURL:  "https://example.com/icons/takada.png",
			},
			Keyword:       "takada TAKADA",
			LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
		},
		Created: mustTimestamp("2009-02-27T03:26:15Z"),
		UpdatedUser: &backlog.User{
			ID:          5686,
			UserID:      "takada",
			Name:        "takada",
			RoleType:    backlog.RoleNoRestriction,
			Lang:        "ja",
			MailAddress: "takada@nulab.example",
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
				Name:     "takada",
				UniqueID: "takada",
				IconURL:  "https://example.com/icons/takada.png",
			},
			Keyword:       "takada TAKADA",
			LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
		},
		Updated: mustTimestamp("2009-03-03T16:57:47Z"),

		ProjectID: 1,
	},
	SingleListJSON: `
[
    {
        "id": 454403,
        "projectId": 1,
        "type": "file",
        "dir": "/icon/",
        "name": "01_buz.png",
        "size": 2735,
        "createdUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example",
            "nulabAccount": {
                "nulabId": "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
                "name": "takada",
                "uniqueId": "takada",
                "iconUrl": "https://example.com/icons/takada.png"
            },
            "keyword": "takada TAKADA",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2009-02-27T03:26:15Z",
        "updatedUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example",
            "nulabAccount": {
                "nulabId": "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
                "name": "takada",
                "uniqueId": "takada",
                "iconUrl": "https://example.com/icons/takada.png"
            },
            "keyword": "takada TAKADA",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "updated": "2009-03-03T16:57:47Z"
    }
]
`,
	SingleList: []*backlog.SharedFile{
		{
			ID:   454403,
			Type: backlog.SharedFileTypeFile,
			Dir:  "/icon/",
			Name: "01_buz.png",
			Size: 2735,
			CreatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNoRestriction,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
					Name:     "takada",
					UniqueID: "takada",
					IconURL:  "https://example.com/icons/takada.png",
				},
				Keyword:       "takada TAKADA",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2009-02-27T03:26:15Z"),
			UpdatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNoRestriction,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
					Name:     "takada",
					UniqueID: "takada",
					IconURL:  "https://example.com/icons/takada.png",
				},
				Keyword:       "takada TAKADA",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Updated: mustTimestamp("2009-03-03T16:57:47Z"),

			ProjectID: 1,
		},
	},
	ListJSON: `
[
    {
        "id": 454403,
        "projectId": 1,
        "type": "file",
        "dir": "/icon/",
        "name": "01_buz.png",
        "size": 2735,
        "createdUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example",
            "nulabAccount": {
                "nulabId": "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
                "name": "takada",
                "uniqueId": "takada",
                "iconUrl": "https://example.com/icons/takada.png"
            },
            "keyword": "takada TAKADA",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2009-02-27T03:26:15Z",
        "updatedUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example",
            "nulabAccount": {
                "nulabId": "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
                "name": "takada",
                "uniqueId": "takada",
                "iconUrl": "https://example.com/icons/takada.png"
            },
            "keyword": "takada TAKADA",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "updated": "2009-03-03T16:57:47Z"
    },
    {
        "id": 454404,
        "projectId": 1,
        "type": "file",
        "dir": "/docs/",
        "name": "readme.md",
        "size": 512,
        "createdUser": {
            "id": 5686,
            "userId": "takada",
            "name": "takada",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "takada@nulab.example",
            "nulabAccount": {
                "nulabId": "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
                "name": "takada",
                "uniqueId": "takada",
                "iconUrl": "https://example.com/icons/takada.png"
            },
            "keyword": "takada TAKADA",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2009-02-27T03:26:15Z",
        "updatedUser": null,
        "updated": "2009-03-03T16:57:47Z"
    }
]
`,
	List: []*backlog.SharedFile{
		{
			ID:   454403,
			Type: backlog.SharedFileTypeFile,
			Dir:  "/icon/",
			Name: "01_buz.png",
			Size: 2735,
			CreatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNoRestriction,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
					Name:     "takada",
					UniqueID: "takada",
					IconURL:  "https://example.com/icons/takada.png",
				},
				Keyword:       "takada TAKADA",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2009-02-27T03:26:15Z"),
			UpdatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNoRestriction,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
					Name:     "takada",
					UniqueID: "takada",
					IconURL:  "https://example.com/icons/takada.png",
				},
				Keyword:       "takada TAKADA",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Updated: mustTimestamp("2009-03-03T16:57:47Z"),

			ProjectID: 1,
		},
		{
			ID:   454404,
			Type: backlog.SharedFileTypeFile,
			Dir:  "/docs/",
			Name: "readme.md",
			Size: 512,
			CreatedUser: &backlog.User{
				ID:          5686,
				UserID:      "takada",
				Name:        "takada",
				RoleType:    backlog.RoleNoRestriction,
				Lang:        "ja",
				MailAddress: "takada@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Tk7RmW3xQz9LcVb2HsYp5NdJf8GaEu4XtKe6MoBi1ZqCvAw0Dr",
					Name:     "takada",
					UniqueID: "takada",
					IconURL:  "https://example.com/icons/takada.png",
				},
				Keyword:       "takada TAKADA",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2009-02-27T03:26:15Z"),
			Updated: mustTimestamp("2009-03-03T16:57:47Z"),

			ProjectID: 1,
		},
	},
}
