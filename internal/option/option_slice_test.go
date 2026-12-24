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
			option:   option.WithActivityTypeIDs("activityTypeIds", []int{1, 2, 26}),
			key:      option.ParamActivityTypeIDs.Value(),
			wantVals: []string{"1", "2", "26"},
		},
		"WithActivityTypeIDs-invalid-empty": {
			option:        option.WithActivityTypeIDs("activityTypeIds", []int{}),
			wantErrTarget: "activityTypeIds",
			wantErrMsg:    "invalid activityTypeIds: must not be empty",
		},
		"WithActivityTypeIDs-invalid-nil": {
			option:        option.WithActivityTypeIDs("activityTypeIds", nil),
			wantErrTarget: "activityTypeIds",
			wantErrMsg:    "invalid activityTypeIds: must not be empty",
		},
		"WithActivityTypeIDs-invalid-0": {
			option:        option.WithActivityTypeIDs("activityTypeIds", []int{0}),
			wantErrTarget: "activityTypeIds",
			wantErrMsg:    "invalid activityTypeIds: 0 must not be less than 1",
		},
		"WithActivityTypeIDs-valid-above-26": {
			option:   option.WithActivityTypeIDs("activityTypeIds", []int{27, 35, 48}),
			key:      option.ParamActivityTypeIDs.Value(),
			wantVals: []string{"27", "35", "48"},
		},
		"WithWebhookActivityTypeIDs-valid": {
			option:   option.WithWebhookActivityTypeIDs("activityTypeIds", []int{1, 2, 26}),
			key:      "activityTypeIds[]",
			wantVals: []string{"1", "2", "26"},
		},
		"WithWebhookActivityTypeIDs-invalid-empty": {
			option:        option.WithWebhookActivityTypeIDs("activityTypeIds", []int{}),
			wantErrTarget: "activityTypeIds",
			wantErrMsg:    "invalid activityTypeIds: must not be empty",
		},
		"WithWebhookActivityTypeIDs-invalid-nil": {
			option:        option.WithWebhookActivityTypeIDs("activityTypeIds", nil),
			wantErrTarget: "activityTypeIds",
			wantErrMsg:    "invalid activityTypeIds: must not be empty",
		},
		"WithWebhookActivityTypeIDs-invalid-0": {
			option:        option.WithWebhookActivityTypeIDs("activityTypeIds", []int{0}),
			wantErrTarget: "activityTypeIds",
			wantErrMsg:    "invalid activityTypeIds: 0 must not be less than 1",
		},
		"WithWebhookActivityTypeIDs-valid-above-26": {
			option:   option.WithWebhookActivityTypeIDs("activityTypeIds", []int{27, 35, 48}),
			key:      "activityTypeIds[]",
			wantVals: []string{"27", "35", "48"},
		},
		"WithApplicableIssueTypeIDs-valid": {
			option:   option.WithApplicableIssueTypeIDs("applicableIssueTypes", []int{1, 2, 3}),
			key:      option.ParamApplicableIssueTypeIDs.Value(),
			wantVals: []string{"1", "2", "3"},
		},
		"WithApplicableIssueTypeIDs-invalid-empty": {
			option:        option.WithApplicableIssueTypeIDs("applicableIssueTypes", []int{}),
			wantErrTarget: "applicableIssueTypes",
			wantErrMsg:    "invalid applicableIssueTypes: must not be empty",
		},
		"WithApplicableIssueTypeIDs-invalid-nil": {
			option:        option.WithApplicableIssueTypeIDs("applicableIssueTypes", nil),
			wantErrTarget: "applicableIssueTypes",
			wantErrMsg:    "invalid applicableIssueTypes: must not be empty",
		},
		"WithApplicableIssueTypeIDs-invalid-0": {
			option:        option.WithApplicableIssueTypeIDs("applicableIssueTypes", []int{0}),
			wantErrTarget: "applicableIssueTypes",
			wantErrMsg:    "invalid applicableIssueTypes: 0 must not be less than 1",
		},
		"WithAttachmentIDs-valid": {
			option:   option.WithAttachmentIDs("attachmentId", []int{10, 20}),
			key:      option.ParamAttachmentIDs.Value(),
			wantVals: []string{"10", "20"},
		},
		"WithAttachmentIDs-invalid-0": {
			option:        option.WithAttachmentIDs("attachmentId", []int{0}),
			wantErrTarget: "attachmentId",
			wantErrMsg:    "invalid attachmentId: 0 must not be less than 1",
		},
		"WithItems-valid": {
			option:   option.WithItems("items[]", []string{"High", "Medium", "Low"}),
			key:      option.ParamItems.Value(),
			wantVals: []string{"High", "Medium", "Low"},
		},
		"WithItems-invalid-empty": {
			option:        option.WithItems("items[]", []string{}),
			wantErrTarget: "items[]",
			wantErrMsg:    "invalid items[]: must not be empty",
		},
		"WithItems-invalid-nil": {
			option:        option.WithItems("items[]", nil),
			wantErrTarget: "items[]",
			wantErrMsg:    "invalid items[]: must not be empty",
		},
		"WithItems-invalid-empty-element": {
			option:        option.WithItems("items[]", []string{"High", "", "Low"}),
			wantErrTarget: "items[]",
			wantErrMsg:    "invalid items[]: element 1 must not be empty",
		},
		"WithItems-invalid-all-empty": {
			option:        option.WithItems("items[]", []string{""}),
			wantErrTarget: "items[]",
			wantErrMsg:    "invalid items[]: element 0 must not be empty",
		},
		"WithIssueExpand-valid": {
			option:   option.WithIssueExpand("expand[]", []string{"childIssueSummary"}),
			key:      option.ParamExpand.Value(),
			wantVals: []string{"childIssueSummary"},
		},
		"WithIssueExpand-unknown-value": {
			option:   option.WithIssueExpand("expand[]", []string{"childIssueSummary", "unknown"}),
			key:      option.ParamExpand.Value(),
			wantVals: []string{"childIssueSummary", "unknown"},
		},
		"WithIssueExpand-invalid-empty-element": {
			option:        option.WithIssueExpand("expand[]", []string{"childIssueSummary", ""}),
			wantErrTarget: "expand[]",
			wantErrMsg:    "invalid expand[]: must not be empty",
		},
		"WithProjectIDs-valid": {
			option:   option.WithProjectIDs("projectId", []int{1, 2}),
			key:      option.ParamProjectIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithProjectIDs-invalid-empty": {
			option:        option.WithProjectIDs("projectId", []int{}),
			wantErrTarget: "projectId",
			wantErrMsg:    "invalid projectId: must not be empty",
		},
		"WithProjectIDs-invalid-nil": {
			option:        option.WithProjectIDs("projectId", nil),
			wantErrTarget: "projectId",
			wantErrMsg:    "invalid projectId: must not be empty",
		},
		"WithProjectIDs-invalid-0": {
			option:        option.WithProjectIDs("projectId", []int{0}),
			wantErrTarget: "projectId",
			wantErrMsg:    "invalid projectId: 0 must not be less than 1",
		},
		"WithIssueTypeIDs-valid": {
			option:   option.WithIssueTypeIDs("issueTypeId", []int{1}),
			key:      option.ParamIssueTypeIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithIssueTypeIDs-invalid-empty": {
			option:        option.WithIssueTypeIDs("issueTypeId", []int{}),
			wantErrTarget: "issueTypeId",
			wantErrMsg:    "invalid issueTypeId: must not be empty",
		},
		"WithIssueTypeIDs-invalid-nil": {
			option:        option.WithIssueTypeIDs("issueTypeId", nil),
			wantErrTarget: "issueTypeId",
			wantErrMsg:    "invalid issueTypeId: must not be empty",
		},
		"WithIssueTypeIDs-invalid-0": {
			option:        option.WithIssueTypeIDs("issueTypeId", []int{0}),
			wantErrTarget: "issueTypeId",
			wantErrMsg:    "invalid issueTypeId: 0 must not be less than 1",
		},
		"WithCategoryIDs-valid": {
			option:   option.WithCategoryIDs("categoryId", []int{1, 2}),
			key:      option.ParamCategoryIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithCategoryIDs-invalid-empty": {
			option:        option.WithCategoryIDs("categoryId", []int{}),
			wantErrTarget: "categoryId",
			wantErrMsg:    "invalid categoryId: must not be empty",
		},
		"WithCategoryIDs-invalid-nil": {
			option:        option.WithCategoryIDs("categoryId", nil),
			wantErrTarget: "categoryId",
			wantErrMsg:    "invalid categoryId: must not be empty",
		},
		"WithCategoryIDs-invalid-0": {
			option:        option.WithCategoryIDs("categoryId", []int{0}),
			wantErrTarget: "categoryId",
			wantErrMsg:    "invalid categoryId: 0 must not be less than 1",
		},
		"WithVersionIDs-valid": {
			option:   option.WithVersionIDs("versionId", []int{1}),
			key:      option.ParamVersionIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithVersionIDs-invalid-empty": {
			option:        option.WithVersionIDs("versionId", []int{}),
			wantErrTarget: "versionId",
			wantErrMsg:    "invalid versionId: must not be empty",
		},
		"WithVersionIDs-invalid-nil": {
			option:        option.WithVersionIDs("versionId", nil),
			wantErrTarget: "versionId",
			wantErrMsg:    "invalid versionId: must not be empty",
		},
		"WithVersionIDs-invalid-0": {
			option:        option.WithVersionIDs("versionId", []int{0}),
			wantErrTarget: "versionId",
			wantErrMsg:    "invalid versionId: 0 must not be less than 1",
		},
		"WithMilestoneIDs-valid": {
			option:   option.WithMilestoneIDs("milestoneId", []int{1}),
			key:      option.ParamMilestoneIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithMilestoneIDs-invalid-empty": {
			option:        option.WithMilestoneIDs("milestoneId", []int{}),
			wantErrTarget: "milestoneId",
			wantErrMsg:    "invalid milestoneId: must not be empty",
		},
		"WithMilestoneIDs-invalid-nil": {
			option:        option.WithMilestoneIDs("milestoneId", nil),
			wantErrTarget: "milestoneId",
			wantErrMsg:    "invalid milestoneId: must not be empty",
		},
		"WithMilestoneIDs-invalid-0": {
			option:        option.WithMilestoneIDs("milestoneId", []int{0}),
			wantErrTarget: "milestoneId",
			wantErrMsg:    "invalid milestoneId: 0 must not be less than 1",
		},
		"WithIssueIDs-valid": {
			option:   option.WithIssueIDs("issueId", []int{1, 2}),
			key:      option.ParamIssueIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithIssueIDs-invalid-empty": {
			option:        option.WithIssueIDs("issueId", []int{}),
			wantErrTarget: "issueId",
			wantErrMsg:    "invalid issueId: must not be empty",
		},
		"WithIssueIDs-invalid-nil": {
			option:        option.WithIssueIDs("issueId", nil),
			wantErrTarget: "issueId",
			wantErrMsg:    "invalid issueId: must not be empty",
		},
		"WithIssueIDs-invalid-0": {
			option:        option.WithIssueIDs("issueId", []int{0}),
			wantErrTarget: "issueId",
			wantErrMsg:    "invalid issueId: 0 must not be less than 1",
		},
		"WithNotifiedUserIDs-valid": {
			option:   option.WithNotifiedUserIDs("notifiedUserId", []int{1}),
			key:      option.ParamNotifiedUserIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithNotifiedUserIDs-invalid-0": {
			option:        option.WithNotifiedUserIDs("notifiedUserId", []int{0}),
			wantErrTarget: "notifiedUserId",
			wantErrMsg:    "invalid notifiedUserId: 0 must not be less than 1",
		},
		"WithStatusIDs-valid": {
			option:   option.WithStatusIDs("statusId", []int{1, 2}),
			key:      option.ParamStatusIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithStatusIDs-invalid-empty": {
			option:        option.WithStatusIDs("statusId", []int{}),
			wantErrTarget: "statusId",
			wantErrMsg:    "invalid statusId: must not be empty",
		},
		"WithStatusIDs-invalid-nil": {
			option:        option.WithStatusIDs("statusId", nil),
			wantErrTarget: "statusId",
			wantErrMsg:    "invalid statusId: must not be empty",
		},
		"WithStatusIDs-invalid-0": {
			option:        option.WithStatusIDs("statusId", []int{0}),
			wantErrTarget: "statusId",
			wantErrMsg:    "invalid statusId: 0 must not be less than 1",
		},
		"WithPriorityIDs-valid": {
			option:   option.WithPriorityIDs("priorityId", []int{2}),
			key:      option.ParamPriorityIDs.Value(),
			wantVals: []string{"2"},
		},
		"WithPriorityIDs-invalid-empty": {
			option:        option.WithPriorityIDs("priorityId", []int{}),
			wantErrTarget: "priorityId",
			wantErrMsg:    "invalid priorityId: must not be empty",
		},
		"WithPriorityIDs-invalid-nil": {
			option:        option.WithPriorityIDs("priorityId", nil),
			wantErrTarget: "priorityId",
			wantErrMsg:    "invalid priorityId: must not be empty",
		},
		"WithPriorityIDs-invalid-0": {
			option:        option.WithPriorityIDs("priorityId", []int{0}),
			wantErrTarget: "priorityId",
			wantErrMsg:    "invalid priorityId: 0 must not be less than 1",
		},
		"WithAssigneeIDs-valid": {
			option:   option.WithAssigneeIDs("assigneeId", []int{1}),
			key:      option.ParamAssigneeIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithAssigneeIDs-invalid-empty": {
			option:        option.WithAssigneeIDs("assigneeId", []int{}),
			wantErrTarget: "assigneeId",
			wantErrMsg:    "invalid assigneeId: must not be empty",
		},
		"WithAssigneeIDs-invalid-nil": {
			option:        option.WithAssigneeIDs("assigneeId", nil),
			wantErrTarget: "assigneeId",
			wantErrMsg:    "invalid assigneeId: must not be empty",
		},
		"WithAssigneeIDs-invalid-0": {
			option:        option.WithAssigneeIDs("assigneeId", []int{0}),
			wantErrTarget: "assigneeId",
			wantErrMsg:    "invalid assigneeId: 0 must not be less than 1",
		},
		"WithCreatedUserIDs-valid": {
			option:   option.WithCreatedUserIDs("createdUserId", []int{1}),
			key:      option.ParamCreatedUserIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithCreatedUserIDs-invalid-empty": {
			option:        option.WithCreatedUserIDs("createdUserId", []int{}),
			wantErrTarget: "createdUserId",
			wantErrMsg:    "invalid createdUserId: must not be empty",
		},
		"WithCreatedUserIDs-invalid-nil": {
			option:        option.WithCreatedUserIDs("createdUserId", nil),
			wantErrTarget: "createdUserId",
			wantErrMsg:    "invalid createdUserId: must not be empty",
		},
		"WithCreatedUserIDs-invalid-0": {
			option:        option.WithCreatedUserIDs("createdUserId", []int{0}),
			wantErrTarget: "createdUserId",
			wantErrMsg:    "invalid createdUserId: 0 must not be less than 1",
		},
		"WithResolutionIDs-valid": {
			option:   option.WithResolutionIDs("resolutionId", []int{1}),
			key:      option.ParamResolutionIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithResolutionIDs-valid-0": {
			option:   option.WithResolutionIDs("resolutionId", []int{0, 1}),
			key:      option.ParamResolutionIDs.Value(),
			wantVals: []string{"0", "1"},
		},
		"WithResolutionIDs-invalid-empty": {
			option:        option.WithResolutionIDs("resolutionId", []int{}),
			wantErrTarget: "resolutionId",
			wantErrMsg:    "invalid resolutionId: must not be empty",
		},
		"WithResolutionIDs-invalid-nil": {
			option:        option.WithResolutionIDs("resolutionId", nil),
			wantErrTarget: "resolutionId",
			wantErrMsg:    "invalid resolutionId: must not be empty",
		},
		"WithResolutionIDs-invalid-neg": {
			option:        option.WithResolutionIDs("resolutionId", []int{0, -1}),
			wantErrTarget: "resolutionId",
			wantErrMsg:    "invalid resolutionId: -1 must not be less than 0",
		},
		"WithIDs-valid": {
			option:   option.WithIDs("id", []int{1, 2, 3}),
			key:      option.ParamIDs.Value(),
			wantVals: []string{"1", "2", "3"},
		},
		"WithIDs-invalid-empty": {
			option:        option.WithIDs("id", []int{}),
			wantErrTarget: "id",
			wantErrMsg:    "invalid id: must not be empty",
		},
		"WithIDs-invalid-nil": {
			option:        option.WithIDs("id", nil),
			wantErrTarget: "id",
			wantErrMsg:    "invalid id: must not be empty",
		},
		"WithIDs-invalid-0": {
			option:        option.WithIDs("id", []int{0}),
			wantErrTarget: "id",
			wantErrMsg:    "invalid id: 0 must not be less than 1",
		},
		"WithParentIssueIDs-valid": {
			option:   option.WithParentIssueIDs("parentIssueId", []int{1}),
			key:      option.ParamParentIssueIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithParentIssueIDs-invalid-empty": {
			option:        option.WithParentIssueIDs("parentIssueId", []int{}),
			wantErrTarget: "parentIssueId",
			wantErrMsg:    "invalid parentIssueId: must not be empty",
		},
		"WithParentIssueIDs-invalid-nil": {
			option:        option.WithParentIssueIDs("parentIssueId", nil),
			wantErrTarget: "parentIssueId",
			wantErrMsg:    "invalid parentIssueId: must not be empty",
		},
		"WithParentIssueIDs-invalid-0": {
			option:        option.WithParentIssueIDs("parentIssueId", []int{0}),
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
