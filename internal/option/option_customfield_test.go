package option_test

import (
	"maps"
	"math"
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
		"WithCustomFieldNum-nan": {
			option:      option.WithCustomFieldNum(5, math.NaN()),
			wantTarget:  "value",
			wantMessage: "invalid value: must be a finite number (customField_5)",
		},
		"WithCustomFieldNum-inf": {
			option:      option.WithCustomFieldNum(5, math.Inf(1)),
			wantTarget:  "value",
			wantMessage: "invalid value: must be a finite number (customField_5)",
		},
		"WithCustomFieldNum-id-zero": {
			option:      option.WithCustomFieldNum(0, 1.0),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
		},
		"WithCustomFieldNum-id-negative": {
			option:      option.WithCustomFieldNum(-1, 1.0),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
		},

		"WithCustomFieldString": {
			option: option.WithCustomFieldString(1, "test"),
			want:   url.Values{"customField_1": {"test"}},
		},
		"WithCustomFieldString-empty": {
			option:      option.WithCustomFieldString(2, ""),
			wantTarget:  "value",
			wantMessage: "invalid value: must not be empty (customField_2)",
		},
		"WithCustomFieldString-blank": {
			option:      option.WithCustomFieldString(2, "  "),
			wantTarget:  "value",
			wantMessage: "invalid value: must not be empty (customField_2)",
		},
		"WithCustomFieldString-id-zero": {
			option:      option.WithCustomFieldString(0, "test"),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
		},
		"WithCustomFieldString-id-negative": {
			option:      option.WithCustomFieldString(-1, "test"),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
		},

		"WithCustomFieldDate": {
			option: option.WithCustomFieldDate(1, "2024-01-10"),
			want:   url.Values{"customField_1": {"2024-01-10"}},
		},
		"WithCustomFieldDate-empty": {
			option:      option.WithCustomFieldDate(1, ""),
			wantTarget:  "date",
			wantMessage: `invalid date: must be formatted as yyyy-MM-dd, got "" (customField_1)`,
		},
		"WithCustomFieldDate-invalid-format": {
			option:      option.WithCustomFieldDate(1, "2024/01/10"),
			wantTarget:  "date",
			wantMessage: `invalid date: must be formatted as yyyy-MM-dd, got "2024/01/10" (customField_1)`,
		},
		"WithCustomFieldDate-id-zero": {
			option:      option.WithCustomFieldDate(0, "2024-01-10"),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
		},
		"WithCustomFieldDate-id-negative": {
			option:      option.WithCustomFieldDate(-1, "2024-01-10"),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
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
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
		},
		"WithCustomFieldItems-id-negative": {
			option:      option.WithCustomFieldItems(-1, []int{101}),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
		},
		"WithCustomFieldItems-empty": {
			option:      option.WithCustomFieldItems(5, []int{}),
			wantTarget:  "itemIDs",
			wantMessage: "invalid itemIDs: must not be empty (customField_5)",
		},
		"WithCustomFieldItems-nil": {
			option:      option.WithCustomFieldItems(5, nil),
			wantTarget:  "itemIDs",
			wantMessage: "invalid itemIDs: must not be empty (customField_5)",
		},
		"WithCustomFieldItems-itemID-zero": {
			option:      option.WithCustomFieldItems(5, []int{0}),
			wantTarget:  "itemIDs",
			wantMessage: "invalid itemIDs: 0 must not be less than 1 (customField_5)",
		},
		"WithCustomFieldItems-itemID-negative": {
			option:      option.WithCustomFieldItems(5, []int{-1}),
			wantTarget:  "itemIDs",
			wantMessage: "invalid itemIDs: -1 must not be less than 1 (customField_5)",
		},
		"WithCustomFieldItems-itemID-in-middle": {
			option:      option.WithCustomFieldItems(5, []int{101, -1, 202}),
			wantTarget:  "itemIDs",
			wantMessage: "invalid itemIDs: -1 must not be less than 1 (customField_5)",
		},

		"WithCustomFieldOther": {
			option: option.WithCustomFieldOther(5, "other text"),
			want:   url.Values{"customField_5_otherValue": {"other text"}},
		},
		"WithCustomFieldOther-empty": {
			option:      option.WithCustomFieldOther(5, ""),
			wantTarget:  "value",
			wantMessage: "invalid value: must not be empty (customField_5)",
		},
		"WithCustomFieldOther-blank": {
			option:      option.WithCustomFieldOther(5, "  "),
			wantTarget:  "value",
			wantMessage: "invalid value: must not be empty (customField_5)",
		},
		"WithCustomFieldOther-id-zero": {
			option:      option.WithCustomFieldOther(0, "other text"),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
		},
		"WithCustomFieldOther-id-negative": {
			option:      option.WithCustomFieldOther(-1, "other text"),
			wantTarget:  "id",
			wantMessage: "invalid id: must not be less than 1",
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

func TestOptionService_customFieldFilter(t *testing.T) {
	t.Parallel()

	const (
		idMessage     = "invalid id: must not be less than 1"
		finiteMessage = "must be a finite number (customField_5)"
	)

	cases := map[string]struct {
		option *option.Option

		want        url.Values
		wantTarget  string
		wantMessage string
	}{
		"WithCustomFieldFilterKeyword-id-zero": {
			option:      option.WithCustomFieldFilterKeyword(0, "a"),
			wantTarget:  "id",
			wantMessage: idMessage,
		},
		"WithCustomFieldFilterNumMin-id-zero": {
			option:      option.WithCustomFieldFilterNumMin(0, 1),
			wantTarget:  "id",
			wantMessage: idMessage,
		},
		"WithCustomFieldFilterNumMax-id-zero": {
			option:      option.WithCustomFieldFilterNumMax(0, 1),
			wantTarget:  "id",
			wantMessage: idMessage,
		},
		"WithCustomFieldFilterDateSince-id-zero": {
			option:      option.WithCustomFieldFilterDateSince(0, "2024-01-10"),
			wantTarget:  "id",
			wantMessage: idMessage,
		},
		"WithCustomFieldFilterDateUntil-id-zero": {
			option:      option.WithCustomFieldFilterDateUntil(0, "2024-01-10"),
			wantTarget:  "id",
			wantMessage: idMessage,
		},
		"WithCustomFieldFilterItems-id-zero": {
			option:      option.WithCustomFieldFilterItems(0, []int{101}),
			wantTarget:  "id",
			wantMessage: idMessage,
		},
		"WithCustomFieldFilterKeyword": {
			option: option.WithCustomFieldFilterKeyword(5, "test"),
			want:   url.Values{"customField_5": {"test"}},
		},
		"WithCustomFieldFilterKeyword-empty": {
			option:      option.WithCustomFieldFilterKeyword(5, ""),
			wantTarget:  "keyword",
			wantMessage: "invalid keyword: must not be empty (customField_5)",
		},
		"WithCustomFieldFilterKeyword-blank": {
			option:      option.WithCustomFieldFilterKeyword(5, "  "),
			wantTarget:  "keyword",
			wantMessage: "invalid keyword: must not be empty (customField_5)",
		},
		"WithCustomFieldFilterNumMin-zero": {
			option: option.WithCustomFieldFilterNumMin(5, 0),
			want:   url.Values{"customField_5_min": {"0"}},
		},
		"WithCustomFieldFilterNumMin-negative-fraction": {
			option: option.WithCustomFieldFilterNumMin(5, -1.5),
			want:   url.Values{"customField_5_min": {"-1.5"}},
		},
		"WithCustomFieldFilterNumMin-nan": {
			option:      option.WithCustomFieldFilterNumMin(5, math.NaN()),
			wantTarget:  "min",
			wantMessage: "invalid min: " + finiteMessage,
		},
		"WithCustomFieldFilterNumMin-inf": {
			option:      option.WithCustomFieldFilterNumMin(5, math.Inf(1)),
			wantTarget:  "min",
			wantMessage: "invalid min: " + finiteMessage,
		},
		"WithCustomFieldFilterNumMax-zero": {
			option: option.WithCustomFieldFilterNumMax(5, 0),
			want:   url.Values{"customField_5_max": {"0"}},
		},
		"WithCustomFieldFilterNumMax-negative-fraction": {
			option: option.WithCustomFieldFilterNumMax(5, -1.5),
			want:   url.Values{"customField_5_max": {"-1.5"}},
		},
		"WithCustomFieldFilterNumMax-nan": {
			option:      option.WithCustomFieldFilterNumMax(5, math.NaN()),
			wantTarget:  "max",
			wantMessage: "invalid max: " + finiteMessage,
		},
		"WithCustomFieldFilterNumMax-inf": {
			option:      option.WithCustomFieldFilterNumMax(5, math.Inf(1)),
			wantTarget:  "max",
			wantMessage: "invalid max: " + finiteMessage,
		},
		"WithCustomFieldFilterDateSince": {
			option: option.WithCustomFieldFilterDateSince(5, "2024-01-10"),
			want:   url.Values{"customField_5_min": {"2024-01-10"}},
		},
		"WithCustomFieldFilterDateSince-invalid-format": {
			option:      option.WithCustomFieldFilterDateSince(5, "2024/01/10"),
			wantTarget:  "date",
			wantMessage: `invalid date: must be formatted as yyyy-MM-dd, got "2024/01/10" (customField_5)`,
		},
		"WithCustomFieldFilterDateUntil": {
			option: option.WithCustomFieldFilterDateUntil(5, "2024-01-10"),
			want:   url.Values{"customField_5_max": {"2024-01-10"}},
		},
		"WithCustomFieldFilterDateUntil-invalid-format": {
			option:      option.WithCustomFieldFilterDateUntil(5, "2024/01/10"),
			wantTarget:  "date",
			wantMessage: `invalid date: must be formatted as yyyy-MM-dd, got "2024/01/10" (customField_5)`,
		},
		"WithCustomFieldFilterItems": {
			option: option.WithCustomFieldFilterItems(5, []int{101, 202}),
			want:   url.Values{"customField_5[]": {"101", "202"}},
		},
		"WithCustomFieldFilterItems-nil": {
			option:      option.WithCustomFieldFilterItems(5, nil),
			wantTarget:  "itemIDs",
			wantMessage: "invalid itemIDs: must not be empty (customField_5)",
		},
		"WithCustomFieldFilterItems-itemID-zero": {
			option:      option.WithCustomFieldFilterItems(5, []int{101, 0}),
			wantTarget:  "itemIDs",
			wantMessage: "invalid itemIDs: 0 must not be less than 1 (customField_5)",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, option.ParamCustomFieldFilter, tc.option.Type)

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

func TestWithCustomFieldSort(t *testing.T) {
	t.Parallel()

	o := option.WithCustomFieldSort(5)
	assert.Equal(t, option.ParamSort, o.Type)
	assert.Equal(t, "sort", o.Key())
	require.Nil(t, o.Check())
	got := url.Values{}
	require.NoError(t, o.Set(got))
	assert.Equal(t, url.Values{"sort": {"customField_5"}}, got)

	ve := option.WithCustomFieldSort(0).Check()
	require.NotNil(t, ve)
	assert.Equal(t, "id", ve.Target())
	assert.Equal(t, "invalid id: must not be less than 1", ve.Message())
}
