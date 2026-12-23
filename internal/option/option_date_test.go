package option_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_date(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option        *option.Option
		key           string
		wantValue     string
		wantErrTarget string
		wantErrMsg    string
	}{
		"WithCreatedSince-valid": {
			option:    option.WithCreatedSince("createdSince", "2024-03-15"),
			key:       option.ParamCreatedSince.Value(),
			wantValue: "2024-03-15",
		},
		"WithCreatedSince-invalid-empty": {
			option:        option.WithCreatedSince("createdSince", ""),
			wantErrTarget: "createdSince",
			wantErrMsg:    `invalid createdSince: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithCreatedSince-invalid-format": {
			option:        option.WithCreatedSince("createdSince", "2024/03/15"),
			wantErrTarget: "createdSince",
			wantErrMsg:    `invalid createdSince: must be formatted as yyyy-MM-dd, got "2024/03/15"`,
		},
		"WithCreatedUntil-valid": {
			option:    option.WithCreatedUntil("createdUntil", "2024-03-15"),
			key:       option.ParamCreatedUntil.Value(),
			wantValue: "2024-03-15",
		},
		"WithCreatedUntil-invalid-empty": {
			option:        option.WithCreatedUntil("createdUntil", ""),
			wantErrTarget: "createdUntil",
			wantErrMsg:    `invalid createdUntil: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithCreatedUntil-invalid-format": {
			option:        option.WithCreatedUntil("createdUntil", "20240315"),
			wantErrTarget: "createdUntil",
			wantErrMsg:    `invalid createdUntil: must be formatted as yyyy-MM-dd, got "20240315"`,
		},
		"WithDueDate-valid": {
			option:    option.WithDueDate("dueDate", "2024-03-15"),
			key:       option.ParamDueDate.Value(),
			wantValue: "2024-03-15",
		},
		"WithDueDate-invalid-empty": {
			option:        option.WithDueDate("dueDate", ""),
			wantErrTarget: "dueDate",
			wantErrMsg:    `invalid dueDate: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithDueDate-invalid-format": {
			option:        option.WithDueDate("dueDate", "20240315"),
			wantErrTarget: "dueDate",
			wantErrMsg:    `invalid dueDate: must be formatted as yyyy-MM-dd, got "20240315"`,
		},
		"WithDueDateSince-valid": {
			option:    option.WithDueDateSince("dueDateSince", "2024-03-15"),
			key:       option.ParamDueDateSince.Value(),
			wantValue: "2024-03-15",
		},
		"WithDueDateSince-invalid-empty": {
			option:        option.WithDueDateSince("dueDateSince", ""),
			wantErrTarget: "dueDateSince",
			wantErrMsg:    `invalid dueDateSince: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithDueDateSince-invalid-format": {
			option:        option.WithDueDateSince("dueDateSince", "2024/03/15"),
			wantErrTarget: "dueDateSince",
			wantErrMsg:    `invalid dueDateSince: must be formatted as yyyy-MM-dd, got "2024/03/15"`,
		},
		"WithDueDateUntil-valid": {
			option:    option.WithDueDateUntil("dueDateUntil", "2024-03-15"),
			key:       option.ParamDueDateUntil.Value(),
			wantValue: "2024-03-15",
		},
		"WithDueDateUntil-invalid-empty": {
			option:        option.WithDueDateUntil("dueDateUntil", ""),
			wantErrTarget: "dueDateUntil",
			wantErrMsg:    `invalid dueDateUntil: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithDueDateUntil-invalid-format": {
			option:        option.WithDueDateUntil("dueDateUntil", "2024-3-15"),
			wantErrTarget: "dueDateUntil",
			wantErrMsg:    `invalid dueDateUntil: must be formatted as yyyy-MM-dd, got "2024-3-15"`,
		},
		"WithReleaseDueDate-valid": {
			option:    option.WithReleaseDueDate("releaseDueDate", "2024-03-15"),
			key:       option.ParamReleaseDueDate.Value(),
			wantValue: "2024-03-15",
		},
		"WithReleaseDueDate-invalid-empty": {
			option:        option.WithReleaseDueDate("releaseDueDate", ""),
			wantErrTarget: "releaseDueDate",
			wantErrMsg:    `invalid releaseDueDate: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithReleaseDueDate-invalid-format": {
			option:        option.WithReleaseDueDate("releaseDueDate", "2024/03/15"),
			wantErrTarget: "releaseDueDate",
			wantErrMsg:    `invalid releaseDueDate: must be formatted as yyyy-MM-dd, got "2024/03/15"`,
		},
		"WithStartDate-valid": {
			option:    option.WithStartDate("startDate", "2024-03-15"),
			key:       option.ParamStartDate.Value(),
			wantValue: "2024-03-15",
		},
		"WithStartDate-invalid-empty": {
			option:        option.WithStartDate("startDate", ""),
			wantErrTarget: "startDate",
			wantErrMsg:    `invalid startDate: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithStartDate-invalid-format": {
			option:        option.WithStartDate("startDate", "20240315"),
			wantErrTarget: "startDate",
			wantErrMsg:    `invalid startDate: must be formatted as yyyy-MM-dd, got "20240315"`,
		},
		"WithStartDateSince-valid": {
			option:    option.WithStartDateSince("startDateSince", "2024-03-15"),
			key:       option.ParamStartDateSince.Value(),
			wantValue: "2024-03-15",
		},
		"WithStartDateSince-invalid-empty": {
			option:        option.WithStartDateSince("startDateSince", ""),
			wantErrTarget: "startDateSince",
			wantErrMsg:    `invalid startDateSince: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithStartDateSince-invalid-format": {
			option:        option.WithStartDateSince("startDateSince", "20240315"),
			wantErrTarget: "startDateSince",
			wantErrMsg:    `invalid startDateSince: must be formatted as yyyy-MM-dd, got "20240315"`,
		},
		"WithStartDateUntil-valid": {
			option:    option.WithStartDateUntil("startDateUntil", "2024-03-15"),
			key:       option.ParamStartDateUntil.Value(),
			wantValue: "2024-03-15",
		},
		"WithStartDateUntil-invalid-empty": {
			option:        option.WithStartDateUntil("startDateUntil", ""),
			wantErrTarget: "startDateUntil",
			wantErrMsg:    `invalid startDateUntil: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithStartDateUntil-invalid-format": {
			option:        option.WithStartDateUntil("startDateUntil", "2024-3-5"),
			wantErrTarget: "startDateUntil",
			wantErrMsg:    `invalid startDateUntil: must be formatted as yyyy-MM-dd, got "2024-3-5"`,
		},
		"WithUpdatedSince-valid": {
			option:    option.WithUpdatedSince("updatedSince", "2024-03-15"),
			key:       option.ParamUpdatedSince.Value(),
			wantValue: "2024-03-15",
		},
		"WithUpdatedSince-invalid-empty": {
			option:        option.WithUpdatedSince("updatedSince", ""),
			wantErrTarget: "updatedSince",
			wantErrMsg:    `invalid updatedSince: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithUpdatedSince-invalid-format": {
			option:        option.WithUpdatedSince("updatedSince", "2024/03/15"),
			wantErrTarget: "updatedSince",
			wantErrMsg:    `invalid updatedSince: must be formatted as yyyy-MM-dd, got "2024/03/15"`,
		},
		"WithUpdatedUntil-valid": {
			option:    option.WithUpdatedUntil("updatedUntil", "2024-03-15"),
			key:       option.ParamUpdatedUntil.Value(),
			wantValue: "2024-03-15",
		},
		"WithUpdatedUntil-invalid-empty": {
			option:        option.WithUpdatedUntil("updatedUntil", ""),
			wantErrTarget: "updatedUntil",
			wantErrMsg:    `invalid updatedUntil: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithUpdatedUntil-invalid-format": {
			option:        option.WithUpdatedUntil("updatedUntil", "2024/03/15"),
			wantErrTarget: "updatedUntil",
			wantErrMsg:    `invalid updatedUntil: must be formatted as yyyy-MM-dd, got "2024/03/15"`,
		},
		"WithInitialDate-valid": {
			option:    option.WithInitialDate("initialDate", "2024-01-15"),
			key:       option.ParamInitialDate.Value(),
			wantValue: "2024-01-15",
		},
		"WithInitialDate-invalid-empty": {
			option:        option.WithInitialDate("initialDate", ""),
			wantErrTarget: "initialDate",
			wantErrMsg:    `invalid initialDate: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithInitialDate-invalid-format": {
			option:        option.WithInitialDate("initialDate", "2024/01/15"),
			wantErrTarget: "initialDate",
			wantErrMsg:    `invalid initialDate: must be formatted as yyyy-MM-dd, got "2024/01/15"`,
		},
		"WithMaxDate-valid": {
			option:    option.WithMaxDate("max", "2024-12-31"),
			key:       option.ParamMax.Value(),
			wantValue: "2024-12-31",
		},
		"WithMaxDate-invalid-empty": {
			option:        option.WithMaxDate("max", ""),
			wantErrTarget: "max",
			wantErrMsg:    `invalid max: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithMaxDate-invalid-format": {
			option:        option.WithMaxDate("max", "20241231"),
			wantErrTarget: "max",
			wantErrMsg:    `invalid max: must be formatted as yyyy-MM-dd, got "20241231"`,
		},
		"WithMinDate-valid": {
			option:    option.WithMinDate("min", "2024-01-01"),
			key:       option.ParamMin.Value(),
			wantValue: "2024-01-01",
		},
		"WithMinDate-invalid-empty": {
			option:        option.WithMinDate("min", ""),
			wantErrTarget: "min",
			wantErrMsg:    `invalid min: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithMinDate-invalid-format": {
			option:        option.WithMinDate("min", "Jan 1 2024"),
			wantErrTarget: "min",
			wantErrMsg:    `invalid min: must be formatted as yyyy-MM-dd, got "Jan 1 2024"`,
		},
		"WithSince-valid": {
			option:    option.WithSince("since", "2024-03-15"),
			key:       option.ParamSince.Value(),
			wantValue: "2024-03-15",
		},
		"WithSince-invalid-empty": {
			option:        option.WithSince("since", ""),
			wantErrTarget: "since",
			wantErrMsg:    `invalid since: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithSince-invalid-format": {
			option:        option.WithSince("since", "2024/03/15"),
			wantErrTarget: "since",
			wantErrMsg:    `invalid since: must be formatted as yyyy-MM-dd, got "2024/03/15"`,
		},
		"WithUntil-valid": {
			option:    option.WithUntil("until", "2024-03-15"),
			key:       option.ParamUntil.Value(),
			wantValue: "2024-03-15",
		},
		"WithUntil-invalid-empty": {
			option:        option.WithUntil("until", ""),
			wantErrTarget: "until",
			wantErrMsg:    `invalid until: must be formatted as yyyy-MM-dd, got ""`,
		},
		"WithUntil-invalid-format": {
			option:        option.WithUntil("until", "20240315"),
			wantErrTarget: "until",
			wantErrMsg:    `invalid until: must be formatted as yyyy-MM-dd, got "20240315"`,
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
			require.True(t, form.Has(tc.key))
			assert.Equal(t, tc.wantValue, form.Get(tc.key))
		})
	}
}
