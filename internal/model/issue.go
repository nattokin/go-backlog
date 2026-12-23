package model

import (
	"encoding/json"
	"time"
)

// Issue represents a Backlog issue.
type Issue struct {
	ID                int                 `json:"id,omitempty"`
	ProjectID         int                 `json:"projectId,omitempty"`
	IssueKey          string              `json:"issueKey,omitempty"`
	KeyID             int                 `json:"keyId,omitempty"`
	IssueType         *IssueType          `json:"issueType,omitempty"`
	Summary           string              `json:"summary,omitempty"`
	Description       string              `json:"description,omitempty"`
	Resolution        *Resolution         `json:"resolution,omitempty"`
	Priority          *Priority           `json:"priority,omitempty"`
	Status            *Status             `json:"status,omitempty"`
	Assignee          *User               `json:"assignee,omitempty"`
	Category          []*Category         `json:"category,omitempty"`
	Versions          []*Version          `json:"versions,omitempty"`
	Milestone         []*Version          `json:"milestone,omitempty"`
	StartDate         time.Time           `json:"startDate,omitempty"`
	DueDate           time.Time           `json:"dueDate,omitempty"`
	EstimatedHours    *float64            `json:"estimatedHours,omitempty"`
	ActualHours       *float64            `json:"actualHours,omitempty"`
	ParentIssueID     int                 `json:"parentIssueId,omitempty"`
	CreatedUser       *User               `json:"createdUser,omitempty"`
	Created           time.Time           `json:"created,omitempty"`
	UpdatedUser       *User               `json:"updatedUser,omitempty"`
	Updated           time.Time           `json:"updated,omitempty"`
	CustomFields      []*IssueCustomField `json:"customFields,omitempty"`
	Attachments       []*Attachment       `json:"attachments,omitempty"`
	SharedFiles       []*SharedFile       `json:"sharedFiles,omitempty"`
	ExternalFileLinks []*ExternalFileLink `json:"externalFileLinks,omitempty"`
	Stars             []*Star             `json:"stars,omitempty"`

	ChildIssueSummary *ChildIssueSummary `json:"childIssueSummary,omitempty"`
}

// IssueCustomField represents the value that an issue has for a custom field.
// The shape of value depends on fieldTypeId, so it is decoded into the field
// that matches the type of the custom field.
type IssueCustomField struct {
	ID          int    `json:"id,omitempty"`
	FieldTypeID int    `json:"fieldTypeId,omitempty"`
	Name        string `json:"name,omitempty"`

	Text       string             `json:"-"`
	Number     *float64           `json:"-"`
	Date       time.Time          `json:"-"`
	Items      []*CustomFieldItem `json:"-"`
	OtherValue string             `json:"-"`
}

// UnmarshalJSON decodes value by fieldTypeId: a string for text and sentence
// types (1, 2), a number for the number type (3), a date for the date type (4),
// an item for the single list and radio types (5, 8), and an array of items for
// the multiple list and checkbox types (6, 7). otherValue is a string.
//
// A value that is null, of an unknown type, or not of the expected shape is
// left empty instead of returning an error, so that one custom field never
// makes a whole issue fail.
func (f *IssueCustomField) UnmarshalJSON(data []byte) error {
	type issueCustomField IssueCustomField
	aux := struct {
		*issueCustomField
		Value      json.RawMessage `json:"value"`
		OtherValue json.RawMessage `json:"otherValue"`
	}{issueCustomField: (*issueCustomField)(f)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	f.Text, f.Number, f.Date, f.Items, f.OtherValue = "", nil, time.Time{}, nil, ""
	decodeValue(aux.OtherValue, &f.OtherValue)

	switch f.FieldTypeID {
	case 1, 2:
		decodeValue(aux.Value, &f.Text)
	case 3:
		var number float64
		if decodeValue(aux.Value, &number) {
			f.Number = &number
		}
	case 4:
		decodeValue(aux.Value, &f.Date)
	case 5, 8:
		var item CustomFieldItem
		if decodeValue(aux.Value, &item) {
			f.Items = []*CustomFieldItem{&item}
		}
	case 6, 7:
		decodeValue(aux.Value, &f.Items)
	}
	return nil
}

// decodeValue decodes data into v and reports whether it did. v is left unchanged
// when data is empty, null, or not of the shape of v.
func decodeValue[T any](data json.RawMessage, v *T) bool {
	if len(data) == 0 || string(data) == "null" {
		return false
	}
	var tmp T
	if err := json.Unmarshal(data, &tmp); err != nil {
		return false
	}
	*v = tmp
	return true
}

// ExternalFileLink represents a link from an issue to an external file, such as
// a file on Google Drive.
type ExternalFileLink struct {
	ID          int       `json:"id,omitempty"`
	ServiceType string    `json:"serviceType,omitempty"`
	Name        string    `json:"name,omitempty"`
	URL         string    `json:"url,omitempty"`
	CreatedUser *User     `json:"createdUser,omitempty"`
	Created     time.Time `json:"created,omitempty"`
	UpdatedUser *User     `json:"updatedUser,omitempty"`
	Updated     time.Time `json:"updated,omitempty"`
}

// ChildIssueSummary counts the direct child issues of an issue.
// It is returned only when expand[]=childIssueSummary is requested.
type ChildIssueSummary struct {
	Total  int `json:"total,omitempty"`
	Closed int `json:"closed,omitempty"`
}

// RelatedIssue represents an issue related to another issue.
// It has the fields of [Issue] and the type of the relation.
type RelatedIssue struct {
	Issue

	Type string `json:"type,omitempty"`
}

// IssueType represents the type of an issue.
type IssueType struct {
	ID           int    `json:"id,omitempty"`
	ProjectID    int    `json:"projectId,omitempty"`
	Name         string `json:"name,omitempty"`
	Color        string `json:"color,omitempty"`
	DisplayOrder int    `json:"displayOrder,omitempty"`

	TemplateSummary     string `json:"templateSummary,omitempty"`
	TemplateDescription string `json:"templateDescription,omitempty"`
}

// Priority represents the priority of an issue.
type Priority struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Resolution represents the resolution of an issue.
type Resolution struct {
	ID   int    `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}
