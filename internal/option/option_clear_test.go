package option_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_clear(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option   *option.Option
		wantType option.ParamType
		wantKey  string
	}{
		"WithoutActualHours": {
			option:   option.WithoutActualHours(),
			wantType: option.ClearActualHours,
			wantKey:  "actualHours",
		},
		"WithoutApplicableIssueTypes": {
			option:   option.WithoutApplicableIssueTypes(),
			wantType: option.ClearApplicableIssueTypeIDs,
			wantKey:  "applicableIssueTypes[]",
		},
		"WithoutAssignee": {
			option:   option.WithoutAssignee(),
			wantType: option.ClearAssigneeID,
			wantKey:  "assigneeId",
		},
		"WithoutDueDate": {
			option:   option.WithoutDueDate(),
			wantType: option.ClearDueDate,
			wantKey:  "dueDate",
		},
		"WithoutEmoji": {
			option:   option.WithoutEmoji(),
			wantType: option.ClearEmoji,
			wantKey:  "emoji",
		},
		"WithoutEstimatedHours": {
			option:   option.WithoutEstimatedHours(),
			wantType: option.ClearEstimatedHours,
			wantKey:  "estimatedHours",
		},
		"WithoutIssue": {
			option:   option.WithoutIssue(),
			wantType: option.ClearIssueID,
			wantKey:  "issueId",
		},
		"WithoutParentIssue": {
			option:   option.WithoutParentIssue(),
			wantType: option.ClearParentIssueID,
			wantKey:  "parentIssueId",
		},
		"WithoutReleaseDueDate": {
			option:   option.WithoutReleaseDueDate(),
			wantType: option.ClearReleaseDueDate,
			wantKey:  "releaseDueDate",
		},
		"WithoutStartDate": {
			option:   option.WithoutStartDate(),
			wantType: option.ClearStartDate,
			wantKey:  "startDate",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.wantType, tc.option.Type)
			assert.Equal(t, tc.wantKey, tc.option.Key())

			form := url.Values{}
			require.Nil(t, tc.option.Check())
			require.NoError(t, tc.option.Set(form))
			assert.Equal(t, url.Values{tc.wantKey: {""}}, form)
		})
	}
}
