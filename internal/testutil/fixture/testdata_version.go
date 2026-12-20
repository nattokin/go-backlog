package fixture

import "github.com/nattokin/go-backlog"

type versionFixtures struct {
	// SingleJSON has the keys that Add, Update and Delete Version/Milestone
	// returned on a real space, with made-up values.
	SingleJSON string
	Single     *backlog.Version
	// ListJSON has the keys that Get Version/Milestone List returned on a real
	// space, with made-up values. The second version has only a name.
	ListJSON string
	List     []*backlog.Version
}

// Version provides test fixtures for Version-related tests.
var Version = versionFixtures{
	SingleJSON: `{
		"id": 1,
		"projectId": 100,
		"name": "Version 1.0",
		"description": "Initial release milestone",
		"startDate": "2024-01-15T00:00:00Z",
		"releaseDueDate": "2024-03-31T00:00:00Z",
		"archived": true,
		"displayOrder": 1
	}`,
	Single: &backlog.Version{
		ID:             1,
		ProjectID:      100,
		Name:           "Version 1.0",
		Description:    "Initial release milestone",
		StartDate:      mustTimestamp("2024-01-15T00:00:00Z"),
		ReleaseDueDate: mustTimestamp("2024-03-31T00:00:00Z"),
		Archived:       true,
		DisplayOrder:   1,
	},
	ListJSON: `[
		{
			"id": 1,
			"projectId": 100,
			"name": "Version 1.0",
			"description": "Initial release milestone",
			"startDate": "2024-01-15T00:00:00Z",
			"releaseDueDate": "2024-03-31T00:00:00Z",
			"archived": false,
			"displayOrder": 1
		},
		{
			"id": 2,
			"projectId": 100,
			"name": "Version 2.0",
			"description": null,
			"startDate": null,
			"releaseDueDate": null,
			"archived": false,
			"displayOrder": 2
		}
	]`,
	List: []*backlog.Version{
		{
			ID:             1,
			ProjectID:      100,
			Name:           "Version 1.0",
			Description:    "Initial release milestone",
			StartDate:      mustTimestamp("2024-01-15T00:00:00Z"),
			ReleaseDueDate: mustTimestamp("2024-03-31T00:00:00Z"),
			Archived:       false,
			DisplayOrder:   1,
		},
		{
			ID:           2,
			ProjectID:    100,
			Name:         "Version 2.0",
			Archived:     false,
			DisplayOrder: 2,
		},
	},
}
