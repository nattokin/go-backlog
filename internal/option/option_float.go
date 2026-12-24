package option

import (
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithActualHours returns an option to set the `actualHours` parameter.
func WithActualHours(target string, hours float64) *Option {
	return nonNegativeFloat64Option(ParamActualHours, target, hours)
}

// WithEstimatedHours returns an option to set the `estimatedHours` parameter.
func WithEstimatedHours(target string, hours float64) *Option {
	return nonNegativeFloat64Option(ParamEstimatedHours, target, hours)
}

// WithInitialValue sets `initialValue` for Number type custom fields.
func WithInitialValue(initialValue float64) *Option {
	return &Option{
		Type: ParamInitialValue,
		CheckFunc: func() *validation.Error {
			return validation.FiniteFloat64("value", initialValue)
		},
		SetFunc: setFloat64Func(ParamInitialValue, initialValue),
	}
}

// WithMax sets `max` for Number type custom fields.
func WithMax(max float64) *Option {
	return &Option{
		Type: ParamMax,
		CheckFunc: func() *validation.Error {
			return validation.FiniteFloat64("max", max)
		},
		SetFunc: setFloat64Func(ParamMax, max),
	}
}

// WithMin sets `min` for Number type custom fields.
func WithMin(min float64) *Option {
	return &Option{
		Type: ParamMin,
		CheckFunc: func() *validation.Error {
			return validation.FiniteFloat64("min", min)
		},
		SetFunc: setFloat64Func(ParamMin, min),
	}
}

func nonNegativeFloat64Option(paramType ParamType, target string, value float64) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.NonNegativeFloat64(target, value)
		},
		SetFunc: setFloat64Func(paramType, value),
	}
}

func setFloat64Func(key ParamType, value float64) func(url.Values) error {
	return func(v url.Values) error {
		v.Set(key.Value(), strconv.FormatFloat(value, 'f', -1, 64))
		return nil
	}
}
