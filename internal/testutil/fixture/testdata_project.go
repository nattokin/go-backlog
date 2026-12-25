package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type projectFixtures struct {
	SingleJSON string
	Single     *backlog.Project
	ListJSON   string
	List       []*backlog.Project
	// DiskUsageJSON has the keys that Get Project Disk Usage returned on a real
	// space, with made-up values.
	DiskUsageJSON string
	DiskUsage     *backlog.ProjectDiskUsage
}

type categoryFixtures struct {
	// SingleJSON has the keys that Add, Update and Delete Category returned on a
	// real space, with made-up values.
	SingleJSON string
	Single     *backlog.Category
	// ListJSON has the keys that Get Category List returned on a real space, with
	// made-up values.
	ListJSON string
	List     []*backlog.Category
}

type issueTypeFixtures struct {
	// SingleJSON has the keys that Add, Update and Delete Issue Type returned on
	// a real space, with made-up values. The templates were null there, so their
	// strings follow the official documentation.
	SingleJSON string
	Single     *backlog.IssueType
	// ListJSON has the keys that Get Issue Type List returned on a real space,
	// with made-up values. The second issue type has no templates, as on the real
	// space, and the templates of the first follow the official documentation.
	ListJSON string
	List     []*backlog.IssueType
}

type statusFixtures struct {
	// SingleJSON has the keys that Add, Update and Delete Status returned on a
	// real space, with made-up values.
	SingleJSON string
	Single     *backlog.Status
	// ListJSON has the keys that Get Status List of Project and Update Order of
	// Status returned on a real space, with made-up values.
	ListJSON string
	List     []*backlog.Status
}

// Project provides test fixtures for Project-related tests.
var Project = projectFixtures{
	SingleJSON: `
{
    "id": 6,
    "projectKey": "TEST",
    "name": "test",
    "chartEnabled": true,
    "subtaskingEnabled": true,
    "grandchildIssueEnabled": true,
    "projectLeaderCanEditProjectLeader": true,
    "textFormattingRule": "markdown",
    "archived": true,
    "useResolvedForChart": true,
    "useWiki": true,
    "useDocument": true,
    "useFileSharing": true,
    "useWikiTreeView": true,
    "useSubversion": true,
    "useGit": true,
    "useOriginalImageSizeAtWiki": true,
    "displayOrder": 2147483646,
    "useDevAttributes": true
}
`,
	Single: &backlog.Project{
		ID:                                6,
		ProjectKey:                        "TEST",
		Name:                              "test",
		ChartEnabled:                      true,
		SubtaskingEnabled:                 true,
		ProjectLeaderCanEditProjectLeader: true,
		TextFormattingRule:                backlog.TextFormattingRuleMarkdown,
		Archived:                          true,
		UseResolvedForChart:               true,
		UseWiki:                           true,
		UseDocument:                       true,
		UseFileSharing:                    true,
		UseWikiTreeView:                   true,
		UseGit:                            true,
		UseOriginalImageSizeAtWiki:        true,
		DisplayOrder:                      2147483646,
		UseDevAttributes:                  true,

		GrandchildIssueEnabled: true,
	},
	ListJSON: `
[
    {
        "id": 1,
        "projectKey": "TEST",
        "name": "test",
        "chartEnabled": false,
        "subtaskingEnabled": false,
        "projectLeaderCanEditProjectLeader": false,
        "textFormattingRule": "markdown",
        "archived": false
    },
    {
        "id": 2,
        "projectKey": "TEST2",
        "name": "test2",
        "chartEnabled": true,
        "subtaskingEnabled": false,
        "projectLeaderCanEditProjectLeader": true,
        "textFormattingRule": "markdown",
        "archived": false
    },
    {
        "id": 3,
        "projectKey": "TEST3",
        "name": "test3",
        "chartEnabled": false,
        "subtaskingEnabled": false,
        "projectLeaderCanEditProjectLeader": false,
        "textFormattingRule": "markdown",
        "archived": false
    }
]
`,
	List: []*backlog.Project{
		{
			ID:                 1,
			ProjectKey:         "TEST",
			Name:               "test",
			TextFormattingRule: backlog.TextFormattingRuleMarkdown,
		},
		{
			ID:                                2,
			ProjectKey:                        "TEST2",
			Name:                              "test2",
			ChartEnabled:                      true,
			ProjectLeaderCanEditProjectLeader: true,
			TextFormattingRule:                backlog.TextFormattingRuleMarkdown,
		},
		{
			ID:                 3,
			ProjectKey:         "TEST3",
			Name:               "test3",
			TextFormattingRule: backlog.TextFormattingRuleMarkdown,
		},
	},
	DiskUsageJSON: `
{
	"projectId": 1,
	"issue": 11931,
	"wiki": 4096,
	"file": 8192,
	"subversion": 16384,
	"git": 32768,
	"gitLFS": 65536,
	"document": 131072,
	"pullRequest": 262144
}
`,
	DiskUsage: &backlog.ProjectDiskUsage{
		ProjectID:   1,
		Issue:       11931,
		Wiki:        4096,
		File:        8192,
		Subversion:  16384,
		Git:         32768,
		GitLFS:      65536,
		Document:    131072,
		PullRequest: 262144,
	},
}

// Category provides test fixtures for Category-related tests.
var Category = categoryFixtures{
	SingleJSON: `
{
    "id": 12,
    "projectId": 1,
    "name": "Bug",
    "displayOrder": 2147483646
}
`,
	Single: &backlog.Category{
		ID:           12,
		Name:         "Bug",
		DisplayOrder: 2147483646,

		ProjectID: 1,
	},
	ListJSON: `
[
    {
        "id": 12,
        "projectId": 1,
        "name": "Bug",
        "displayOrder": 0
    },
    {
        "id": 13,
        "projectId": 1,
        "name": "Feature",
        "displayOrder": 1
    }
]
`,
	List: []*backlog.Category{
		{
			ID:   12,
			Name: "Bug",

			ProjectID: 1,
		},
		{
			ID:           13,
			Name:         "Feature",
			DisplayOrder: 1,

			ProjectID: 1,
		},
	},
}

// IssueType provides test fixtures for IssueType-related tests.
var IssueType = issueTypeFixtures{
	SingleJSON: `
{
    "id": 1,
    "projectId": 6,
    "name": "Bug",
    "color": "#e30000",
    "displayOrder": 0,
    "templateSummary": "default summary",
    "templateDescription": "default description"
}
`,
	Single: &backlog.IssueType{
		ID:        1,
		ProjectID: 6,
		Name:      "Bug",
		Color:     "#e30000",

		TemplateSummary:     "default summary",
		TemplateDescription: "default description",
	},
	ListJSON: `
[
    {
        "id": 1,
        "projectId": 6,
        "name": "Bug",
        "color": "#e30000",
        "displayOrder": 0,
        "templateSummary": "default summary",
        "templateDescription": "default description"
    },
    {
        "id": 2,
        "projectId": 6,
        "name": "Task",
        "color": "#7ea800",
        "displayOrder": 1,
        "templateSummary": null,
        "templateDescription": null
    }
]
`,
	List: []*backlog.IssueType{
		{
			ID:        1,
			ProjectID: 6,
			Name:      "Bug",
			Color:     "#e30000",

			TemplateSummary:     "default summary",
			TemplateDescription: "default description",
		},
		{
			ID:           2,
			ProjectID:    6,
			Name:         "Task",
			Color:        "#7ea800",
			DisplayOrder: 1,
		},
	},
}

// Status provides test fixtures for Status-related tests.
var Status = statusFixtures{
	SingleJSON: `
{
    "id": 101,
    "projectId": 6,
    "name": "In Review",
    "color": "#3b9dbd",
    "displayOrder": 3999
}
`,
	Single: &backlog.Status{
		ID:           101,
		ProjectID:    6,
		Name:         "In Review",
		Color:        "#3b9dbd",
		DisplayOrder: 3999,
	},
	ListJSON: `
[
    {
        "id": 1,
        "projectId": 6,
        "name": "Open",
        "color": "#ed8077",
        "displayOrder": 1000
    },
    {
        "id": 2,
        "projectId": 6,
        "name": "In Progress",
        "color": "#f5ab35",
        "displayOrder": 2000
    }
]
`,
	List: []*backlog.Status{
		{
			ID:           1,
			ProjectID:    6,
			Name:         "Open",
			Color:        "#ed8077",
			DisplayOrder: 1000,
		},
		{
			ID:           2,
			ProjectID:    6,
			Name:         "In Progress",
			Color:        "#f5ab35",
			DisplayOrder: 2000,
		},
	},
}
