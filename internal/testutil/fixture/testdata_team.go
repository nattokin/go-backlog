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
            "lang": null,
            "nulabAccount": {
                "nulabId": "wZmTYcgsR75zebBQpyYRNES4cBZySC5rRizXxNeLJ83swN4nrS",
                "name": "developer",
                "uniqueId": "developer"
            },
            "mailAddress": "developer@nulab.example",
            "lastLoginTime": "2022-09-01T06:35:39Z"
        }
    ],
    "displayOrder": null,
    "createdUser": {
        "id": 1,
        "userId": "admin",
        "name": "admin",
        "roleType": 1,
        "lang": "ja",
        "nulabAccount": {
            "nulabId": "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
            "name": "admin",
            "uniqueId": "admin"
        },
        "mailAddress": "eguchi@nulab.example",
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
            "uniqueId": "admin"
        },
        "mailAddress": "eguchi@nulab.example",
        "lastLoginTime": "2022-09-01T06:35:39Z"
    },
    "updated": "2013-05-30T09:11:36Z"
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
			LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
			NulabAccount: &backlog.NulabAccount{
				NulabID:  "Prm9ZD9DQD5snNWcSYSwZiQoA9WFBUEa2ySznrSnSQRhdC2X8G",
				Name:     "admin",
				UniqueID: "admin",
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
				RoleType:      backlog.RoleNormalUser,
				MailAddress:   "developer@nulab.example",
				LastLoginTime: mustTimestamp("2022-09-01T06:35:39Z"),
				NulabAccount: &backlog.NulabAccount{
					NulabID:  "wZmTYcgsR75zebBQpyYRNES4cBZySC5rRizXxNeLJ83swN4nrS",
					Name:     "developer",
					UniqueID: "developer",
				},
			},
		},
		CreatedUser: admin(),
		Created:     mustTimestamp("2013-05-30T09:11:36Z"),
		UpdatedUser: admin(),
		Updated:     mustTimestamp("2013-05-30T09:11:36Z"),
	}
}

// Team provides test fixtures for Team-related tests.
// The JSON is the example response of the official API documentation.
var Team = teamFixtures{
	SingleJSON: teamJSON,
	Single:     newTeam(),
	ListJSON:   "[" + teamJSON + "\n]",
	List:       []*backlog.Team{newTeam()},
}
