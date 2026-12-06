package validate_test

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestValidateDateFormat(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		date       string
		wantErrMsg string
	}{
		"valid": {date: "2024-01-01"},
		"invalid-empty": {
			date:       "",
			wantErrMsg: `invalid dueDate: must be formatted as yyyy-MM-dd, got ""`,
		},
		"invalid-slash": {
			date:       "2024/01/01",
			wantErrMsg: `invalid dueDate: must be formatted as yyyy-MM-dd, got "2024/01/01"`,
		},
		"invalid-no-padding": {
			date:       "2024-1-1",
			wantErrMsg: `invalid dueDate: must be formatted as yyyy-MM-dd, got "2024-1-1"`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateDateFormat("dueDate", tc.date)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "dueDate", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateIDOrKey(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value      string
		wantErrMsg string
	}{
		"valid-key": {value: "PRJ-1"},
		"valid-id":  {value: "1"},
		"invalid-empty": {
			value:      "",
			wantErrMsg: "invalid issueIDOrKey: must not be empty",
		},
		"invalid-whitespace": {
			value:      " \t\n ",
			wantErrMsg: "invalid issueIDOrKey: must not be empty",
		},
		"invalid-zero": {
			value:      "0",
			wantErrMsg: "invalid issueIDOrKey: must not be '0'",
		},
		"invalid-traversal": {
			value:      "../projects/PRJ",
			wantErrMsg: `invalid issueIDOrKey: must not contain '/' or '\'`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateIDOrKey("issueIDOrKey", tc.value)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "issueIDOrKey", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateIntRange(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value      int
		wantErrMsg string
	}{
		"valid-min": {value: 1},
		"valid-mid": {value: 50},
		"valid-max": {value: 100},
		"invalid-below": {
			value:      0,
			wantErrMsg: "invalid count: must be between 1 and 100",
		},
		"invalid-above": {
			value:      101,
			wantErrMsg: "invalid count: must be between 1 and 100",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateIntRange("count", tc.value, 1, 100)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "count", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateNonEmptyString(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value      string
		wantErrMsg string
	}{
		"valid": {value: "main"},
		"invalid-empty": {
			value:      "",
			wantErrMsg: "invalid branch: must not be empty",
		},
		"invalid-whitespace": {
			value:      "   ",
			wantErrMsg: "invalid branch: must not be empty",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateNonEmptyString("branch", tc.value)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "branch", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateNonEmptyInts(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		values  []int
		wantErr bool
	}{
		"valid-single":  {values: []int{1}},
		"valid-has-0":   {values: []int{0}},
		"invalid-nil":   {values: nil, wantErr: true},
		"invalid-empty": {values: []int{}, wantErr: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateNonEmptyInts("statusIDs", tc.values)
			if tc.wantErr {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "statusIDs", ve.Target())
					assert.Equal(t, "invalid statusIDs: must not be empty", ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateNonNilReader(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		r       io.Reader
		wantErr bool
	}{
		"valid":       {r: strings.NewReader("")},
		"invalid-nil": {r: nil, wantErr: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateNonNilReader("r", tc.r)
			if tc.wantErr {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "r", ve.Target())
					assert.Equal(t, "invalid r: must not be nil", ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateNonNegativeInt(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value   int
		wantErr bool
	}{
		"valid-0":     {value: 0},
		"valid-1":     {value: 1},
		"invalid-neg": {value: -1, wantErr: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateNonNegativeInt("resolutionId", tc.value)
			if tc.wantErr {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "resolutionId", ve.Target())
					assert.Equal(t, "invalid resolutionId: must not be less than 0", ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateNonNegativeInts(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		values  []int
		wantErr bool
	}{
		"valid-empty":     {values: []int{}},
		"valid-has-0":     {values: []int{0, 1, 2}},
		"invalid-has-neg": {values: []int{0, -1}, wantErr: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateNonNegativeInts("resolutionId", tc.values)
			if tc.wantErr {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "resolutionId", ve.Target())
					assert.Equal(t, "invalid resolutionId: -1 must not be less than 0", ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidatePathSegment(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value      string
		wantErrMsg string
	}{
		"valid-key":            {value: "PRJ-1"},
		"valid-dots-in-name":   {value: "app.v2"},
		"valid-reserved-chars": {value: "a?b#c%d e"},
		"invalid-dot": {
			value:      ".",
			wantErrMsg: "invalid projectIDOrKey: must not be '.' or '..'",
		},
		"invalid-dot-dot": {
			value:      "..",
			wantErrMsg: "invalid projectIDOrKey: must not be '.' or '..'",
		},
		"invalid-slash": {
			value:      "PRJ/users",
			wantErrMsg: `invalid projectIDOrKey: must not contain '/' or '\'`,
		},
		"invalid-backslash": {
			value:      `PRJ\users`,
			wantErrMsg: `invalid projectIDOrKey: must not contain '/' or '\'`,
		},
		"invalid-control-character": {
			value:      "PRJ\x00",
			wantErrMsg: "invalid projectIDOrKey: must not contain control characters",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidatePathSegment("projectIDOrKey", tc.value)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "projectIDOrKey", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidatePositiveFloat64(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value      float64
		wantErrMsg string
	}{
		"valid-small": {value: 0.1},
		"valid-large": {value: 100.5},
		"invalid-zero": {
			value:      0,
			wantErrMsg: "invalid estimatedHours: must be greater than 0",
		},
		"invalid-neg": {
			value:      -1,
			wantErrMsg: "invalid estimatedHours: must be greater than 0",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidatePositiveFloat64("estimatedHours", tc.value)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "estimatedHours", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidatePositiveInt(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value      int
		wantErrMsg string
	}{
		"valid-1": {value: 1},
		"valid-2": {value: 2},
		"invalid-0": {
			value:      0,
			wantErrMsg: "invalid userId: must not be less than 1",
		},
		"invalid-neg": {
			value:      -1,
			wantErrMsg: "invalid userId: must not be less than 1",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidatePositiveInt("userId", tc.value)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "userId", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidatePositiveInts(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		values     []int
		wantErrMsg string
	}{
		"valid-empty": {values: []int{}},
		"valid-all-1": {values: []int{1, 2, 3}},
		"invalid-has-0": {
			values:     []int{1, 0, 3},
			wantErrMsg: "invalid userId: 0 must not be less than 1",
		},
		"invalid-has-neg": {
			values:     []int{1, -1},
			wantErrMsg: "invalid userId: -1 must not be less than 1",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidatePositiveInts("userId", tc.values)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "userId", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateDirPath(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		dirPath    string
		wantErrMsg string
	}{
		"valid-root":             {dirPath: "/"},
		"valid-nested":           {dirPath: "/PressRelease/20091130/"},
		"valid-without-slashes":  {dirPath: "design"},
		"valid-repeated-slashes": {dirPath: "//design//2024/"},
		"valid-dots-in-name":     {dirPath: "/v1.2/"},
		"invalid-empty": {
			dirPath:    "",
			wantErrMsg: "invalid dirPath: must not be empty",
		},
		"invalid-parent-directory": {
			dirPath:    "/design/../../users/1/",
			wantErrMsg: "invalid dirPath: must not be '.' or '..'",
		},
		"invalid-backslash": {
			dirPath:    `/..\design/`,
			wantErrMsg: `invalid dirPath: must not contain '/' or '\'`,
		},
		"invalid-control-character": {
			dirPath:    "/design\x00/",
			wantErrMsg: "invalid dirPath: must not contain control characters",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateDirPath(tc.dirPath)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "dirPath", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateIssueIDOrKey(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string
		wantErrMsg   string
	}{
		"valid-key": {issueIDOrKey: "PRJ-1"},
		"valid-id":  {issueIDOrKey: "1"},
		"error-validation-empty": {
			issueIDOrKey: "",
			wantErrMsg:   "invalid issueIDOrKey: must not be empty",
		},
		"error-validation-whitespace-space": {
			issueIDOrKey: " ",
			wantErrMsg:   "invalid issueIDOrKey: must not be empty",
		},
		"error-validation-whitespace-tab": {
			issueIDOrKey: "\t",
			wantErrMsg:   "invalid issueIDOrKey: must not be empty",
		},
		"error-validation-whitespace-mixed": {
			issueIDOrKey: " \t\n ",
			wantErrMsg:   "invalid issueIDOrKey: must not be empty",
		},
		"error-validation-zero": {
			issueIDOrKey: "0",
			wantErrMsg:   "invalid issueIDOrKey: must not be '0'",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateIssueIDOrKey(tc.issueIDOrKey)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "issueIDOrKey", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateProjectIDOrKey(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		projectIDOrKey string
		wantErrMsg     string
	}{
		"valid-key": {projectIDOrKey: "PRJ"},
		"valid-id":  {projectIDOrKey: "1"},
		"error-validation-empty": {
			projectIDOrKey: "",
			wantErrMsg:     "invalid projectIDOrKey: must not be empty",
		},
		"error-validation-whitespace-space": {
			projectIDOrKey: " ",
			wantErrMsg:     "invalid projectIDOrKey: must not be empty",
		},
		"error-validation-whitespace-tab": {
			projectIDOrKey: "\t",
			wantErrMsg:     "invalid projectIDOrKey: must not be empty",
		},
		"error-validation-whitespace-mixed": {
			projectIDOrKey: " \t\n ",
			wantErrMsg:     "invalid projectIDOrKey: must not be empty",
		},
		"error-validation-zero": {
			projectIDOrKey: "0",
			wantErrMsg:     "invalid projectIDOrKey: must not be '0'",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateProjectIDOrKey(tc.projectIDOrKey)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "projectIDOrKey", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateRepositoryIDOrName(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		repositoryIDOrName string
		wantErrMsg         string
	}{
		"valid-name": {repositoryIDOrName: "my-repo"},
		"valid-id":   {repositoryIDOrName: "1"},
		"error-validation-empty": {
			repositoryIDOrName: "",
			wantErrMsg:         "invalid repositoryIDOrName: must not be empty",
		},
		"error-validation-whitespace-space": {
			repositoryIDOrName: " ",
			wantErrMsg:         "invalid repositoryIDOrName: must not be empty",
		},
		"error-validation-whitespace-tab": {
			repositoryIDOrName: "\t",
			wantErrMsg:         "invalid repositoryIDOrName: must not be empty",
		},
		"error-validation-whitespace-mixed": {
			repositoryIDOrName: " \t\n ",
			wantErrMsg:         "invalid repositoryIDOrName: must not be empty",
		},
		"error-validation-zero": {
			repositoryIDOrName: "0",
			wantErrMsg:         "invalid repositoryIDOrName: must not be '0'",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validate.ValidateRepositoryIDOrName(tc.repositoryIDOrName)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "repositoryIDOrName", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestValidateIntIDs(t *testing.T) {
	t.Parallel()

	validators := map[string]struct {
		fn     func(int) *validation.Error
		target string
	}{
		"ValidateActivityID":     {fn: validate.ValidateActivityID, target: "activityID"},
		"ValidateAttachmentID":   {fn: validate.ValidateAttachmentID, target: "attachmentID"},
		"ValidateCategoryID":     {fn: validate.ValidateCategoryID, target: "categoryID"},
		"ValidateCommentID":      {fn: validate.ValidateCommentID, target: "commentID"},
		"ValidateCustomFieldID":  {fn: validate.ValidateCustomFieldID, target: "customFieldID"},
		"ValidateIssueTypeID":    {fn: validate.ValidateIssueTypeID, target: "issueTypeID"},
		"ValidateItemID":         {fn: validate.ValidateItemID, target: "itemID"},
		"ValidateNotificationID": {fn: validate.ValidateNotificationID, target: "notificationID"},
		"ValidatePRNumber":       {fn: validate.ValidatePRNumber, target: "prNumber"},
		"ValidateProjectID":      {fn: validate.ValidateProjectID, target: "projectID"},
		"ValidateSharedFileID":   {fn: validate.ValidateSharedFileID, target: "sharedFileID"},
		"ValidateStarID":         {fn: validate.ValidateStarID, target: "starID"},
		"ValidateStatusID":       {fn: validate.ValidateStatusID, target: "statusID"},
		"ValidateUserID":         {fn: validate.ValidateUserID, target: "userID"},
		"ValidateVersionID":      {fn: validate.ValidateVersionID, target: "versionID"},
		"ValidateWatchingID":     {fn: validate.ValidateWatchingID, target: "watchingID"},
		"ValidateWebhookID":      {fn: validate.ValidateWebhookID, target: "webhookID"},
		"ValidateWikiID":         {fn: validate.ValidateWikiID, target: "wikiID"},
	}

	cases := map[string]struct {
		value   int
		wantErr bool
	}{
		"valid-1":          {value: 1},
		"valid-large":      {value: 1000000},
		"invalid-zero":     {value: 0, wantErr: true},
		"invalid-negative": {value: -1, wantErr: true},
	}

	for vname, v := range validators {
		for name, tc := range cases {
			t.Run(vname+"/"+name, func(t *testing.T) {
				t.Parallel()

				ve := v.fn(tc.value)
				if tc.wantErr {
					if assert.NotNil(t, ve) {
						assert.Equal(t, v.target, ve.Target())
						assert.Equal(t, "invalid "+v.target+": must not be less than 1", ve.Message())
					}
					return
				}
				assert.Nil(t, ve)
			})
		}
	}
}
