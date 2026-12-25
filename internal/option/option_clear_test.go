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
		"WithoutCategories": {
			option:   option.WithoutCategories(),
			wantType: option.ClearCategoryIDs,
			wantKey:  "categoryId[]",
		},
		"WithoutCustomField": {
			option:   option.WithoutCustomField(5),
			wantType: option.ClearCustomField,
			wantKey:  "customField_5",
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
		"WithoutItems": {
			option:   option.WithoutItems(),
			wantType: option.ClearItems,
			wantKey:  "items[]",
		},
		"WithoutMilestones": {
			option:   option.WithoutMilestones(),
			wantType: option.ClearMilestoneIDs,
			wantKey:  "milestoneId[]",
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
		"WithoutResolution": {
			option:   option.WithoutResolution(),
			wantType: option.ClearResolutionID,
			wantKey:  "resolutionId",
		},
		"WithoutStartDate": {
			option:   option.WithoutStartDate(),
			wantType: option.ClearStartDate,
			wantKey:  "startDate",
		},
		"WithoutTemplateDescription": {
			option:   option.WithoutTemplateDescription(),
			wantType: option.ClearTemplateDescription,
			wantKey:  "templateDescription",
		},
		"WithoutTemplateSummary": {
			option:   option.WithoutTemplateSummary(),
			wantType: option.ClearTemplateSummary,
			wantKey:  "templateSummary",
		},
		"WithoutVersions": {
			option:   option.WithoutVersions(),
			wantType: option.ClearVersionIDs,
			wantKey:  "versionId[]",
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

func TestOptionService_clear_customField_invalidID(t *testing.T) {
	t.Parallel()

	for _, id := range []int{0, -1} {
		ve := option.WithoutCustomField(id).Check()
		require.NotNil(t, ve)
		assert.Equal(t, "id", ve.Target())
		assert.Equal(t, "invalid id: must not be less than 1", ve.Message())
	}
}
