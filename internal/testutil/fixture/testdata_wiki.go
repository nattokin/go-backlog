package fixture

import "github.com/nattokin/go-backlog"

type wikiFixtures struct {
	// MaximumJSON has the keys that Get Wiki Page returned on a real space, with
	// made-up values. The items of attachments and sharedFiles, and the star
	// with a comment, were not seen there and follow the official documentation.
	MaximumJSON string
	Maximum     backlog.Wiki
	// MinimumJSON has the keys that Get, Add, Update and Delete Wiki Page
	// returned on a real space, with made-up values.
	MinimumJSON string
	Minimum     backlog.Wiki
	// ListJSON has the keys that Get Wiki Page List returned on a real space,
	// with made-up values. The content is always null there.
	ListJSON string
	List     []*backlog.Wiki
}

// Wiki provides test fixtures for Wiki-related tests.
var Wiki = wikiFixtures{
	MaximumJSON: `
{
    "id": 34,
    "projectId": 56,
    "name": "Maximum Wiki Page",
    "content": "This is a muximal wiki page.",
    "tags": [
        {
            "id": 12,
            "name": "proceedings"
        }
    ],
    "attachments": [
        {
            "id": 23,
            "name": "test.json",
            "size": 8857,
            "createdUser": {
                "id": 1,
                "userId": "admin",
                "name": "admin",
                "roleType": 1,
                "lang": "ja",
                "mailAddress": "eguchi@nulab.example"
            },
            "created": "2014-01-06T11:10:45Z"
        }
    ],
    "sharedFiles": [
        {
            "id": 454403,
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
                "mailAddress": "takada@nulab.example"
            },
            "created": "2009-02-27T03:26:15Z",
            "updatedUser": {
                "id": 5686,
                "userId": "takada",
                "name": "takada",
                "roleType": 2,
                "lang": "ja",
                "mailAddress": "takada@nulab.example"
            },
            "updated": "2009-03-03T16:57:47Z"
        }
    ],
    "stars": [
        { 
            "id":75, 
            "comment":null, 
            "url": "https://xx.backlogtool.com/view/BLG-1", 
            "title": "[BLG-1] first issue | Show issue - Backlog", 
            "presenter":{ 
                "id":1, 
                "userId": "admin", 
                "name":"admin", 
                "roleType":1, 
                "lang":"ja", 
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
            "created":"2014-01-23T10:55:19Z" 
        },
        { 
            "id":76, 
            "comment":"ok", 
            "url": "https://xx.backlogtool.com/view/BLG-1", 
            "title": "[BLG-1] first issue | Show issue - Backlog", 
            "presenter":{ 
                "id":1, 
                "userId": "admin", 
                "name":"admin", 
                "roleType":1, 
                "lang":"ja", 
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
            "created":"2014-01-23T10:55:19Z" 
        }
    ],
    "migration": {
        "documentId": "019d46599c2d7e19adfa562d5b9019a6",
        "status": 3
    },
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
    "created": "2012-07-23T06:09:48Z",
    "updatedUser": {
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
    "updated": "2012-07-23T06:09:48Z"
}
`,
	Maximum: backlog.Wiki{
		ID:        34,
		ProjectID: 56,
		Name:      "Maximum Wiki Page",
		Content:   "This is a muximal wiki page.",
		Tags: []*backlog.WikiTag{
			{ID: 12, Name: "proceedings"},
		},
		Attachments: []*backlog.Attachment{
			{
				ID:   23,
				Name: "test.json",
				Size: 8857,
				CreatedUser: &backlog.User{
					ID:          1,
					UserID:      "admin",
					Name:        "admin",
					RoleType:    backlog.RoleAdministrator,
					Lang:        "ja",
					MailAddress: "eguchi@nulab.example",
				},
				Created: mustTime("2014-01-06T11:10:45Z"),
			},
		},
		SharedFiles: []*backlog.SharedFile{
			{
				ID:   454403,
				Type: "file",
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
				},
				Created: mustTime("2009-02-27T03:26:15Z"),
				UpdatedUser: &backlog.User{
					ID:          5686,
					UserID:      "takada",
					Name:        "takada",
					RoleType:    backlog.RoleNoRestriction,
					Lang:        "ja",
					MailAddress: "takada@nulab.example",
				},
				Updated: mustTime("2009-03-03T16:57:47Z"),
			},
		},
		Stars: []*backlog.Star{
			{
				ID:    75,
				URL:   "https://xx.backlogtool.com/view/BLG-1",
				Title: "[BLG-1] first issue | Show issue - Backlog",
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
					LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
				},
				Created: mustTime("2014-01-23T10:55:19Z"),
			},
			{
				ID:      76,
				Comment: "ok",
				URL:     "https://xx.backlogtool.com/view/BLG-1",
				Title:   "[BLG-1] first issue | Show issue - Backlog",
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
					LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
				},
				Created: mustTime("2014-01-23T10:55:19Z"),
			},
		},
		Migration: &backlog.WikiMigration{
			DocumentID: "019d46599c2d7e19adfa562d5b9019a6",
			Status:     3,
		},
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
			LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
		},
		Created: mustTime("2012-07-23T06:09:48Z"),
		UpdatedUser: &backlog.User{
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
			LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
		},
		Updated: mustTime("2012-07-23T06:09:48Z"),
	},
	MinimumJSON: `
{
    "id": 34,
    "projectId": 56,
    "name": "Minimum Wiki Page",
    "content": "This is a minimal wiki page.",
    "tags": [
        {
            "id": 12,
            "name": "proceedings"
        }
    ],
    "attachments": [],
    "sharedFiles": [],
    "stars": [],
    "migration": null,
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
    "created": "2012-07-23T06:09:48Z",
    "updatedUser": {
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
    "updated": "2012-07-23T06:09:48Z"
}
`,
	Minimum: backlog.Wiki{
		ID:        34,
		ProjectID: 56,
		Name:      "Minimum Wiki Page",
		Content:   "This is a minimal wiki page.",
		Tags: []*backlog.WikiTag{
			{ID: 12, Name: "proceedings"},
		},
		Attachments: []*backlog.Attachment{},
		SharedFiles: []*backlog.SharedFile{},
		Stars:       []*backlog.Star{},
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
			LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
		},
		Created: mustTime("2012-07-23T06:09:48Z"),
		UpdatedUser: &backlog.User{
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
			LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
		},
		Updated: mustTime("2012-07-23T06:09:48Z"),
	},
	ListJSON: `
[
    {
        "id": 112,
        "projectId": 56,
        "name": "test1",
        "content": null,
        "tags": [
            {
                "id": 12,
                "name": "proceedings"
            }
        ],
        "attachments": [],
        "sharedFiles": [],
        "stars": [],
        "migration": null,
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
        "created": "2013-05-30T09:11:36Z",
        "updatedUser": {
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
        "updated": "2013-05-30T09:11:36Z"
    },
    {
        "id": 115,
        "projectId": 56,
        "name": "test2",
        "content": null,
        "tags": [
            {
                "id": 12,
                "name": "proceedings"
            }
        ],
        "attachments": [],
        "sharedFiles": [],
        "stars": [],
        "migration": null,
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
        "created": "2013-05-30T09:11:36Z",
        "updatedUser": {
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
        "updated": "2013-05-30T09:11:36Z"
    }
]
`,
	List: []*backlog.Wiki{
		{
			ID:          112,
			ProjectID:   56,
			Name:        "test1",
			Tags:        []*backlog.WikiTag{{ID: 12, Name: "proceedings"}},
			Attachments: []*backlog.Attachment{},
			SharedFiles: []*backlog.SharedFile{},
			Stars:       []*backlog.Star{},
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
				LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
			},
			Created: mustTime("2013-05-30T09:11:36Z"),
			UpdatedUser: &backlog.User{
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
				LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
			},
			Updated: mustTime("2013-05-30T09:11:36Z"),
		},
		{
			ID:          115,
			ProjectID:   56,
			Name:        "test2",
			Tags:        []*backlog.WikiTag{{ID: 12, Name: "proceedings"}},
			Attachments: []*backlog.Attachment{},
			SharedFiles: []*backlog.SharedFile{},
			Stars:       []*backlog.Star{},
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
				LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
			},
			Created: mustTime("2013-05-30T09:11:36Z"),
			UpdatedUser: &backlog.User{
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
				LastLoginTime: mustTime("2022-09-01T06:35:39Z"),
			},
			Updated: mustTime("2013-05-30T09:11:36Z"),
		},
	},
}
