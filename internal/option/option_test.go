package option_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

// TestParamType_Value pins every Param* constant to the literal
// parameter name documented in the Backlog API, every Clear* constant to
// the parameter with an empty value, and every Filter* constant to the name of
// the type, which is never sent. Other tests usually compare
// against option.ParamXxx.Value(), which cannot catch a constant whose value
// is wrong; this table is the single place where the literal values are checked.
func TestParamType_Value(t *testing.T) {
	t.Parallel()

	want := map[option.ParamType]string{
		option.ParamActivityTypeIDs:                   "activityTypeId[]",
		option.ParamActualHours:                       "actualHours",
		option.ParamAlreadyRead:                       "alreadyRead",
		option.ParamAddLast:                           "addLast",
		option.ParamAll:                               "all",
		option.ParamAllEvent:                          "allEvent",
		option.ParamAllowAddItem:                      "allowAddItem",
		option.ParamAllowInput:                        "allowInput",
		option.ParamApplicableIssueTypeIDs:            "applicableIssueTypes[]",
		option.ParamArchived:                          "archived",
		option.ParamAssigneeID:                        "assigneeId",
		option.ParamAssigneeIDs:                       "assigneeId[]",
		option.ParamAttachment:                        "attachment",
		option.ParamAttachmentIDs:                     "attachmentId[]",
		option.ParamBase:                              "base",
		option.ParamBranch:                            "branch",
		option.ParamCategoryIDs:                       "categoryId[]",
		option.ParamChartEnabled:                      "chartEnabled",
		option.ParamColor:                             "color",
		option.ParamComment:                           "comment",
		option.ParamCommentID:                         "commentId",
		option.ParamContent:                           "content",
		option.ParamCount:                             "count",
		option.ParamCreatedSince:                      "createdSince",
		option.ParamCreatedUntil:                      "createdUntil",
		option.ParamCreatedUserIDs:                    "createdUserId[]",
		option.ParamCustomField:                       "customField",
		option.ParamDescription:                       "description",
		option.ParamDueDate:                           "dueDate",
		option.ParamDueDateSince:                      "dueDateSince",
		option.ParamDueDateUntil:                      "dueDateUntil",
		option.ParamEmoji:                             "emoji",
		option.ParamEstimatedHours:                    "estimatedHours",
		option.ParamExcludeGroupMembers:               "excludeGroupMembers",
		option.ParamExpand:                            "expand[]",
		option.ParamGrandchildIssueEnabled:            "grandchildIssueEnabled",
		option.ParamHasDueDate:                        "hasDueDate",
		option.ParamHookURL:                           "hookUrl",
		option.ParamIDs:                               "id[]",
		option.ParamInitialDate:                       "initialDate",
		option.ParamInitialShift:                      "initialShift",
		option.ParamInitialValue:                      "initialValue",
		option.ParamInitialValueType:                  "initialValueType",
		option.ParamIssueID:                           "issueId",
		option.ParamIssueIDs:                          "issueId[]",
		option.ParamIssueTypeID:                       "issueTypeId",
		option.ParamIssueTypeIDs:                      "issueTypeId[]",
		option.ParamItems:                             "items[]",
		option.ParamKey:                               "key",
		option.ParamKeyword:                           "keyword",
		option.ParamMailNotify:                        "mailNotify",
		option.ParamMax:                               "max",
		option.ParamMaxID:                             "maxId",
		option.ParamMilestoneIDs:                      "milestoneId[]",
		option.ParamMin:                               "min",
		option.ParamMinID:                             "minId",
		option.ParamName:                              "name",
		option.ParamNote:                              "note",
		option.ParamNotifiedUserIDs:                   "notifiedUserId[]",
		option.ParamOffset:                            "offset",
		option.ParamOrder:                             "order",
		option.ParamParentChild:                       "parentChild",
		option.ParamParentID:                          "parentId",
		option.ParamParentIssueID:                     "parentIssueId",
		option.ParamParentIssueIDs:                    "parentIssueId[]",
		option.ParamPriorityID:                        "priorityId",
		option.ParamPriorityIDs:                       "priorityId[]",
		option.ParamProjectIDs:                        "projectId[]",
		option.ParamProjectLeaderCanEditProjectLeader: "projectLeaderCanEditProjectLeader",
		option.ParamPullRequestCommentID:              "pullRequestCommentId",
		option.ParamPullRequestID:                     "pullRequestId",
		option.ParamReleaseDueDate:                    "releaseDueDate",
		option.ParamRequired:                          "required",
		option.ParamResolutionID:                      "resolutionId",
		option.ParamResolutionIDs:                     "resolutionId[]",
		option.ParamResourceAlreadyRead:               "resourceAlreadyRead",
		option.ParamSenderID:                          "senderId",
		option.ParamSharedFile:                        "sharedFile",
		option.ParamSince:                             "since",
		option.ParamSort:                              "sort",
		option.ParamStartDate:                         "startDate",
		option.ParamStartDateSince:                    "startDateSince",
		option.ParamStartDateUntil:                    "startDateUntil",
		option.ParamStatusID:                          "statusId",
		option.ParamStatusIDs:                         "statusId[]",
		option.ParamSubtaskingEnabled:                 "subtaskingEnabled",
		option.ParamSummary:                           "summary",
		option.ParamTemplateDescription:               "templateDescription",
		option.ParamTemplateSummary:                   "templateSummary",
		option.ParamTextFormattingRule:                "textFormattingRule",
		option.ParamTitle:                             "title",
		option.ParamTypeID:                            "typeId",
		option.ParamUnit:                              "unit",
		option.ParamUntil:                             "until",
		option.ParamUpdatedSince:                      "updatedSince",
		option.ParamUpdatedUntil:                      "updatedUntil",
		option.ParamUseDevAttributes:                  "useDevAttributes",
		option.ParamUseDocument:                       "useDocument",
		option.ParamUseFileSharing:                    "useFileSharing",
		option.ParamUseGit:                            "useGit",
		option.ParamUseOriginalImageSizeAtWiki:        "useOriginalImageSizeAtWiki",
		option.ParamUseResolvedForChart:               "useResolvedForChart",
		option.ParamUseWiki:                           "useWiki",
		option.ParamUseWikiTreeView:                   "useWikiTreeView",
		option.ParamVersionIDs:                        "versionId[]",
		option.ParamWebhookActivityTypeIDs:            "activityTypeIds[]",
		option.ParamWikiID:                            "wikiId",
		option.ClearActualHours:                       "_clearActualHours",
		option.ClearApplicableIssueTypeIDs:            "_clearApplicableIssueTypes",
		option.ClearAssigneeID:                        "_clearAssigneeId",
		option.ClearCategoryIDs:                       "_clearCategoryId",
		option.ClearCustomField:                       "_clearCustomField",
		option.ClearDueDate:                           "_clearDueDate",
		option.ClearEmoji:                             "_clearEmoji",
		option.ClearEstimatedHours:                    "_clearEstimatedHours",
		option.ClearIssueID:                           "_clearIssueId",
		option.ClearItems:                             "_clearItems",
		option.ClearMilestoneIDs:                      "_clearMilestoneId",
		option.ClearParentIssueID:                     "_clearParentIssueId",
		option.ClearReleaseDueDate:                    "_clearReleaseDueDate",
		option.ClearResolutionID:                      "_clearResolutionId",
		option.ClearStartDate:                         "_clearStartDate",
		option.ClearTemplateDescription:               "_clearTemplateDescription",
		option.ClearTemplateSummary:                   "_clearTemplateSummary",
		option.ClearVersionIDs:                        "_clearVersionId",
		option.FilterCustomField:                      "_filterCustomField",
	}

	for typ, value := range want {
		t.Run(value, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, value, typ.Value())
		})
	}

	t.Run("covers-all-constants", func(t *testing.T) {
		t.Parallel()

		got := declaredParamConstants(t)
		assert.Len(t, want, len(got), "every ParamType constant in option.go must be listed in this table")
	})
}

// declaredParamConstants returns the names of all ParamType constants
// declared in option.go, so that adding a constant without pinning it fails.
func declaredParamConstants(t *testing.T) []string {
	t.Helper()

	f, err := parser.ParseFile(token.NewFileSet(), "option.go", nil, 0)
	require.NoError(t, err)

	var names []string
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			ident, ok := vs.Type.(*ast.Ident)
			if !ok || ident.Name != "ParamType" {
				continue
			}
			for _, n := range vs.Names {
				names = append(names, n.Name)
			}
		}
	}
	return names
}

func TestOption_Key(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option  *option.Option
		wantKey string
	}{
		"Type-only": {
			option: &option.Option{
				Type: option.ParamKey,
			},
			wantKey: option.ParamKey.Value(),
		},
		"KeyFunc-overrides-Type": {
			option: &option.Option{
				Type:    option.ParamKey,
				KeyFunc: func() string { return "customKey" },
			},
			wantKey: "customKey",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}

func TestOption(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option      *option.Option
		expectPanic bool
	}{
		"SetFunc-nil": {
			option: &option.Option{
				Type:      option.ParamKey,
				CheckFunc: func() *validation.Error { return nil },
				SetFunc:   nil,
			},
			expectPanic: true,
		},
		"CheckFunc-nil": {
			option: &option.Option{
				Type:      option.ParamKey,
				CheckFunc: nil,
				SetFunc:   func(_ url.Values) error { return nil },
			},
			expectPanic: false,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			defer func() {
				r := recover()

				if tc.expectPanic && r == nil {
					t.Fatalf("expected panic")
				}

				if !tc.expectPanic && r != nil {
					t.Fatalf("unexpected panic: %v", r)
				}
			}()

			v := url.Values{}
			option.Apply(v, &option.CallConfig{}, []option.ParamType{option.ParamKey}, nil, tc.option)
		})
	}
}

func TestApply_nilCallConfig(t *testing.T) {
	t.Parallel()

	// Apply panics even when no option changes the config.
	assert.PanicsWithValue(t, "option: Apply called with a nil CallConfig", func() {
		_ = option.Apply(url.Values{}, nil, nil, nil)
	})
}

func TestApply(t *testing.T) {
	t.Parallel()

	// validTypes lists the keys accepted from opts. It deliberately excludes
	// the keys used for fixed (summary, description).
	validTypes := []option.ParamType{option.ParamKey, option.ParamName, option.ParamCustomField}

	ok := func(typ option.ParamType, val string) *option.Option {
		return &option.Option{
			Type:    typ,
			SetFunc: func(v url.Values) error { v.Set(typ.Value(), val); return nil },
		}
	}
	failCheck := func(typ option.ParamType) *option.Option {
		return &option.Option{
			Type:      typ,
			CheckFunc: func() *validation.Error { return validation.NewError(typ.Value(), "invalid") },
			SetFunc:   func(v url.Values) error { v.Set(typ.Value(), "x"); return nil },
		}
	}
	errSet := errors.New("set failed")
	failSet := func(typ option.ParamType) *option.Option {
		return &option.Option{
			Type:    typ,
			SetFunc: func(url.Values) error { return errSet },
		}
	}
	// untyped is an option without a type, such as a custom option that sends
	// a parameter the operation does not list.
	untyped := func(key, val string) *option.Option {
		return &option.Option{
			KeyFunc: func() string { return key },
			SetFunc: func(v url.Values) error { v.Set(key, val); return nil },
		}
	}
	// config is an option that sets only the CallConfig. Its ResponseFunc
	// writes name to the response header, to tell which option set it.
	config := func(name string) *option.Option {
		return &option.Option{
			SetFunc: func(url.Values) error { return nil },
			ConfigFunc: func(c *option.CallConfig) {
				c.ResponseFunc = func(r *http.Response) { r.Header.Set("X-Config", name) }
			},
		}
	}

	cases := map[string]struct {
		fixed []*option.Option
		opts  []*option.Option

		want                  url.Values
		wantConfig            string // the name of the config option whose ResponseFunc is set; empty for none
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-options": {
			want: url.Values{},
		},
		"success-opts-only": {
			opts: []*option.Option{ok(option.ParamKey, "KEY"), ok(option.ParamName, "name")},
			want: url.Values{"key": {"KEY"}, "name": {"name"}},
		},
		"success-fixed-only": {
			fixed: []*option.Option{ok(option.ParamSummary, "summary")},
			want:  url.Values{"summary": {"summary"}},
		},
		"success-fixed-and-opts": {
			fixed: []*option.Option{ok(option.ParamSummary, "summary"), ok(option.ParamDescription, "desc")},
			opts:  []*option.Option{ok(option.ParamKey, "KEY")},
			want:  url.Values{"summary": {"summary"}, "description": {"desc"}, "key": {"KEY"}},
		},

		"error-nil-option": {
			opts:        []*option.Option{nil},
			assertError: mock.ErrorAs[*option.InvalidError](),
		},
		"error-nil-option-second": {
			opts:        []*option.Option{ok(option.ParamKey, "KEY"), nil},
			assertError: mock.ErrorAs[*option.InvalidError](),
		},
		"error-nil-option-with-fixed": {
			fixed:       []*option.Option{ok(option.ParamSummary, "summary")},
			opts:        []*option.Option{nil},
			assertError: mock.ErrorAs[*option.InvalidError](),
		},
		"error-unsupported-type": {
			opts:        []*option.Option{ok(option.ParamOffset, "1")},
			assertError: mock.ErrorAs[*option.UnsupportedError](),
		},
		"error-unsupported-fixed-type": {
			fixed:       []*option.Option{ok(option.ParamSummary, "summary")},
			opts:        []*option.Option{ok(option.ParamSummary, "other")},
			assertError: mock.ErrorAs[*option.UnsupportedError](),
		},
		"error-unsupported-discards-validation-errors": {
			fixed:       []*option.Option{failCheck(option.ParamSummary)},
			opts:        []*option.Option{failCheck(option.ParamKey), ok(option.ParamSummary, "other")},
			assertError: mock.ErrorAs[*option.UnsupportedError](),
		},
		"error-unsupported-before-duplicate": {
			opts:        []*option.Option{ok(option.ParamKey, "a"), ok(option.ParamKey, "b"), ok(option.ParamOffset, "1")},
			assertError: mock.ErrorAs[*option.UnsupportedError](),
		},

		"error-duplicate": {
			opts:        []*option.Option{ok(option.ParamKey, "a"), ok(option.ParamName, "n"), ok(option.ParamKey, "b")},
			assertError: assertDuplicateKey("key"),
		},
		"error-duplicate-slice": {
			opts:        []*option.Option{option.WithCustomFieldItems(5, []int{1}), option.WithCustomFieldItems(5, []int{2})},
			assertError: assertDuplicateKey("customField_5"),
		},
		"error-duplicate-custom-field-same-id": {
			opts:        []*option.Option{option.WithCustomFieldText(5, "a"), option.WithCustomFieldDate(5, "2026-01-01")},
			assertError: assertDuplicateKey("customField_5"),
		},
		"error-duplicate-discards-validation-errors": {
			fixed:       []*option.Option{failCheck(option.ParamSummary)},
			opts:        []*option.Option{failCheck(option.ParamKey), failCheck(option.ParamKey)},
			assertError: assertDuplicateKey("key"),
		},
		"success-custom-field-different-keys": {
			opts: []*option.Option{
				option.WithCustomFieldText(5, "a"),
				option.WithCustomFieldText(6, "b"),
				option.WithCustomFieldItems(7, []int{1}),
				option.WithCustomFieldOtherValue(7, "other"),
			},
			want: url.Values{
				"customField_5":            {"a"},
				"customField_6":            {"b"},
				"customField_7":            {"1"},
				"customField_7_otherValue": {"other"},
			},
		},

		"error-validation-opt-single": {
			opts:                  []*option.Option{failCheck(option.ParamKey)},
			want:                  url.Values{},
			wantValidationTargets: []string{"key"},
		},
		"error-validation-opt-multiple": {
			opts:                  []*option.Option{failCheck(option.ParamKey), failCheck(option.ParamName)},
			want:                  url.Values{},
			wantValidationTargets: []string{"key", "name"},
		},
		"error-validation-fixed-before-opts": {
			fixed:                 []*option.Option{failCheck(option.ParamSummary), failCheck(option.ParamDescription)},
			opts:                  []*option.Option{failCheck(option.ParamKey)},
			want:                  url.Values{},
			wantValidationTargets: []string{"summary", "description", "key"},
		},
		"error-validation-nothing-written": {
			opts:                  []*option.Option{ok(option.ParamKey, "KEY"), failCheck(option.ParamName)},
			want:                  url.Values{},
			wantValidationTargets: []string{"name"},
		},
		"error-validation-fixed-not-set": {
			fixed:                 []*option.Option{ok(option.ParamSummary, "summary")},
			opts:                  []*option.Option{failCheck(option.ParamKey)},
			want:                  url.Values{},
			wantValidationTargets: []string{"key"},
		},

		"error-opt-set-failed": {
			opts:        []*option.Option{failSet(option.ParamKey)},
			assertError: mock.ErrorIs(errSet),
		},
		"error-fixed-set-failed": {
			fixed:       []*option.Option{failSet(option.ParamSummary)},
			assertError: mock.ErrorIs(errSet),
		},

		"success-untyped-not-checked-against-valid-types": {
			opts: []*option.Option{untyped("extra", "x"), ok(option.ParamKey, "KEY")},
			want: url.Values{"extra": {"x"}, "key": {"KEY"}},
		},
		"error-untyped-duplicate-key": {
			opts:        []*option.Option{untyped("extra", "x"), untyped("extra", "y")},
			assertError: assertDuplicateKey("extra"),
		},
		"success-config": {
			opts:       []*option.Option{ok(option.ParamKey, "KEY"), config("a")},
			want:       url.Values{"key": {"KEY"}},
			wantConfig: "a",
		},
		"success-config-fixed": {
			fixed:      []*option.Option{config("a")},
			want:       url.Values{},
			wantConfig: "a",
		},
		"success-config-empty-key-not-duplicate": {
			// Both are applied in order, so the second one is set.
			opts:       []*option.Option{config("a"), config("b")},
			want:       url.Values{},
			wantConfig: "b",
		},
		"error-config-not-applied-on-unsupported": {
			opts:        []*option.Option{config("a"), ok(option.ParamOffset, "1")},
			assertError: mock.ErrorAs[*option.UnsupportedError](),
		},
		"error-config-not-applied-on-validation-error": {
			opts:                  []*option.Option{config("a"), failCheck(option.ParamKey)},
			want:                  url.Values{},
			wantValidationTargets: []string{"key"},
		},
		"error-config-not-applied-on-set-error": {
			opts:        []*option.Option{config("a"), failSet(option.ParamKey)},
			assertError: mock.ErrorIs(errSet),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			v := url.Values{}
			var cfg option.CallConfig
			err := option.Apply(v, &cfg, validTypes, tc.fixed, tc.opts...)

			if tc.wantConfig == "" {
				assert.Nil(t, cfg.ResponseFunc)
			} else if assert.NotNil(t, cfg.ResponseFunc) {
				resp := &http.Response{Header: http.Header{}}
				cfg.ResponseFunc(resp)
				assert.Equal(t, tc.wantConfig, resp.Header.Get("X-Config"))
			}

			if tc.wantValidationTargets != nil {
				var ves validation.Errors
				require.ErrorAs(t, err, &ves)
				assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				assert.Equal(t, tc.want, v)
				return
			}
			if tc.assertError != nil {
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, v)
		})
	}
}

// TestMergeValidationErrors covers every branch of MergeValidationErrors
// directly, independent of any Apply call site. Some call sites
// (e.g. functions that build their options internally rather than
// accepting them from the caller) can never actually produce a fail-fast
// optErr in practice, so the fail-fast branch is only reachable through
// this direct test.
func TestApplyRequired(t *testing.T) {
	t.Parallel()

	validTypes := []option.ParamType{option.ParamName, option.ParamAttachmentIDs}
	config := &option.Option{
		SetFunc:    func(url.Values) error { return nil },
		ConfigFunc: func(*option.CallConfig) {},
	}

	cases := map[string]struct {
		opts []*option.Option

		want    url.Values
		wantErr string
	}{
		"parameter": {
			opts: []*option.Option{option.WithName("name", "a")},
			want: url.Values{"name": {"a"}},
		},
		"parameter-after-config": {
			opts: []*option.Option{config, option.WithName("name", "a")},
			want: url.Values{"name": {"a"}},
		},
		"error-config-only": {
			opts:    []*option.Option{config},
			wantErr: "invalid opt: must include an option that sets a parameter",
		},
		"error-empty-slice-only": {
			opts:    []*option.Option{option.WithAttachmentIDs("ids", nil)},
			wantErr: "invalid opt: must include an option that sets a parameter",
		},
		"error-invalid-option": {
			opts:    []*option.Option{option.WithName("name", "")},
			wantErr: "invalid name: must not be empty",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			form := url.Values{}
			err := option.ApplyRequired(form, &option.CallConfig{}, validTypes, tc.opts...)

			if tc.wantErr != "" {
				var ves validation.Errors
				require.ErrorAs(t, err, &ves)
				require.EqualError(t, err, tc.wantErr)
				assert.Empty(t, form)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, form)
		})
	}
}

func TestMergeValidationErrors(t *testing.T) {
	t.Parallel()

	fixedVe := validation.NewError("fixed", "fixed arg is invalid")
	optVe := validation.NewError("opt", "opt is invalid")
	failFastErr := option.NewInvalidError("nil option is not allowed")

	cases := map[string]struct {
		ves    validation.Errors
		optErr error

		wantNil               bool
		wantValidationTargets []string
		wantFailFastErr       error
	}{
		"no ves and no optErr": {
			ves:     nil,
			optErr:  nil,
			wantNil: true,
		},
		"ves only": {
			ves:                   validation.Errors{fixedVe},
			optErr:                nil,
			wantValidationTargets: []string{"fixed"},
		},
		"optErr ValidationErrors only": {
			ves:                   nil,
			optErr:                validation.Errors{optVe},
			wantValidationTargets: []string{"opt"},
		},
		"ves and optErr ValidationErrors are merged": {
			ves:                   validation.Errors{fixedVe},
			optErr:                validation.Errors{optVe},
			wantValidationTargets: []string{"fixed", "opt"},
		},
		"fail-fast optErr discards ves": {
			ves:             validation.Errors{fixedVe},
			optErr:          failFastErr,
			wantFailFastErr: failFastErr,
		},
		"fail-fast optErr with empty ves": {
			ves:             nil,
			optErr:          failFastErr,
			wantFailFastErr: failFastErr,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := option.MergeValidationErrors(tc.ves, tc.optErr)

			if tc.wantNil {
				assert.NoError(t, err)
				return
			}

			if tc.wantFailFastErr != nil {
				assert.Equal(t, tc.wantFailFastErr, err)
				var ves validation.Errors
				assert.NotErrorAs(t, err, &ves)
				return
			}

			var ves validation.Errors
			require.ErrorAs(t, err, &ves)
			assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
		})
	}
}

func TestUnsupportedError_Error_form(t *testing.T) {
	err := option.NewUnsupportedError(&option.Option{Type: option.ParamKey}, []option.ParamType{option.ParamName, option.ParamKey, option.ParamChartEnabled})
	assert.EqualError(t, err, `custom option: option of type "key" is not supported`)
}

func TestUnsupportedError_Error_query(t *testing.T) {
	err := option.NewUnsupportedError(&option.Option{Type: option.ParamActivityTypeIDs}, []option.ParamType{option.ParamAll, option.ParamArchived, option.ParamOrder})
	assert.EqualError(t, err, `custom option: option of type "activityTypeId[]" is not supported`)
}

func TestUnsupportedError_errorsAs(t *testing.T) {
	opt := &option.Option{Type: option.ParamActivityTypeIDs}
	err := option.NewUnsupportedError(opt, []option.ParamType{option.ParamAll, option.ParamArchived})
	wrapped := fmt.Errorf("wrap: %w", err)

	var target *option.UnsupportedError
	require.ErrorAs(t, wrapped, &target)
	assert.Same(t, opt, target.Option)
	assert.Equal(t, []option.ParamType{option.ParamAll, option.ParamArchived}, target.Supported)
}

func TestUnsupportedError_Error_withName(t *testing.T) {
	opt := (&option.Option{Type: option.ParamCount}).SetName("WithCount")
	err := option.NewUnsupportedError(opt, []option.ParamType{option.ParamKeyword})
	assert.EqualError(t, err, `WithCount: option is not supported`)
}

func TestDuplicateError_Error(t *testing.T) {
	t.Parallel()

	customField := func(name string) *option.Option {
		return (&option.Option{
			Type:    option.ParamCustomField,
			KeyFunc: func() string { return "customField_5" },
		}).SetName(name)
	}

	cases := map[string]struct {
		opts []*option.Option
		want string
	}{
		"no-names": {
			opts: []*option.Option{customField(""), customField("")},
			want: `custom option: option key "customField_5" is specified more than once`,
		},
		"one-name": {
			opts: []*option.Option{customField(""), customField("WithCustomFieldDate")},
			want: `custom option, WithCustomFieldDate: option key "customField_5" is specified more than once`,
		},
		"same-name-twice": {
			opts: []*option.Option{customField("WithCustomFieldDate"), customField("WithCustomFieldDate")},
			want: `WithCustomFieldDate: option is specified more than once (customField_5)`,
		},
		"different-names": {
			opts: []*option.Option{customField("WithCustomFieldText"), customField("WithCustomFieldDate")},
			want: `WithCustomFieldText, WithCustomFieldDate: option is specified more than once (customField_5)`,
		},
		"three-options": {
			opts: []*option.Option{customField("WithCustomFieldText"), customField("WithCustomFieldDate"), customField("WithCustomFieldNumeric")},
			want: `WithCustomFieldText, WithCustomFieldDate, WithCustomFieldNumeric: option is specified more than once (customField_5)`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := option.NewDuplicateError(tc.opts[0], tc.opts[1], tc.opts[2:]...)
			assert.Equal(t, tc.opts, err.Options)
			assert.Equal(t, "customField_5", err.Key())
			assert.EqualError(t, err, tc.want)
		})
	}
}

func TestDuplicateError_Error_notCustomField(t *testing.T) {
	t.Parallel()

	opt := (&option.Option{Type: option.ParamCount}).SetName("WithCount")
	err := option.NewDuplicateError(opt, opt)
	assert.EqualError(t, err, `WithCount: option is specified more than once`)
}

func TestOption_SetName(t *testing.T) {
	t.Parallel()

	opt := &option.Option{Type: option.ParamCount}
	assert.Empty(t, opt.Name())
	assert.Same(t, opt, opt.SetName("WithCount"))
	assert.Equal(t, "WithCount", opt.Name())
}

func TestOption_Check(t *testing.T) {
	t.Parallel()

	invalid := func() *validation.Error { return validation.Invalid("count", "must be between 1 and 100") }

	cases := map[string]struct {
		opt         *option.Option
		wantMessage string
	}{
		"without-name": {
			opt:         &option.Option{CheckFunc: invalid},
			wantMessage: "invalid count: must be between 1 and 100",
		},
		"with-name": {
			opt:         (&option.Option{CheckFunc: invalid}).SetName("WithCount"),
			wantMessage: "WithCount: invalid count: must be between 1 and 100",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := tc.opt.Check()
			require.NotNil(t, ve)
			assert.Equal(t, "count", ve.Target())
			assert.Equal(t, tc.wantMessage, ve.Message())
		})
	}
}

func TestOption_Check_passes(t *testing.T) {
	t.Parallel()

	opt := (&option.Option{CheckFunc: func() *validation.Error { return nil }}).SetName("WithCount")
	assert.Nil(t, opt.Check())
}

func TestApply_optionNames(t *testing.T) {
	t.Parallel()

	named := func(typ option.ParamType, name string) *option.Option {
		return (&option.Option{
			Type:    typ,
			SetFunc: func(url.Values) error { return nil },
		}).SetName(name)
	}

	t.Run("unsupported", func(t *testing.T) {
		t.Parallel()

		err := option.Apply(url.Values{}, &option.CallConfig{}, []option.ParamType{option.ParamKey}, nil, named(option.ParamName, "WithName"))

		var target *option.UnsupportedError
		require.ErrorAs(t, err, &target)
		assert.Equal(t, "WithName", target.Option.Name())
	})

	t.Run("duplicate", func(t *testing.T) {
		t.Parallel()

		err := option.Apply(url.Values{}, &option.CallConfig{}, []option.ParamType{option.ParamKey}, nil,
			named(option.ParamKey, "WithKey"), named(option.ParamKey, "WithOtherKey"))

		var target *option.DuplicateError
		require.ErrorAs(t, err, &target)
		assert.Equal(t, []string{"WithKey", "WithOtherKey"}, optionNames(target.Options))
	})

	t.Run("duplicate-every-option-with-the-key", func(t *testing.T) {
		t.Parallel()

		err := option.Apply(url.Values{}, &option.CallConfig{}, []option.ParamType{option.ParamKey, option.ParamName}, nil,
			named(option.ParamKey, "WithKey"), named(option.ParamName, "WithName"),
			named(option.ParamKey, "WithOtherKey"), named(option.ParamKey, "WithThirdKey"))

		var target *option.DuplicateError
		require.ErrorAs(t, err, &target)
		assert.Equal(t, []string{"WithKey", "WithOtherKey", "WithThirdKey"}, optionNames(target.Options))
	})

	t.Run("duplicate-first-key", func(t *testing.T) {
		t.Parallel()

		// The name key appears first, though the key key is duplicated first.
		err := option.Apply(url.Values{}, &option.CallConfig{}, []option.ParamType{option.ParamKey, option.ParamName}, nil,
			named(option.ParamName, "WithName"), named(option.ParamKey, "WithKey"),
			named(option.ParamKey, "WithOtherKey"), named(option.ParamName, "WithOtherName"))

		var target *option.DuplicateError
		require.ErrorAs(t, err, &target)
		assert.Equal(t, "name", target.Key())
		assert.Equal(t, []string{"WithName", "WithOtherName"}, optionNames(target.Options))
	})
}

// optionNames returns the names of opts.
func optionNames(opts []*option.Option) []string {
	names := make([]string, len(opts))
	for i, opt := range opts {
		names[i] = opt.Name()
	}
	return names
}

func TestDuplicateError_errorsAs(t *testing.T) {
	opt := &option.Option{Type: option.ParamDueDate}
	err := option.NewDuplicateError(opt, opt)
	wrapped := fmt.Errorf("wrap: %w", err)

	var target *option.DuplicateError
	require.ErrorAs(t, wrapped, &target)
	assert.Equal(t, "dueDate", target.Key())
}

func TestInvalidError_errorsAs(t *testing.T) {
	err := option.NewInvalidError("nil option is not allowed")
	wrapped := fmt.Errorf("wrap: %w", err)

	var target *option.InvalidError
	require.ErrorAs(t, wrapped, &target)
	assert.Equal(t, "nil option is not allowed", target.Error())
}

// assertDuplicateKey returns an assertion that the error is an
// *option.DuplicateError for key.
func assertDuplicateKey(key string) assert.ErrorAssertionFunc {
	return func(t assert.TestingT, err error, _ ...any) bool {
		var target *option.DuplicateError
		if !errors.As(err, &target) {
			return assert.Fail(t, fmt.Sprintf("want *option.DuplicateError, got %v", err))
		}
		return assert.Equal(t, key, target.Key())
	}
}
