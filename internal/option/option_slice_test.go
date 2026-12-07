package option_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_slice(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option        *option.Option
		key           string
		wantVals      []string
		wantErrTarget string
		wantErrMsg    string
	}{
		"WithActivityTypeIDs-valid": {
			option:   option.WithActivityTypeIDs([]int{1, 2, 26}),
			key:      option.ParamActivityTypeIDs.Value(),
			wantVals: []string{"1", "2", "26"},
		},
		"WithActivityTypeIDs-invalid-0": {
			option:        option.WithActivityTypeIDs([]int{0}),
			wantErrTarget: "activityTypeIds",
			wantErrMsg:    "invalid activityTypeIds: 0 must not be less than 1",
		},
		"WithActivityTypeIDs-valid-above-26": {
			option:   option.WithActivityTypeIDs([]int{27, 35, 48}),
			key:      option.ParamActivityTypeIDs.Value(),
			wantVals: []string{"27", "35", "48"},
		},
		"WithWebhookActivityTypeIDs-valid": {
			option:   option.WithWebhookActivityTypeIDs([]int{1, 2, 26}),
			key:      "activityTypeIds[]",
			wantVals: []string{"1", "2", "26"},
		},
		"WithWebhookActivityTypeIDs-invalid-0": {
			option:        option.WithWebhookActivityTypeIDs([]int{0}),
			wantErrTarget: "activityTypeIds",
			wantErrMsg:    "invalid activityTypeIds: 0 must not be less than 1",
		},
		"WithWebhookActivityTypeIDs-valid-above-26": {
			option:   option.WithWebhookActivityTypeIDs([]int{27, 35, 48}),
			key:      "activityTypeIds[]",
			wantVals: []string{"27", "35", "48"},
		},
		"WithApplicableIssueTypeIDs-valid": {
			option:   option.WithApplicableIssueTypeIDs([]int{1, 2, 3}),
			key:      option.ParamApplicableIssueTypeIDs.Value(),
			wantVals: []string{"1", "2", "3"},
		},
		"WithApplicableIssueTypeIDs-invalid-0": {
			option:        option.WithApplicableIssueTypeIDs([]int{0}),
			wantErrTarget: "applicableIssueTypes",
			wantErrMsg:    "invalid applicableIssueTypes: 0 must not be less than 1",
		},
		"WithAttachmentIDs-valid": {
			option:   option.WithAttachmentIDs([]int{10, 20}),
			key:      option.ParamAttachmentIDs.Value(),
			wantVals: []string{"10", "20"},
		},
		"WithAttachmentIDs-invalid-0": {
			option:        option.WithAttachmentIDs([]int{0}),
			wantErrTarget: "attachmentId",
			wantErrMsg:    "invalid attachmentId: 0 must not be less than 1",
		},
		"WithItems-valid": {
			option:   option.WithItems([]string{"High", "Medium", "Low"}),
			key:      option.ParamItems.Value(),
			wantVals: []string{"High", "Medium", "Low"},
		},
		"WithItems-invalid-empty-element": {
			option:        option.WithItems([]string{"High", "", "Low"}),
			wantErrTarget: "items[]",
			wantErrMsg:    "invalid items[]: items[1] must not be empty",
		},
		"WithItems-invalid-all-empty": {
			option:        option.WithItems([]string{""}),
			wantErrTarget: "items[]",
			wantErrMsg:    "invalid items[]: items[0] must not be empty",
		},
		"WithIssueExpand-valid": {
			option:   option.WithIssueExpand([]string{"childIssueSummary"}),
			key:      option.ParamExpand.Value(),
			wantVals: []string{"childIssueSummary"},
		},
		"WithIssueExpand-unknown-value": {
			option:   option.WithIssueExpand([]string{"childIssueSummary", "unknown"}),
			key:      option.ParamExpand.Value(),
			wantVals: []string{"childIssueSummary", "unknown"},
		},
		"WithIssueExpand-invalid-empty-element": {
			option:        option.WithIssueExpand([]string{"childIssueSummary", ""}),
			wantErrTarget: "expand[]",
			wantErrMsg:    "invalid expand[]: must not be empty",
		},
		"WithProjectIDs-valid": {
			option:   option.WithProjectIDs([]int{1, 2}),
			key:      option.ParamProjectIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithProjectIDs-invalid-0": {
			option:        option.WithProjectIDs([]int{0}),
			wantErrTarget: "projectId",
			wantErrMsg:    "invalid projectId: 0 must not be less than 1",
		},
		"WithIssueTypeIDs-valid": {
			option:   option.WithIssueTypeIDs([]int{1}),
			key:      option.ParamIssueTypeIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithIssueTypeIDs-invalid-0": {
			option:        option.WithIssueTypeIDs([]int{0}),
			wantErrTarget: "issueTypeId",
			wantErrMsg:    "invalid issueTypeId: 0 must not be less than 1",
		},
		"WithCategoryIDs-valid": {
			option:   option.WithCategoryIDs([]int{1, 2}),
			key:      option.ParamCategoryIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithCategoryIDs-invalid-0": {
			option:        option.WithCategoryIDs([]int{0}),
			wantErrTarget: "categoryId",
			wantErrMsg:    "invalid categoryId: 0 must not be less than 1",
		},
		"WithVersionIDs-valid": {
			option:   option.WithVersionIDs([]int{1}),
			key:      option.ParamVersionIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithVersionIDs-invalid-0": {
			option:        option.WithVersionIDs([]int{0}),
			wantErrTarget: "versionId",
			wantErrMsg:    "invalid versionId: 0 must not be less than 1",
		},
		"WithMilestoneIDs-valid": {
			option:   option.WithMilestoneIDs([]int{1}),
			key:      option.ParamMilestoneIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithMilestoneIDs-invalid-0": {
			option:        option.WithMilestoneIDs([]int{0}),
			wantErrTarget: "milestoneId",
			wantErrMsg:    "invalid milestoneId: 0 must not be less than 1",
		},
		"WithIssueIDs-valid": {
			option:   option.WithIssueIDs([]int{1, 2}),
			key:      option.ParamIssueIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithIssueIDs-invalid-0": {
			option:        option.WithIssueIDs([]int{0}),
			wantErrTarget: "issueId",
			wantErrMsg:    "invalid issueId: 0 must not be less than 1",
		},
		"WithNotifiedUserIDs-valid": {
			option:   option.WithNotifiedUserIDs([]int{1}),
			key:      option.ParamNotifiedUserIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithNotifiedUserIDs-invalid-0": {
			option:        option.WithNotifiedUserIDs([]int{0}),
			wantErrTarget: "notifiedUserId",
			wantErrMsg:    "invalid notifiedUserId: 0 must not be less than 1",
		},
		"WithStatusIDs-valid": {
			option:   option.WithStatusIDs([]int{1, 2}),
			key:      option.ParamStatusIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithStatusIDs-invalid-0": {
			option:        option.WithStatusIDs([]int{0}),
			wantErrTarget: "statusId",
			wantErrMsg:    "invalid statusId: 0 must not be less than 1",
		},
		"WithPriorityIDs-valid": {
			option:   option.WithPriorityIDs([]int{2}),
			key:      option.ParamPriorityIDs.Value(),
			wantVals: []string{"2"},
		},
		"WithPriorityIDs-invalid-0": {
			option:        option.WithPriorityIDs([]int{0}),
			wantErrTarget: "priorityId",
			wantErrMsg:    "invalid priorityId: 0 must not be less than 1",
		},
		"WithAssigneeIDs-valid": {
			option:   option.WithAssigneeIDs([]int{1}),
			key:      option.ParamAssigneeIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithAssigneeIDs-invalid-0": {
			option:        option.WithAssigneeIDs([]int{0}),
			wantErrTarget: "assigneeId",
			wantErrMsg:    "invalid assigneeId: 0 must not be less than 1",
		},
		"WithCreatedUserIDs-valid": {
			option:   option.WithCreatedUserIDs([]int{1}),
			key:      option.ParamCreatedUserIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithCreatedUserIDs-invalid-0": {
			option:        option.WithCreatedUserIDs([]int{0}),
			wantErrTarget: "createdUserId",
			wantErrMsg:    "invalid createdUserId: 0 must not be less than 1",
		},
		"WithResolutionIDs-valid": {
			option:   option.WithResolutionIDs([]int{1}),
			key:      option.ParamResolutionIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithResolutionIDs-valid-0": {
			option:   option.WithResolutionIDs([]int{0, 1}),
			key:      option.ParamResolutionIDs.Value(),
			wantVals: []string{"0", "1"},
		},
		"WithResolutionIDs-invalid-neg": {
			option:        option.WithResolutionIDs([]int{0, -1}),
			wantErrTarget: "resolutionId",
			wantErrMsg:    "invalid resolutionId: -1 must not be less than 0",
		},
		"WithIDs-valid": {
			option:   option.WithIDs([]int{1, 2, 3}),
			key:      option.ParamIDs.Value(),
			wantVals: []string{"1", "2", "3"},
		},
		"WithIDs-invalid-0": {
			option:        option.WithIDs([]int{0}),
			wantErrTarget: "id",
			wantErrMsg:    "invalid id: 0 must not be less than 1",
		},
		"WithParentIssueIDs-valid": {
			option:   option.WithParentIssueIDs([]int{1}),
			key:      option.ParamParentIssueIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithParentIssueIDs-invalid-0": {
			option:        option.WithParentIssueIDs([]int{0}),
			wantErrTarget: "parentIssueId",
			wantErrMsg:    "invalid parentIssueId: 0 must not be less than 1",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			form := url.Values{}
			ve := tc.option.Check()
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, tc.wantErrTarget, ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			require.Nil(t, ve)
			require.NoError(t, tc.option.Set(form))
			assert.Equal(t, tc.wantVals, form[tc.key])
		})
	}
}
