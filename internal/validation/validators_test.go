package validation_test

import (
	"io"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nattokin/go-backlog/internal/validation"
)

func TestDateFormat(t *testing.T) {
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

			ve := validation.DateFormat("dueDate", tc.date)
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

func TestIDOrKey(t *testing.T) {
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

			ve := validation.IDOrKey("issueIDOrKey", tc.value)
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

func TestFiniteFloat64(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value   float64
		wantErr bool
	}{
		"valid-zero":      {value: 0},
		"valid-negative":  {value: -1.5},
		"valid-max":       {value: math.MaxFloat64},
		"invalid-nan":     {value: math.NaN(), wantErr: true},
		"invalid-inf":     {value: math.Inf(1), wantErr: true},
		"invalid-neg-inf": {value: math.Inf(-1), wantErr: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validation.FiniteFloat64("value", tc.value)
			if tc.wantErr {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "value", ve.Target())
					assert.Equal(t, "invalid value: must be a finite number", ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestIntRange(t *testing.T) {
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

			ve := validation.IntRange("count", tc.value, 1, 100)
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

func TestNonEmptyString(t *testing.T) {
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

			ve := validation.NonEmptyString("branch", tc.value)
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

func TestNonEmptyInts(t *testing.T) {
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

			ve := validation.NonEmptyInts("statusIDs", tc.values)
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

func TestNonEmptyStrings(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		values     []string
		wantErrMsg string
	}{
		"valid-single":   {values: []string{"tag"}},
		"valid-multiple": {values: []string{"tag1", "tag2"}},
		"invalid-nil": {
			values:     nil,
			wantErrMsg: "invalid tagNames: must not be empty",
		},
		"invalid-empty": {
			values:     []string{},
			wantErrMsg: "invalid tagNames: must not be empty",
		},
		"invalid-empty-element": {
			values:     []string{"tag", ""},
			wantErrMsg: "invalid tagNames: must not contain empty values",
		},
		"invalid-whitespace-element": {
			values:     []string{" "},
			wantErrMsg: "invalid tagNames: must not contain empty values",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validation.NonEmptyStrings("tagNames", tc.values)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "tagNames", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestNonNilReader(t *testing.T) {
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

			ve := validation.NonNilReader("r", tc.r)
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

func TestNonNegativeFloat64(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		value      float64
		wantErrMsg string
	}{
		"valid-zero":  {value: 0},
		"valid-small": {value: 0.1},
		"valid-large": {value: 100.5},
		"invalid-neg": {
			value:      -0.5,
			wantErrMsg: "invalid estimatedHours: must not be less than 0",
		},
		"invalid-nan": {
			value:      math.NaN(),
			wantErrMsg: "invalid estimatedHours: must be a finite number",
		},
		"invalid-inf": {
			value:      math.Inf(1),
			wantErrMsg: "invalid estimatedHours: must be a finite number",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validation.NonNegativeFloat64("estimatedHours", tc.value)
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

func TestNonNegativeInt(t *testing.T) {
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

			ve := validation.NonNegativeInt("resolutionId", tc.value)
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

func TestNonNegativeInts(t *testing.T) {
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

			ve := validation.NonNegativeInts("resolutionId", tc.values)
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

func TestPathSegment(t *testing.T) {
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

			ve := validation.PathSegment("projectIDOrKey", tc.value)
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

func TestPositiveInt(t *testing.T) {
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

			ve := validation.PositiveInt("userId", tc.value)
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

func TestPositiveInts(t *testing.T) {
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

			ve := validation.PositiveInts("userId", tc.values)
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

func TestDirPath(t *testing.T) {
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

			ve := validation.DirPath(tc.dirPath)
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

func TestDocumentID(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		documentID string
		wantErrMsg string
	}{
		"valid":      {documentID: "0193b335c62173de9547bab5dd0b5324"},
		"valid-zero": {documentID: "0"},
		"error-validation-empty": {
			documentID: "",
			wantErrMsg: "invalid documentID: must not be empty",
		},
		"error-validation-whitespace": {
			documentID: " \t",
			wantErrMsg: "invalid documentID: must not be empty",
		},
		"error-validation-slash": {
			documentID: "a/b",
			wantErrMsg: `invalid documentID: must not contain '/' or '\'`,
		},
		"error-validation-dot-dot": {
			documentID: "..",
			wantErrMsg: "invalid documentID: must not be '.' or '..'",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ve := validation.DocumentID(tc.documentID)
			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "documentID", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				return
			}
			assert.Nil(t, ve)
		})
	}
}

func TestIssueIDOrKey(t *testing.T) {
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

			ve := validation.IssueIDOrKey(tc.issueIDOrKey)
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

func TestProjectIDOrKey(t *testing.T) {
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

			ve := validation.ProjectIDOrKey(tc.projectIDOrKey)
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

func TestRepositoryIDOrName(t *testing.T) {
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

			ve := validation.RepositoryIDOrName(tc.repositoryIDOrName)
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

func TestIntIDs(t *testing.T) {
	t.Parallel()

	validators := map[string]struct {
		fn     func(int) *validation.Error
		target string
	}{
		"ActivityID":     {fn: validation.ActivityID, target: "activityID"},
		"AttachmentID":   {fn: validation.AttachmentID, target: "attachmentID"},
		"CategoryID":     {fn: validation.CategoryID, target: "categoryID"},
		"CommentID":      {fn: validation.CommentID, target: "commentID"},
		"CustomFieldID":  {fn: validation.CustomFieldID, target: "customFieldID"},
		"IssueTypeID":    {fn: validation.IssueTypeID, target: "issueTypeID"},
		"ItemID":         {fn: validation.ItemID, target: "itemID"},
		"NotificationID": {fn: validation.NotificationID, target: "notificationID"},
		"PRNumber":       {fn: validation.PRNumber, target: "prNumber"},
		"ProjectID":      {fn: validation.ProjectID, target: "projectID"},
		"SharedFileID":   {fn: validation.SharedFileID, target: "sharedFileID"},
		"StarID":         {fn: validation.StarID, target: "starID"},
		"StatusID":       {fn: validation.StatusID, target: "statusID"},
		"TeamID":         {fn: validation.TeamID, target: "teamID"},
		"UserID":         {fn: validation.UserID, target: "userID"},
		"VersionID":      {fn: validation.VersionID, target: "versionID"},
		"WatchingID":     {fn: validation.WatchingID, target: "watchingID"},
		"WebhookID":      {fn: validation.WebhookID, target: "webhookID"},
		"WikiID":         {fn: validation.WikiID, target: "wikiID"},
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
