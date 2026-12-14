package backlog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	backlog "github.com/nattokin/go-backlog"
)

func TestFormat_String(t *testing.T) {
	cases := map[string]struct {
		format backlog.Format
		want   string
	}{
		"Markdown": {
			format: backlog.FormatMarkdown,
			want:   "Markdown",
		},
		"Backlog": {
			format: backlog.FormatBacklog,
			want:   "Backlog",
		},
		"Unknown": {
			format: backlog.Format("test"),
			want:   "unknown Format type test",
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.format.String())
		})

	}
}

func TestOrder_String(t *testing.T) {
	cases := map[string]struct {
		format backlog.Order
		want   string
	}{
		"Markdown": {
			format: backlog.OrderAsc,
			want:   "Asc",
		},
		"Backlog": {
			format: backlog.OrderDesc,
			want:   "Desc",
		},
		"Unknown": {
			format: backlog.Order("test"),
			want:   "unknown Order type test",
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.format.String())
		})

	}
}

func TestRole_String(t *testing.T) {
	cases := map[string]struct {
		roleType backlog.Role
		want     string
	}{
		"Administrator": {
			roleType: backlog.RoleAdministrator,
			want:     "Administrator",
		},
		"NormalUser": {
			roleType: backlog.RoleNormalUser,
			want:     "NormalUser",
		},
		"Reporter": {
			roleType: backlog.RoleReporter,
			want:     "Reporter",
		},
		"Viewer": {
			roleType: backlog.RoleViewer,
			want:     "Viewer",
		},
		"GuestReporter": {
			roleType: backlog.RoleGuestReporter,
			want:     "GuestReporter",
		},
		"GuestViewer": {
			roleType: backlog.RoleGuestViewer,
			want:     "GuestViewer",
		},
		"Unknown": {
			roleType: backlog.Role(0),
			want:     "unknown Role type 0",
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.roleType.String())
		})

	}
}

func TestActivityType_ID(t *testing.T) {
	cases := map[string]struct {
		activityType backlog.ActivityType
		want         int
	}{
		"IssueCreated": {
			activityType: backlog.ActivityTypeIssueCreated,
			want:         1,
		},
		"RelatedIssueDeleted": {
			activityType: backlog.ActivityTypeRelatedIssueDeleted,
			want:         51,
		},
		"PullRequestDeleted": {
			activityType: backlog.ActivityTypePullRequestDeleted,
			want:         21,
		},
		"NoConstant": {
			activityType: backlog.ActivityType(27),
			want:         27,
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.activityType.ID())
		})
	}
}

func TestCustomFieldInitialValueType_ID(t *testing.T) {
	cases := map[string]struct {
		initialValueType backlog.CustomFieldInitialValueType
		want             int
	}{
		"Today": {
			initialValueType: backlog.CustomFieldInitialValueToday,
			want:             1,
		},
		"Shift": {
			initialValueType: backlog.CustomFieldInitialValueShift,
			want:             2,
		},
		"Date": {
			initialValueType: backlog.CustomFieldInitialValueDate,
			want:             3,
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.initialValueType.ID())
		})
	}
}

func TestCustomFieldType_ID(t *testing.T) {
	cases := map[string]struct {
		fieldType backlog.CustomFieldType
		want      int
	}{
		"Text": {
			fieldType: backlog.CustomFieldTypeText,
			want:      1,
		},
		"Radio": {
			fieldType: backlog.CustomFieldTypeRadio,
			want:      8,
		},
		"NoConstant": {
			fieldType: backlog.CustomFieldType(9),
			want:      9,
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.fieldType.ID())
		})
	}
}

func TestNotificationReason_ID(t *testing.T) {
	cases := map[string]struct {
		reason backlog.NotificationReason
		want   int
	}{
		"IssueAssigned": {
			reason: backlog.NotificationReasonIssueAssigned,
			want:   1,
		},
		"DocumentMentioned": {
			reason: backlog.NotificationReasonDocumentMentioned,
			want:   17,
		},
		"NoConstant": {
			reason: backlog.NotificationReason(16),
			want:   16,
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.reason.ID())
		})
	}
}

func TestDocumentStatus_ID(t *testing.T) {
	assert.Equal(t, 1, backlog.DocumentStatus(1).ID())
}

func TestDocumentCommentStatus_ID(t *testing.T) {
	cases := map[string]struct {
		status backlog.DocumentCommentStatus
		want   int
	}{
		"Unresolved": {
			status: backlog.DocumentCommentStatusUnresolved,
			want:   0,
		},
		"Resolved": {
			status: backlog.DocumentCommentStatusResolved,
			want:   1,
		},
		"ResolvedHidden": {
			status: backlog.DocumentCommentStatusResolvedHidden,
			want:   2,
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.status.ID())
		})
	}
}

func TestPullRequestStatusType_ID(t *testing.T) {
	cases := map[string]struct {
		statusType backlog.PullRequestStatusType
		want       int
	}{
		"Open": {
			statusType: backlog.PullRequestStatusTypeOpen,
			want:       1,
		},
		"Closed": {
			statusType: backlog.PullRequestStatusTypeClosed,
			want:       2,
		},
		"Merged": {
			statusType: backlog.PullRequestStatusTypeMerged,
			want:       3,
		},
		"Draft": {
			statusType: backlog.PullRequestStatusTypeDraft,
			want:       4,
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.statusType.ID())
		})
	}
}
