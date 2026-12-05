package backlog_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
)

func TestIssueOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.Issue.Option

	date := "2024-01-01"

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithActualHours":       {option: s.WithActualHours(1.0), wantKey: option.ParamActualHours.Value()},
		"WithAssigneeID":        {option: s.WithAssigneeID(1), wantKey: option.ParamAssigneeID.Value()},
		"WithAssigneeIDs":       {option: s.WithAssigneeIDs([]int{1}), wantKey: option.ParamAssigneeIDs.Value()},
		"WithAttachment":        {option: s.WithAttachment(true), wantKey: option.ParamAttachment.Value()},
		"WithAttachmentIDs":     {option: s.WithAttachmentIDs([]int{1}), wantKey: option.ParamAttachmentIDs.Value()},
		"WithCategoryIDs":       {option: s.WithCategoryIDs([]int{1}), wantKey: option.ParamCategoryIDs.Value()},
		"WithComment":           {option: s.WithComment("comment"), wantKey: option.ParamComment.Value()},
		"WithCount":             {option: s.WithCount(20), wantKey: option.ParamCount.Value()},
		"WithCreatedSince":      {option: s.WithCreatedSince(date), wantKey: option.ParamCreatedSince.Value()},
		"WithCreatedUntil":      {option: s.WithCreatedUntil(date), wantKey: option.ParamCreatedUntil.Value()},
		"WithCreatedUserIDs":    {option: s.WithCreatedUserIDs([]int{1}), wantKey: option.ParamCreatedUserIDs.Value()},
		"WithCustomFieldDate":   {option: s.WithCustomFieldDate(1, date), wantKey: "customField"},
		"WithCustomFieldItems":  {option: s.WithCustomFieldItems(1, []int{10}), wantKey: "customField"},
		"WithCustomFieldNum":    {option: s.WithCustomFieldNum(1, 3.0), wantKey: "customField"},
		"WithCustomFieldOther":  {option: s.WithCustomFieldOther(1, "other"), wantKey: "customField"},
		"WithCustomFieldString": {option: s.WithCustomFieldString(1, "string"), wantKey: "customField"},
		"WithDescription":       {option: s.WithDescription("desc"), wantKey: option.ParamDescription.Value()},
		"WithDueDate":           {option: s.WithDueDate(date), wantKey: option.ParamDueDate.Value()},
		"WithDueDateSince":      {option: s.WithDueDateSince(date), wantKey: option.ParamDueDateSince.Value()},
		"WithDueDateUntil":      {option: s.WithDueDateUntil(date), wantKey: option.ParamDueDateUntil.Value()},
		"WithEstimatedHours":    {option: s.WithEstimatedHours(1.0), wantKey: option.ParamEstimatedHours.Value()},
		"WithExpand":            {option: s.WithExpand([]backlog.IssueExpand{backlog.IssueExpandChildIssueSummary}), wantKey: option.ParamExpand.Value()},
		"WithHasDueDate":        {option: s.WithHasDueDate(false), wantKey: option.ParamHasDueDate.Value()},
		"WithIDs":               {option: s.WithIDs([]int{1}), wantKey: option.ParamIDs.Value()},
		"WithIssueTypeID":       {option: s.WithIssueTypeID(1), wantKey: option.ParamIssueTypeID.Value()},
		"WithIssueTypeIDs":      {option: s.WithIssueTypeIDs([]int{1}), wantKey: option.ParamIssueTypeIDs.Value()},
		"WithKeyword":           {option: s.WithKeyword("bug"), wantKey: option.ParamKeyword.Value()},
		"WithMilestoneIDs":      {option: s.WithMilestoneIDs([]int{1}), wantKey: option.ParamMilestoneIDs.Value()},
		"WithNotifiedUserIDs":   {option: s.WithNotifiedUserIDs([]int{1}), wantKey: option.ParamNotifiedUserIDs.Value()},
		"WithOffset":            {option: s.WithOffset(0), wantKey: option.ParamOffset.Value()},
		"WithOrder":             {option: s.WithOrder(backlog.OrderAsc), wantKey: option.ParamOrder.Value()},
		"WithParentChild":       {option: s.WithParentChild(backlog.IssueParentChildAll), wantKey: option.ParamParentChild.Value()},
		"WithParentIssueID":     {option: s.WithParentIssueID(1), wantKey: option.ParamParentIssueID.Value()},
		"WithParentIssueIDs":    {option: s.WithParentIssueIDs([]int{1}), wantKey: option.ParamParentIssueIDs.Value()},
		"WithPriorityID":        {option: s.WithPriorityID(1), wantKey: option.ParamPriorityID.Value()},
		"WithPriorityIDs":       {option: s.WithPriorityIDs([]int{1}), wantKey: option.ParamPriorityIDs.Value()},
		"WithProjectIDs":        {option: s.WithProjectIDs([]int{1}), wantKey: option.ParamProjectIDs.Value()},
		"WithResolutionID":      {option: s.WithResolutionID(1), wantKey: option.ParamResolutionID.Value()},
		"WithResolutionIDs":     {option: s.WithResolutionIDs([]int{1}), wantKey: option.ParamResolutionIDs.Value()},
		"WithSharedFile":        {option: s.WithSharedFile(true), wantKey: option.ParamSharedFile.Value()},
		"WithSort":              {option: s.WithSort(backlog.IssueSortCreated), wantKey: option.ParamSort.Value()},
		"WithStartDate":         {option: s.WithStartDate(date), wantKey: option.ParamStartDate.Value()},
		"WithStartDateSince":    {option: s.WithStartDateSince(date), wantKey: option.ParamStartDateSince.Value()},
		"WithStartDateUntil":    {option: s.WithStartDateUntil(date), wantKey: option.ParamStartDateUntil.Value()},
		"WithStatusID":          {option: s.WithStatusID(1), wantKey: option.ParamStatusID.Value()},
		"WithStatusIDs":         {option: s.WithStatusIDs([]int{backlog.IssueStatusOpen}), wantKey: option.ParamStatusIDs.Value()},
		"WithSummary":           {option: s.WithSummary("summary"), wantKey: option.ParamSummary.Value()},
		"WithUpdatedSince":      {option: s.WithUpdatedSince(date), wantKey: option.ParamUpdatedSince.Value()},
		"WithUpdatedUntil":      {option: s.WithUpdatedUntil(date), wantKey: option.ParamUpdatedUntil.Value()},
		"WithVersionIDs":        {option: s.WithVersionIDs([]int{1}), wantKey: option.ParamVersionIDs.Value()},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}

func TestIssueOptionService_customField(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.Issue.Option

	cases := map[string]struct {
		option backlog.RequestOption

		want        url.Values
		wantTarget  string
		wantMessage string
	}{
		"WithCustomFieldNum-integer": {
			option: s.WithCustomFieldNum(1, 1.0),
			want:   url.Values{"customField_1": {"1"}},
		},
		"WithCustomFieldNum-fraction": {
			option: s.WithCustomFieldNum(2, 1.5),
			want:   url.Values{"customField_2": {"1.5"}},
		},
		"WithCustomFieldNum-negative-integer": {
			option: s.WithCustomFieldNum(3, -1.0),
			want:   url.Values{"customField_3": {"-1"}},
		},
		"WithCustomFieldNum-negative-fraction": {
			option: s.WithCustomFieldNum(4, -1.5),
			want:   url.Values{"customField_4": {"-1.5"}},
		},
		"WithCustomFieldNum-id-zero": {
			option:      s.WithCustomFieldNum(0, 1.0),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},
		"WithCustomFieldNum-id-negative": {
			option:      s.WithCustomFieldNum(-1, 1.0),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},

		"WithCustomFieldString": {
			option: s.WithCustomFieldString(1, "test"),
			want:   url.Values{"customField_1": {"test"}},
		},
		"WithCustomFieldString-empty": {
			option:      s.WithCustomFieldString(2, ""),
			wantTarget:  "customField",
			wantMessage: "customField value must not be empty",
		},
		"WithCustomFieldString-id-zero": {
			option:      s.WithCustomFieldString(0, "test"),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},
		"WithCustomFieldString-id-negative": {
			option:      s.WithCustomFieldString(-1, "test"),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},

		"WithCustomFieldDate": {
			option: s.WithCustomFieldDate(1, "2024-01-10"),
			want:   url.Values{"customField_1": {"2024-01-10"}},
		},
		"WithCustomFieldDate-empty": {
			option:      s.WithCustomFieldDate(1, ""),
			wantTarget:  "customField",
			wantMessage: `invalid customField: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithCustomFieldDate-invalid-format": {
			option:      s.WithCustomFieldDate(1, "2024/01/10"),
			wantTarget:  "customField",
			wantMessage: `invalid customField: must be formatted as yyyy-MM-dd, got "2024/01/10"`,
		},
		"WithCustomFieldDate-id-zero": {
			option:      s.WithCustomFieldDate(0, "2024-01-10"),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},
		"WithCustomFieldDate-id-negative": {
			option:      s.WithCustomFieldDate(-1, "2024-01-10"),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},

		"WithCustomFieldItems-single": {
			option: s.WithCustomFieldItems(5, []int{101}),
			want:   url.Values{"customField_5": {"101"}},
		},
		"WithCustomFieldItems-multiple": {
			option: s.WithCustomFieldItems(5, []int{101, 202}),
			want:   url.Values{"customField_5": {"101", "202"}},
		},
		"WithCustomFieldItems-id-zero": {
			option:      s.WithCustomFieldItems(0, []int{101}),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},
		"WithCustomFieldItems-id-negative": {
			option:      s.WithCustomFieldItems(-1, []int{101}),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},
		"WithCustomFieldItems-itemID-zero": {
			option:      s.WithCustomFieldItems(5, []int{0}),
			wantTarget:  "customField_itemID",
			wantMessage: "customField itemID must not be less than 1, got 0",
		},
		"WithCustomFieldItems-itemID-negative": {
			option:      s.WithCustomFieldItems(5, []int{-1}),
			wantTarget:  "customField_itemID",
			wantMessage: "customField itemID must not be less than 1, got -1",
		},
		"WithCustomFieldItems-itemID-in-middle": {
			option:      s.WithCustomFieldItems(5, []int{101, -1, 202}),
			wantTarget:  "customField_itemID",
			wantMessage: "customField itemID must not be less than 1, got -1",
		},

		"WithCustomFieldOther": {
			option: s.WithCustomFieldOther(5, "other text"),
			want:   url.Values{"customField_5_otherValue": {"other text"}},
		},
		"WithCustomFieldOther-id-zero": {
			option:      s.WithCustomFieldOther(0, "other text"),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},
		"WithCustomFieldOther-id-negative": {
			option:      s.WithCustomFieldOther(-1, "other text"),
			wantTarget:  "customFieldID",
			wantMessage: "invalid customFieldID: must not be less than 1",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "customField", tc.option.Key())

			ve := tc.option.Check()
			if tc.wantTarget != "" {
				require.NotNil(t, ve)
				assert.Equal(t, tc.wantTarget, ve.Target())
				assert.Equal(t, tc.wantMessage, ve.Message())
				return
			}
			require.Nil(t, ve)

			got := url.Values{}
			require.NoError(t, tc.option.Set(got))
			assert.Equal(t, tc.want, got)
		})
	}
}
