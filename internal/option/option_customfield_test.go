package option_test

import (
	"maps"
	"net/url"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_customField(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option *option.Option

		want        url.Values
		wantTarget  string
		wantMessage string
	}{
		"WithCustomFieldNum-integer": {
			option: option.WithCustomFieldNum(1, 1.0),
			want:   url.Values{"customField_1": {"1"}},
		},
		"WithCustomFieldNum-fraction": {
			option: option.WithCustomFieldNum(2, 1.5),
			want:   url.Values{"customField_2": {"1.5"}},
		},
		"WithCustomFieldNum-negative-integer": {
			option: option.WithCustomFieldNum(3, -1.0),
			want:   url.Values{"customField_3": {"-1"}},
		},
		"WithCustomFieldNum-negative-fraction": {
			option: option.WithCustomFieldNum(4, -1.5),
			want:   url.Values{"customField_4": {"-1.5"}},
		},
		"WithCustomFieldNum-id-zero": {
			option:      option.WithCustomFieldNum(0, 1.0),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},
		"WithCustomFieldNum-id-negative": {
			option:      option.WithCustomFieldNum(-1, 1.0),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},

		"WithCustomFieldString": {
			option: option.WithCustomFieldString(1, "test"),
			want:   url.Values{"customField_1": {"test"}},
		},
		"WithCustomFieldString-empty": {
			option:      option.WithCustomFieldString(2, ""),
			wantTarget:  "customField",
			wantMessage: "invalid customField: value of customField_2 must not be empty",
		},
		"WithCustomFieldString-blank": {
			option:      option.WithCustomFieldString(2, "  "),
			wantTarget:  "customField",
			wantMessage: "invalid customField: value of customField_2 must not be empty",
		},
		"WithCustomFieldString-id-zero": {
			option:      option.WithCustomFieldString(0, "test"),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},
		"WithCustomFieldString-id-negative": {
			option:      option.WithCustomFieldString(-1, "test"),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},

		"WithCustomFieldDate": {
			option: option.WithCustomFieldDate(1, "2024-01-10"),
			want:   url.Values{"customField_1": {"2024-01-10"}},
		},
		"WithCustomFieldDate-empty": {
			option:      option.WithCustomFieldDate(1, ""),
			wantTarget:  "customField",
			wantMessage: `invalid customField: date of customField_1 must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithCustomFieldDate-invalid-format": {
			option:      option.WithCustomFieldDate(1, "2024/01/10"),
			wantTarget:  "customField",
			wantMessage: `invalid customField: date of customField_1 must be formatted as yyyy-MM-dd, got "2024/01/10"`,
		},
		"WithCustomFieldDate-id-zero": {
			option:      option.WithCustomFieldDate(0, "2024-01-10"),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},
		"WithCustomFieldDate-id-negative": {
			option:      option.WithCustomFieldDate(-1, "2024-01-10"),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},

		"WithCustomFieldItems-single": {
			option: option.WithCustomFieldItems(5, []int{101}),
			want:   url.Values{"customField_5": {"101"}},
		},
		"WithCustomFieldItems-multiple": {
			option: option.WithCustomFieldItems(5, []int{101, 202}),
			want:   url.Values{"customField_5": {"101", "202"}},
		},
		"WithCustomFieldItems-id-zero": {
			option:      option.WithCustomFieldItems(0, []int{101}),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},
		"WithCustomFieldItems-id-negative": {
			option:      option.WithCustomFieldItems(-1, []int{101}),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},
		"WithCustomFieldItems-itemID-zero": {
			option:      option.WithCustomFieldItems(5, []int{0}),
			wantTarget:  "customField",
			wantMessage: "invalid customField: itemIDs of customField_5: 0 must not be less than 1",
		},
		"WithCustomFieldItems-itemID-negative": {
			option:      option.WithCustomFieldItems(5, []int{-1}),
			wantTarget:  "customField",
			wantMessage: "invalid customField: itemIDs of customField_5: -1 must not be less than 1",
		},
		"WithCustomFieldItems-itemID-in-middle": {
			option:      option.WithCustomFieldItems(5, []int{101, -1, 202}),
			wantTarget:  "customField",
			wantMessage: "invalid customField: itemIDs of customField_5: -1 must not be less than 1",
		},

		"WithCustomFieldOther": {
			option: option.WithCustomFieldOther(5, "other text"),
			want:   url.Values{"customField_5_otherValue": {"other text"}},
		},
		"WithCustomFieldOther-id-zero": {
			option:      option.WithCustomFieldOther(0, "other text"),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},
		"WithCustomFieldOther-id-negative": {
			option:      option.WithCustomFieldOther(-1, "other text"),
			wantTarget:  "customField",
			wantMessage: "invalid customField: id must not be less than 1",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, option.ParamCustomField, tc.option.Type)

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
			// Key is the request key the option writes.
			assert.Equal(t, []string{tc.option.Key()}, slices.Collect(maps.Keys(got)))
		})
	}
}
