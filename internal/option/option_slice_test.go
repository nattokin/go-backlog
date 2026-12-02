package option_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_slice(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		option   *option.APIParamOption
		key      string
		wantVals []string
		wantErr  bool
	}{
		"WithActivityTypeIDs-valid": {
			option:   o.WithActivityTypeIDs([]int{1, 2, 26}),
			key:      option.ParamActivityTypeIDs.Value(),
			wantVals: []string{"1", "2", "26"},
		},
		"WithActivityTypeIDs-invalid-0": {
			option:  o.WithActivityTypeIDs([]int{0}),
			wantErr: true,
		},
		"WithActivityTypeIDs-valid-above-26": {
			option:   o.WithActivityTypeIDs([]int{27, 35, 48}),
			key:      option.ParamActivityTypeIDs.Value(),
			wantVals: []string{"27", "35", "48"},
		},
		"WithWebhookActivityTypeIDs-valid": {
			option:   o.WithWebhookActivityTypeIDs([]int{1, 2, 26}),
			key:      "activityTypeIds[]",
			wantVals: []string{"1", "2", "26"},
		},
		"WithWebhookActivityTypeIDs-invalid-0": {
			option:  o.WithWebhookActivityTypeIDs([]int{0}),
			wantErr: true,
		},
		"WithWebhookActivityTypeIDs-valid-above-26": {
			option:   o.WithWebhookActivityTypeIDs([]int{27, 35, 48}),
			key:      "activityTypeIds[]",
			wantVals: []string{"27", "35", "48"},
		},
		"WithApplicableIssueTypeIDs-valid": {
			option:   o.WithApplicableIssueTypeIDs([]int{1, 2, 3}),
			key:      option.ParamApplicableIssueTypeIDs.Value(),
			wantVals: []string{"1", "2", "3"},
		},
		"WithApplicableIssueTypeIDs-invalid-0": {
			option:  o.WithApplicableIssueTypeIDs([]int{0}),
			wantErr: true,
		},
		"WithAttachmentIDs-valid": {
			option:   o.WithAttachmentIDs([]int{10, 20}),
			key:      option.ParamAttachmentIDs.Value(),
			wantVals: []string{"10", "20"},
		},
		"WithAttachmentIDs-invalid-0": {
			option:  o.WithAttachmentIDs([]int{0}),
			wantErr: true,
		},
		"WithItems-valid": {
			option:   o.WithItems([]string{"High", "Medium", "Low"}),
			key:      option.ParamItems.Value(),
			wantVals: []string{"High", "Medium", "Low"},
		},
		"WithItems-invalid-empty-element": {
			option:  o.WithItems([]string{"High", "", "Low"}),
			wantErr: true,
		},
		"WithItems-invalid-all-empty": {
			option:  o.WithItems([]string{""}),
			wantErr: true,
		},
		"WithIssueExpand-valid": {
			option:   o.WithIssueExpand([]string{"childIssueSummary"}),
			key:      option.ParamExpand.Value(),
			wantVals: []string{"childIssueSummary"},
		},
		"WithIssueExpand-unknown-value": {
			option:   o.WithIssueExpand([]string{"childIssueSummary", "unknown"}),
			key:      option.ParamExpand.Value(),
			wantVals: []string{"childIssueSummary", "unknown"},
		},
		"WithIssueExpand-invalid-empty-element": {
			option:  o.WithIssueExpand([]string{"childIssueSummary", ""}),
			wantErr: true,
		},
		"WithProjectIDs-valid": {
			option:   o.WithProjectIDs([]int{1, 2}),
			key:      option.ParamProjectIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithProjectIDs-invalid-0": {
			option:  o.WithProjectIDs([]int{0}),
			wantErr: true,
		},
		"WithIssueTypeIDs-valid": {
			option:   o.WithIssueTypeIDs([]int{1}),
			key:      option.ParamIssueTypeIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithIssueTypeIDs-invalid-0": {
			option:  o.WithIssueTypeIDs([]int{0}),
			wantErr: true,
		},
		"WithCategoryIDs-valid": {
			option:   o.WithCategoryIDs([]int{1, 2}),
			key:      option.ParamCategoryIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithCategoryIDs-invalid-0": {
			option:  o.WithCategoryIDs([]int{0}),
			wantErr: true,
		},
		"WithVersionIDs-valid": {
			option:   o.WithVersionIDs([]int{1}),
			key:      option.ParamVersionIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithVersionIDs-invalid-0": {
			option:  o.WithVersionIDs([]int{0}),
			wantErr: true,
		},
		"WithMilestoneIDs-valid": {
			option:   o.WithMilestoneIDs([]int{1}),
			key:      option.ParamMilestoneIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithMilestoneIDs-invalid-0": {
			option:  o.WithMilestoneIDs([]int{0}),
			wantErr: true,
		},
		"WithIssueIDs-valid": {
			option:   o.WithIssueIDs([]int{1, 2}),
			key:      option.ParamIssueIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithIssueIDs-invalid-0": {
			option:  o.WithIssueIDs([]int{0}),
			wantErr: true,
		},
		"WithNotifiedUserIDs-valid": {
			option:   o.WithNotifiedUserIDs([]int{1}),
			key:      option.ParamNotifiedUserIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithNotifiedUserIDs-invalid-0": {
			option:  o.WithNotifiedUserIDs([]int{0}),
			wantErr: true,
		},
		"WithStatusIDs-valid": {
			option:   o.WithStatusIDs([]int{1, 2}),
			key:      option.ParamStatusIDs.Value(),
			wantVals: []string{"1", "2"},
		},
		"WithStatusIDs-invalid-0": {
			option:  o.WithStatusIDs([]int{0}),
			wantErr: true,
		},
		"WithPriorityIDs-valid": {
			option:   o.WithPriorityIDs([]int{2}),
			key:      option.ParamPriorityIDs.Value(),
			wantVals: []string{"2"},
		},
		"WithPriorityIDs-invalid-0": {
			option:  o.WithPriorityIDs([]int{0}),
			wantErr: true,
		},
		"WithAssigneeIDs-valid": {
			option:   o.WithAssigneeIDs([]int{1}),
			key:      option.ParamAssigneeIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithAssigneeIDs-invalid-0": {
			option:  o.WithAssigneeIDs([]int{0}),
			wantErr: true,
		},
		"WithCreatedUserIDs-valid": {
			option:   o.WithCreatedUserIDs([]int{1}),
			key:      option.ParamCreatedUserIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithCreatedUserIDs-invalid-0": {
			option:  o.WithCreatedUserIDs([]int{0}),
			wantErr: true,
		},
		"WithResolutionIDs-valid": {
			option:   o.WithResolutionIDs([]int{1}),
			key:      option.ParamResolutionIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithResolutionIDs-valid-0": {
			option:   o.WithResolutionIDs([]int{0, 1}),
			key:      option.ParamResolutionIDs.Value(),
			wantVals: []string{"0", "1"},
		},
		"WithResolutionIDs-invalid-neg": {
			option:  o.WithResolutionIDs([]int{0, -1}),
			wantErr: true,
		},
		"WithIDs-valid": {
			option:   o.WithIDs([]int{1, 2, 3}),
			key:      option.ParamIDs.Value(),
			wantVals: []string{"1", "2", "3"},
		},
		"WithIDs-invalid-0": {
			option:  o.WithIDs([]int{0}),
			wantErr: true,
		},
		"WithParentIssueIDs-valid": {
			option:   o.WithParentIssueIDs([]int{1}),
			key:      option.ParamParentIssueIDs.Value(),
			wantVals: []string{"1"},
		},
		"WithParentIssueIDs-invalid-0": {
			option:  o.WithParentIssueIDs([]int{0}),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			form := url.Values{}
			ve := tc.option.Check()
			if tc.wantErr {
				assert.NotNil(t, ve)
				return
			}
			require.Nil(t, ve)
			_ = tc.option.Set(form)
			assert.Equal(t, tc.wantVals, form[tc.key])
		})
	}
}
