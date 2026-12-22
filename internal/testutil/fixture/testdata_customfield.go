package fixture

import (
	backlog "github.com/nattokin/go-backlog"
)

type customFieldFixtures struct {
	// SingleJSON has the keys of a text type custom field that Add, Update and
	// Delete Custom Field returned on a real space, with made-up values.
	SingleJSON string
	Single     *backlog.CustomField
	// ListJSON has the keys that Get Custom Field List returned on a real space,
	// with made-up values: a text type, a single list type, and a number type
	// without the optional settings, whose settings are null.
	ListJSON string
	List     []*backlog.CustomField

	// NumberJSON, DateJSON and CheckBoxJSON have the keys of each type that
	// Add Custom Field returned on a real space, with made-up values.
	NumberJSON   string
	Number       *backlog.CustomField
	DateJSON     string
	Date         *backlog.CustomField
	CheckBoxJSON string
	CheckBox     *backlog.CustomField
}

// CustomField provides test fixtures for CustomField-related tests.
var CustomField = customFieldFixtures{
	SingleJSON: `
{
    "id": 1,
    "projectId": 1,
    "typeId": 1,
    "version": 1704067200000,
    "name": "Sprint",
    "description": "",
    "required": false,
    "useIssueType": false,
    "applicableIssueTypes": [],
    "displayOrder": 0
}
`,
	Single: &backlog.CustomField{
		ID:                     1,
		Type:                   1,
		Name:                   "Sprint",
		ApplicableIssueTypeIDs: []int{},
		Items:                  []*backlog.CustomFieldItem{},

		ProjectID: 1,
		Version:   1704067200000,
	},
	ListJSON: `
[
    {
        "id": 1,
        "projectId": 1,
        "typeId": 1,
        "version": 1704067200000,
        "name": "Sprint",
        "description": "",
        "required": false,
        "useIssueType": false,
        "applicableIssueTypes": [],
        "displayOrder": 0
    },
    {
        "id": 2,
        "projectId": 1,
        "typeId": 5,
        "version": 1704067201000,
        "name": "Priority Label",
        "description": "Priority of the work",
        "required": true,
        "useIssueType": false,
        "applicableIssueTypes": [],
        "displayOrder": 1,
        "allowAddItem": true,
        "items": [
            {"id": 10, "name": "High", "displayOrder": 0},
            {"id": 11, "name": "Low", "displayOrder": 1}
        ]
    },
    {
        "id": 6,
        "projectId": 1,
        "typeId": 3,
        "version": 1704067202000,
        "name": "Points",
        "description": "",
        "required": false,
        "useIssueType": false,
        "applicableIssueTypes": [],
        "displayOrder": 2,
        "min": null,
        "max": null,
        "initialValue": null,
        "unit": null
    }
]
`,
	List: []*backlog.CustomField{
		{
			ID:                     1,
			Type:                   1,
			Name:                   "Sprint",
			ApplicableIssueTypeIDs: []int{},
			Items:                  []*backlog.CustomFieldItem{},

			ProjectID: 1,
			Version:   1704067200000,
		},
		{
			ID:                     2,
			Type:                   5,
			Name:                   "Priority Label",
			Description:            "Priority of the work",
			Required:               true,
			ApplicableIssueTypeIDs: []int{},
			AllowAddItem:           true,
			Items: []*backlog.CustomFieldItem{
				{ID: 10, Name: "High"},
				{ID: 11, Name: "Low", DisplayOrder: 1},
			},

			ProjectID:    1,
			DisplayOrder: 1,
			Version:      1704067201000,
		},
		{
			ID:                     6,
			Type:                   3,
			Name:                   "Points",
			ApplicableIssueTypeIDs: []int{},
			Items:                  []*backlog.CustomFieldItem{},

			ProjectID:    1,
			DisplayOrder: 2,
			Version:      1704067202000,
		},
	},
	NumberJSON: `
{
    "id": 3,
    "projectId": 1,
    "typeId": 3,
    "name": "Estimate",
    "description": "",
    "required": false,
    "useIssueType": true,
    "applicableIssueTypes": [],
    "displayOrder": 2,
    "version": 1704067203000,
    "min": 0,
    "max": 100,
    "initialValue": 8,
    "unit": "h"
}
`,
	Number: &backlog.CustomField{
		ID:                     3,
		Type:                   3,
		Name:                   "Estimate",
		ApplicableIssueTypeIDs: []int{},
		Items:                  []*backlog.CustomFieldItem{},

		Min:          ptrFloat64(0),
		Max:          ptrFloat64(100),
		InitialValue: ptrFloat64(8),
		Unit:         "h",

		ProjectID:    1,
		UseIssueType: true,
		DisplayOrder: 2,
		Version:      1704067203000,
	},
	DateJSON: `
{
    "id": 4,
    "projectId": 1,
    "typeId": 4,
    "version": 1704067204000,
    "name": "Deadline",
    "description": "",
    "required": false,
    "useIssueType": false,
    "applicableIssueTypes": [],
    "displayOrder": 3,
    "min": "2024-01-15T00:00:00Z",
    "max": "2024-12-31T00:00:00Z",
    "initialDate": {
        "id": 2,
        "shift": 7
    }
}
`,
	Date: &backlog.CustomField{
		ID:                     4,
		Type:                   4,
		Name:                   "Deadline",
		ApplicableIssueTypeIDs: []int{},
		Items:                  []*backlog.CustomFieldItem{},

		MinDate:     mustTimestamp("2024-01-15T00:00:00Z"),
		MaxDate:     mustTimestamp("2024-12-31T00:00:00Z"),
		InitialDate: &backlog.CustomFieldInitialDate{InitialValueType: 2, Shift: 7},

		ProjectID:    1,
		DisplayOrder: 3,
		Version:      1704067204000,
	},
	CheckBoxJSON: `
{
    "id": 5,
    "projectId": 1,
    "typeId": 7,
    "version": 1704067205000,
    "name": "Platform",
    "description": "",
    "required": false,
    "useIssueType": false,
    "applicableIssueTypes": [],
    "displayOrder": 4,
    "allowAddItem": true,
    "allowInput": true,
    "items": [
        {"id": 20, "name": "Windows", "displayOrder": 0}
    ]
}
`,
	CheckBox: &backlog.CustomField{
		ID:                     5,
		Type:                   7,
		Name:                   "Platform",
		ApplicableIssueTypeIDs: []int{},
		AllowAddItem:           true,
		Items: []*backlog.CustomFieldItem{
			{ID: 20, Name: "Windows"},
		},

		AllowInput: true,

		ProjectID:    1,
		DisplayOrder: 4,
		Version:      1704067205000,
	},
}
