package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomFieldBound_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	number := 1.5
	date := time.Date(2024, 1, 14, 15, 0, 0, 0, time.UTC)

	cases := map[string]struct {
		input   string
		want    *CustomFieldBound
		wantErr bool
	}{
		"number": {
			input: `{"min": 1.5}`,
			want:  &CustomFieldBound{Number: &number},
		},
		"date": {
			input: `{"min": "2024-01-14T15:00:00Z"}`,
			want:  &CustomFieldBound{Date: &date},
		},
		"null": {
			input: `{"min": null}`,
			want:  nil,
		},
		"absent": {
			input: `{}`,
			want:  nil,
		},
		"error-invalid-date": {
			input:   `{"min": "2024-01-15"}`,
			wantErr: true,
		},
		"error-invalid-type": {
			input:   `{"min": true}`,
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got CustomField
			err := json.Unmarshal([]byte(tc.input), &got)

			if tc.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got.Min)
		})
	}
}

func TestProject_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "projectKey": "TEST",
    "name": "test",
    "chartEnabled": true,
    "subtaskingEnabled": true,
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
    "displayOrder": 2,
    "useDevAttributes": true,
    "grandchildIssueEnabled": true
}`, Project{
		ID:                                1,
		ProjectKey:                        "TEST",
		Name:                              "test",
		ChartEnabled:                      true,
		SubtaskingEnabled:                 true,
		ProjectLeaderCanEditProjectLeader: true,
		TextFormattingRule:                "markdown",
		Archived:                          true,
		UseResolvedForChart:               true,
		UseWiki:                           true,
		UseDocument:                       true,
		UseFileSharing:                    true,
		UseWikiTreeView:                   true,
		UseSubversion:                     true,
		UseGit:                            true,
		UseOriginalImageSizeAtWiki:        true,
		DisplayOrder:                      2,
		UseDevAttributes:                  true,
		GrandchildIssueEnabled:            true,
	})
}

func TestCategory_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "category",
    "displayOrder": 2,
    "projectId": 3
}`, Category{
		ID:           1,
		Name:         "category",
		DisplayOrder: 2,
		ProjectID:    3,
	})
}

func TestCustomField_decode(t *testing.T) {
	t.Parallel()

	minNumber := 1.5
	maxDate := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	initialValue := 2.5

	// The type-specific settings never appear together in a real response,
	// but all of them are set here so that every json tag is checked.
	assertDecode(t, `
{
    "id": 1,
    "typeId": 2,
    "name": "custom field",
    "description": "description",
    "required": true,
    "applicableIssueTypes": [3],
    "allowAddItem": true,
    "items": [{"id": 4}],
    "min": 1.5,
    "max": "2024-01-02T00:00:00Z",
    "initialValue": 2.5,
    "unit": "kg",
    "initialDate": {"id": 5},
    "allowInput": true,
    "projectId": 6,
    "useIssueType": true,
    "displayOrder": 7,
    "version": 8
}`, CustomField{
		ID:                     1,
		TypeID:                 2,
		Name:                   "custom field",
		Description:            "description",
		Required:               true,
		ApplicableIssueTypeIDs: []int{3},
		AllowAddItem:           true,
		Items:                  []*CustomFieldItem{{ID: 4}},
		Min:                    &CustomFieldBound{Number: &minNumber},
		Max:                    &CustomFieldBound{Date: &maxDate},
		InitialValue:           &initialValue,
		Unit:                   "kg",
		InitialDate:            &CustomFieldInitialDate{ID: 5},
		AllowInput:             true,
		ProjectID:              6,
		UseIssueType:           true,
		DisplayOrder:           7,
		Version:                8,
	})
}

func TestCustomFieldInitialDate_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "shift": 2,
    "date": "2024-01-01T00:00:00Z"
}`, CustomFieldInitialDate{
		ID:    1,
		Shift: 2,
		Date:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}

func TestCustomFieldItem_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "item",
    "displayOrder": 2
}`, CustomFieldItem{
		ID:           1,
		Name:         "item",
		DisplayOrder: 2,
	})
}

func TestDiskUsageProject_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "projectId": 1,
    "issue": 2,
    "document": 3,
    "pullRequest": 4
}`, DiskUsageProject{
		DiskUsageBase: DiskUsageBase{Issue: 2},
		ProjectID:     1,
		Document:      3,
		PullRequest:   4,
	})
}

func TestStatus_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "projectId": 2,
    "name": "Open",
    "color": "#ed8077",
    "displayOrder": 3
}`, Status{
		ID:           1,
		ProjectID:    2,
		Name:         "Open",
		Color:        "#ed8077",
		DisplayOrder: 3,
	})
}

func TestVersion_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "projectId": 2,
    "name": "v1.0",
    "description": "description",
    "startDate": "2024-01-01T00:00:00Z",
    "releaseDueDate": "2024-01-02T00:00:00Z",
    "archived": true,
    "displayOrder": 3
}`, Version{
		ID:             1,
		ProjectID:      2,
		Name:           "v1.0",
		Description:    "description",
		StartDate:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ReleaseDueDate: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		Archived:       true,
		DisplayOrder:   3,
	})
}

func TestWebhook_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "webhook",
    "description": "description",
    "hookUrl": "https://example.com/hook",
    "allEvent": true,
    "activityTypeIds": [2],
    "createdUser": {"id": 3},
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {"id": 4},
    "updated": "2024-01-02T00:00:00Z"
}`, Webhook{
		ID:              1,
		Name:            "webhook",
		Description:     "description",
		HookURL:         "https://example.com/hook",
		AllEvent:        true,
		ActivityTypeIDs: []int{2},
		CreatedUser:     &User{ID: 3},
		Created:         time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUser:     &User{ID: 4},
		Updated:         time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	})
}
