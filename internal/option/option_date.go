package option

import (
	"github.com/nattokin/go-backlog/internal/validation"
)

// WithCreatedSince sets `createdSince`.
// The date must be formatted as yyyy-MM-dd.
func WithCreatedSince(target string, date string) *Option {
	return dateFormatStringOption(ParamCreatedSince, target, date)
}

// WithCreatedUntil sets `createdUntil`.
// The date must be formatted as yyyy-MM-dd.
func WithCreatedUntil(target string, date string) *Option {
	return dateFormatStringOption(ParamCreatedUntil, target, date)
}

// WithDueDate sets `dueDate`.
// The date must be formatted as yyyy-MM-dd; an empty string clears the date.
func WithDueDate(target string, date string) *Option {
	return clearableDateFormatStringOption(ParamDueDate, target, date)
}

// WithDueDateSince sets `dueDateSince`.
// The date must be formatted as yyyy-MM-dd.
func WithDueDateSince(target string, date string) *Option {
	return dateFormatStringOption(ParamDueDateSince, target, date)
}

// WithDueDateUntil sets `dueDateUntil`.
// The date must be formatted as yyyy-MM-dd.
func WithDueDateUntil(target string, date string) *Option {
	return dateFormatStringOption(ParamDueDateUntil, target, date)
}

// WithInitialDate sets `initialDate` for Date type custom fields.
// The date must be formatted as yyyy-MM-dd.
func WithInitialDate(target string, date string) *Option {
	return dateFormatStringOption(ParamInitialDate, target, date)
}

// WithMaxDate sets `max` for Date type custom fields.
// The date must be formatted as yyyy-MM-dd.
func WithMaxDate(target string, date string) *Option {
	return dateFormatStringOption(ParamMax, target, date)
}

// WithMinDate sets `min` for Date type custom fields.
// The date must be formatted as yyyy-MM-dd.
func WithMinDate(target string, date string) *Option {
	return dateFormatStringOption(ParamMin, target, date)
}

// WithReleaseDueDate sets `releaseDueDate`.
// The date must be formatted as yyyy-MM-dd; an empty string clears the date.
func WithReleaseDueDate(target string, date string) *Option {
	return clearableDateFormatStringOption(ParamReleaseDueDate, target, date)
}

// WithSince sets `since`.
// The date must be formatted as yyyy-MM-dd.
func WithSince(target string, date string) *Option {
	return dateFormatStringOption(ParamSince, target, date)
}

// WithStartDate sets `startDate`.
// The date must be formatted as yyyy-MM-dd; an empty string clears the date.
func WithStartDate(target string, date string) *Option {
	return clearableDateFormatStringOption(ParamStartDate, target, date)
}

// WithStartDateSince sets `startDateSince`.
// The date must be formatted as yyyy-MM-dd.
func WithStartDateSince(target string, date string) *Option {
	return dateFormatStringOption(ParamStartDateSince, target, date)
}

// WithStartDateUntil sets `startDateUntil`.
// The date must be formatted as yyyy-MM-dd.
func WithStartDateUntil(target string, date string) *Option {
	return dateFormatStringOption(ParamStartDateUntil, target, date)
}

// WithUntil sets `until`.
// The date must be formatted as yyyy-MM-dd.
func WithUntil(target string, date string) *Option {
	return dateFormatStringOption(ParamUntil, target, date)
}

// WithUpdatedSince sets `updatedSince`.
// The date must be formatted as yyyy-MM-dd.
func WithUpdatedSince(target string, date string) *Option {
	return dateFormatStringOption(ParamUpdatedSince, target, date)
}

// WithUpdatedUntil sets `updatedUntil`.
// The date must be formatted as yyyy-MM-dd.
func WithUpdatedUntil(target string, date string) *Option {
	return dateFormatStringOption(ParamUpdatedUntil, target, date)
}

func dateFormatStringOption(paramType ParamType, target string, date string) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.DateFormat(target, date)
		},
		SetFunc: setStringFunc(paramType, date),
	}
}

// clearableDateFormatStringOption is like dateFormatStringOption but also
// accepts an empty string, which the Backlog API interprets as clearing the date.
func clearableDateFormatStringOption(paramType ParamType, target string, date string) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			if date == "" {
				return nil
			}
			return validation.DateFormat(target, date)
		},
		SetFunc: setStringFunc(paramType, date),
	}
}
