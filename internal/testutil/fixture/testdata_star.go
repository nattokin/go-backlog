package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type starFixtures struct {
	// ListJSON has the keys that Get Received Star List and Get Wiki Page Star
	// returned on a real space, with made-up values. A star with a comment was not
	// seen there.
	ListJSON string
	List     []*backlog.Star
	// CountJSON has the key that Count User Received Stars returned on a real
	// space, with a made-up value.
	CountJSON string
}

// Star provides test fixtures for Star-related tests.
var Star = starFixtures{
	ListJSON: `
[
    {
        "id": 10,
        "comment": null,
        "url": "https://example.backlog.com/view/TEST-1",
        "title": "[TEST-1] first issue",
        "presenter": {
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
        "created": "2024-01-15T10:00:00Z"
    },
    {
        "id": 20,
        "comment": "nice!",
        "url": "https://example.backlog.com/view/TEST-2",
        "title": "[TEST-2] second issue",
        "presenter": {
            "id": 2,
            "userId": "normal_user",
            "name": "normal_user",
            "roleType": 2,
            "lang": "ja",
            "mailAddress": "sato@nulab.example",
            "nulabAccount": {
                "nulabId": "Xk4TnB7cVq2LwYz8RfHs5JmDpGa9EuCt3NbKe6WxQy1AoZiUv0",
                "name": "normal_user",
                "uniqueId": "normal_user",
                "iconUrl": "https://example.com/icons/normal_user.png"
            },
            "keyword": "normal_user NORMAL_USER",
            "lastLoginTime": "2022-09-02T08:15:20Z"
        },
        "created": "2024-02-20T12:00:00Z"
    }
]
`,
	List: []*backlog.Star{
		{
			ID:      10,
			Comment: "",
			URL:     "https://example.backlog.com/view/TEST-1",
			Title:   "[TEST-1] first issue",
			Presenter: &backlog.User{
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
			Created: mustTimestamp("2024-01-15T10:00:00Z"),
		},
		{
			ID:      20,
			Comment: "nice!",
			URL:     "https://example.backlog.com/view/TEST-2",
			Title:   "[TEST-2] second issue",
			Presenter: &backlog.User{
				ID:          2,
				UserID:      "normal_user",
				Name:        "normal_user",
				RoleType:    backlog.RoleNoRestriction,
				Lang:        "ja",
				MailAddress: "sato@nulab.example",
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "Xk4TnB7cVq2LwYz8RfHs5JmDpGa9EuCt3NbKe6WxQy1AoZiUv0",
					Name:     "normal_user",
					UniqueID: "normal_user",
					IconURL:  "https://example.com/icons/normal_user.png",
				},
				Keyword:       "normal_user NORMAL_USER",
				LastLoginTime: mustTimestamp("2022-09-02T08:15:20Z"),
			},
			Created: mustTimestamp("2024-02-20T12:00:00Z"),
		},
	},
	CountJSON: `{"count": 42}`,
}
