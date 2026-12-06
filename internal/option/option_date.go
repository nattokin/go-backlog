package option

import (
	"github.com/nattokin/go-backlog/internal/validation"
)

// WithCreatedSince sets `createdSince`.
// The date must be formatted as yyyy-MM-dd.
func WithCreatedSince(date string) *Option {
	return dateFormatStringOption(ParamCreatedSince, date)
}

// WithCreatedUntil sets `createdUntil`.
// The date must be formatted as yyyy-MM-dd.
func WithCreatedUntil(date string) *Option {
	return dateFormatStringOption(ParamCreatedUntil, date)
}

// WithDueDate sets `dueDate`.
// The date must be formatted as yyyy-MM-dd; an empty string clears the date.
func WithDueDate(date string) *Option {
	return clearableDateFormatStringOption(ParamDueDate, date)
}

// WithDueDateSince sets `dueDateSince`.
// The date must be formatted as yyyy-MM-dd.
func WithDueDateSince(date string) *Option {
	return dateFormatStringOption(ParamDueDateSince, date)
}

// WithDueDateUntil sets `dueDateUntil`.
// The date must be formatted as yyyy-MM-dd.
func WithDueDateUntil(date string) *Option {
	return dateFormatStringOption(ParamDueDateUntil, date)
}

// WithInitialDate sets `initialDate` for Date type custom fields.
// The date must be formatted as yyyy-MM-dd.
func WithInitialDate(date string) *Option {
	return dateFormatStringOption(ParamInitialDate, date)
}

// WithMaxDate sets `max` for Date type custom fields.
// The date must be formatted as yyyy-MM-dd.
func WithMaxDate(date string) *Option {
	return dateFormatStringOption(ParamMax, date)
}

// WithMinDate sets `min` for Date type custom fields.
// The date must be formatted as yyyy-MM-dd.
func WithMinDate(date string) *Option {
	return dateFormatStringOption(ParamMin, date)
}

// WithReleaseDueDate sets `releaseDueDate`.
// The date must be formatted as yyyy-MM-dd; an empty string clears the date.
func WithReleaseDueDate(date string) *Option {
	return clearableDateFormatStringOption(ParamReleaseDueDate, date)
}

// WithSince sets `since`.
// The date must be formatted as yyyy-MM-dd.
func WithSince(date string) *Option {
	return dateFormatStringOption(ParamSince, date)
}

// WithStartDate sets `startDate`.
// The date must be formatted as yyyy-MM-dd; an empty string clears the date.
func WithStartDate(date string) *Option {
	return clearableDateFormatStringOption(ParamStartDate, date)
}

// WithStartDateSince sets `startDateSince`.
// The date must be formatted as yyyy-MM-dd.
func WithStartDateSince(date string) *Option {
	return dateFormatStringOption(ParamStartDateSince, date)
}

// WithStartDateUntil sets `startDateUntil`.
// The date must be formatted as yyyy-MM-dd.
func WithStartDateUntil(date string) *Option {
	return dateFormatStringOption(ParamStartDateUntil, date)
}

// WithUntil sets `until`.
// The date must be formatted as yyyy-MM-dd.
func WithUntil(date string) *Option {
	return dateFormatStringOption(ParamUntil, date)
}

// WithUpdatedSince sets `updatedSince`.
// The date must be formatted as yyyy-MM-dd.
func WithUpdatedSince(date string) *Option {
	return dateFormatStringOption(ParamUpdatedSince, date)
}

// WithUpdatedUntil sets `updatedUntil`.
// The date must be formatted as yyyy-MM-dd.
func WithUpdatedUntil(date string) *Option {
	return dateFormatStringOption(ParamUpdatedUntil, date)
}

func dateFormatStringOption(paramType ParamType, date string) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.DateFormat(paramType.Value(), date)
		},
		SetFunc: setStringFunc(paramType, date),
	}
}

// clearableDateFormatStringOption is like dateFormatStringOption but also
// accepts an empty string, which the Backlog API interprets as clearing the date.
func clearableDateFormatStringOption(paramType ParamType, date string) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			if date == "" {
				return nil
			}
			return validation.DateFormat(paramType.Value(), date)
		},
		SetFunc: setStringFunc(paramType, date),
	}
}
