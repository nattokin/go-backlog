package option

import (
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithActualHours returns an option to set the `actualHours` parameter.
func WithActualHours(hours float64) *Option {
	return positiveFloat64Option(ParamActualHours, hours)
}

// WithEstimatedHours returns an option to set the `estimatedHours` parameter.
func WithEstimatedHours(hours float64) *Option {
	return positiveFloat64Option(ParamEstimatedHours, hours)
}

// WithInitialValue sets `initialValue` for Number type custom fields.
func WithInitialValue(initialValue float64) *Option {
	return &Option{
		Type:    ParamInitialValue,
		SetFunc: setFloat64Func(ParamInitialValue, initialValue),
	}
}

// WithMax sets `max` for Number type custom fields.
func WithMax(max float64) *Option {
	return &Option{
		Type:    ParamMax,
		SetFunc: setFloat64Func(ParamMax, max),
	}
}

// WithMin sets `min` for Number type custom fields.
func WithMin(min float64) *Option {
	return &Option{
		Type:    ParamMin,
		SetFunc: setFloat64Func(ParamMin, min),
	}
}

func positiveFloat64Option(paramType ParamType, value float64) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.PositiveFloat64(paramType.Value(), value)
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
