package option_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_string(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option        *option.Option
		key           string
		wantValue     string
		wantErrTarget string
		wantErrMsg    string
	}{
		"WithBase-empty": {
			option:        option.WithBase("base", ""),
			key:           option.ParamBase.Value(),
			wantErrTarget: "base",
			wantErrMsg:    "invalid base: must not be empty",
		},
		"WithBase-whitespace": {
			option:        option.WithBase("base", "   "),
			key:           option.ParamBase.Value(),
			wantErrTarget: "base",
			wantErrMsg:    "invalid base: must not be empty",
		},
		"WithBase-valid": {
			option:    option.WithBase("base", "main"),
			key:       option.ParamBase.Value(),
			wantValue: "main",
		},
		"WithBranch-empty": {
			option:        option.WithBranch("branch", ""),
			key:           option.ParamBranch.Value(),
			wantErrTarget: "branch",
			wantErrMsg:    "invalid branch: must not be empty",
		},
		"WithBranch-whitespace": {
			option:        option.WithBranch("branch", "   "),
			key:           option.ParamBranch.Value(),
			wantErrTarget: "branch",
			wantErrMsg:    "invalid branch: must not be empty",
		},
		"WithBranch-valid": {
			option:    option.WithBranch("branch", "feature/foo"),
			key:       option.ParamBranch.Value(),
			wantValue: "feature/foo",
		},
		"WithColor-empty": {
			option:        option.WithColor("color", ""),
			key:           option.ParamColor.Value(),
			wantErrTarget: "color",
			wantErrMsg:    "invalid color: must not be empty",
		},
		"WithColor-whitespace": {
			option:        option.WithColor("color", "   "),
			key:           option.ParamColor.Value(),
			wantErrTarget: "color",
			wantErrMsg:    "invalid color: must not be empty",
		},
		"WithColor-valid": {
			option:    option.WithColor("color", "#e30000"),
			key:       option.ParamColor.Value(),
			wantValue: "#e30000",
		},
		"WithComment-empty": {
			option:    option.WithComment(""),
			key:       option.ParamComment.Value(),
			wantValue: "",
		},
		"WithComment-valid": {
			option:    option.WithComment("looks good"),
			key:       option.ParamComment.Value(),
			wantValue: "looks good",
		},
		"WithContent-empty": {
			option:        option.WithContent("content", ""),
			key:           option.ParamContent.Value(),
			wantErrTarget: "content",
			wantErrMsg:    "invalid content: must not be empty",
		},
		"WithContent-whitespace": {
			option:        option.WithContent("content", "   "),
			key:           option.ParamContent.Value(),
			wantErrTarget: "content",
			wantErrMsg:    "invalid content: must not be empty",
		},
		"WithContent-valid": {
			option:    option.WithContent("content", "Hello"),
			key:       option.ParamContent.Value(),
			wantValue: "Hello",
		},
		"WithDescription-empty": {
			option:    option.WithDescription(""),
			key:       option.ParamDescription.Value(),
			wantValue: "",
		},
		"WithDescription-non-empty": {
			option:    option.WithDescription("desc"),
			key:       option.ParamDescription.Value(),
			wantValue: "desc",
		},
		"WithEmoji-empty": {
			option:        option.WithEmoji("emoji", ""),
			key:           option.ParamEmoji.Value(),
			wantErrTarget: "emoji",
			wantErrMsg:    "invalid emoji: must not be empty",
		},
		"WithEmoji-non-empty": {
			option:    option.WithEmoji("emoji", "📝"),
			key:       option.ParamEmoji.Value(),
			wantValue: "📝",
		},
		"WithHookURL-empty": {
			option:        option.WithHookURL("hookUrl", ""),
			key:           option.ParamHookURL.Value(),
			wantErrTarget: "hookUrl",
			wantErrMsg:    "invalid hookUrl: must not be empty",
		},
		"WithHookURL-whitespace": {
			option:        option.WithHookURL("hookUrl", "   "),
			key:           option.ParamHookURL.Value(),
			wantErrTarget: "hookUrl",
			wantErrMsg:    "invalid hookUrl: must not be empty",
		},
		"WithHookURL-valid": {
			option:    option.WithHookURL("hookUrl", "https://example.com/webhook"),
			key:       option.ParamHookURL.Value(),
			wantValue: "https://example.com/webhook",
		},
		"WithKey-empty": {
			option:        option.WithKey("key", ""),
			key:           option.ParamKey.Value(),
			wantErrTarget: "key",
			wantErrMsg:    "invalid key: must not be empty",
		},
		"WithKey-whitespace": {
			option:        option.WithKey("key", "   "),
			key:           option.ParamKey.Value(),
			wantErrTarget: "key",
			wantErrMsg:    "invalid key: must not be empty",
		},
		"WithKey-valid": {
			option:    option.WithKey("key", "ABC"),
			key:       option.ParamKey.Value(),
			wantValue: "ABC",
		},
		"WithKeyword-empty": {
			option:    option.WithKeyword(""),
			key:       option.ParamKeyword.Value(),
			wantValue: "",
		},
		"WithKeyword-non-empty": {
			option:    option.WithKeyword("backlog"),
			key:       option.ParamKeyword.Value(),
			wantValue: "backlog",
		},
		"WithName-empty": {
			option:        option.WithName("name", ""),
			key:           option.ParamName.Value(),
			wantErrTarget: "name",
			wantErrMsg:    "invalid name: must not be empty",
		},
		"WithName-whitespace": {
			option:        option.WithName("name", "   "),
			key:           option.ParamName.Value(),
			wantErrTarget: "name",
			wantErrMsg:    "invalid name: must not be empty",
		},
		"WithName-valid": {
			option:    option.WithName("name", "testname"),
			key:       option.ParamName.Value(),
			wantValue: "testname",
		},
		"WithParentID-empty": {
			option:        option.WithParentID("parentID", ""),
			key:           option.ParamParentID.Value(),
			wantErrTarget: "parentID",
			wantErrMsg:    "invalid parentID: must not be empty",
		},
		"WithParentID-whitespace": {
			option:        option.WithParentID("parentID", "   "),
			key:           option.ParamParentID.Value(),
			wantErrTarget: "parentID",
			wantErrMsg:    "invalid parentID: must not be empty",
		},
		"WithParentID-valid": {
			option:    option.WithParentID("parentID", "0193b335c62173de9547bab5dd0b5324"),
			key:       option.ParamParentID.Value(),
			wantValue: "0193b335c62173de9547bab5dd0b5324",
		},
		"WithSpaceNotificationContent-empty": {
			option:    option.WithSpaceNotificationContent(""),
			key:       option.ParamContent.Value(),
			wantValue: "",
		},
		"WithSpaceNotificationContent-valid": {
			option:    option.WithSpaceNotificationContent("Hello"),
			key:       option.ParamContent.Value(),
			wantValue: "Hello",
		},
		"WithSummary-empty": {
			option:        option.WithSummary("summary", ""),
			key:           option.ParamSummary.Value(),
			wantErrTarget: "summary",
			wantErrMsg:    "invalid summary: must not be empty",
		},
		"WithSummary-whitespace": {
			option:        option.WithSummary("summary", "   "),
			key:           option.ParamSummary.Value(),
			wantErrTarget: "summary",
			wantErrMsg:    "invalid summary: must not be empty",
		},
		"WithSummary-valid": {
			option:    option.WithSummary("summary", "summary"),
			key:       option.ParamSummary.Value(),
			wantValue: "summary",
		},
		"WithTemplateDescription-empty": {
			option:        option.WithTemplateDescription("description", ""),
			key:           option.ParamTemplateDescription.Value(),
			wantErrTarget: "description",
			wantErrMsg:    "invalid description: must not be empty",
		},
		"WithTemplateDescription-non-empty": {
			option:    option.WithTemplateDescription("description", "default description"),
			key:       option.ParamTemplateDescription.Value(),
			wantValue: "default description",
		},
		"WithTemplateSummary-empty": {
			option:        option.WithTemplateSummary("summary", ""),
			key:           option.ParamTemplateSummary.Value(),
			wantErrTarget: "summary",
			wantErrMsg:    "invalid summary: must not be empty",
		},
		"WithTemplateSummary-non-empty": {
			option:    option.WithTemplateSummary("summary", "default summary"),
			key:       option.ParamTemplateSummary.Value(),
			wantValue: "default summary",
		},
		"WithTitle-empty": {
			option:    option.WithTitle(""),
			key:       option.ParamTitle.Value(),
			wantValue: "",
		},
		"WithTitle-non-empty": {
			option:    option.WithTitle("title"),
			key:       option.ParamTitle.Value(),
			wantValue: "title",
		},
		"WithUnit-empty": {
			option:    option.WithUnit(""),
			key:       option.ParamUnit.Value(),
			wantValue: "",
		},
		"WithUnit-valid": {
			option:    option.WithUnit("kg"),
			key:       option.ParamUnit.Value(),
			wantValue: "kg",
		},
		"WithNote-empty": {
			option:    option.WithNote(""),
			key:       option.ParamNote.Value(),
			wantValue: "",
		},
		"WithNote-non-empty": {
			option:    option.WithNote("check later"),
			key:       option.ParamNote.Value(),
			wantValue: "check later",
		},
		"WithOrder-asc": {
			option:    option.WithOrder("order", "asc"),
			key:       option.ParamOrder.Value(),
			wantValue: "asc",
		},
		"WithOrder-desc": {
			option:    option.WithOrder("order", "desc"),
			key:       option.ParamOrder.Value(),
			wantValue: "desc",
		},
		"WithOrder-empty": {
			option:        option.WithOrder("order", ""),
			key:           option.ParamOrder.Value(),
			wantErrTarget: "order",
			wantErrMsg:    "invalid order: must not be empty",
		},
		"WithOrder-unknown": {
			option:    option.WithOrder("order", "unknown"),
			key:       option.ParamOrder.Value(),
			wantValue: "unknown",
		},
		"WithTextFormattingRule-invalid-empty": {
			option:        option.WithTextFormattingRule("textFormattingRule", ""),
			key:           option.ParamTextFormattingRule.Value(),
			wantErrTarget: "textFormattingRule",
			wantErrMsg:    "invalid textFormattingRule: must not be empty",
		},
		"WithTextFormattingRule-valid-backlog": {
			option:    option.WithTextFormattingRule("textFormattingRule", "backlog"),
			key:       option.ParamTextFormattingRule.Value(),
			wantValue: "backlog",
		},
		"WithTextFormattingRule-valid-markdown": {
			option:    option.WithTextFormattingRule("textFormattingRule", "markdown"),
			key:       option.ParamTextFormattingRule.Value(),
			wantValue: "markdown",
		},
		"WithTextFormattingRule-unknown": {
			option:    option.WithTextFormattingRule("textFormattingRule", "unknown"),
			key:       option.ParamTextFormattingRule.Value(),
			wantValue: "unknown",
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
			assert.Equal(t, tc.wantValue, form.Get(tc.key))
		})
	}

	// --- IssueSort option ---------------------------------------------------------
	t.Run("WithIssueSort", func(t *testing.T) {
		cases := map[string]struct {
			sort       string
			wantErrMsg string
		}{
			"actualHours":    {sort: "actualHours"},
			"assignee":       {sort: "assignee"},
			"attachment":     {sort: "attachment"},
			"category":       {sort: "category"},
			"childIssue":     {sort: "childIssue"},
			"created":        {sort: "created"},
			"createdUser":    {sort: "createdUser"},
			"dueDate":        {sort: "dueDate"},
			"estimatedHours": {sort: "estimatedHours"},
			"issueType":      {sort: "issueType"},
			"milestone":      {sort: "milestone"},
			"priority":       {sort: "priority"},
			"sharedFile":     {sort: "sharedFile"},
			"startDate":      {sort: "startDate"},
			"status":         {sort: "status"},
			"summary":        {sort: "summary"},
			"updated":        {sort: "updated"},
			"updatedUser":    {sort: "updatedUser"},
			"version":        {sort: "version"},

			"unknown": {sort: "unknown"},

			"empty": {sort: "", wantErrMsg: "invalid sort: must not be empty"},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				opt := option.WithIssueSort("sort", tc.sort)
				q := url.Values{}
				ve := opt.Check()
				if tc.wantErrMsg != "" {
					if assert.NotNil(t, ve) {
						assert.Equal(t, "sort", ve.Target())
						assert.Equal(t, tc.wantErrMsg, ve.Message())
					}
					return
				}
				require.Nil(t, ve)
				require.NoError(t, opt.Set(q))
				assert.Equal(t, tc.sort, q.Get(option.ParamSort.Value()))
			})
		}
	})

	// --- DocumentSort option ------------------------------------------------------
	t.Run("WithDocumentSort", func(t *testing.T) {
		cases := map[string]struct {
			sort       string
			wantErrMsg string
		}{
			"score":   {sort: "score"},
			"title":   {sort: "title"},
			"created": {sort: "created"},
			"updated": {sort: "updated"},

			"unknown": {sort: "unknown"},

			"empty": {sort: "", wantErrMsg: "invalid sort: must not be empty"},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				opt := option.WithDocumentSort("sort", tc.sort)
				q := url.Values{}
				ve := opt.Check()
				if tc.wantErrMsg != "" {
					if assert.NotNil(t, ve) {
						assert.Equal(t, "sort", ve.Target())
						assert.Equal(t, tc.wantErrMsg, ve.Message())
					}
					return
				}
				require.Nil(t, ve)
				require.NoError(t, opt.Set(q))
				assert.Equal(t, tc.sort, q.Get(option.ParamSort.Value()))
			})
		}
	})

	// --- WatchingSort option ------------------------------------------------------
	t.Run("WithWatchingSort", func(t *testing.T) {
		cases := map[string]struct {
			sort       string
			wantErrMsg string
		}{
			"created":      {sort: "created"},
			"issueUpdated": {sort: "issueUpdated"},
			"updated":      {sort: "updated"},

			"unknown": {sort: "unknown"},

			"empty": {sort: "", wantErrMsg: "invalid sort: must not be empty"},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				opt := option.WithWatchingSort("sort", tc.sort)
				q := url.Values{}
				ve := opt.Check()
				if tc.wantErrMsg != "" {
					if assert.NotNil(t, ve) {
						assert.Equal(t, "sort", ve.Target())
						assert.Equal(t, tc.wantErrMsg, ve.Message())
					}
					return
				}
				require.Nil(t, ve)
				require.NoError(t, opt.Set(q))
				assert.Equal(t, tc.sort, q.Get(option.ParamSort.Value()))
			})
		}
	})
}
