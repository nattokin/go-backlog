package model

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIssue_decode(t *testing.T) {
	t.Parallel()

	estimatedHours, actualHours := 1.5, 2.5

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
    "externalFileLinks": [{"id": 20}],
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
		EstimatedHours:    &estimatedHours,
		ActualHours:       &actualHours,
		ParentIssueID:     12,
		CreatedUser:       &User{ID: 13},
		Created:           time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		UpdatedUser:       &User{ID: 14},
		Updated:           time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
		CustomFields:      []*IssueCustomField{{ID: 15}},
		Attachments:       []*Attachment{{ID: 16}},
		SharedFiles:       []*SharedFile{{ID: 17}},
		ExternalFileLinks: []*ExternalFileLink{{ID: 20}},
		Stars:             []*Star{{ID: 18}},
		ChildIssueSummary: &ChildIssueSummary{Total: 19},
	})
}

func TestExternalFileLink_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "serviceType": "google-drive",
    "name": "name",
    "url": "https://example.com/file",
    "createdUser": {"id": 2},
    "created": "2024-01-01T00:00:00Z",
    "updatedUser": {"id": 3},
    "updated": "2024-01-02T00:00:00Z"
}`, ExternalFileLink{
		ID:          1,
		ServiceType: "google-drive",
		Name:        "name",
		URL:         "https://example.com/file",
		CreatedUser: &User{ID: 2},
		Created:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedUser: &User{ID: 3},
		Updated:     time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	})
}

func TestIssueCustomField_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	number := 1.5
	zero := 0.0
	date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)

	cases := map[string]struct {
		input string
		want  IssueCustomField
	}{
		"keys": {
			input: `{"id": 1, "fieldTypeId": 7, "name": "name", "value": [{"id": 2}], "otherValue": "other"}`,
			want:  IssueCustomField{ID: 1, FieldTypeID: 7, Name: "name", Items: []*CustomFieldItem{{ID: 2}}, OtherValue: "other"},
		},
		"text": {
			input: `{"fieldTypeId": 1, "value": "text"}`,
			want:  IssueCustomField{FieldTypeID: 1, Text: "text"},
		},
		"sentence": {
			input: `{"fieldTypeId": 2, "value": "sentence"}`,
			want:  IssueCustomField{FieldTypeID: 2, Text: "sentence"},
		},
		"number": {
			input: `{"fieldTypeId": 3, "value": 1.5}`,
			want:  IssueCustomField{FieldTypeID: 3, Number: &number},
		},
		"number_zero": {
			input: `{"fieldTypeId": 3, "value": 0}`,
			want:  IssueCustomField{FieldTypeID: 3, Number: &zero},
		},
		"date": {
			input: `{"fieldTypeId": 4, "value": "2024-01-02T00:00:00Z"}`,
			want:  IssueCustomField{FieldTypeID: 4, Date: date},
		},
		"single_list": {
			input: `{"fieldTypeId": 5, "value": {"id": 1, "name": "a", "displayOrder": 2}}`,
			want:  IssueCustomField{FieldTypeID: 5, Items: []*CustomFieldItem{{ID: 1, Name: "a", DisplayOrder: 2}}},
		},
		"multiple_list": {
			input: `{"fieldTypeId": 6, "value": [{"id": 1}, {"id": 2}]}`,
			want:  IssueCustomField{FieldTypeID: 6, Items: []*CustomFieldItem{{ID: 1}, {ID: 2}}},
		},
		"multiple_list_empty": {
			input: `{"fieldTypeId": 6, "value": []}`,
			want:  IssueCustomField{FieldTypeID: 6, Items: []*CustomFieldItem{}},
		},
		"checkbox": {
			input: `{"fieldTypeId": 7, "value": [{"id": 1}], "otherValue": "other"}`,
			want:  IssueCustomField{FieldTypeID: 7, Items: []*CustomFieldItem{{ID: 1}}, OtherValue: "other"},
		},
		"radio": {
			input: `{"fieldTypeId": 8, "value": {"id": 1}, "otherValue": "other"}`,
			want:  IssueCustomField{FieldTypeID: 8, Items: []*CustomFieldItem{{ID: 1}}, OtherValue: "other"},
		},
		"null": {
			input: `{"fieldTypeId": 8, "value": null, "otherValue": null}`,
			want:  IssueCustomField{FieldTypeID: 8},
		},
		"missing": {
			input: `{"fieldTypeId": 1}`,
			want:  IssueCustomField{FieldTypeID: 1},
		},
		"unknown_type": {
			input: `{"fieldTypeId": 99, "value": "text"}`,
			want:  IssueCustomField{FieldTypeID: 99},
		},
		"text_unexpected_shape": {
			input: `{"fieldTypeId": 1, "value": 1}`,
			want:  IssueCustomField{FieldTypeID: 1},
		},
		"number_unexpected_shape": {
			input: `{"fieldTypeId": 3, "value": "1"}`,
			want:  IssueCustomField{FieldTypeID: 3},
		},
		"date_unexpected_shape": {
			input: `{"fieldTypeId": 4, "value": "2024/01/02"}`,
			want:  IssueCustomField{FieldTypeID: 4},
		},
		"single_list_unexpected_shape": {
			input: `{"fieldTypeId": 5, "value": [{"id": 1}]}`,
			want:  IssueCustomField{FieldTypeID: 5},
		},
		"multiple_list_unexpected_shape": {
			input: `{"fieldTypeId": 6, "value": [{"id": 1}, "a"]}`,
			want:  IssueCustomField{FieldTypeID: 6},
		},
		"other_value_unexpected_shape": {
			input: `{"fieldTypeId": 7, "value": [], "otherValue": 1}`,
			want:  IssueCustomField{FieldTypeID: 7, Items: []*CustomFieldItem{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got IssueCustomField
			require.NoError(t, json.Unmarshal([]byte(tc.input), &got))
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestIssueCustomField_UnmarshalJSON_reset(t *testing.T) {
	t.Parallel()

	number := 1.0
	got := IssueCustomField{
		Text:       "text",
		Number:     &number,
		Date:       time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		Items:      []*CustomFieldItem{{ID: 1}},
		OtherValue: "other",
	}
	require.NoError(t, json.Unmarshal([]byte(`{"fieldTypeId": 1}`), &got))
	assert.Equal(t, IssueCustomField{FieldTypeID: 1}, got)
}

func TestIssueCustomField_UnmarshalJSON_error(t *testing.T) {
	t.Parallel()

	var got IssueCustomField
	err := json.Unmarshal([]byte(`{"id": "1"}`), &got)

	var typeErr *json.UnmarshalTypeError
	require.ErrorAs(t, err, &typeErr)
	assert.Equal(t, "string", typeErr.Value)
	assert.Equal(t, reflect.TypeFor[int](), typeErr.Type)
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
