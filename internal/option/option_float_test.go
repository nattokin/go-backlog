package option_test

import (
	"math"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/option"
)

func TestOptionService_float(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option    *option.Option
		key       string
		wantValue float64
	}{
		"WithMin-positive": {
			option:    option.WithMin(1.5),
			key:       option.ParamMin.Value(),
			wantValue: 1.5,
		},
		"WithMin-zero": {
			option:    option.WithMin(0),
			key:       option.ParamMin.Value(),
			wantValue: 0,
		},
		"WithMin-negative": {
			option:    option.WithMin(-10),
			key:       option.ParamMin.Value(),
			wantValue: -10,
		},
		"WithMax-positive": {
			option:    option.WithMax(100.5),
			key:       option.ParamMax.Value(),
			wantValue: 100.5,
		},
		"WithMax-zero": {
			option:    option.WithMax(0),
			key:       option.ParamMax.Value(),
			wantValue: 0,
		},
		"WithMax-negative": {
			option:    option.WithMax(-1),
			key:       option.ParamMax.Value(),
			wantValue: -1,
		},
		"WithInitialValue-positive": {
			option:    option.WithInitialValue(3.14),
			key:       option.ParamInitialValue.Value(),
			wantValue: 3.14,
		},
		"WithInitialValue-zero": {
			option:    option.WithInitialValue(0),
			key:       option.ParamInitialValue.Value(),
			wantValue: 0,
		},
		"WithInitialValue-negative": {
			option:    option.WithInitialValue(-5.5),
			key:       option.ParamInitialValue.Value(),
			wantValue: -5.5,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			form := url.Values{}
			require.Nil(t, tc.option.Check())
			require.NoError(t, tc.option.Set(form))
			assert.Equal(t, strconv.FormatFloat(tc.wantValue, 'f', -1, 64), form.Get(tc.key))
		})
	}
}

func TestOptionService_float_notFinite(t *testing.T) {
	t.Parallel()

	options := map[string]struct {
		newOption  func(float64) *option.Option
		wantTarget string
	}{
		"WithInitialValue": {newOption: option.WithInitialValue, wantTarget: "value"},
		"WithMax":          {newOption: option.WithMax, wantTarget: "max"},
		"WithMin":          {newOption: option.WithMin, wantTarget: "min"},
		"WithActualHours": {
			newOption:  func(v float64) *option.Option { return option.WithActualHours("hours", v) },
			wantTarget: "hours",
		},
		"WithEstimatedHours": {
			newOption:  func(v float64) *option.Option { return option.WithEstimatedHours("hours", v) },
			wantTarget: "hours",
		},
	}
	values := map[string]float64{"nan": math.NaN(), "inf": math.Inf(1), "negative-inf": math.Inf(-1)}

	for name, tc := range options {
		for valueName, value := range values {
			t.Run(name+"-"+valueName, func(t *testing.T) {
				t.Parallel()

				ve := tc.newOption(value).Check()
				require.NotNil(t, ve)
				assert.Equal(t, tc.wantTarget, ve.Target())
				assert.Equal(t, "invalid "+tc.wantTarget+": must be a finite number", ve.Message())
			})
		}
	}
}
