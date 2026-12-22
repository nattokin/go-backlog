package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type attachmentFixtures struct {
	// SingleJSON has the keys that Delete Issue Attachment, Delete Pull Request
	// Attachments and Remove Wiki Attachment returned on a real space, with
	// made-up values.
	SingleJSON string
	Single     *backlog.Attachment
	// ListJSON has the keys that Get List of Issue Attachments, Get List of Pull
	// Request Attachments and Get List of Wiki Attachments returned on a real
	// space, with made-up values.
	ListJSON string
	List     []*backlog.Attachment
	// SingleListJSON has the keys that Attach File to Wiki returned on a real
	// space, with made-up values.
	SingleListJSON string
	SingleList     []*backlog.Attachment
	// UploadJSON has the keys that Post Attachment File returned on a real space,
	// with made-up values.
	UploadJSON string
	Upload     *backlog.Attachment
}

// Attachment provides test fixtures for Attachment-related tests.
var Attachment = attachmentFixtures{
	SingleJSON: `
{
    "id": 8,
    "name": "IMG0088.png",
    "size": 5563,
    "createdUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "mailAddress": "eguchi@nulab.example",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "created": "2014-10-28T09:24:43Z"
}
`,
	Single: &backlog.Attachment{
		ID:   8,
		Name: "IMG0088.png",
		Size: 5563,
		CreatedUser: &backlog.User{
			ID:          1,
			UserID:      "admin",
			Name:        "admin",
			RoleType:    backlog.RoleAdministrator,
			Lang:        "ja",
			MailAddress: "eguchi@nulab.example",
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
				Name:     "admin",
				UniqueID: "admin",
				IconURL:  "https://example.com/icons/admin.png",
			},
			Keyword:       "admin ADMIN",
			LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
		},
		Created: mustTimestamp("2014-10-28T09:24:43Z"),
	},
	ListJSON: `
[
    {
        "id": 2,
        "name": "A.png",
        "size": 196186,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2014-07-11T06:26:05Z"
    },
    {
        "id": 5,
        "name": "B.png",
        "size": 201257,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2014-07-11T06:26:05Z"
    }
]
`,
	List: []*backlog.Attachment{
		{
			ID:   2,
			Name: "A.png",
			Size: 196186,
			CreatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "eguchi@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2014-07-11T06:26:05Z"),
		},
		{
			ID:   5,
			Name: "B.png",
			Size: 201257,
			CreatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "eguchi@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2014-07-11T06:26:05Z"),
		},
	},
	SingleListJSON: `
[
    {
        "id": 2,
        "name": "A.png",
        "size": 196186,
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example",
            "nulabAccount": {
                "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
                "name": "admin",
                "uniqueId": "admin",
                "iconUrl": "https://example.com/icons/admin.png"
            },
            "keyword": "admin ADMIN",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        },
        "created": "2014-07-11T06:26:05Z"
    }
]
`,
	SingleList: []*backlog.Attachment{
		{
			ID:   2,
			Name: "A.png",
			Size: 196186,
			CreatedUser: &backlog.User{
				ID:          1,
				UserID:      "admin",
				Name:        "admin",
				RoleType:    backlog.RoleAdministrator,
				Lang:        "ja",
				MailAddress: "eguchi@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
					Name:     "admin",
					UniqueID: "admin",
					IconURL:  "https://example.com/icons/admin.png",
				},
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			},
			Created: mustTimestamp("2014-07-11T06:26:05Z"),
		},
	},
	UploadJSON: `
{
    "id": 1,
    "name": "test.txt",
    "size": 8857
}
`,
	Upload: &backlog.Attachment{
		ID:   1,
		Name: "test.txt",
		Size: 8857,
	},
}
