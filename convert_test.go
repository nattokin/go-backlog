package backlog

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/nattokin/go-backlog/internal/model"
)

func Test_changeLogFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.ChangeLog
		want  *ChangeLog
	}{
		"basic_fields_only": {
			input: &model.ChangeLog{Field: "status", NewValue: "4", OriginalValue: "1"},
			want:  &ChangeLog{Field: "status", NewValue: "4", OriginalValue: "1"},
		},
		"with_attachment_info": {
			input: &model.ChangeLog{
				Field:          "attachment",
				AttachmentInfo: &model.AttachmentInfo{ID: 10, Name: "file.txt"},
			},
			want: &ChangeLog{
				Field:          "attachment",
				AttachmentInfo: &Attachment{ID: 10, Name: "file.txt"},
			},
		},
		"with_attribute_info": {
			input: &model.ChangeLog{
				Field:         "attribute",
				AttributeInfo: &model.AttributeInfo{ID: 5, TypeID: "text"},
			},
			want: &ChangeLog{
				Field:         "attribute",
				AttributeInfo: &ChangeLogAttributeInfo{ID: 5, TypeID: "text"},
			},
		},
		"with_notification_info": {
			input: &model.ChangeLog{
				Field:            "notification",
				NotificationInfo: &model.NotificationInfo{Type: "issueAssigned"},
			},
			want: &ChangeLog{
				Field:            "notification",
				NotificationInfo: &ChangeLogNotificationInfo{Type: "issueAssigned"},
			},
		},
		"with_all_info_fields": {
			input: &model.ChangeLog{
				Field:            "status",
				NewValue:         "4",
				OriginalValue:    "1",
				AttachmentInfo:   &model.AttachmentInfo{ID: 10, Name: "file.txt"},
				AttributeInfo:    &model.AttributeInfo{ID: 5, TypeID: "text"},
				NotificationInfo: &model.NotificationInfo{Type: "issueAssigned"},
			},
			want: &ChangeLog{
				Field:            "status",
				NewValue:         "4",
				OriginalValue:    "1",
				AttachmentInfo:   &Attachment{ID: 10, Name: "file.txt"},
				AttributeInfo:    &ChangeLogAttributeInfo{ID: 5, TypeID: "text"},
				NotificationInfo: &ChangeLogNotificationInfo{Type: "issueAssigned"},
			},
		},
		"nil_info_fields_remain_nil": {
			input: &model.ChangeLog{
				Field:            "status",
				AttachmentInfo:   nil,
				AttributeInfo:    nil,
				NotificationInfo: nil,
			},
			want: &ChangeLog{
				Field:            "status",
				AttachmentInfo:   nil,
				AttributeInfo:    nil,
				NotificationInfo: nil,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, changeLogFromModel(tc.input))
		})
	}
}

func Test_commentFromModel(t *testing.T) {
	t.Parallel()

	created := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	input := &model.Comment{
		ID:            1,
		ProjectID:     3,
		IssueID:       4,
		Content:       "content",
		ChangeLogs:    []*model.ChangeLog{{Field: "status", NewValue: "4", OriginalValue: "1"}},
		Created:       created,
		Updated:       created,
		Notifications: []*model.Notification{{ID: 2, Reason: 2}},
		OldBlobID:     "old",
		NewBlobID:     "new",
		FilePath:      "docs/guide.md",
		Position:      33,
	}

	t.Run("issue", func(t *testing.T) {
		t.Parallel()

		want := &IssueComment{
			ID:            1,
			ProjectID:     3,
			IssueID:       4,
			Content:       "content",
			ChangeLogs:    []*ChangeLog{{Field: "status", NewValue: "4", OriginalValue: "1"}},
			Created:       Timestamp{created},
			Updated:       Timestamp{created},
			Notifications: []*Notification{{ID: 2, Reason: 2}},
		}
		assert.Equal(t, want, issueCommentFromModel(input))
	})

	t.Run("pull_request", func(t *testing.T) {
		t.Parallel()

		want := &PullRequestComment{
			ID: 1,
			Location: &PullRequestCommentLocation{
				FilePath:  "docs/guide.md",
				Position:  33,
				OldBlobID: "old",
				NewBlobID: "new",
			},
			Content:       "content",
			ChangeLogs:    []*ChangeLog{{Field: "status", NewValue: "4", OriginalValue: "1"}},
			Created:       Timestamp{created},
			Updated:       Timestamp{created},
			Notifications: []*Notification{{ID: 2, Reason: 2}},
		}
		assert.Equal(t, want, pullRequestCommentFromModel(input))
	})
}

func TestPullRequestCommentLocationFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.Comment
		want  *PullRequestCommentLocation
	}{
		"none": {
			input: &model.Comment{ID: 1, Content: "content"},
			want:  nil,
		},
		"added-file": {
			input: &model.Comment{NewBlobID: "new", FilePath: "docs/guide.md", Position: 1},
			want:  &PullRequestCommentLocation{NewBlobID: "new", FilePath: "docs/guide.md", Position: 1},
		},
		"file-path-only": {
			input: &model.Comment{FilePath: "docs/guide.md"},
			want:  &PullRequestCommentLocation{FilePath: "docs/guide.md"},
		},
		"position-only": {
			input: &model.Comment{Position: 1},
			want:  &PullRequestCommentLocation{Position: 1},
		},
		"old-blob-id-only": {
			input: &model.Comment{OldBlobID: "old"},
			want:  &PullRequestCommentLocation{OldBlobID: "old"},
		},
		"new-blob-id-only": {
			input: &model.Comment{NewBlobID: "new"},
			want:  &PullRequestCommentLocation{NewBlobID: "new"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, pullRequestCommentLocationFromModel(tc.input))
		})
	}
}

func Test_customFieldFromModel(t *testing.T) {
	t.Parallel()

	minNumber, maxNumber, initialValue := 0.0, 100.0, 8.0
	minDate := time.Date(2024, 1, 14, 15, 0, 0, 0, time.UTC)
	maxDate := time.Date(2024, 12, 30, 15, 0, 0, 0, time.UTC)
	initialDate := time.Date(2024, 3, 31, 15, 0, 0, 0, time.UTC)

	cases := map[string]struct {
		input *model.CustomField
		want  *CustomField
	}{
		"with_items": {
			input: &model.CustomField{
				ID:                     1,
				TypeID:                 6,
				Name:                   "custom",
				Description:            "desc",
				Required:               true,
				ApplicableIssueTypeIDs: []int{1, 2},
				AllowAddItem:           true,
				Items: []*model.CustomFieldItem{
					{ID: 1, Name: "Windows 8", DisplayOrder: 0},
					{ID: 2, Name: "Windows 10", DisplayOrder: 1},
				},
			},
			want: &CustomField{
				ID:                     1,
				Type:                   6,
				Name:                   "custom",
				Description:            "desc",
				Required:               true,
				ApplicableIssueTypeIDs: []int{1, 2},
				AllowAddItem:           true,
				Items: []*CustomFieldItem{
					{ID: 1, Name: "Windows 8", DisplayOrder: 0},
					{ID: 2, Name: "Windows 10", DisplayOrder: 1},
				},
			},
		},
		"empty_items": {
			input: &model.CustomField{
				ID:    2,
				Name:  "no items",
				Items: []*model.CustomFieldItem{},
			},
			want: &CustomField{
				ID:    2,
				Name:  "no items",
				Items: []*CustomFieldItem{},
			},
		},
		"number_type": {
			input: &model.CustomField{
				ID:           3,
				TypeID:       3,
				Min:          &model.CustomFieldBound{Number: &minNumber},
				Max:          &model.CustomFieldBound{Number: &maxNumber},
				InitialValue: &initialValue,
				Unit:         "h",
			},
			want: &CustomField{
				ID:           3,
				Type:         3,
				Items:        []*CustomFieldItem{},
				Min:          &minNumber,
				Max:          &maxNumber,
				InitialValue: &initialValue,
				Unit:         "h",
			},
		},
		"date_type": {
			input: &model.CustomField{
				ID:          4,
				TypeID:      4,
				Min:         &model.CustomFieldBound{Date: &minDate},
				Max:         &model.CustomFieldBound{Date: &maxDate},
				InitialDate: &model.CustomFieldInitialDate{ID: 3, Date: initialDate},
			},
			want: &CustomField{
				ID:          4,
				Type:        4,
				Items:       []*CustomFieldItem{},
				MinDate:     Timestamp{minDate},
				MaxDate:     Timestamp{maxDate},
				InitialDate: &CustomFieldInitialDate{InitialValueType: 3, Date: Timestamp{initialDate}},
			},
		},
		"list_type_allow_input": {
			input: &model.CustomField{
				ID:         5,
				TypeID:     7,
				AllowInput: true,
			},
			want: &CustomField{
				ID:         5,
				Type:       7,
				Items:      []*CustomFieldItem{},
				AllowInput: true,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, customFieldFromModel(tc.input))
		})
	}
}

func Test_customFieldItemFromModel(t *testing.T) {
	t.Parallel()

	input := &model.CustomFieldItem{ID: 1, Name: "Windows 8", DisplayOrder: 0}
	want := &CustomFieldItem{ID: 1, Name: "Windows 8", DisplayOrder: 0}
	assert.Equal(t, want, customFieldItemFromModel(input))
}

func Test_projectDiskUsageFromModel(t *testing.T) {
	t.Parallel()

	input := &model.ProjectDiskUsage{
		DiskUsageBase: model.DiskUsageBase{
			Issue:      11931,
			Wiki:       0,
			File:       512,
			Subversion: 0,
			Git:        1024,
			GitLFS:     0,
		},
		ProjectID:   1,
		Document:    2048,
		PullRequest: 4096,
	}
	want := &ProjectDiskUsage{
		ProjectID:   1,
		Issue:       11931,
		Wiki:        0,
		File:        512,
		Subversion:  0,
		Git:         1024,
		GitLFS:      0,
		Document:    2048,
		PullRequest: 4096,
	}
	assert.Equal(t, want, projectDiskUsageFromModel(input))
}

func Test_spaceDiskUsageFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.SpaceDiskUsage
		want  *SpaceDiskUsage
	}{
		"with_details": {
			input: &model.SpaceDiskUsage{
				DiskUsageBase: model.DiskUsageBase{
					Issue:      119511,
					Wiki:       0,
					File:       0,
					Subversion: 0,
					Git:        0,
					GitLFS:     0,
				},
				Capacity:    1073741824,
				Document:    2048,
				PullRequest: 4096,
				Details: []*model.ProjectDiskUsage{
					{
						DiskUsageBase: model.DiskUsageBase{Issue: 11931},
						ProjectID:     1,
					},
				},
			},
			want: &SpaceDiskUsage{
				Capacity:    1073741824,
				Issue:       119511,
				Wiki:        0,
				File:        0,
				Subversion:  0,
				Git:         0,
				GitLFS:      0,
				Document:    2048,
				PullRequest: 4096,
				Details: []*ProjectDiskUsage{
					{ProjectID: 1, Issue: 11931},
				},
			},
		},
		"empty_details": {
			input: &model.SpaceDiskUsage{
				Capacity: 512,
				Details:  []*model.ProjectDiskUsage{},
			},
			want: &SpaceDiskUsage{
				Capacity: 512,
				Details:  []*ProjectDiskUsage{},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, spaceDiskUsageFromModel(tc.input))
		})
	}
}

func Test_documentJSONFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input json.RawMessage
		want  json.RawMessage
	}{
		"missing": {
			input: nil,
			want:  nil,
		},
		"null": {
			input: json.RawMessage(`null`),
			want:  nil,
		},
		"object": {
			input: json.RawMessage(`{"type":"doc"}`),
			want:  json.RawMessage(`{"type":"doc"}`),
		},
		"json_encoded_string": {
			input: json.RawMessage(`"{\"type\":\"doc\"}"`),
			want:  json.RawMessage(`{"type":"doc"}`),
		},
		"string_not_json": {
			input: json.RawMessage(`"text"`),
			want:  json.RawMessage(`"text"`),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, documentJSONFromModel(tc.input))
		})
	}
}

func Test_documentCommentUserFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.DocumentCommentUser
		want  *User
	}{
		"without_unique_id": {
			input: &model.DocumentCommentUser{
				ID:          2,
				UserID:      "admin",
				Name:        "Admin",
				RoleType:    1,
				Lang:        "ja",
				MailAddress: "admin@example.com",
				Icon:        "icons/person_168.gif",
			},
			want: &User{
				ID:          2,
				UserID:      "admin",
				Name:        "Admin",
				RoleType:    RoleAdministrator,
				Lang:        "ja",
				MailAddress: "admin@example.com",
				Icon:        "icons/person_168.gif",
			},
		},
		"with_unique_id": {
			input: &model.DocumentCommentUser{ID: 2, UniqueID: "admin-unique"},
			want: &User{
				ID:           2,
				NulabAccount: &NulabAccount{UniqueID: "admin-unique"},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, documentCommentUserFromModel(tc.input))
		})
	}
}

func Test_issueFromModel(t *testing.T) {
	t.Parallel()

	created := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	startDate := time.Date(2023, 12, 31, 15, 0, 0, 0, time.UTC)
	dueDate := time.Date(2024, 5, 31, 15, 0, 0, 0, time.UTC)
	estimatedHours, actualHours := 8.0, 4.0

	user := &model.User{ID: 1, UserID: "admin", Name: "admin", RoleType: 1, Lang: "ja", MailAddress: "admin@example.com"}
	wantUser := &User{ID: 1, UserID: "admin", Name: "admin", RoleType: RoleAdministrator, Lang: "ja", MailAddress: "admin@example.com"}

	cases := map[string]struct {
		input *model.Issue
		want  *Issue
	}{
		"full": {
			input: &model.Issue{
				ID:          1,
				ProjectID:   10,
				IssueKey:    "BLG-1",
				KeyID:       1,
				IssueType:   &model.IssueType{ID: 2, ProjectID: 10, Name: "Task", Color: "#7ea800", DisplayOrder: 0},
				Summary:     "test issue",
				Description: "desc",
				Resolution:  &model.Resolution{ID: 0, Name: "Fixed"},
				Priority:    &model.Priority{ID: 3, Name: "Normal"},
				Status:      &model.Status{ID: 1, ProjectID: 10, Name: "Open", Color: "#ed8077", DisplayOrder: 1000},
				Assignee:    user,
				Category: []*model.Category{
					{ID: 5, Name: "Frontend", DisplayOrder: 0},
				},
				Versions: []*model.Version{
					{ID: 30, Name: "v1.0"},
				},
				Milestone: []*model.Version{
					{ID: 31, Name: "v1.1"},
				},
				StartDate:      startDate,
				DueDate:        dueDate,
				EstimatedHours: &estimatedHours,
				ActualHours:    &actualHours,
				ParentIssueID:  0,
				CreatedUser:    user,
				Created:        created,
				UpdatedUser:    user,
				Updated:        updated,
				CustomFields: []*model.IssueCustomField{
					{ID: 1, FieldTypeID: 7, Name: "OS", Items: []*model.CustomFieldItem{
						{ID: 1, Name: "Windows", DisplayOrder: 0},
					}, OtherValue: "other"},
				},
				Attachments: []*model.Attachment{
					{ID: 10, Name: "file.txt", Size: 100, CreatedUser: user, Created: created},
				},
				SharedFiles: []*model.SharedFile{
					{ID: 20, Type: "file", Dir: "/", Name: "shared.txt", Size: 200, CreatedUser: user, Created: created},
				},
				Stars: []*model.Star{
					{ID: 75, Comment: "good", URL: "https://example.com", Title: "title", Presenter: user, Created: created},
				},
				ChildIssueSummary: &model.ChildIssueSummary{Total: 3, Closed: 1},
			},
			want: &Issue{
				ID:          1,
				ProjectID:   10,
				IssueKey:    "BLG-1",
				KeyID:       1,
				IssueType:   &IssueType{ID: 2, ProjectID: 10, Name: "Task", Color: "#7ea800", DisplayOrder: 0},
				Summary:     "test issue",
				Description: "desc",
				Resolution:  &Resolution{ID: 0, Name: "Fixed"},
				Priority:    &Priority{ID: 3, Name: "Normal"},
				Status:      &Status{ID: 1, ProjectID: 10, Name: "Open", Color: "#ed8077", DisplayOrder: 1000},
				Assignee:    wantUser,
				Categories: []*Category{
					{ID: 5, Name: "Frontend", DisplayOrder: 0},
				},
				Versions: []*Version{
					{ID: 30, Name: "v1.0"},
				},
				Milestones: []*Version{
					{ID: 31, Name: "v1.1"},
				},
				StartDate:      Timestamp{startDate},
				DueDate:        Timestamp{dueDate},
				EstimatedHours: &estimatedHours,
				ActualHours:    &actualHours,
				ParentIssueID:  0,
				CreatedUser:    wantUser,
				Created:        Timestamp{created},
				UpdatedUser:    wantUser,
				Updated:        Timestamp{updated},
				CustomFields: []*IssueCustomField{
					{ID: 1, Type: CustomFieldTypeCheckbox, Name: "OS", Items: []*CustomFieldItem{
						{ID: 1, Name: "Windows", DisplayOrder: 0},
					}, OtherValue: "other"},
				},
				Attachments: []*Attachment{
					{ID: 10, Name: "file.txt", Size: 100, CreatedUser: wantUser, Created: Timestamp{created}},
				},
				SharedFiles: []*SharedFile{
					{ID: 20, Type: SharedFileTypeFile, Dir: "/", Name: "shared.txt", Size: 200, CreatedUser: wantUser, Created: Timestamp{created}},
				},
				Stars: []*Star{
					{ID: 75, Comment: "good", URL: "https://example.com", Title: "title", Presenter: wantUser, Created: Timestamp{created}},
				},
				ChildIssueSummary: &ChildIssueSummary{Total: 3, Closed: 1},
			},
		},
		"nil_elements": {
			input: &model.Issue{
				Category:     []*model.Category{nil},
				Versions:     []*model.Version{nil},
				Milestone:    []*model.Version{nil},
				CustomFields: []*model.IssueCustomField{nil},
				Attachments:  []*model.Attachment{nil},
				SharedFiles:  []*model.SharedFile{nil},
				Stars:        []*model.Star{nil},
			},
			want: &Issue{
				Categories:   []*Category{nil},
				Versions:     []*Version{nil},
				Milestones:   []*Version{nil},
				CustomFields: []*IssueCustomField{nil},
				Attachments:  []*Attachment{nil},
				SharedFiles:  []*SharedFile{nil},
				Stars:        []*Star{nil},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, issueFromModel(tc.input))
		})
	}
}

func Test_issueCustomFieldFromModel(t *testing.T) {
	t.Parallel()

	number := 1.5
	date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)

	cases := map[string]struct {
		input *model.IssueCustomField
		want  *IssueCustomField
	}{
		"text": {
			input: &model.IssueCustomField{ID: 1, FieldTypeID: 1, Name: "text", Text: "value"},
			want:  &IssueCustomField{ID: 1, Type: CustomFieldTypeText, Name: "text", Text: "value"},
		},
		"number": {
			input: &model.IssueCustomField{ID: 3, FieldTypeID: 3, Name: "number", Number: &number},
			want:  &IssueCustomField{ID: 3, Type: CustomFieldTypeNumber, Name: "number", Number: &number},
		},
		"date": {
			input: &model.IssueCustomField{ID: 4, FieldTypeID: 4, Name: "date", Date: date},
			want:  &IssueCustomField{ID: 4, Type: CustomFieldTypeDate, Name: "date", Date: Timestamp{date}},
		},
		"radio": {
			input: &model.IssueCustomField{
				ID: 8, FieldTypeID: 8, Name: "radio",
				Items:      []*model.CustomFieldItem{{ID: 1, Name: "a", DisplayOrder: 2}},
				OtherValue: "other",
			},
			want: &IssueCustomField{
				ID: 8, Type: CustomFieldTypeRadio, Name: "radio",
				Items:      []*CustomFieldItem{{ID: 1, Name: "a", DisplayOrder: 2}},
				OtherValue: "other",
			},
		},
		"empty_items": {
			input: &model.IssueCustomField{ID: 6, FieldTypeID: 6, Items: []*model.CustomFieldItem{}},
			want:  &IssueCustomField{ID: 6, Type: CustomFieldTypeMultipleList, Items: []*CustomFieldItem{}},
		},
		"no_value": {
			input: &model.IssueCustomField{ID: 5, FieldTypeID: 5},
			want:  &IssueCustomField{ID: 5, Type: CustomFieldTypeSingleList},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, issueCustomFieldFromModel(tc.input))
		})
	}
}

func Test_notificationFromModel(t *testing.T) {
	t.Parallel()

	created := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	user := &model.User{ID: 1, UserID: "admin", Name: "admin", RoleType: 1, Lang: "ja", MailAddress: "admin@example.com"}
	wantUser := &User{ID: 1, UserID: "admin", Name: "admin", RoleType: RoleAdministrator, Lang: "ja", MailAddress: "admin@example.com"}

	input := &model.Notification{
		ID:                   10,
		AlreadyRead:          false,
		Reason:               2,
		ResourceAlreadyRead:  true,
		Repository:           &model.Repository{ID: 2, Name: "app"},
		Document:             &model.Document{ID: "a"},
		DocumentComment:      &model.DocumentComment{ID: "b"},
		DocumentCommentReply: &model.DocumentCommentReply{ID: "c"},
		Sender:               user,
		User:                 user,
		Created:              created,
	}
	want := &Notification{
		ID:                   10,
		AlreadyRead:          false,
		Reason:               2,
		ResourceAlreadyRead:  true,
		Repository:           &GitRepository{ID: 2, Name: "app"},
		Document:             &Document{ID: "a"},
		DocumentComment:      &DocumentComment{ID: "b"},
		DocumentCommentReply: &DocumentCommentReply{ID: "c"},
		Sender:               wantUser,
		User:                 wantUser,
		Created:              Timestamp{created},
	}
	assert.Equal(t, want, notificationFromModel(input))
}

func Test_pullRequestFromModel(t *testing.T) {
	t.Parallel()

	created := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	closeAt := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	mergeAt := time.Date(2024, 5, 2, 0, 0, 0, 0, time.UTC)

	user := &model.User{ID: 1, UserID: "admin", Name: "admin", RoleType: 1, Lang: "ja", MailAddress: "admin@example.com"}
	wantUser := &User{ID: 1, UserID: "admin", Name: "admin", RoleType: RoleAdministrator, Lang: "ja", MailAddress: "admin@example.com"}

	input := &model.PullRequest{
		ID:           2,
		ProjectID:    3,
		RepositoryID: 5,
		Number:       1,
		Summary:      "test PR",
		Description:  "PR desc",
		Base:         "main",
		Branch:       "feature",
		Status:       &model.Status{ID: 1, ProjectID: 3, Name: "Open", Color: "#ed8077", DisplayOrder: 1000},
		Assignee:     user,
		Issue:        &model.Issue{ID: 10, Summary: "related issue"},
		BaseCommit:   "abc123",
		BranchCommit: "def456",
		CloseAt:      closeAt,
		MergeAt:      mergeAt,
		CreatedUser:  user,
		Created:      created,
		UpdatedUser:  user,
		Updated:      updated,
		Attachments: []*model.Attachment{
			{ID: 10, Name: "file.txt", Size: 100, CreatedUser: user, Created: created},
		},
		Stars: []*model.Star{
			{ID: 75, Comment: "good", URL: "https://example.com", Title: "title", Presenter: user, Created: created},
		},
	}
	want := &PullRequest{
		ID:           2,
		ProjectID:    3,
		RepositoryID: 5,
		Number:       1,
		Summary:      "test PR",
		Description:  "PR desc",
		Base:         "main",
		Branch:       "feature",
		Status:       &PullRequestStatus{ID: 1, Name: "Open"},
		Assignee:     wantUser,
		Issue: &Issue{
			ID:      10,
			Summary: "related issue",
		},
		BaseCommit:   "abc123",
		BranchCommit: "def456",
		CloseAt:      Timestamp{closeAt},
		MergeAt:      Timestamp{mergeAt},
		CreatedUser:  wantUser,
		Created:      Timestamp{created},
		UpdatedUser:  wantUser,
		Updated:      Timestamp{updated},
		Attachments: []*Attachment{
			{ID: 10, Name: "file.txt", Size: 100, CreatedUser: wantUser, Created: Timestamp{created}},
		},
		Stars: []*Star{
			{ID: 75, Comment: "good", URL: "https://example.com", Title: "title", Presenter: wantUser, Created: Timestamp{created}},
		},
	}
	assert.Equal(t, want, pullRequestFromModel(input))
}

func Test_spaceFromModel(t *testing.T) {
	t.Parallel()

	created := time.Date(2008, 7, 6, 15, 0, 0, 0, time.UTC)
	updated := time.Date(2013, 6, 18, 7, 55, 37, 0, time.UTC)
	input := &model.Space{
		SpaceKey:           "nulab",
		Name:               "Nulab Inc.",
		OwnerID:            1,
		Lang:               "ja",
		Timezone:           "Asia/Tokyo",
		ReportSendTime:     "08:00:00",
		TextFormattingRule: "markdown",
		Created:            created,
		Updated:            updated,
	}
	want := &Space{
		SpaceKey:           "nulab",
		Name:               "Nulab Inc.",
		OwnerID:            1,
		Lang:               "ja",
		Timezone:           "Asia/Tokyo",
		ReportSendTime:     "08:00:00",
		TextFormattingRule: TextFormattingRuleMarkdown,
		Created:            Timestamp{created},
		Updated:            Timestamp{updated},
	}
	assert.Equal(t, want, spaceFromModel(input))
}

func Test_spaceNotificationFromModel(t *testing.T) {
	t.Parallel()

	updated := time.Date(2013, 6, 18, 7, 55, 37, 0, time.UTC)
	input := &model.SpaceNotification{
		Content: "Backlog is a project management tool.",
		Updated: updated,
	}
	want := &SpaceNotification{
		Content: "Backlog is a project management tool.",
		Updated: Timestamp{updated},
	}
	assert.Equal(t, want, spaceNotificationFromModel(input))
}

func Test_statusFromModel(t *testing.T) {
	t.Parallel()

	input := &model.Status{ID: 1, ProjectID: 6, Name: "Open", Color: "#ed8077", DisplayOrder: 1000}
	want := &Status{ID: 1, ProjectID: 6, Name: "Open", Color: "#ed8077", DisplayOrder: 1000}
	assert.Equal(t, want, statusFromModel(input))
}

func Test_versionFromModel(t *testing.T) {
	t.Parallel()

	startDate := time.Date(2023, 12, 31, 15, 0, 0, 0, time.UTC)
	releaseDueDate := time.Date(2024, 3, 30, 15, 0, 0, 0, time.UTC)

	input := &model.Version{
		ID:             30,
		ProjectID:      1,
		Name:           "v1.0",
		Description:    "first release",
		StartDate:      startDate,
		ReleaseDueDate: releaseDueDate,
		Archived:       false,
		DisplayOrder:   0,
	}
	want := &Version{
		ID:             30,
		ProjectID:      1,
		Name:           "v1.0",
		Description:    "first release",
		StartDate:      Timestamp{startDate},
		ReleaseDueDate: Timestamp{releaseDueDate},
		Archived:       false,
		DisplayOrder:   0,
	}
	assert.Equal(t, want, versionFromModel(input))
}

func Test_versionsFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input []*model.Version
		want  []*Version
	}{
		"with_elements": {
			input: []*model.Version{
				{ID: 1, Name: "v1.0"},
				{ID: 2, Name: "v2.0"},
			},
			want: []*Version{
				{ID: 1, Name: "v1.0"},
				{ID: 2, Name: "v2.0"},
			},
		},
		"empty": {
			input: []*model.Version{},
			want:  []*Version{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, versionsFromModel(tc.input))
		})
	}
}

func Test_wikiTagsFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input []*model.Tag
		want  []*WikiTag
	}{
		"with_elements": {
			input: []*model.Tag{
				{ID: 1, Name: "tag1"},
				{ID: 2, Name: "tag2"},
			},
			want: []*WikiTag{
				{ID: 1, Name: "tag1"},
				{ID: 2, Name: "tag2"},
			},
		},
		"empty": {
			input: []*model.Tag{},
			want:  []*WikiTag{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, wikiTagsFromModel(tc.input))
		})
	}
}

func Test_prioritiesFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input []*model.Priority
		want  []*Priority
	}{
		"with_elements": {
			input: []*model.Priority{
				{ID: 2, Name: "High"},
				{ID: 3, Name: "Normal"},
			},
			want: []*Priority{
				{ID: 2, Name: "High"},
				{ID: 3, Name: "Normal"},
			},
		},
		"empty": {
			input: []*model.Priority{},
			want:  []*Priority{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, prioritiesFromModel(tc.input))
		})
	}
}

func Test_resolutionsFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input []*model.Resolution
		want  []*Resolution
	}{
		"with_elements": {
			input: []*model.Resolution{
				{ID: 0, Name: "Fixed"},
				{ID: 1, Name: "Won't Fix"},
			},
			want: []*Resolution{
				{ID: 0, Name: "Fixed"},
				{ID: 1, Name: "Won't Fix"},
			},
		},
		"empty": {
			input: []*model.Resolution{},
			want:  []*Resolution{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, resolutionsFromModel(tc.input))
		})
	}
}

func Test_watchingsFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input []*model.Watching
		want  []*Watching
	}{
		"with_elements": {
			input: []*model.Watching{
				{ID: 1, ResourceAlreadyRead: true, Note: "note", Type: "issue"},
				{ID: 2, Type: "issue"},
			},
			want: []*Watching{
				{ID: 1, ResourceAlreadyRead: true, Note: "note", Type: "issue"},
				{ID: 2, Type: "issue"},
			},
		},
		"empty": {
			input: []*model.Watching{},
			want:  []*Watching{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, watchingsFromModel(tc.input))
		})
	}
}

func Test_activityIssueMultiFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.ActivityIssueMulti
		want  *ActivityIssueMulti
	}{
		"with_link": {
			input: &model.ActivityIssueMulti{
				Link: []*model.ActivityIssueMultiLink{{ID: 1, KeyID: 2, Title: "title"}},
			},
			want: &ActivityIssueMulti{
				Issues: []*ActivityIssueMultiItem{{ID: 1, KeyID: 2, Summary: "title"}},
			},
		},
		"updated": {
			input: &model.ActivityIssueMulti{
				TxID:    3,
				Comment: &model.ActivityIssueMultiComment{Content: "comment"},
				Link:    []*model.ActivityIssueMultiLink{{ID: 1, KeyID: 2, Title: "title"}},
				Changes: []*model.ActivityIssueMultiChange{{Field: "priority", NewValue: "2", Type: "standard"}},
			},
			want: &ActivityIssueMulti{
				TxID:    3,
				Comment: &ActivityIssueMultiComment{Content: "comment"},
				Issues:  []*ActivityIssueMultiItem{{ID: 1, KeyID: 2, Summary: "title"}},
				Changes: []*ActivityIssueMultiChange{{Field: "priority", NewValue: "2", Type: "standard"}},
			},
		},
		"without_link": {
			input: &model.ActivityIssueMulti{},
			want:  &ActivityIssueMulti{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, activityIssueMultiFromModel(tc.input))
		})
	}
}

func Test_activityDocumentMultiFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.ActivityDocumentMulti
		want  *ActivityDocumentMulti
	}{
		"with_documents": {
			input: &model.ActivityDocumentMulti{
				Documents: []*model.ActivityDocument{{ID: "01abc", Title: "title"}},
			},
			want: &ActivityDocumentMulti{
				Documents: []*ActivityDocument{{ID: "01abc", Title: "title"}},
			},
		},
		"without_documents": {
			input: &model.ActivityDocumentMulti{},
			want:  &ActivityDocumentMulti{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, activityDocumentMultiFromModel(tc.input))
		})
	}
}

func Test_activityProjectMemberFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.ActivityProjectMember
		want  *ActivityProjectMember
	}{
		"users": {
			input: &model.ActivityProjectMember{
				Users:   []*model.User{{ID: 1, Name: "user"}},
				Comment: "comment",
			},
			want: &ActivityProjectMember{
				Users:   []*User{{ID: 1, Name: "user"}},
				Comment: "comment",
			},
		},
		"teams": {
			input: &model.ActivityProjectMember{
				Parties: []*model.ActivityProjectMemberParty{{ID: 2, Name: "team"}},
			},
			want: &ActivityProjectMember{
				Teams: []*ActivityProjectMemberTeam{{ID: 2, Name: "team"}},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, activityProjectMemberFromModel(tc.input))
		})
	}
}

func Test_activityMilestoneFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.ActivityMilestone
		want  *ActivityMilestone
	}{
		"created": {
			input: &model.ActivityMilestone{
				ID:            1,
				Name:          "v1",
				StartDate:     "2024-01-01",
				ReferenceDate: "2024-01-31",
				Description:   "desc",
			},
			want: &ActivityMilestone{
				ID:             1,
				Name:           "v1",
				StartDate:      "2024-01-01",
				ReleaseDueDate: "2024-01-31",
				Description:    "desc",
			},
		},
		"updated": {
			input: &model.ActivityMilestone{
				ID:      1,
				Name:    "v2",
				Changes: []*model.ActivityChange{{Field: "name", NewValue: "v2", OldValue: "v1"}},
			},
			want: &ActivityMilestone{
				ID:      1,
				Name:    "v2",
				Changes: []*ActivityChange{{Field: "name", NewValue: "v2", OldValue: "v1"}},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, activityMilestoneFromModel(tc.input))
		})
	}
}

func Test_activityStatusFromModel(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input *model.ActivityStatus
		want  *ActivityStatus
	}{
		"with_issues": {
			input: &model.ActivityStatus{
				DeletedStatus: &model.ActivityDeletedStatus{Name: "In Review"},
				Link:          []*model.ActivityIssueMultiLink{{ID: 1, KeyID: 2, Title: "title"}},
				Change:        &model.ActivityIssueMultiChange{Field: "status", NewValue: "1", Type: "standard"},
			},
			want: &ActivityStatus{
				Name:   "In Review",
				Issues: []*ActivityIssueMultiItem{{ID: 1, KeyID: 2, Summary: "title"}},
				Change: &ActivityIssueMultiChange{Field: "status", NewValue: "1", Type: "standard"},
			},
		},
		"without_issues": {
			input: &model.ActivityStatus{
				DeletedStatus: &model.ActivityDeletedStatus{Name: "In Review"},
				Link:          []*model.ActivityIssueMultiLink{},
			},
			want: &ActivityStatus{
				Name:   "In Review",
				Issues: []*ActivityIssueMultiItem{},
			},
		},
		"empty": {
			input: &model.ActivityStatus{},
			want:  &ActivityStatus{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, activityStatusFromModel(tc.input))
		})
	}
}

func Test_fromModel_nil(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		call func() any
	}{
		"activity":                 {call: func() any { return activityFromModel(nil) }},
		"activities":               {call: func() any { return activitiesFromModel(nil) }},
		"activity_content":         {call: func() any { return activityContentFromModel(nil) }},
		"activity_document":        {call: func() any { return activityDocumentFromModel(nil) }},
		"activity_document_multi":  {call: func() any { return activityDocumentMultiFromModel(nil) }},
		"activity_file":            {call: func() any { return activityFileFromModel(nil) }},
		"activity_git":             {call: func() any { return activityGitFromModel(nil) }},
		"activity_git_repository":  {call: func() any { return activityGitRepositoryFromModel(nil) }},
		"activity_issue":           {call: func() any { return activityIssueFromModel(nil) }},
		"activity_issue_multi":     {call: func() any { return activityIssueMultiFromModel(nil) }},
		"activity_milestone":       {call: func() any { return activityMilestoneFromModel(nil) }},
		"activity_project_member":  {call: func() any { return activityProjectMemberFromModel(nil) }},
		"activity_pull_request":    {call: func() any { return activityPullRequestFromModel(nil) }},
		"activity_status":          {call: func() any { return activityStatusFromModel(nil) }},
		"activity_types":           {call: func() any { return activityTypesFromModel(nil) }},
		"activity_wiki":            {call: func() any { return activityWikiFromModel(nil) }},
		"attachment":               {call: func() any { return attachmentFromModel(nil) }},
		"categories":               {call: func() any { return categoriesFromModel(nil) }},
		"category":                 {call: func() any { return categoryFromModel(nil) }},
		"change_log":               {call: func() any { return changeLogFromModel(nil) }},
		"child_issue_summary":      {call: func() any { return childIssueSummaryFromModel(nil) }},
		"custom_field":             {call: func() any { return customFieldFromModel(nil) }},
		"custom_fields":            {call: func() any { return customFieldsFromModel(nil) }},
		"custom_field_item":        {call: func() any { return customFieldItemFromModel(nil) }},
		"custom_field_init_date":   {call: func() any { return customFieldInitialDateFromModel(nil) }},
		"project_disk_usage":       {call: func() any { return projectDiskUsageFromModel(nil) }},
		"space_disk_usage":         {call: func() any { return spaceDiskUsageFromModel(nil) }},
		"document":                 {call: func() any { return documentFromModel(nil) }},
		"document_comment":         {call: func() any { return documentCommentFromModel(nil) }},
		"document_comment_replies": {call: func() any { return documentCommentRepliesFromModel(nil) }},
		"document_comment_reply":   {call: func() any { return documentCommentReplyFromModel(nil) }},
		"document_comment_user":    {call: func() any { return documentCommentUserFromModel(nil) }},
		"document_comments":        {call: func() any { return documentCommentsFromModel(nil) }},
		"document_content_update":  {call: func() any { return documentContentUpdateFromModel(nil) }},
		"document_tag":             {call: func() any { return documentTagFromModel(nil) }},
		"document_tags":            {call: func() any { return documentTagsFromModel(nil) }},
		"document_tree":            {call: func() any { return documentTreeFromModel(nil) }},
		"document_tree_node":       {call: func() any { return documentTreeNodeFromModel(nil) }},
		"document_tree_nodes":      {call: func() any { return documentTreeNodesFromModel(nil) }},
		"documents":                {call: func() any { return documentsFromModel(nil) }},
		"git_repository":           {call: func() any { return gitRepositoryFromModel(nil) }},
		"git_repositories":         {call: func() any { return gitRepositoriesFromModel(nil) }},
		"issue":                    {call: func() any { return issueFromModel(nil) }},
		"issue_custom_field":       {call: func() any { return issueCustomFieldFromModel(nil) }},
		"issue_custom_fields":      {call: func() any { return issueCustomFieldsFromModel(nil) }},
		"issue_comment":            {call: func() any { return issueCommentFromModel(nil) }},
		"issue_comments":           {call: func() any { return issueCommentsFromModel(nil) }},
		"issues":                   {call: func() any { return issuesFromModel(nil) }},
		"issue_type":               {call: func() any { return issueTypeFromModel(nil) }},
		"issue_types":              {call: func() any { return issueTypesFromModel(nil) }},
		"licence":                  {call: func() any { return licenceFromModel(nil) }},
		"notification":             {call: func() any { return notificationFromModel(nil) }},
		"notifications":            {call: func() any { return notificationsFromModel(nil) }},
		"priorities":               {call: func() any { return prioritiesFromModel(nil) }},
		"priority":                 {call: func() any { return priorityFromModel(nil) }},
		"project":                  {call: func() any { return projectFromModel(nil) }},
		"projects":                 {call: func() any { return projectsFromModel(nil) }},
		"pull_request":             {call: func() any { return pullRequestFromModel(nil) }},
		"pull_request_comment":     {call: func() any { return pullRequestCommentFromModel(nil) }},
		"pull_request_comments":    {call: func() any { return pullRequestCommentsFromModel(nil) }},
		"pull_request_status":      {call: func() any { return pullRequestStatusFromModel(nil) }},
		"pull_requests":            {call: func() any { return pullRequestsFromModel(nil) }},
		"rate_limit":               {call: func() any { return rateLimitFromModel(nil) }},
		"rate_limit_status":        {call: func() any { return rateLimitStatusFromModel(nil) }},
		"recently_viewed_issue":    {call: func() any { return recentlyViewedIssueFromModel(nil) }},
		"recently_viewed_issues":   {call: func() any { return recentlyViewedIssuesFromModel(nil) }},
		"recently_viewed_project":  {call: func() any { return recentlyViewedProjectFromModel(nil) }},
		"recently_viewed_projects": {call: func() any { return recentlyViewedProjectsFromModel(nil) }},
		"recently_viewed_wiki":     {call: func() any { return recentlyViewedWikiFromModel(nil) }},
		"recently_viewed_wikis":    {call: func() any { return recentlyViewedWikisFromModel(nil) }},
		"related_issue":            {call: func() any { return relatedIssueFromModel(nil) }},
		"related_issues":           {call: func() any { return relatedIssuesFromModel(nil) }},
		"resolution":               {call: func() any { return resolutionFromModel(nil) }},
		"resolutions":              {call: func() any { return resolutionsFromModel(nil) }},
		"shared_file":              {call: func() any { return sharedFileFromModel(nil) }},
		"shared_files":             {call: func() any { return sharedFilesFromModel(nil) }},
		"space":                    {call: func() any { return spaceFromModel(nil) }},
		"space_notification":       {call: func() any { return spaceNotificationFromModel(nil) }},
		"star":                     {call: func() any { return starFromModel(nil) }},
		"stars":                    {call: func() any { return starsFromModel(nil) }},
		"status":                   {call: func() any { return statusFromModel(nil) }},
		"statuses":                 {call: func() any { return statusesFromModel(nil) }},
		"team":                     {call: func() any { return teamFromModel(nil) }},
		"teams":                    {call: func() any { return teamsFromModel(nil) }},
		"user":                     {call: func() any { return userFromModel(nil) }},
		"users":                    {call: func() any { return usersFromModel(nil) }},
		"version":                  {call: func() any { return versionFromModel(nil) }},
		"versions":                 {call: func() any { return versionsFromModel(nil) }},
		"watching":                 {call: func() any { return watchingFromModel(nil) }},
		"watchings":                {call: func() any { return watchingsFromModel(nil) }},
		"webhook":                  {call: func() any { return webhookFromModel(nil) }},
		"webhooks":                 {call: func() any { return webhooksFromModel(nil) }},
		"wiki":                     {call: func() any { return wikiFromModel(nil) }},
		"wiki_history":             {call: func() any { return wikiHistoryFromModel(nil) }},
		"wiki_histories":           {call: func() any { return wikiHistoriesFromModel(nil) }},
		"wiki_tag":                 {call: func() any { return wikiTagFromModel(nil) }},
		"wiki_tags":                {call: func() any { return wikiTagsFromModel(nil) }},
		"wikis":                    {call: func() any { return wikisFromModel(nil) }},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, tc.call())
		})
	}
}
