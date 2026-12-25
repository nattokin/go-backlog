package fixture

import backlog "github.com/nattokin/go-backlog"

type teamFixtures struct {
	SingleJSON string
	Single     *backlog.Team
	ListJSON   string
	List       []*backlog.Team
}

const teamJSON = `
{
    "id": 1,
    "name": "test",
    "members": [
        {
            "id": 2,
            "userId": "developer",
            "name": "developer",
            "roleType": 2,
            "lang": "ja",
            "nulabAccount": {
                "nulabId": "wZmTYcgsR75zebBQpyYRNES4cBZySC5rRizXxNeLJ83swN4nrS",
                "name": "developer",
                "uniqueId": "developer",
                "iconUrl": "https://example.com/icons/developer.png"
            },
            "mailAddress": "developer@nulab.example",
            "keyword": "developer DEVELOPER",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        }
    ],
    "displayOrder": 2147483646,
    "createdUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "mailAddress": "eguchi@nulab.example",
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "created": "2013-05-30T09:11:36Z",
    "updatedUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin",
            "iconUrl": "https://example.com/icons/admin.png"
        },
        "mailAddress": "eguchi@nulab.example",
        "keyword": "admin ADMIN",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "updated": "2013-05-30T09:11:36Z"
}`

// teamWithoutUsersJSON is a team whose createdUser and updatedUser are null.
const teamWithoutUsersJSON = `
{
    "id": 2,
    "name": "test2",
    "members": [],
    "displayOrder": 2147483646,
    "createdUser": null,
    "created": "2013-05-31T09:11:36Z",
    "updatedUser": null,
    "updated": "2013-05-31T09:11:36Z"
}`

func newTeam() *backlog.Team {
	admin := func() *backlog.User {
		return &backlog.User{
			ID:            1,
			UserID:        "admin",
			Name:          "admin",
			RoleType:      backlog.RoleAdministrator,
			Lang:          "ja",
			MailAddress:   "eguchi@nulab.example",
			Keyword:       "admin ADMIN",
			LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
				Name:     "admin",
				UniqueID: "admin",
				IconURL:  "https://example.com/icons/admin.png",
			},
		}
	}
	return &backlog.Team{
		ID:   1,
		Name: "test",
		Members: []*backlog.User{
			{
				ID:            2,
				UserID:        "developer",
				Name:          "developer",
				RoleType:      backlog.RoleNoRestriction,
				Lang:          "ja",
				MailAddress:   "developer@nulab.example",
				Keyword:       "developer DEVELOPER",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "wZmTYcgsR75zebBQpyYRNES4cBZySC5rRizXxNeLJ83swN4nrS",
					Name:     "developer",
					UniqueID: "developer",
					IconURL:  "https://example.com/icons/developer.png",
				},
			},
		},
		DisplayOrder: 2147483646,
		CreatedUser:  admin(),
		Created:      mustTimestamp("2013-05-30T09:11:36Z"),
		UpdatedUser:  admin(),
		Updated:      mustTimestamp("2013-05-30T09:11:36Z"),
	}
}

// Team provides test fixtures for Team-related tests.
// The JSON has the keys that Get Project Team List, Add Project Team and Delete
// Project Team returned on a real space, with made-up values. createdUser and
// updatedUser were null there, as in the second team of ListJSON; their objects
// follow the official documentation.
var Team = teamFixtures{
	SingleJSON: teamJSON,
	Single:     newTeam(),
	ListJSON:   "[" + teamJSON + "," + teamWithoutUsersJSON + "\n]",
	List: []*backlog.Team{
		newTeam(),
		{
			ID:           2,
			Name:         "test2",
			Members:      []*backlog.User{},
			DisplayOrder: 2147483646,
			Created:      mustTimestamp("2013-05-31T09:11:36Z"),
			Updated:      mustTimestamp("2013-05-31T09:11:36Z"),
		},
	},
}
