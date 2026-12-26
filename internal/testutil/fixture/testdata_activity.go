package fixture

import (
	"github.com/nattokin/go-backlog"
)

type activityFixtures struct {
	// ListJSON has the keys that Get Recent Updates, Get User Recent Updates and
	// Get Project Recent Updates returned on a real space, with made-up values. An
	// activity of type 11 and a user without a Nulab account were not seen there.
	ListJSON string
	List     []*backlog.Activity
	// SingleJSON has the keys that Get Activity returned on a real space, with
	// made-up values. Its notifications are filled, while they are always empty in
	// ListJSON.
	SingleJSON string
	Single     *backlog.Activity
}

// Activity provides test fixtures for Activity-related tests.
var Activity = activityFixtures{
	ListJSON: `
[
    {
        "id": 3153,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 2,
        "content": {
            "id": 4809,
            "key_id": 121,
            "summary": "Fix the login page",
            "description": "The login page does not load.",
            "comment": {
                "id": 7237,
                "content": "Fixed in the latest build."
            },
            "changes": [
                {
                    "field": "status",
                    "field_text": "Status",
                    "new_value": "4",
                    "old_value": "1",
                    "type": "standard"
                },
                {
                    "field": "Browser",
                    "field_text": "lbl.changelog.Browser",
                    "new_value": "2",
                    "old_value": "1",
                    "type": "custom"
                }
            ],
            "attachments": [
                {
                    "id": 8,
                    "name": "screenshot.png",
                    "size": 5563
                }
            ],
            "shared_files": [
                {
                    "id": 454403,
                    "dir": "/docs/",
                    "name": "spec.md",
                    "size": 512
                }
            ],
            "external_file_links": [
                {
                    "name": "Design.pdf",
                    "url": "https://drive.example.com/file/d/1a2b3c/view"
                }
            ]
        },
        "notifications": [],
        "createdUser": {
            "id": 1,
            "userId": "admin",
            "name": "admin",
            "roleType": 1,
            "lang": "ja",
            "mailAddress": "eguchi@nulab.example",
            "nulabAccount": null,
            "keyword": "admin ADMIN",
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-21T06:48:40Z"
    },
    {
        "id": 3154,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 40,
        "content": {
            "id": "01939983409c79d5a06a49859789e38f",
            "title": "Release notes",
            "isDeleted": false,
            "comment": {
                "id": "0193998340a17e6bb1e0e8fd0e83c6a4",
                "content": "Please check the wording.",
                "isDeleted": false
            },
            "reply": null
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T01:00:00Z"
    },
    {
        "id": 3155,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 43,
        "content": {
            "id": "01939983409c79d5a06a49859789e38f",
            "title": "Release notes",
            "isDeleted": false,
            "comment": null,
            "reply": {
                "id": "0193998340b27c1d9f4e0a5b6c7d8e9f",
                "commentId": "0193998340a17e6bb1e0e8fd0e83c6a4",
                "content": "Updated.",
                "isDeleted": false
            }
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T02:00:00Z"
    },
    {
        "id": 3156,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 6,
        "content": {
            "id": 112,
            "name": "Home",
            "content": "Welcome to the wiki.",
            "diff": "1c1\n< Welcome.\n---\n> Welcome to the wiki.",
            "version": 2,
            "attachments": [],
            "shared_files": []
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T03:00:00Z"
    },
    {
        "id": 3157,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 8,
        "content": {
            "id": 825,
            "dir": "/docs/",
            "name": "manual.pdf",
            "size": 2048
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T04:00:00Z"
    },
    {
        "id": 3158,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 12,
        "content": {
            "repository": {
                "id": 21,
                "name": "app",
                "description": null
            },
            "change_type": "update",
            "revision_type": "commit",
            "ref": "refs/heads/main",
            "revision_count": 1,
            "revisions": [
                {
                    "rev": "3f2a9c1d8e7b6a5f4e3d2c1b0a9f8e7d6c5b4a39",
                    "comment": "Fix the login page"
                }
            ]
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T05:00:00Z"
    },
    {
        "id": 3159,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 20,
        "content": {
            "id": 301,
            "number": 7,
            "summary": "Add the login page",
            "description": "",
            "comment": {
                "id": 501,
                "content": "Looks good."
            },
            "changes": [
                {
                    "field": "status",
                    "new_value": "3",
                    "old_value": "1"
                }
            ],
            "issue": {
                "id": 4809,
                "key_id": 12,
                "issue_key": "SUB-12",
                "summary": "Login page",
                "description": "Add a login page."
            },
            "repository": {
                "id": 21,
                "name": "app",
                "description": null
            }
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T06:00:00Z"
    },
    {
        "id": 3160,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 11,
        "content": {
            "rev": 42,
            "comment": "Fix the build"
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T07:00:00Z"
    },
    {
        "id": 3161,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 47,
        "content": {
            "link": [
                {
                    "id": 4810,
                    "key_id": 122,
                    "title": "Add the sign-up page"
                },
                {
                    "id": 4811,
                    "key_id": 123,
                    "title": "Add the password reset page"
                }
            ]
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T08:00:00Z"
    },
    {
        "id": 3162,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 14,
        "content": {
            "tx_id": 58,
            "comment": {
                "content": "Moved to the next sprint."
            },
            "link": [
                {
                    "id": 4810,
                    "key_id": 122,
                    "title": "Add the sign-up page",
                    "comment": {
                        "id": 7101,
                        "content": "Moved to the next sprint."
                    }
                },
                {
                    "id": 4811,
                    "key_id": 123,
                    "title": "Add the password reset page",
                    "comment": {
                        "id": 7102,
                        "content": "Moved to the next sprint."
                    }
                }
            ],
            "changes": [
                {
                    "field": "priority",
                    "new_value": "2",
                    "type": "standard"
                }
            ]
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T09:00:00Z"
    },
    {
        "id": 3163,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 48,
        "content": {
            "documents": [
                {
                    "id": "019347fc760c7b7ab4e3a2b4c3f4e8d1",
                    "title": "Release notes",
                    "isDeleted": false,
                    "comment": null,
                    "reply": null
                },
                {
                    "id": "019347fc760c7b7ab4e3a2b4c3f4e8d2",
                    "title": "Setup guide",
                    "isDeleted": false,
                    "comment": null,
                    "reply": null
                }
            ]
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T10:00:00Z"
    },
    {
        "id": 3164,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 15,
        "content": {
            "users": [
                {
                    "id": 5686,
                    "userId": "takada",
                    "name": "takada",
                    "roleType": 2,
                    "lang": "ja",
                    "mailAddress": "takada@nulab.example",
                    "nulabAccount": {
                        "nulabId": "Xw3kQ7RtLp9VbN2mZc6HsYd4JfGa8TeUo5iKr1BqWvCxMnEyDz",
                        "name": "takada",
                        "uniqueId": "takada",
                        "iconUrl": "https://example.com/icons/takada.png"
                    },
                    "keyword": "takada TAKADA",
                    "lastLoginTime": "2014-07-21T06:00:00Z"
                }
            ],
            "group_project_activities": [],
            "comment": ""
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T11:00:00Z"
    },
    {
        "id": 3165,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 25,
        "content": {
            "parties": [
                {
                    "id": 31,
                    "name": "Developers"
                }
            ]
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T12:00:00Z"
    },
    {
        "id": 3166,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 22,
        "content": {
            "id": 41,
            "name": "Sprint 1",
            "start_date": "2014-08-01",
            "reference_date": "2014-08-15",
            "description": "First sprint"
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T13:00:00Z"
    },
    {
        "id": 3167,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 23,
        "content": {
            "id": 41,
            "name": "Sprint 2",
            "changes": [
                {
                    "field": "name",
                    "new_value": "Sprint 2",
                    "old_value": "Sprint 1"
                }
            ]
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T14:00:00Z"
    },
    {
        "id": 3168,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 6,
        "content": {
            "id": 112,
            "name": "Home",
            "content": "Welcome to the wiki.",
            "diff": null,
            "version": null,
            "attachments": [
                {
                    "id": 9,
                    "name": "diagram.png",
                    "size": 7421
                }
            ],
            "shared_files": []
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T15:00:00Z"
    },
    {
        "id": 3169,
        "project": {
            "id": 92,
            "projectKey": "SUB",
            "name": "Subtasking",
            "chartEnabled": true,
            "useResolvedForChart": false,
            "subtaskingEnabled": true,
            "grandchildIssueEnabled": false,
            "projectLeaderCanEditProjectLeader": false,
            "textFormattingRule": "markdown",
            "archived": false,
            "displayOrder": 0,
            "useDocument": true,
            "useWiki": true,
            "useFileSharing": true,
            "useWikiTreeView": true,
            "useSubversion": true,
            "useGit": true,
            "useOriginalImageSizeAtWiki": false,
            "useDevAttributes": true
        },
        "type": 34,
        "content": {
            "deletedStatus": {
                "name": "In Review"
            },
            "link": [
                {
                    "id": 4810,
                    "key_id": 122,
                    "title": "Add the sign-up page",
                    "comment": null
                }
            ],
            "change": {
                "field": "status",
                "new_value": "1",
                "type": "standard"
            }
        },
        "notifications": [],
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
            "lastLoginTime": "2014-07-21T06:00:00Z"
        },
        "created": "2014-07-22T16:00:00Z"
    }
]
`,
	List: []*backlog.Activity{
		{
			ID:      3153,
			Project: activityProject(),
			Type:    backlog.ActivityTypeIssueUpdated,
			Content: &backlog.ActivityContent{
				Issue: &backlog.ActivityIssue{
					ID:          4809,
					KeyID:       121,
					Summary:     "Fix the login page",
					Description: "The login page does not load.",
					Comment: &backlog.ActivityIssueComment{
						ID:      7237,
						Content: "Fixed in the latest build.",
					},
					Changes: []*backlog.ActivityIssueChange{
						{
							Field:     "status",
							FieldText: "Status",
							NewValue:  "4",
							OldValue:  "1",
							Type:      "standard",
						},
						{
							Field:     "Browser",
							FieldText: "lbl.changelog.Browser",
							NewValue:  "2",
							OldValue:  "1",
							Type:      "custom",
						},
					},
					Attachments: []*backlog.Attachment{
						{ID: 8, Name: "screenshot.png", Size: 5563},
					},
					SharedFiles: []*backlog.ActivityFile{
						{ID: 454403, Dir: "/docs/", Name: "spec.md", Size: 512},
					},
					ExternalFileLinks: []*backlog.ActivityExternalFileLink{
						{Name: "Design.pdf", URL: "https://drive.example.com/file/d/1a2b3c/view"},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser: &backlog.User{
				ID:            1,
				UserID:        "admin",
				Name:          "admin",
				RoleType:      backlog.RoleAdministrator,
				Lang:          "ja",
				MailAddress:   "eguchi@nulab.example",
				Keyword:       "admin ADMIN",
				LastLoginTime: mustTime("2014-07-21T06:00:00Z"),
			},
			Created: mustTime("2014-07-21T06:48:40Z"),
		},
		{
			ID:      3154,
			Project: activityProject(),
			Type:    backlog.ActivityTypeDocumentCommented,
			Content: &backlog.ActivityContent{
				Document: &backlog.ActivityDocument{
					ID:    "01939983409c79d5a06a49859789e38f",
					Title: "Release notes",
					Comment: &backlog.ActivityDocumentComment{
						ID:      "0193998340a17e6bb1e0e8fd0e83c6a4",
						Content: "Please check the wording.",
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T01:00:00Z"),
		},
		{
			ID:      3155,
			Project: activityProject(),
			Type:    backlog.ActivityTypeDocumentCommentReplyCreated,
			Content: &backlog.ActivityContent{
				Document: &backlog.ActivityDocument{
					ID:    "01939983409c79d5a06a49859789e38f",
					Title: "Release notes",
					Reply: &backlog.ActivityDocumentCommentReply{
						ID:        "0193998340b27c1d9f4e0a5b6c7d8e9f",
						CommentID: "0193998340a17e6bb1e0e8fd0e83c6a4",
						Content:   "Updated.",
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T02:00:00Z"),
		},
		{
			ID:      3156,
			Project: activityProject(),
			Type:    backlog.ActivityTypeWikiUpdated,
			Content: &backlog.ActivityContent{
				Wiki: &backlog.ActivityWiki{
					ID:          112,
					Name:        "Home",
					Content:     "Welcome to the wiki.",
					Diff:        "1c1\n< Welcome.\n---\n> Welcome to the wiki.",
					Version:     2,
					Attachments: []*backlog.Attachment{},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T03:00:00Z"),
		},
		{
			ID:      3157,
			Project: activityProject(),
			Type:    backlog.ActivityTypeFileAdded,
			Content: &backlog.ActivityContent{
				File: &backlog.ActivityFile{
					ID:   825,
					Dir:  "/docs/",
					Name: "manual.pdf",
					Size: 2048,
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T04:00:00Z"),
		},
		{
			ID:      3158,
			Project: activityProject(),
			Type:    backlog.ActivityTypeGitPushed,
			Content: &backlog.ActivityContent{
				Git: &backlog.ActivityGit{
					Repository: &backlog.ActivityGitRepository{
						ID:   21,
						Name: "app",
					},
					ChangeType:    "update",
					RevisionType:  "commit",
					Ref:           "refs/heads/main",
					RevisionCount: 1,
					Revisions: []*backlog.ActivityGitRevision{
						{
							Rev:     "3f2a9c1d8e7b6a5f4e3d2c1b0a9f8e7d6c5b4a39",
							Comment: "Fix the login page",
						},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T05:00:00Z"),
		},
		{
			ID:      3159,
			Project: activityProject(),
			Type:    backlog.ActivityTypePullRequestCommented,
			Content: &backlog.ActivityContent{
				PullRequest: &backlog.ActivityPullRequest{
					ID:      301,
					Number:  7,
					Summary: "Add the login page",
					Comment: &backlog.ActivityPullRequestComment{
						ID:      501,
						Content: "Looks good.",
					},
					Changes: []*backlog.ActivityChange{
						{
							Field:    "status",
							NewValue: "3",
							OldValue: "1",
						},
					},
					Issue: &backlog.ActivityPullRequestIssue{
						ID:          4809,
						KeyID:       12,
						IssueKey:    "SUB-12",
						Summary:     "Login page",
						Description: "Add a login page.",
					},
					Repository: &backlog.ActivityGitRepository{
						ID:   21,
						Name: "app",
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T06:00:00Z"),
		},
		{
			ID:      3160,
			Project: activityProject(),
			Type:    backlog.ActivityTypeSVNCommitted,
			// The content of a type that the library does not cover is
			// left empty.
			Content:       &backlog.ActivityContent{},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T07:00:00Z"),
		},
		{
			ID:      3161,
			Project: activityProject(),
			Type:    backlog.ActivityTypeIssueMultiCreated,
			Content: &backlog.ActivityContent{
				IssueMulti: &backlog.ActivityIssueMulti{
					Issues: []*backlog.ActivityIssueMultiItem{
						{ID: 4810, KeyID: 122, Summary: "Add the sign-up page"},
						{ID: 4811, KeyID: 123, Summary: "Add the password reset page"},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T08:00:00Z"),
		},
		{
			ID:      3162,
			Project: activityProject(),
			Type:    backlog.ActivityTypeIssueMultiUpdated,
			Content: &backlog.ActivityContent{
				IssueMulti: &backlog.ActivityIssueMulti{
					TxID:    58,
					Comment: &backlog.ActivityIssueMultiComment{Content: "Moved to the next sprint."},
					Issues: []*backlog.ActivityIssueMultiItem{
						{ID: 4810, KeyID: 122, Summary: "Add the sign-up page", Comment: &backlog.ActivityIssueComment{ID: 7101, Content: "Moved to the next sprint."}},
						{ID: 4811, KeyID: 123, Summary: "Add the password reset page", Comment: &backlog.ActivityIssueComment{ID: 7102, Content: "Moved to the next sprint."}},
					},
					Changes: []*backlog.ActivityIssueMultiChange{
						{Field: "priority", NewValue: "2", Type: "standard"},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T09:00:00Z"),
		},
		{
			ID:      3163,
			Project: activityProject(),
			Type:    backlog.ActivityTypeDocumentMultiCreated,
			Content: &backlog.ActivityContent{
				DocumentMulti: &backlog.ActivityDocumentMulti{
					Documents: []*backlog.ActivityDocument{
						{ID: "019347fc760c7b7ab4e3a2b4c3f4e8d1", Title: "Release notes"},
						{ID: "019347fc760c7b7ab4e3a2b4c3f4e8d2", Title: "Setup guide"},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T10:00:00Z"),
		},
		{
			ID:      3164,
			Project: activityProject(),
			Type:    backlog.ActivityTypeProjectUserAdded,
			Content: &backlog.ActivityContent{
				ProjectMember: &backlog.ActivityProjectMember{
					Users: []*backlog.User{
						{
							ID:          5686,
							UserID:      "takada",
							Name:        "takada",
							RoleType:    backlog.RoleNoRestriction,
							Lang:        "ja",
							MailAddress: "takada@nulab.example",
							NulabAccount: &backlog.NulabAccount{
								NulabID:  "Xw3kQ7RtLp9VbN2mZc6HsYd4JfGa8TeUo5iKr1BqWvCxMnEyDz",
								Name:     "takada",
								UniqueID: "takada",
								IconURL:  "https://example.com/icons/takada.png",
							},
							Keyword:       "takada TAKADA",
							LastLoginTime: mustTime("2014-07-21T06:00:00Z"),
						},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T11:00:00Z"),
		},
		{
			ID:      3165,
			Project: activityProject(),
			Type:    backlog.ActivityTypeProjectTeamAdded,
			Content: &backlog.ActivityContent{
				ProjectMember: &backlog.ActivityProjectMember{
					Teams: []*backlog.ActivityProjectMemberTeam{
						{ID: 31, Name: "Developers"},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T12:00:00Z"),
		},
		{
			ID:      3166,
			Project: activityProject(),
			Type:    backlog.ActivityTypeMilestoneCreated,
			Content: &backlog.ActivityContent{
				Milestone: &backlog.ActivityMilestone{
					ID:             41,
					Name:           "Sprint 1",
					StartDate:      "2014-08-01",
					ReleaseDueDate: "2014-08-15",
					Description:    "First sprint",
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T13:00:00Z"),
		},
		{
			ID:      3167,
			Project: activityProject(),
			Type:    backlog.ActivityTypeMilestoneUpdated,
			Content: &backlog.ActivityContent{
				Milestone: &backlog.ActivityMilestone{
					ID:   41,
					Name: "Sprint 2",
					Changes: []*backlog.ActivityChange{
						{Field: "name", NewValue: "Sprint 2", OldValue: "Sprint 1"},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T14:00:00Z"),
		},
		{
			ID:      3168,
			Project: activityProject(),
			Type:    backlog.ActivityTypeWikiUpdated,
			Content: &backlog.ActivityContent{
				Wiki: &backlog.ActivityWiki{
					ID:      112,
					Name:    "Home",
					Content: "Welcome to the wiki.",
					Attachments: []*backlog.Attachment{
						{ID: 9, Name: "diagram.png", Size: 7421},
					},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T15:00:00Z"),
		},
		{
			ID:      3169,
			Project: activityProject(),
			Type:    backlog.ActivityTypeStatusDeleted,
			Content: &backlog.ActivityContent{
				Status: &backlog.ActivityStatus{
					Name: "In Review",
					Issues: []*backlog.ActivityIssueMultiItem{
						{ID: 4810, KeyID: 122, Summary: "Add the sign-up page"},
					},
					Change: &backlog.ActivityIssueMultiChange{Field: "status", NewValue: "1", Type: "standard"},
				},
			},
			Notifications: []*backlog.Notification{},
			CreatedUser:   activityUser(),
			Created:       mustTime("2014-07-22T16:00:00Z"),
		},
	},
	SingleJSON: `{
    "id": 3153,
    "project": {
        "id": 92,
        "projectKey": "SUB",
        "name": "Subtasking",
        "chartEnabled": true,
        "useResolvedForChart": false,
        "subtaskingEnabled": true,
        "grandchildIssueEnabled": false,
        "projectLeaderCanEditProjectLeader": false,
        "textFormattingRule": "markdown",
        "archived": false,
        "displayOrder": 0,
        "useDocument": true,
        "useWiki": true,
        "useFileSharing": true,
        "useWikiTreeView": true,
        "useSubversion": true,
        "useGit": true,
        "useOriginalImageSizeAtWiki": false,
        "useDevAttributes": true
    },
    "type": 2,
    "content": {
        "id": 4809,
        "key_id": 121,
        "summary": "Fix the login page",
        "description": "",
        "comment": null,
        "changes": [],
        "attachments": [],
        "shared_files": [],
        "external_file_links": []
    },
    "notifications": [
        {
            "id": 25,
            "alreadyRead": false,
            "reason": 2,
            "user": {
                "id": 5686,
                "userId": "takada",
                "name": "takada",
                "roleType": 2,
                "lang": "ja",
                "mailAddress": "takada@nulab.example",
                "nulabAccount": {
                    "nulabId": "Xw3kQ7RtLp9VbN2mZc6HsYd4JfGa8TeUo5iKr1BqWvCxMnEyDz",
                    "name": "takada",
                    "uniqueId": "takada",
                    "iconUrl": "https://example.com/icons/takada.png"
                },
                "keyword": "takada TAKADA",
                "lastLoginTime": null
            },
            "resourceAlreadyRead": false
        }
    ],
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
        "lastLoginTime": "2014-07-21T06:00:00Z"
    },
    "created": "2014-07-21T06:48:40Z"
}`,
	Single: &backlog.Activity{
		ID:      3153,
		Project: activityProject(),
		Type:    backlog.ActivityTypeIssueUpdated,
		Content: &backlog.ActivityContent{
			Issue: &backlog.ActivityIssue{
				ID:                4809,
				KeyID:             121,
				Summary:           "Fix the login page",
				Changes:           []*backlog.ActivityIssueChange{},
				Attachments:       []*backlog.Attachment{},
				SharedFiles:       []*backlog.ActivityFile{},
				ExternalFileLinks: []*backlog.ActivityExternalFileLink{},
			},
		},
		Notifications: []*backlog.Notification{
			{
				ID:          25,
				AlreadyRead: false,
				Reason:      2,
				User: &backlog.User{
					ID:          5686,
					UserID:      "takada",
					Name:        "takada",
					RoleType:    backlog.RoleNoRestriction,
					Lang:        "ja",
					MailAddress: "takada@nulab.example",
					NulabAccount: &backlog.NulabAccount{
						NulabID:  "Xw3kQ7RtLp9VbN2mZc6HsYd4JfGa8TeUo5iKr1BqWvCxMnEyDz",
						Name:     "takada",
						UniqueID: "takada",
						IconURL:  "https://example.com/icons/takada.png",
					},
					Keyword: "takada TAKADA",
				},
			},
		},
		CreatedUser: activityUser(),
		Created:     mustTime("2014-07-21T06:48:40Z"),
	},
}

// activityProject returns the project of the activities in Activity.
func activityProject() *backlog.Project {
	return &backlog.Project{
		ID:                 92,
		ProjectKey:         "SUB",
		Name:               "Subtasking",
		ChartEnabled:       true,
		SubtaskingEnabled:  true,
		TextFormattingRule: backlog.TextFormattingRuleMarkdown,
		UseWiki:            true,
		UseDocument:        true,
		UseFileSharing:     true,
		UseWikiTreeView:    true,
		UseGit:             true,
		UseDevAttributes:   true,
	}
}

// activityUser returns the user who created the activities in Activity.
func activityUser() *backlog.User {
	return &backlog.User{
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
		LastLoginTime: mustTime("2014-07-21T06:00:00Z"),
	}
}
