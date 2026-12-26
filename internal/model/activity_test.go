package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActivity_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "project": {"id": 2},
    "type": 1,
    "content": {"id": 4},
    "notifications": [{"id": 5}],
    "createdUser": {"id": 6},
    "created": "2024-01-01T00:00:00Z"
}`, Activity{
		ID:            1,
		Project:       &Project{ID: 2},
		Type:          1,
		Content:       &ActivityContent{Issue: &ActivityIssue{ID: 4}},
		Notifications: []*Notification{{ID: 5}},
		CreatedUser:   &User{ID: 6},
		Created:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}

func TestActivity_UnmarshalJSON_content(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input string
		want  *ActivityContent
	}{
		"issue_created": {
			input: `{"type": 1, "content": {"id": 10}}`,
			want:  &ActivityContent{Issue: &ActivityIssue{ID: 10}},
		},
		"issue_deleted": {
			input: `{"type": 4, "content": {"id": 10}}`,
			want:  &ActivityContent{Issue: &ActivityIssue{ID: 10}},
		},
		"comment_notification_added": {
			input: `{"type": 17, "content": {"id": 10, "comment": {"id": 11, "content": "Hi"}}}`,
			want:  &ActivityContent{Issue: &ActivityIssue{ID: 10, Comment: &ActivityIssueComment{ID: 11, Content: "Hi"}}},
		},
		"document_created": {
			input: `{"type": 36, "content": {"id": "01abc"}}`,
			want:  &ActivityContent{Document: &ActivityDocument{ID: "01abc"}},
		},
		"document_attachment_added": {
			input: `{"type": 46, "content": {"id": "01abc"}}`,
			want:  &ActivityContent{Document: &ActivityDocument{ID: "01abc"}},
		},
		"document_mentioned": {
			input: `{"type": 49, "content": {"id": "01abc", "title": "Spec", "isDeleted": false, "comment": null, "reply": null}}`,
			want:  &ActivityContent{Document: &ActivityDocument{ID: "01abc", Title: "Spec"}},
		},
		"issue_multi_created": {
			input: `{"type": 47, "content": {"link": [{"id": 10, "key_id": 11, "title": "Fix it"}]}}`,
			want: &ActivityContent{IssueMulti: &ActivityIssueMulti{
				Link: []*ActivityIssueMultiLink{{ID: 10, KeyID: 11, Title: "Fix it"}},
			}},
		},
		"wiki_created": {
			input: `{"type": 5, "content": {"id": 20}}`,
			want:  &ActivityContent{Wiki: &ActivityWiki{ID: 20}},
		},
		"wiki_deleted": {
			input: `{"type": 7, "content": {"id": 20}}`,
			want:  &ActivityContent{Wiki: &ActivityWiki{ID: 20}},
		},
		"file_added": {
			input: `{"type": 8, "content": {"id": 30}}`,
			want:  &ActivityContent{File: &ActivityFile{ID: 30}},
		},
		"file_deleted": {
			input: `{"type": 10, "content": {"id": 30}}`,
			want:  &ActivityContent{File: &ActivityFile{ID: 30}},
		},
		"git_pushed": {
			input: `{"type": 12, "content": {"ref": "refs/heads/main"}}`,
			want:  &ActivityContent{Git: &ActivityGit{Ref: "refs/heads/main"}},
		},
		"git_repository_created": {
			input: `{"type": 13, "content": {"repository": {"id": 40}}}`,
			want:  &ActivityContent{Git: &ActivityGit{Repository: &ActivityGitRepository{ID: 40}}},
		},
		"pull_request_added": {
			input: `{"type": 18, "content": {"id": 60, "issue": null}}`,
			want:  &ActivityContent{PullRequest: &ActivityPullRequest{ID: 60}},
		},
		"pull_request_deleted": {
			input: `{"type": 21, "content": {"id": 60}}`,
			want:  &ActivityContent{PullRequest: &ActivityPullRequest{ID: 60}},
		},
		// The content of a type that no field covers is left empty.
		"other": {
			input: `{"type": 11, "content": {"rev": 50}}`,
			want:  &ActivityContent{},
		},
		"unknown_type": {
			input: `{"type": 999, "content": {"id": "x"}}`,
			want:  &ActivityContent{},
		},
		// A content that does not have the expected shape is left empty
		// instead of failing, like the string IDs of documents did in #949.
		"invalid_issue": {
			input: `{"type": 1, "content": {"id": "10"}}`,
			want:  &ActivityContent{},
		},
		"invalid_document": {
			input: `{"type": 36, "content": {"id": 10}}`,
			want:  &ActivityContent{},
		},
		"invalid_wiki": {
			input: `{"type": 5, "content": {"id": "20"}}`,
			want:  &ActivityContent{},
		},
		"invalid_file": {
			input: `{"type": 8, "content": {"id": "30"}}`,
			want:  &ActivityContent{},
		},
		"invalid_git": {
			input: `{"type": 12, "content": {"revision_count": "1"}}`,
			want:  &ActivityContent{},
		},
		"issue_multi_updated": {
			input: `{"type": 14, "content": {"tx_id": 12, "comment": {"content": "Done"}, "link": [{"id": 10, "key_id": 11, "title": "Fix it", "comment": {"id": 13, "content": "Done"}}, {"id": 14, "key_id": 15, "title": "Test it", "comment": null}], "changes": [{"field": "priority", "new_value": "2", "type": "standard"}]}}`,
			want: &ActivityContent{IssueMulti: &ActivityIssueMulti{
				TxID:    12,
				Comment: &ActivityIssueMultiComment{Content: "Done"},
				Link: []*ActivityIssueMultiLink{
					{ID: 10, KeyID: 11, Title: "Fix it", Comment: &ActivityIssueComment{ID: 13, Content: "Done"}},
					{ID: 14, KeyID: 15, Title: "Test it"},
				},
				Changes: []*ActivityIssueMultiChange{{Field: "priority", NewValue: "2", Type: "standard"}},
			}},
		},
		"issue_dates_multi_updated": {
			input: `{"type": 35, "content": {"tx_id": 13, "comment": {"content": ""}, "link": [{"id": 10, "key_id": 11, "title": "Fix it", "comment": null}], "changes": [{"field": "startDate", "new_value": "2024-01-02", "type": "standard"}, {"field": "limitDate", "new_value": "2024-01-05", "type": "standard"}]}}`,
			want: &ActivityContent{IssueMulti: &ActivityIssueMulti{
				TxID:    13,
				Comment: &ActivityIssueMultiComment{},
				Link:    []*ActivityIssueMultiLink{{ID: 10, KeyID: 11, Title: "Fix it"}},
				Changes: []*ActivityIssueMultiChange{
					{Field: "startDate", NewValue: "2024-01-02", Type: "standard"},
					{Field: "limitDate", NewValue: "2024-01-05", Type: "standard"},
				},
			}},
		},
		"document_multi_created": {
			input: `{"type": 48, "content": {"documents": [{"id": "01abc", "title": "Spec", "isDeleted": false, "comment": null, "reply": null}]}}`,
			want: &ActivityContent{DocumentMulti: &ActivityDocumentMulti{
				Documents: []*ActivityDocument{{ID: "01abc", Title: "Spec"}},
			}},
		},
		"project_user_added": {
			input: `{"type": 15, "content": {"users": [{"id": 10}], "group_project_activities": [], "comment": ""}}`,
			want:  &ActivityContent{ProjectMember: &ActivityProjectMember{Users: []*User{{ID: 10}}}},
		},
		"project_team_deleted": {
			input: `{"type": 26, "content": {"parties": [{"id": 11, "name": "Dev"}]}}`,
			want: &ActivityContent{ProjectMember: &ActivityProjectMember{
				Parties: []*ActivityProjectMemberParty{{ID: 11, Name: "Dev"}},
			}},
		},
		"milestone_created": {
			input: `{"type": 22, "content": {"id": 12, "name": "v1", "start_date": "2024-01-01", "reference_date": null, "description": ""}}`,
			want:  &ActivityContent{Milestone: &ActivityMilestone{ID: 12, Name: "v1", StartDate: "2024-01-01"}},
		},
		"milestone_updated": {
			input: `{"type": 23, "content": {"id": 12, "name": "v2", "changes": [{"field": "name", "new_value": "v2", "old_value": "v1"}]}}`,
			want: &ActivityContent{Milestone: &ActivityMilestone{
				ID:      12,
				Name:    "v2",
				Changes: []*ActivityChange{{Field: "name", NewValue: "v2", OldValue: "v1"}},
			}},
		},
		"status_deleted": {
			input: `{"type": 34, "content": {"deletedStatus": {"name": "In Review"}, "link": [{"id": 10, "key_id": 11, "title": "Fix it", "comment": null}], "change": {"field": "status", "new_value": "1", "type": "standard"}}}`,
			want: &ActivityContent{Status: &ActivityStatus{
				DeletedStatus: &ActivityDeletedStatus{Name: "In Review"},
				Link:          []*ActivityIssueMultiLink{{ID: 10, KeyID: 11, Title: "Fix it"}},
				Change:        &ActivityIssueMultiChange{Field: "status", NewValue: "1", Type: "standard"},
			}},
		},
		"status_deleted_without_issues": {
			input: `{"type": 34, "content": {"deletedStatus": {"name": "In Review"}, "link": [], "change": null}}`,
			want: &ActivityContent{Status: &ActivityStatus{
				DeletedStatus: &ActivityDeletedStatus{Name: "In Review"},
				Link:          []*ActivityIssueMultiLink{},
			}},
		},
		"invalid_status": {
			input: `{"type": 34, "content": {"deletedStatus": {"name": 1}}}`,
			want:  &ActivityContent{},
		},
		"invalid_issue_multi": {
			input: `{"type": 47, "content": {"link": [{"id": "10"}]}}`,
			want:  &ActivityContent{},
		},
		"invalid_document_multi": {
			input: `{"type": 48, "content": {"documents": [{"id": 10}]}}`,
			want:  &ActivityContent{},
		},
		"invalid_milestone": {
			input: `{"type": 24, "content": {"id": "12"}}`,
			want:  &ActivityContent{},
		},
		"invalid_project_member": {
			input: `{"type": 15, "content": {"users": [{"id": "10"}]}}`,
			want:  &ActivityContent{},
		},
		"invalid_pr": {
			input: `{"type": 18, "content": {"id": "60"}}`,
			want:  &ActivityContent{},
		},
		"null": {
			input: `{"type": 1, "content": null}`,
			want:  nil,
		},
		"missing": {
			input: `{"type": 1}`,
			want:  nil,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got Activity
			require.NoError(t, json.Unmarshal([]byte(tc.input), &got))
			assert.Equal(t, tc.want, got.Content)
		})
	}
}

func TestActivity_UnmarshalJSON_error(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		input string
	}{
		"invalid_activity": {input: `{"type": "1"}`},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got Activity
			assert.Error(t, json.Unmarshal([]byte(tc.input), &got))
		})
	}
}

func TestActivityIssue_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "key_id": 2,
    "summary": "summary",
    "description": "description",
    "comment": {"id": 3},
    "changes": [{"field": "status"}],
    "attachments": [{"id": 4}],
    "shared_files": [{"id": 5}],
    "external_file_links": [{"name": "name"}]
}`, ActivityIssue{
		ID:                1,
		KeyID:             2,
		Summary:           "summary",
		Description:       "description",
		Comment:           &ActivityIssueComment{ID: 3},
		Changes:           []*ActivityIssueChange{{Field: "status"}},
		Attachments:       []*Attachment{{ID: 4}},
		SharedFiles:       []*ActivityFile{{ID: 5}},
		ExternalFileLinks: []*ActivityExternalFileLink{{Name: "name"}},
	})
}

func TestActivityExternalFileLink_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "name": "name",
    "url": "https://example.com/file"
}`, ActivityExternalFileLink{
		Name: "name",
		URL:  "https://example.com/file",
	})
}

func TestActivityIssueChange_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "field": "status",
    "field_text": "Status",
    "new_value": "4",
    "old_value": "1",
    "type": "standard"
}`, ActivityIssueChange{
		Field:     "status",
		FieldText: "Status",
		NewValue:  "4",
		OldValue:  "1",
		Type:      "standard",
	})
}

func TestActivityIssueComment_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "content": "content"
}`, ActivityIssueComment{
		ID:      1,
		Content: "content",
	})
}

func TestActivityDocument_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": "01abc",
    "title": "title",
    "isDeleted": true,
    "comment": {"id": "01def"},
    "reply": {"id": "01ghi"}
}`, ActivityDocument{
		ID:        "01abc",
		Title:     "title",
		IsDeleted: true,
		Comment:   &ActivityDocumentComment{ID: "01def"},
		Reply:     &ActivityDocumentCommentReply{ID: "01ghi"},
	})
}

func TestActivityDocumentComment_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": "01abc",
    "content": "content",
    "isDeleted": true
}`, ActivityDocumentComment{
		ID:        "01abc",
		Content:   "content",
		IsDeleted: true,
	})
}

func TestActivityDocumentCommentReply_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": "01abc",
    "commentId": "01def",
    "content": "content",
    "isDeleted": true
}`, ActivityDocumentCommentReply{
		ID:        "01abc",
		CommentID: "01def",
		Content:   "content",
		IsDeleted: true,
	})
}

func TestActivityWiki_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "Home",
    "content": "content",
    "diff": "diff",
    "version": 2,
    "attachments": [{"id": 3}]
}`, ActivityWiki{
		ID:          1,
		Name:        "Home",
		Content:     "content",
		Diff:        "diff",
		Version:     2,
		Attachments: []*Attachment{{ID: 3}},
	})
}

func TestActivityFile_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "dir": "/docs/",
    "name": "manual.pdf",
    "size": 2048
}`, ActivityFile{
		ID:   1,
		Dir:  "/docs/",
		Name: "manual.pdf",
		Size: 2048,
	})
}

func TestActivityGit_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "repository": {"id": 1},
    "change_type": "update",
    "revision_type": "commit",
    "ref": "refs/heads/main",
    "revision_count": 2,
    "revisions": [{"rev": "abc"}]
}`, ActivityGit{
		Repository:    &ActivityGitRepository{ID: 1},
		ChangeType:    "update",
		RevisionType:  "commit",
		Ref:           "refs/heads/main",
		RevisionCount: 2,
		Revisions:     []*ActivityGitRevision{{Rev: "abc"}},
	})
}

func TestActivityGitRepository_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "name": "app",
    "description": "description"
}`, ActivityGitRepository{
		ID:          1,
		Name:        "app",
		Description: "description",
	})
}

func TestActivityGitRevision_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "rev": "abc",
    "comment": "comment"
}`, ActivityGitRevision{
		Rev:     "abc",
		Comment: "comment",
	})
}

func TestActivityPullRequest_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "number": 2,
    "summary": "summary",
    "description": "description",
    "comment": {"id": 3},
    "changes": [{"field": "status"}],
    "issue": {"id": 5},
    "repository": {"id": 4}
}`, ActivityPullRequest{
		ID:          1,
		Number:      2,
		Summary:     "summary",
		Description: "description",
		Comment:     &ActivityPullRequestComment{ID: 3},
		Changes:     []*ActivityChange{{Field: "status"}},
		Issue:       &ActivityPullRequestIssue{ID: 5},
		Repository:  &ActivityGitRepository{ID: 4},
	})
}

func TestActivityPullRequestIssue_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "key_id": 2,
    "issue_key": "TEST-2",
    "summary": "summary",
    "description": "description"
}`, ActivityPullRequestIssue{
		ID:          1,
		KeyID:       2,
		IssueKey:    "TEST-2",
		Summary:     "summary",
		Description: "description",
	})
}

func TestActivityPullRequestComment_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "content": "content"
}`, ActivityPullRequestComment{
		ID:      1,
		Content: "content",
	})
}

func TestActivityChange_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "field": "status",
    "new_value": "2",
    "old_value": "1"
}`, ActivityChange{
		Field:    "status",
		NewValue: "2",
		OldValue: "1",
	})
}
