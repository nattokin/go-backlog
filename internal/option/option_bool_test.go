package option_test

import (
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_bool(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option    *option.Option
		key       string
		wantValue bool
	}{
		"WithAddLast-false": {
			option:    option.WithAddLast(false),
			key:       option.ParamAddLast.Value(),
			wantValue: false,
		},
		"WithAddLast-true": {
			option:    option.WithAddLast(true),
			key:       option.ParamAddLast.Value(),
			wantValue: true,
		},
		"WithAll-false": {
			option:    option.WithAll(false),
			key:       option.ParamAll.Value(),
			wantValue: false,
		},
		"WithAll-true": {
			option:    option.WithAll(true),
			key:       option.ParamAll.Value(),
			wantValue: true,
		},
		"WithAllEvent-false": {
			option:    option.WithAllEvent(false),
			key:       option.ParamAllEvent.Value(),
			wantValue: false,
		},
		"WithAllEvent-true": {
			option:    option.WithAllEvent(true),
			key:       option.ParamAllEvent.Value(),
			wantValue: true,
		},
		"WithAllowAddItem-false": {
			option:    option.WithAllowAddItem(false),
			key:       option.ParamAllowAddItem.Value(),
			wantValue: false,
		},
		"WithAllowAddItem-true": {
			option:    option.WithAllowAddItem(true),
			key:       option.ParamAllowAddItem.Value(),
			wantValue: true,
		},
		"WithAllowInput-false": {
			option:    option.WithAllowInput(false),
			key:       option.ParamAllowInput.Value(),
			wantValue: false,
		},
		"WithAllowInput-true": {
			option:    option.WithAllowInput(true),
			key:       option.ParamAllowInput.Value(),
			wantValue: true,
		},
		"WithAlreadyRead-false": {
			option:    option.WithAlreadyRead(false),
			key:       option.ParamAlreadyRead.Value(),
			wantValue: false,
		},
		"WithAlreadyRead-true": {
			option:    option.WithAlreadyRead(true),
			key:       option.ParamAlreadyRead.Value(),
			wantValue: true,
		},
		"WithArchived-false": {
			option:    option.WithArchived(false),
			key:       option.ParamArchived.Value(),
			wantValue: false,
		},
		"WithArchived-true": {
			option:    option.WithArchived(true),
			key:       option.ParamArchived.Value(),
			wantValue: true,
		},
		"WithAttachment-false": {
			option:    option.WithAttachment(false),
			key:       option.ParamAttachment.Value(),
			wantValue: false,
		},
		"WithAttachment-true": {
			option:    option.WithAttachment(true),
			key:       option.ParamAttachment.Value(),
			wantValue: true,
		},
		"WithChartEnabled-false": {
			option:    option.WithChartEnabled(false),
			key:       option.ParamChartEnabled.Value(),
			wantValue: false,
		},
		"WithChartEnabled-true": {
			option:    option.WithChartEnabled(true),
			key:       option.ParamChartEnabled.Value(),
			wantValue: true,
		},
		"WithExcludeGroupMembers-false": {
			option:    option.WithExcludeGroupMembers(false),
			key:       option.ParamExcludeGroupMembers.Value(),
			wantValue: false,
		},
		"WithExcludeGroupMembers-true": {
			option:    option.WithExcludeGroupMembers(true),
			key:       option.ParamExcludeGroupMembers.Value(),
			wantValue: true,
		},
		"WithGrandchildIssueEnabled-false": {
			option:    option.WithGrandchildIssueEnabled(false),
			key:       option.ParamGrandchildIssueEnabled.Value(),
			wantValue: false,
		},
		"WithGrandchildIssueEnabled-true": {
			option:    option.WithGrandchildIssueEnabled(true),
			key:       option.ParamGrandchildIssueEnabled.Value(),
			wantValue: true,
		},
		"WithHasDueDate-false": {
			option:    option.WithHasDueDate(false),
			key:       option.ParamHasDueDate.Value(),
			wantValue: false,
		},
		"WithHasDueDate-true": {
			option:    option.WithHasDueDate(true),
			key:       option.ParamHasDueDate.Value(),
			wantValue: true,
		},
		"WithMailNotify-false": {
			option:    option.WithMailNotify(false),
			key:       option.ParamMailNotify.Value(),
			wantValue: false,
		},
		"WithMailNotify-true": {
			option:    option.WithMailNotify(true),
			key:       option.ParamMailNotify.Value(),
			wantValue: true,
		},
		"WithProjectLeaderCanEditProjectLeader-false": {
			option:    option.WithProjectLeaderCanEditProjectLeader(false),
			key:       option.ParamProjectLeaderCanEditProjectLeader.Value(),
			wantValue: false,
		},
		"WithProjectLeaderCanEditProjectLeader-true": {
			option:    option.WithProjectLeaderCanEditProjectLeader(true),
			key:       option.ParamProjectLeaderCanEditProjectLeader.Value(),
			wantValue: true,
		},
		"WithRequired-false": {
			option:    option.WithRequired(false),
			key:       option.ParamRequired.Value(),
			wantValue: false,
		},
		"WithRequired-true": {
			option:    option.WithRequired(true),
			key:       option.ParamRequired.Value(),
			wantValue: true,
		},
		"WithResourceAlreadyRead-false": {
			option:    option.WithResourceAlreadyRead(false),
			key:       option.ParamResourceAlreadyRead.Value(),
			wantValue: false,
		},
		"WithResourceAlreadyRead-true": {
			option:    option.WithResourceAlreadyRead(true),
			key:       option.ParamResourceAlreadyRead.Value(),
			wantValue: true,
		},
		"WithSharedFile-false": {
			option:    option.WithSharedFile(false),
			key:       option.ParamSharedFile.Value(),
			wantValue: false,
		},
		"WithSharedFile-true": {
			option:    option.WithSharedFile(true),
			key:       option.ParamSharedFile.Value(),
			wantValue: true,
		},
		"WithSubtaskingEnabled-false": {
			option:    option.WithSubtaskingEnabled(false),
			key:       option.ParamSubtaskingEnabled.Value(),
			wantValue: false,
		},
		"WithSubtaskingEnabled-true": {
			option:    option.WithSubtaskingEnabled(true),
			key:       option.ParamSubtaskingEnabled.Value(),
			wantValue: true,
		},
		"WithUseDevAttributes-false": {
			option:    option.WithUseDevAttributes(false),
			key:       option.ParamUseDevAttributes.Value(),
			wantValue: false,
		},
		"WithUseDevAttributes-true": {
			option:    option.WithUseDevAttributes(true),
			key:       option.ParamUseDevAttributes.Value(),
			wantValue: true,
		},
		"WithUseDocument-false": {
			option:    option.WithUseDocument(false),
			key:       option.ParamUseDocument.Value(),
			wantValue: false,
		},
		"WithUseDocument-true": {
			option:    option.WithUseDocument(true),
			key:       option.ParamUseDocument.Value(),
			wantValue: true,
		},
		"WithUseFileSharing-false": {
			option:    option.WithUseFileSharing(false),
			key:       option.ParamUseFileSharing.Value(),
			wantValue: false,
		},
		"WithUseFileSharing-true": {
			option:    option.WithUseFileSharing(true),
			key:       option.ParamUseFileSharing.Value(),
			wantValue: true,
		},
		"WithUseGit-false": {
			option:    option.WithUseGit(false),
			key:       option.ParamUseGit.Value(),
			wantValue: false,
		},
		"WithUseGit-true": {
			option:    option.WithUseGit(true),
			key:       option.ParamUseGit.Value(),
			wantValue: true,
		},
		"WithUseOriginalImageSizeAtWiki-false": {
			option:    option.WithUseOriginalImageSizeAtWiki(false),
			key:       option.ParamUseOriginalImageSizeAtWiki.Value(),
			wantValue: false,
		},
		"WithUseOriginalImageSizeAtWiki-true": {
			option:    option.WithUseOriginalImageSizeAtWiki(true),
			key:       option.ParamUseOriginalImageSizeAtWiki.Value(),
			wantValue: true,
		},
		"WithUseResolvedForChart-false": {
			option:    option.WithUseResolvedForChart(false),
			key:       option.ParamUseResolvedForChart.Value(),
			wantValue: false,
		},
		"WithUseResolvedForChart-true": {
			option:    option.WithUseResolvedForChart(true),
			key:       option.ParamUseResolvedForChart.Value(),
			wantValue: true,
		},
		"WithUseWiki-false": {
			option:    option.WithUseWiki(false),
			key:       option.ParamUseWiki.Value(),
			wantValue: false,
		},
		"WithUseWiki-true": {
			option:    option.WithUseWiki(true),
			key:       option.ParamUseWiki.Value(),
			wantValue: true,
		},
		"WithUseWikiTreeView-false": {
			option:    option.WithUseWikiTreeView(false),
			key:       option.ParamUseWikiTreeView.Value(),
			wantValue: false,
		},
		"WithUseWikiTreeView-true": {
			option:    option.WithUseWikiTreeView(true),
			key:       option.ParamUseWikiTreeView.Value(),
			wantValue: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			form := url.Values{}
			require.Nil(t, tc.option.Check())
			require.NoError(t, tc.option.Set(form))
			assert.Equal(t, strconv.FormatBool(tc.wantValue), form.Get(tc.key))
		})
	}
}
