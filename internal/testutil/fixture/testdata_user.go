package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type userFixtures struct {
	// SingleJSON has the keys that Add and Delete Project User, and Add and Delete
	// Project Administrator returned on a real space, with made-up values.
	SingleJSON string
	Single     *backlog.User
	// ListJSON has the keys that Get Project User List and Get List of Project
	// Administrators returned on a real space, with made-up values. The second
	// user has no Nulab account, as in Get User List, and the last has never
	// logged in.
	ListJSON string
	List     []*backlog.User
}

// User provides test fixtures for User-related tests.
var User = userFixtures{
	SingleJSON: `
{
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
}
`,
	Single: &backlog.User{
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
		Keyword: "admin ADMIN",

		LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
	},
	ListJSON: `
[ 
    { 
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
    { 
        "id": 2, 
        "userId": "normal_user", 
        "name": "normal_user", 
        "roleType": 2, 
        "lang": "ja", 
        "mailAddress": "sato@nulab.example",
        "nulabAccount": null,
        "keyword": "normal_user NORMAL_USER",
        "lastLoginTime": "2022-09-02T08:15:20Z"
    },
    { 
        "id": 3, 
        "userId": "reporter", 
        "name": "reporter", 
        "roleType": 3, 
        "lang": "ja", 
        "mailAddress": "yamada@nulab.example",
        "nulabAccount": {
            "nulabId": "Vc8NqY2mKz5RtLb7HwXj3PdFs9GaEu6TkBe4MoCi1ZxQvAn0Wr",
            "name": "reporter",
            "uniqueId": "reporter",
            "iconUrl": "https://example.com/icons/reporter.png"
        },
        "keyword": "reporter REPORTER",
        "lastLoginTime": "2022-09-03T10:05:00Z"
    },
    { 
        "id": 4, 
        "userId": "viewer", 
        "name": "viewer", 
        "roleType": 4, 
        "lang": "ja", 
        "mailAddress": "tanaka@nulab.example",
        "nulabAccount": {
            "nulabId": "Hd5WkP9tQm2XzLc7VbRy4NsJf8GaEu3TgKe6MoBi1YpCvAx0Zq",
            "name": "viewer",
            "uniqueId": "viewer",
            "iconUrl": "https://example.com/icons/viewer.png"
        },
        "keyword": "viewer VIEWER",
        "lastLoginTime": null
    }
] 
`,
	List: []*backlog.User{
		{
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
		{
			ID:            2,
			UserID:        "normal_user",
			Name:          "normal_user",
			RoleType:      backlog.RoleNoRestriction,
			Lang:          "ja",
			MailAddress:   "sato@nulab.example",
			Keyword:       "normal_user NORMAL_USER",
			LastLoginTime: mustTimestamp("2022-09-02T08:15:20Z"),
		},
		{
			ID:          3,
			UserID:      "reporter",
			Name:        "reporter",
			RoleType:    backlog.RoleAddIssueOnly,
			Lang:        "ja",
			MailAddress: "yamada@nulab.example",
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Vc8NqY2mKz5RtLb7HwXj3PdFs9GaEu6TkBe4MoCi1ZxQvAn0Wr",
				Name:     "reporter",
				UniqueID: "reporter",
				IconURL:  "https://example.com/icons/reporter.png",
			},
			Keyword:       "reporter REPORTER",
			LastLoginTime: mustTimestamp("2022-09-03T10:05:00Z"),
		},
		{
			ID:          4,
			UserID:      "viewer",
			Name:        "viewer",
			RoleType:    backlog.RoleViewOnly,
			Lang:        "ja",
			MailAddress: "tanaka@nulab.example",
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Hd5WkP9tQm2XzLc7VbRy4NsJf8GaEu3TgKe6MoBi1YpCvAx0Zq",
				Name:     "viewer",
				UniqueID: "viewer",
				IconURL:  "https://example.com/icons/viewer.png",
			},
			Keyword: "viewer VIEWER",
		},
	},
}
