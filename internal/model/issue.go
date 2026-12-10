package model

import "time"

// Issue represents a Backlog issue.
type Issue struct {
	ID             int            `json:"id,omitempty"`
	ProjectID      int            `json:"projectId,omitempty"`
	IssueKey       string         `json:"issueKey,omitempty"`
	KeyID          int            `json:"keyId,omitempty"`
	IssueType      *IssueType     `json:"issueType,omitempty"`
	Summary        string         `json:"summary,omitempty"`
	Description    string         `json:"description,omitempty"`
	Resolution     *Resolution    `json:"resolution,omitempty"`
	Priority       *Priority      `json:"priority,omitempty"`
	Status         *Status        `json:"status,omitempty"`
	Assignee       *User          `json:"assignee,omitempty"`
	Category       []*Category    `json:"category,omitempty"`
	Versions       []*Version     `json:"versions,omitempty"`
	Milestone      []*Version     `json:"milestone,omitempty"`
	StartDate      time.Time      `json:"startDate,omitempty"`
	DueDate        time.Time      `json:"dueDate,omitempty"`
	EstimatedHours float64        `json:"estimatedHours,omitempty"`
	ActualHours    float64        `json:"actualHours,omitempty"`
	ParentIssueID  int            `json:"parentIssueId,omitempty"`
	CreatedUser    *User          `json:"createdUser,omitempty"`
	Created        time.Time      `json:"created,omitempty"`
	UpdatedUser    *User          `json:"updatedUser,omitempty"`
	Updated        time.Time      `json:"updated,omitempty"`
	CustomFields   []*CustomField `json:"customFields,omitempty"`
	Attachments    []*Attachment  `json:"attachments,omitempty"`
	SharedFiles    []*SharedFile  `json:"sharedFiles,omitempty"`
	Stars          []*Star        `json:"stars,omitempty"`

	ChildIssueSummary *ChildIssueSummary `json:"childIssueSummary,omitempty"`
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
