package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type webhookFixtures struct {
	// AllEventJSON has the keys that Get, Add, Update and Delete Webhook returned
	// on a real space for a webhook of all events without a description, with
	// made-up values.
	AllEventJSON string
	AllEvent     *backlog.Webhook
	// ActivityTypesJSON has the same keys as AllEventJSON, for a webhook of some
	// events with a description.
	ActivityTypesJSON string
	ActivityTypes     *backlog.Webhook
	// ListJSON has the keys that Get List of Webhooks returned on a real space,
	// with made-up values.
	ListJSON string
	List     []*backlog.Webhook
}

var webhookAllEvent = &backlog.Webhook{
	ID:              1,
	Name:            "Example Webhook",
	HookURL:         "https://example.com/webhook",
	AllEvent:        true,
	ActivityTypeIDs: []backlog.ActivityType{},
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
	Created: mustTimestamp("2024-01-01T00:00:00Z"),
	UpdatedUser: &backlog.User{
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
	Updated: mustTimestamp("2024-01-02T00:00:00Z"),
}

var webhookActivityTypes = &backlog.Webhook{
	ID:              2,
	Name:            "Issue Events Webhook",
	Description:     "Webhook for issue updates",
	HookURL:         "https://example.com/issues",
	AllEvent:        false,
	ActivityTypeIDs: []backlog.ActivityType{1, 2, 3, 4},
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
	Created: mustTimestamp("2024-01-01T00:00:00Z"),
	UpdatedUser: &backlog.User{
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
	Updated: mustTimestamp("2024-01-02T00:00:00Z"),
}

// Webhook provides test fixtures for Webhook-related tests.
var Webhook = webhookFixtures{
	AllEventJSON: `
{
    "id": 1,
    "name": "Example Webhook",
    "description": "",
    "hookUrl": "https://example.com/webhook",
    "allEvent": true,
    "activityTypeIds": [],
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
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {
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
    "updated": "2024-01-02T00:00:00Z"
}
`,
	AllEvent: webhookAllEvent,
	ActivityTypesJSON: `
{
    "id": 2,
    "name": "Issue Events Webhook",
    "description": "Webhook for issue updates",
    "hookUrl": "https://example.com/issues",
    "allEvent": false,
    "activityTypeIds": [1,2,3,4],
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
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {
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
    "updated": "2024-01-02T00:00:00Z"
}
`,
	ActivityTypes: webhookActivityTypes,
	ListJSON: `
[
    {
        "id": 1,
        "name": "Example Webhook",
        "description": "",
        "hookUrl": "https://example.com/webhook",
        "allEvent": true,
        "activityTypeIds": [],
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
        "created": "2024-01-01T00:00:00Z",
        "updatedUser": {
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
        "updated": "2024-01-02T00:00:00Z"
    },
    {
        "id": 2,
        "name": "Issue Events Webhook",
        "description": "Webhook for issue updates",
        "hookUrl": "https://example.com/issues",
        "allEvent": false,
        "activityTypeIds": [1,2,3,4],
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
        "created": "2024-01-01T00:00:00Z",
        "updatedUser": {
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
        "updated": "2024-01-02T00:00:00Z"
    }
]
`,
	List: []*backlog.Webhook{
		webhookAllEvent,
		webhookActivityTypes,
	},
}
