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

	o := &option.OptionService{}

	cases := map[string]struct {
		option        *option.APIParamOption
		key           string
		wantValue     string
		wantErrTarget string
		wantErrMsg    string
	}{
		"WithBase-empty": {
			option:        o.WithBase(""),
			key:           option.ParamBase.Value(),
			wantErrTarget: "base",
			wantErrMsg:    "invalid base: must not be empty",
		},
		"WithBase-whitespace": {
			option:        o.WithBase("   "),
			key:           option.ParamBase.Value(),
			wantErrTarget: "base",
			wantErrMsg:    "invalid base: must not be empty",
		},
		"WithBase-valid": {
			option:    o.WithBase("main"),
			key:       option.ParamBase.Value(),
			wantValue: "main",
		},
		"WithBranch-empty": {
			option:        o.WithBranch(""),
			key:           option.ParamBranch.Value(),
			wantErrTarget: "branch",
			wantErrMsg:    "invalid branch: must not be empty",
		},
		"WithBranch-whitespace": {
			option:        o.WithBranch("   "),
			key:           option.ParamBranch.Value(),
			wantErrTarget: "branch",
			wantErrMsg:    "invalid branch: must not be empty",
		},
		"WithBranch-valid": {
			option:    o.WithBranch("feature/foo"),
			key:       option.ParamBranch.Value(),
			wantValue: "feature/foo",
		},
		"WithColor-empty": {
			option:        o.WithColor(""),
			key:           option.ParamColor.Value(),
			wantErrTarget: "color",
			wantErrMsg:    "invalid color: must not be empty",
		},
		"WithColor-whitespace": {
			option:        o.WithColor("   "),
			key:           option.ParamColor.Value(),
			wantErrTarget: "color",
			wantErrMsg:    "invalid color: must not be empty",
		},
		"WithColor-valid": {
			option:    o.WithColor("#e30000"),
			key:       option.ParamColor.Value(),
			wantValue: "#e30000",
		},
		"WithComment-empty": {
			option:    o.WithComment(""),
			key:       option.ParamComment.Value(),
			wantValue: "",
		},
		"WithComment-valid": {
			option:    o.WithComment("looks good"),
			key:       option.ParamComment.Value(),
			wantValue: "looks good",
		},
		"WithContent-empty": {
			option:        o.WithContent(""),
			key:           option.ParamContent.Value(),
			wantErrTarget: "content",
			wantErrMsg:    "invalid content: must not be empty",
		},
		"WithContent-whitespace": {
			option:        o.WithContent("   "),
			key:           option.ParamContent.Value(),
			wantErrTarget: "content",
			wantErrMsg:    "invalid content: must not be empty",
		},
		"WithContent-valid": {
			option:    o.WithContent("Hello"),
			key:       option.ParamContent.Value(),
			wantValue: "Hello",
		},
		"WithDescription-empty": {
			option:    o.WithDescription(""),
			key:       option.ParamDescription.Value(),
			wantValue: "",
		},
		"WithDescription-non-empty": {
			option:    o.WithDescription("desc"),
			key:       option.ParamDescription.Value(),
			wantValue: "desc",
		},
		"WithHookURL-empty": {
			option:        o.WithHookURL(""),
			key:           option.ParamHookURL.Value(),
			wantErrTarget: "hookUrl",
			wantErrMsg:    "invalid hookUrl: must not be empty",
		},
		"WithHookURL-whitespace": {
			option:        o.WithHookURL("   "),
			key:           option.ParamHookURL.Value(),
			wantErrTarget: "hookUrl",
			wantErrMsg:    "invalid hookUrl: must not be empty",
		},
		"WithHookURL-valid": {
			option:    o.WithHookURL("https://example.com/webhook"),
			key:       option.ParamHookURL.Value(),
			wantValue: "https://example.com/webhook",
		},
		"WithKey-empty": {
			option:        o.WithKey(""),
			key:           option.ParamKey.Value(),
			wantErrTarget: "key",
			wantErrMsg:    "invalid key: must not be empty",
		},
		"WithKey-whitespace": {
			option:        o.WithKey("   "),
			key:           option.ParamKey.Value(),
			wantErrTarget: "key",
			wantErrMsg:    "invalid key: must not be empty",
		},
		"WithKey-valid": {
			option:    o.WithKey("ABC"),
			key:       option.ParamKey.Value(),
			wantValue: "ABC",
		},
		"WithKeyword-empty": {
			option:    o.WithKeyword(""),
			key:       option.ParamKeyword.Value(),
			wantValue: "",
		},
		"WithKeyword-non-empty": {
			option:    o.WithKeyword("backlog"),
			key:       option.ParamKeyword.Value(),
			wantValue: "backlog",
		},
		"WithName-empty": {
			option:        o.WithName(""),
			key:           option.ParamName.Value(),
			wantErrTarget: "name",
			wantErrMsg:    "invalid name: must not be empty",
		},
		"WithName-whitespace": {
			option:        o.WithName("   "),
			key:           option.ParamName.Value(),
			wantErrTarget: "name",
			wantErrMsg:    "invalid name: must not be empty",
		},
		"WithName-valid": {
			option:    o.WithName("testname"),
			key:       option.ParamName.Value(),
			wantValue: "testname",
		},
		"WithSummary-empty": {
			option:        o.WithSummary(""),
			key:           option.ParamSummary.Value(),
			wantErrTarget: "summary",
			wantErrMsg:    "invalid summary: must not be empty",
		},
		"WithSummary-whitespace": {
			option:        o.WithSummary("   "),
			key:           option.ParamSummary.Value(),
			wantErrTarget: "summary",
			wantErrMsg:    "invalid summary: must not be empty",
		},
		"WithSummary-valid": {
			option:    o.WithSummary("summary"),
			key:       option.ParamSummary.Value(),
			wantValue: "summary",
		},
		"WithTemplateDescription-empty": {
			option:    o.WithTemplateDescription(""),
			key:       option.ParamTemplateDescription.Value(),
			wantValue: "",
		},
		"WithTemplateDescription-non-empty": {
			option:    o.WithTemplateDescription("default description"),
			key:       option.ParamTemplateDescription.Value(),
			wantValue: "default description",
		},
		"WithTemplateSummary-empty": {
			option:    o.WithTemplateSummary(""),
			key:       option.ParamTemplateSummary.Value(),
			wantValue: "",
		},
		"WithTemplateSummary-non-empty": {
			option:    o.WithTemplateSummary("default summary"),
			key:       option.ParamTemplateSummary.Value(),
			wantValue: "default summary",
		},
		"WithUnit-empty": {
			option:    o.WithUnit(""),
			key:       option.ParamUnit.Value(),
			wantValue: "",
		},
		"WithUnit-valid": {
			option:    o.WithUnit("kg"),
			key:       option.ParamUnit.Value(),
			wantValue: "kg",
		},
		"WithNote-empty": {
			option:    o.WithNote(""),
			key:       option.ParamNote.Value(),
			wantValue: "",
		},
		"WithNote-non-empty": {
			option:    o.WithNote("check later"),
			key:       option.ParamNote.Value(),
			wantValue: "check later",
		},
		"WithOrder-asc": {
			option:    o.WithOrder("asc"),
			key:       option.ParamOrder.Value(),
			wantValue: "asc",
		},
		"WithOrder-desc": {
			option:    o.WithOrder("desc"),
			key:       option.ParamOrder.Value(),
			wantValue: "desc",
		},
		"WithOrder-empty": {
			option:        o.WithOrder(""),
			key:           option.ParamOrder.Value(),
			wantErrTarget: "order",
			wantErrMsg:    "invalid order: must not be empty",
		},
		"WithOrder-unknown": {
			option:    o.WithOrder("unknown"),
			key:       option.ParamOrder.Value(),
			wantValue: "unknown",
		},
		"WithTextFormattingRule-invalid-empty": {
			option:        o.WithTextFormattingRule(""),
			key:           option.ParamTextFormattingRule.Value(),
			wantErrTarget: "textFormattingRule",
			wantErrMsg:    "invalid textFormattingRule: must not be empty",
		},
		"WithTextFormattingRule-valid-backlog": {
			option:    o.WithTextFormattingRule("backlog"),
			key:       option.ParamTextFormattingRule.Value(),
			wantValue: "backlog",
		},
		"WithTextFormattingRule-valid-markdown": {
			option:    o.WithTextFormattingRule("markdown"),
			key:       option.ParamTextFormattingRule.Value(),
			wantValue: "markdown",
		},
		"WithTextFormattingRule-unknown": {
			option:    o.WithTextFormattingRule("unknown"),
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

				opt := o.WithIssueSort(tc.sort)
				q := url.Values{}
				ve := opt.Check()
				if tc.wantErrMsg != "" {
					if assert.NotNil(t, ve) {
						assert.Equal(t, option.ParamSort.Value(), ve.Target())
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

				opt := o.WithWatchingSort(tc.sort)
				q := url.Values{}
				ve := opt.Check()
				if tc.wantErrMsg != "" {
					if assert.NotNil(t, ve) {
						assert.Equal(t, option.ParamSort.Value(), ve.Target())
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
