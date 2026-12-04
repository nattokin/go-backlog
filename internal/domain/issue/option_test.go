package issue_test

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/issue"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestWithCustomField(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option    *option.APIParamOption
		key       string
		wantValue string
		wantErr   bool
	}{
		"string": {
			option:    issue.WithCustomField(1, "test"),
			key:       "customField_1",
			wantValue: "test",
		},
		"string-invalid-empty": {
			option:  issue.WithCustomField(2, ""),
			wantErr: true,
		},
		"string-invalid-id-zero": {
			option:  issue.WithCustomField(0, "test"),
			wantErr: true,
		},
		"string-invalid-id-negative": {
			option:  issue.WithCustomField(-1, "test"),
			wantErr: true,
		},
		"float-1": {
			option:    issue.WithCustomField(1, 1.0),
			key:       "customField_1",
			wantValue: "1",
		},
		"float-1.5": {
			option:    issue.WithCustomField(2, 1.5),
			key:       "customField_2",
			wantValue: "1.5",
		},
		"float-negative-1": {
			option:    issue.WithCustomField(3, -1.0),
			key:       "customField_3",
			wantValue: "-1",
		},
		"float-negative-1.5": {
			option:    issue.WithCustomField(4, -1.5),
			key:       "customField_4",
			wantValue: "-1.5",
		},
		"float-invalid-id-zero": {
			option:  issue.WithCustomField(0, 1.0),
			wantErr: true,
		},
		"float-invalid-id-negative": {
			option:  issue.WithCustomField(-1, 1.0),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			form := url.Values{}
			ve := tc.option.Check()
			if tc.wantErr {
				assert.NotNil(t, ve)
				var errType *validation.Error
				assert.ErrorAs(t, ve, &errType)
				return
			}
			require.Nil(t, ve)

			require.NoError(t, tc.option.Set(form))
			_, exists := form[tc.key]
			assert.True(t, exists)
			assert.Equal(t, tc.wantValue, form.Get(tc.key))
		})
	}
}

func TestWithCustomFieldDate(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		id        int
		date      string
		wantValue string
		wantErr   bool
	}{
		"valid": {
			id:        1,
			date:      "2024-01-10",
			wantValue: "2024-01-10",
		},
		"invalid-empty": {
			id:      1,
			date:    "",
			wantErr: true,
		},
		"invalid-format": {
			id:      1,
			date:    "2024/01/10",
			wantErr: true,
		},
		"invalid-id-zero": {
			id:      0,
			date:    "2024-01-10",
			wantErr: true,
		},
		"invalid-id-negative": {
			id:      -1,
			date:    "2024-01-10",
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			opt := issue.WithCustomFieldDate(tc.id, tc.date)
			ve := opt.Check()
			if tc.wantErr {
				assert.NotNil(t, ve)
				var errType *validation.Error
				assert.ErrorAs(t, ve, &errType)
				return
			}
			require.Nil(t, ve)

			form := url.Values{}
			require.NoError(t, opt.Set(form))
			key := fmt.Sprintf("customField_%d", tc.id)
			assert.Equal(t, tc.wantValue, form.Get(key))
		})
	}
}

func TestWithCustomFieldItems(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		id        int
		itemIDs   []int
		wantValue []string
		wantErr   bool
	}{
		"single": {
			id:        5,
			itemIDs:   []int{101},
			wantValue: []string{"101"},
		},
		"multiple": {
			id:        5,
			itemIDs:   []int{101, 202},
			wantValue: []string{"101", "202"},
		},
		"invalid-id-zero": {
			id:      0,
			itemIDs: []int{101},
			wantErr: true,
		},
		"invalid-id-negative": {
			id:      -1,
			itemIDs: []int{101},
			wantErr: true,
		},
		"invalid-itemID-zero": {
			id:      5,
			itemIDs: []int{0},
			wantErr: true,
		},
		"invalid-itemID-negative": {
			id:      5,
			itemIDs: []int{-1},
			wantErr: true,
		},
		"invalid-itemID-in-middle": {
			id:      5,
			itemIDs: []int{101, -1, 202},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			opt := issue.WithCustomFieldItems(tc.id, tc.itemIDs)
			assert.Equal(t, "customField", opt.Key())

			ve := opt.Check()
			if tc.wantErr {
				assert.NotNil(t, ve)
				var errType *validation.Error
				assert.ErrorAs(t, ve, &errType)
				return
			}
			require.Nil(t, ve)

			v := url.Values{}
			require.NoError(t, opt.Set(v))
			assert.Equal(t, tc.wantValue, v[fmt.Sprintf("customField_%d", tc.id)])
		})
	}
}

func TestWithCustomFieldOther(t *testing.T) {
	opt := issue.WithCustomFieldOther(5, "other text")
	assert.Equal(t, "customField", opt.Key())
	require.Nil(t, opt.Check())

	v := url.Values{}
	require.NoError(t, opt.Set(v))
	assert.Equal(t, "other text", v.Get("customField_5_otherValue"))
}
