package model

import (
	"testing"
	"time"
)

func TestIssue_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "projectId": 2,
    "issueKey": "TEST-3",
    "keyId": 3,
    "issueType": {"id": 4},
    "summary": "summary",
    "description": "description",
    "resolution": {"id": 5},
    "priority": {"id": 6},
    "status": {"id": 7},
    "assignee": {"id": 8},
    "category": [{"id": 9}],
    "versions": [{"id": 10}],
    "milestone": [{"id": 11}],
    "startDate": "2024-01-01T00:00:00Z",
    "dueDate": "2024-01-02T00:00:00Z",
    "estimatedHours": 1.5,
    "actualHours": 2.5,
    "parentIssueId": 12,
    "createdUser": {"id": 13},
    "created": "2024-01-03T00:00:00Z",
    "updatedUser": {"id": 14},
    "updated": "2024-01-04T00:00:00Z",
    "customFields": [{"id": 15}],
    "attachments": [{"id": 16}],
    "sharedFiles": [{"id": 17}],
    "stars": [{"id": 18}],
    "childIssueSummary": {"total": 19}
}`, Issue{
		ID:                1,
		ProjectID:         2,
		IssueKey:          "TEST-3",
		KeyID:             3,
		IssueType:         &IssueType{ID: 4},
		Summary:           "summary",
		Description:       "description",
		Resolution:        &Resolution{ID: 5},
		Priority:          &Priority{ID: 6},
		Status:            &Status{ID: 7},
		Assignee:          &User{ID: 8},
		Category:          []*Category{{ID: 9}},
		Versions:          []*Version{{ID: 10}},
		Milestone:         []*Version{{ID: 11}},
		StartDate:         time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		DueDate:           time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		EstimatedHours:    1.5,
		ActualHours:       2.5,
		ParentIssueID:     12,
		CreatedUser:       &User{ID: 13},
		Created:           time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		UpdatedUser:       &User{ID: 14},
		Updated:           time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
		CustomFields:      []*CustomField{{ID: 15}},
		Attachments:       []*Attachment{{ID: 16}},
		SharedFiles:       []*SharedFile{{ID: 17}},
		Stars:             []*Star{{ID: 18}},
		ChildIssueSummary: &ChildIssueSummary{Total: 19},
	})
}

func TestChildIssueSummary_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "total": 1,
    "closed": 2
}`, ChildIssueSummary{
		Total:  1,
		Closed: 2,
	})
}

func TestRelatedIssue_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "issueKey": "TEST-1",
    "summary": "summary",
    "type": "RELATES"
}`, RelatedIssue{
		Issue: Issue{
			ID:       1,
			IssueKey: "TEST-1",
			Summary:  "summary",
		},
		Type: "RELATES",
	})
}

func TestIssueType_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "projectId": 2,
    "name": "Bug",
    "color": "#990000",
    "displayOrder": 3,
    "templateSummary": "template summary",
    "templateDescription": "template description"
}`, IssueType{
		ID:                  1,
		ProjectID:           2,
		Name:                "Bug",
		Color:               "#990000",
		DisplayOrder:        3,
		TemplateSummary:     "template summary",
		TemplateDescription: "template description",
	})
}

func TestPriority_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "High"
}`, Priority{
		ID:   1,
		Name: "High",
	})
}

func TestResolution_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "Fixed"
}`, Resolution{
		ID:   1,
		Name: "Fixed",
	})
}
