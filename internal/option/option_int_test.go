package option_test

import (
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_int(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option        *option.Option
		key           string
		wantValue     int
		wantErrTarget string
		wantErrMsg    string
	}{
		"WithActualHours-valid-1": {
			option:    option.WithActualHours("actualHours", 1),
			key:       option.ParamActualHours.Value(),
			wantValue: 1,
		},
		"WithActualHours-valid-0": {
			option:    option.WithActualHours("actualHours", 0),
			key:       option.ParamActualHours.Value(),
			wantValue: 0,
		},
		"WithActualHours-invalid-negative": {
			option:        option.WithActualHours("actualHours", -0.5),
			wantErrTarget: "actualHours",
			wantErrMsg:    "invalid actualHours: must not be less than 0",
		},
		"WithAssigneeID-valid-1": {
			option:    option.WithAssigneeID("assigneeId", 1),
			key:       option.ParamAssigneeID.Value(),
			wantValue: 1,
		},
		"WithAssigneeID-invalid-0": {
			option:        option.WithAssigneeID("assigneeId", 0),
			wantErrTarget: "assigneeId",
			wantErrMsg:    "invalid assigneeId: must not be less than 1",
		},
		"WithCommentID-valid-1": {
			option:    option.WithCommentID("commentId", 1),
			key:       option.ParamCommentID.Value(),
			wantValue: 1,
		},
		"WithCommentID-invalid-0": {
			option:        option.WithCommentID("commentId", 0),
			wantErrTarget: "commentId",
			wantErrMsg:    "invalid commentId: must not be less than 1",
		},
		"WithCount-valid-1": {
			option:    option.WithCount("count", 1),
			key:       option.ParamCount.Value(),
			wantValue: 1,
		},
		"WithCount-valid-100": {
			option:    option.WithCount("count", 100),
			key:       option.ParamCount.Value(),
			wantValue: 100,
		},
		"WithCount-invalid-0": {
			option:        option.WithCount("count", 0),
			wantErrTarget: "count",
			wantErrMsg:    "invalid count: must be between 1 and 100",
		},
		"WithCount-invalid-101": {
			option:        option.WithCount("count", 101),
			wantErrTarget: "count",
			wantErrMsg:    "invalid count: must be between 1 and 100",
		},
		"WithSharedFileCount-valid-1": {
			option:    option.WithSharedFileCount("count", 1),
			key:       option.ParamCount.Value(),
			wantValue: 1,
		},
		"WithSharedFileCount-valid-1000": {
			option:    option.WithSharedFileCount("count", 1000),
			key:       option.ParamCount.Value(),
			wantValue: 1000,
		},
		"WithSharedFileCount-invalid-0": {
			option:        option.WithSharedFileCount("count", 0),
			wantErrTarget: "count",
			wantErrMsg:    "invalid count: must be between 1 and 1000",
		},
		"WithSharedFileCount-invalid-1001": {
			option:        option.WithSharedFileCount("count", 1001),
			wantErrTarget: "count",
			wantErrMsg:    "invalid count: must be between 1 and 1000",
		},
		"WithEstimatedHours-valid-1": {
			option:    option.WithEstimatedHours("estimatedHours", 1),
			key:       option.ParamEstimatedHours.Value(),
			wantValue: 1,
		},
		"WithEstimatedHours-valid-0": {
			option:    option.WithEstimatedHours("estimatedHours", 0),
			key:       option.ParamEstimatedHours.Value(),
			wantValue: 0,
		},
		"WithEstimatedHours-invalid-negative": {
			option:        option.WithEstimatedHours("estimatedHours", -0.5),
			wantErrTarget: "estimatedHours",
			wantErrMsg:    "invalid estimatedHours: must not be less than 0",
		},
		"WithFieldType-valid-1": {
			option:    option.WithFieldType("typeId", 1),
			key:       option.ParamTypeID.Value(),
			wantValue: 1,
		},
		"WithFieldType-valid-8": {
			option:    option.WithFieldType("typeId", 8),
			key:       option.ParamTypeID.Value(),
			wantValue: 8,
		},
		"WithFieldType-invalid-0": {
			option:        option.WithFieldType("typeId", 0),
			wantErrTarget: "typeId",
			wantErrMsg:    "invalid typeId: must not be less than 1",
		},
		"WithInitialShift-zero": {
			option:    option.WithInitialShift(0),
			key:       option.ParamInitialShift.Value(),
			wantValue: 0,
		},
		"WithInitialShift-positive": {
			option:    option.WithInitialShift(7),
			key:       option.ParamInitialShift.Value(),
			wantValue: 7,
		},
		"WithInitialShift-negative": {
			option:    option.WithInitialShift(-3),
			key:       option.ParamInitialShift.Value(),
			wantValue: -3,
		},
		"WithInitialValueType-valid-1": {
			option:    option.WithInitialValueType("initialValueType", 1),
			key:       option.ParamInitialValueType.Value(),
			wantValue: 1,
		},
		"WithInitialValueType-valid-2": {
			option:    option.WithInitialValueType("initialValueType", 2),
			key:       option.ParamInitialValueType.Value(),
			wantValue: 2,
		},
		"WithInitialValueType-valid-3": {
			option:    option.WithInitialValueType("initialValueType", 3),
			key:       option.ParamInitialValueType.Value(),
			wantValue: 3,
		},
		"WithInitialValueType-valid-4": {
			option:    option.WithInitialValueType("initialValueType", 4),
			key:       option.ParamInitialValueType.Value(),
			wantValue: 4,
		},
		"WithInitialValueType-invalid-0": {
			option:        option.WithInitialValueType("initialValueType", 0),
			wantErrTarget: "initialValueType",
			wantErrMsg:    "invalid initialValueType: must not be less than 1",
		},
		"WithIssueID-valid-1": {
			option:    option.WithIssueID("issueId", 1),
			key:       option.ParamIssueID.Value(),
			wantValue: 1,
		},
		"WithIssueID-invalid-0": {
			option:        option.WithIssueID("issueId", 0),
			wantErrTarget: "issueId",
			wantErrMsg:    "invalid issueId: must not be less than 1",
		},
		"WithIssueTypeID-valid-1": {
			option:    option.WithIssueTypeID("issueTypeId", 1),
			key:       option.ParamIssueTypeID.Value(),
			wantValue: 1,
		},
		"WithIssueTypeID-invalid-0": {
			option:        option.WithIssueTypeID("issueTypeId", 0),
			wantErrTarget: "issueTypeId",
			wantErrMsg:    "invalid issueTypeId: must not be less than 1",
		},
		"WithMaxID-valid-1": {
			option:    option.WithMaxID("maxId", 1),
			key:       option.ParamMaxID.Value(),
			wantValue: 1,
		},
		"WithMaxID-valid-9999": {
			option:    option.WithMaxID("maxId", 9999),
			key:       option.ParamMaxID.Value(),
			wantValue: 9999,
		},
		"WithMaxID-invalid-0": {
			option:        option.WithMaxID("maxId", 0),
			wantErrTarget: "maxId",
			wantErrMsg:    "invalid maxId: must not be less than 1",
		},
		"WithMinID-valid-1": {
			option:    option.WithMinID("minId", 1),
			key:       option.ParamMinID.Value(),
			wantValue: 1,
		},
		"WithMinID-valid-9999": {
			option:    option.WithMinID("minId", 9999),
			key:       option.ParamMinID.Value(),
			wantValue: 9999,
		},
		"WithMinID-invalid-0": {
			option:        option.WithMinID("minId", 0),
			wantErrTarget: "minId",
			wantErrMsg:    "invalid minId: must not be less than 1",
		},
		"WithOffset-valid-0": {
			option:    option.WithOffset("offset", 0),
			key:       option.ParamOffset.Value(),
			wantValue: 0,
		},
		"WithOffset-valid-100": {
			option:    option.WithOffset("offset", 100),
			key:       option.ParamOffset.Value(),
			wantValue: 100,
		},
		"WithOffset-invalid-negative": {
			option:        option.WithOffset("offset", -1),
			wantErrTarget: "offset",
			wantErrMsg:    "invalid offset: must not be less than 0",
		},
		"WithParentChild-valid-0": {
			option:    option.WithParentChild("parentChild", 0),
			key:       option.ParamParentChild.Value(),
			wantValue: 0,
		},
		"WithParentChild-valid-4": {
			option:    option.WithParentChild("parentChild", 4),
			key:       option.ParamParentChild.Value(),
			wantValue: 4,
		},
		"WithParentChild-valid-5": {
			option:    option.WithParentChild("parentChild", 5),
			key:       option.ParamParentChild.Value(),
			wantValue: 5,
		},
		"WithParentChild-valid-10": {
			option:    option.WithParentChild("parentChild", 10),
			key:       option.ParamParentChild.Value(),
			wantValue: 10,
		},
		"WithParentChild-valid-11": {
			option:    option.WithParentChild("parentChild", 11),
			key:       option.ParamParentChild.Value(),
			wantValue: 11,
		},
		"WithParentChild-invalid-negative": {
			option:        option.WithParentChild("parentChild", -1),
			wantErrTarget: "parentChild",
			wantErrMsg:    "invalid parentChild: must not be less than 0",
		},
		"WithParentIssueID-valid-1": {
			option:    option.WithParentIssueID("parentIssueId", 1),
			key:       option.ParamParentIssueID.Value(),
			wantValue: 1,
		},
		"WithParentIssueID-invalid-0": {
			option:        option.WithParentIssueID("parentIssueId", 0),
			wantErrTarget: "parentIssueId",
			wantErrMsg:    "invalid parentIssueId: must not be less than 1",
		},
		"WithPriorityID-valid-1": {
			option:    option.WithPriorityID("priorityId", 1),
			key:       option.ParamPriorityID.Value(),
			wantValue: 1,
		},
		"WithPriorityID-invalid-0": {
			option:        option.WithPriorityID("priorityId", 0),
			wantErrTarget: "priorityId",
			wantErrMsg:    "invalid priorityId: must not be less than 1",
		},
		"WithPullRequestCommentID-valid-1": {
			option:    option.WithPullRequestCommentID("pullRequestCommentId", 1),
			key:       option.ParamPullRequestCommentID.Value(),
			wantValue: 1,
		},
		"WithPullRequestCommentID-invalid-0": {
			option:        option.WithPullRequestCommentID("pullRequestCommentId", 0),
			wantErrTarget: "pullRequestCommentId",
			wantErrMsg:    "invalid pullRequestCommentId: must not be less than 1",
		},
		"WithPullRequestID-valid-1": {
			option:    option.WithPullRequestID("pullRequestId", 1),
			key:       option.ParamPullRequestID.Value(),
			wantValue: 1,
		},
		"WithPullRequestID-invalid-0": {
			option:        option.WithPullRequestID("pullRequestId", 0),
			wantErrTarget: "pullRequestId",
			wantErrMsg:    "invalid pullRequestId: must not be less than 1",
		},
		"WithResolutionID-valid-1": {
			option:    option.WithResolutionID("resolutionId", 1),
			key:       option.ParamResolutionID.Value(),
			wantValue: 1,
		},
		"WithResolutionID-valid-0": {
			option:    option.WithResolutionID("resolutionId", 0),
			key:       option.ParamResolutionID.Value(),
			wantValue: 0,
		},
		"WithResolutionID-invalid-neg": {
			option:        option.WithResolutionID("resolutionId", -1),
			wantErrTarget: "resolutionId",
			wantErrMsg:    "invalid resolutionId: must not be less than 0",
		},
		"WithSenderID-valid-1": {
			option:    option.WithSenderID("senderId", 1),
			key:       option.ParamSenderID.Value(),
			wantValue: 1,
		},
		"WithSenderID-invalid-0": {
			option:        option.WithSenderID("senderId", 0),
			wantErrTarget: "senderId",
			wantErrMsg:    "invalid senderId: must not be less than 1",
		},
		"WithStatusID-valid-1": {
			option:    option.WithStatusID("statusId", 1),
			key:       option.ParamStatusID.Value(),
			wantValue: 1,
		},
		"WithStatusID-invalid-0": {
			option:        option.WithStatusID("statusId", 0),
			wantErrTarget: "statusId",
			wantErrMsg:    "invalid statusId: must not be less than 1",
		},
		"WithWikiID-valid-1": {
			option:    option.WithWikiID("wikiId", 1),
			key:       option.ParamWikiID.Value(),
			wantValue: 1,
		},
		"WithWikiID-invalid-0": {
			option:        option.WithWikiID("wikiId", 0),
			wantErrTarget: "wikiId",
			wantErrMsg:    "invalid wikiId: must not be less than 1",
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
			assert.Equal(t, strconv.Itoa(tc.wantValue), form.Get(tc.key))
		})
	}
}
