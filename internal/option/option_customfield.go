package option

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithCustomFieldNumber sets `customField_{id}` to value for a Number type
// custom field. value must be finite.
func WithCustomFieldNumber(id int, value float64) *Option {
	return customFieldOption(id, value)
}

// WithCustomFieldText sets `customField_{id}` to value for a Text or
// Sentence type custom field. value must not be empty or whitespace-only.
func WithCustomFieldText(id int, value string) *Option {
	return customFieldOption(id, value)
}

// customFieldOption returns an option that sets a custom field value for
// Text, Sentence and Number types.
func customFieldOption[T string | float64](id int, value T) *Option {
	return &Option{
		Type:    ParamCustomField,
		KeyFunc: func() string { return customFieldKey(id) },
		CheckFunc: func() *validation.Error {
			if ve := checkCustomFieldID(id); ve != nil {
				return ve
			}

			switch v := any(value).(type) {
			case string:
				if strings.TrimSpace(v) == "" {
					return customFieldError("value", id, "must not be empty")
				}
			case float64:
				if validation.FiniteFloat64("value", v) != nil {
					return customFieldError("value", id, "must be a finite number")
				}
			}
			return nil
		},
		SetFunc: func(vals url.Values) error {
			key := customFieldKey(id)
			var serialized string
			switch v := any(value).(type) {
			case string:
				serialized = v
			case float64:
				serialized = strconv.FormatFloat(v, 'f', -1, 64)
			}
			vals.Set(key, serialized)
			return nil
		},
	}
}

// WithCustomFieldDate sets `customField_{id}` to date for a Date type custom
// field. The date must be formatted as yyyy-MM-dd.
func WithCustomFieldDate(id int, date string) *Option {
	return &Option{
		Type:    ParamCustomField,
		KeyFunc: func() string { return customFieldKey(id) },
		CheckFunc: func() *validation.Error {
			if ve := checkCustomFieldID(id); ve != nil {
				return ve
			}
			return checkCustomFieldDate(id, date)
		},
		SetFunc: func(vals url.Values) error {
			vals.Set(customFieldKey(id), date)
			return nil
		},
	}
}

// WithCustomFieldItems sets `customField_{id}` to the selected items of a
// list-type custom field, repeating the key for each item. itemIDs must not be
// empty.
func WithCustomFieldItems(id int, itemIDs []int) *Option {
	return &Option{
		Type:    ParamCustomField,
		KeyFunc: func() string { return customFieldKey(id) },
		CheckFunc: func() *validation.Error {
			if ve := checkCustomFieldID(id); ve != nil {
				return ve
			}
			return checkCustomFieldItemIDs(id, itemIDs)
		},
		SetFunc: func(vals url.Values) error {
			key := customFieldKey(id)
			for _, itemID := range itemIDs {
				vals.Add(key, strconv.Itoa(itemID))
			}
			return nil
		},
	}
}

// WithCustomFieldOtherValue sets `customField_{id}_otherValue`, the free-text
// "Other" value of a list-type custom field where allowInput is enabled.
// value must not be empty or whitespace-only.
func WithCustomFieldOtherValue(id int, value string) *Option {
	return &Option{
		Type:    ParamCustomField,
		KeyFunc: func() string { return customFieldKey(id) + "_otherValue" },
		CheckFunc: func() *validation.Error {
			if ve := checkCustomFieldID(id); ve != nil {
				return ve
			}
			if strings.TrimSpace(value) == "" {
				return customFieldError("value", id, "must not be empty")
			}
			return nil
		},
		SetFunc: func(vals url.Values) error {
			key := customFieldKey(id) + "_otherValue"
			vals.Set(key, value)
			return nil
		},
	}
}

// WithCustomFieldFilterKeyword sets `customField_{id}` to keyword to filter issues by
// a Text or Sentence type custom field. keyword must not be empty or
// whitespace-only.
func WithCustomFieldFilterKeyword(id int, keyword string) *Option {
	return customFieldFilterOption(id, "", func() *validation.Error {
		if strings.TrimSpace(keyword) == "" {
			return customFieldError("keyword", id, "must not be empty")
		}
		return nil
	}, keyword)
}

// WithCustomFieldFilterNumberMin sets `customField_{id}_min` to min to filter issues by
// a Number type custom field. min must be finite.
func WithCustomFieldFilterNumberMin(id int, min float64) *Option {
	return customFieldNumberFilterOption(id, "_min", "min", min)
}

// WithCustomFieldFilterNumberMax sets `customField_{id}_max` to max to filter issues by
// a Number type custom field. max must be finite.
func WithCustomFieldFilterNumberMax(id int, max float64) *Option {
	return customFieldNumberFilterOption(id, "_max", "max", max)
}

// WithCustomFieldFilterDateSince sets `customField_{id}_min` to date to filter issues
// by a Date type custom field. The date must be formatted as yyyy-MM-dd.
func WithCustomFieldFilterDateSince(id int, date string) *Option {
	return customFieldDateFilterOption(id, "_min", date)
}

// WithCustomFieldFilterDateUntil sets `customField_{id}_max` to date to filter issues
// by a Date type custom field. The date must be formatted as yyyy-MM-dd.
func WithCustomFieldFilterDateUntil(id int, date string) *Option {
	return customFieldDateFilterOption(id, "_max", date)
}

// WithCustomFieldFilterItems sets `customField_{id}[]` to filter issues by the
// items of a list-type custom field, repeating the key for each item. itemIDs
// must not be empty.
func WithCustomFieldFilterItems(id int, itemIDs []int) *Option {
	values := make([]string, len(itemIDs))
	for i, itemID := range itemIDs {
		values[i] = strconv.Itoa(itemID)
	}
	return customFieldFilterOption(id, "[]", func() *validation.Error {
		return checkCustomFieldItemIDs(id, itemIDs)
	}, values...)
}

// WithCustomFieldSort sets `sort` to `customField_{id}`.
func WithCustomFieldSort(id int) *Option {
	return &Option{
		Type:      ParamSort,
		CheckFunc: func() *validation.Error { return checkCustomFieldID(id) },
		SetFunc:   setStringFunc(ParamSort, customFieldKey(id)),
	}
}

// customFieldNumberFilterOption returns an option that filters issues by a limit
// of a Number type custom field.
func customFieldNumberFilterOption(id int, suffix, target string, limit float64) *Option {
	return customFieldFilterOption(id, suffix, func() *validation.Error {
		if validation.FiniteFloat64(target, limit) != nil {
			return customFieldError(target, id, "must be a finite number")
		}
		return nil
	}, strconv.FormatFloat(limit, 'f', -1, 64))
}

// customFieldDateFilterOption returns an option that filters issues by a limit
// of a Date type custom field.
func customFieldDateFilterOption(id int, suffix, date string) *Option {
	return customFieldFilterOption(id, suffix, func() *validation.Error {
		return checkCustomFieldDate(id, date)
	}, date)
}

// customFieldFilterOption returns an option that filters issues by a custom
// field. It writes values to the request key of the custom field followed by
// suffix. check validates the arguments other than the ID.
func customFieldFilterOption(id int, suffix string, check func() *validation.Error, values ...string) *Option {
	key := customFieldKey(id) + suffix
	return &Option{
		Type:    FilterCustomField,
		KeyFunc: func() string { return key },
		CheckFunc: func() *validation.Error {
			if ve := checkCustomFieldID(id); ve != nil {
				return ve
			}
			return check()
		},
		SetFunc: func(vals url.Values) error {
			for _, value := range values {
				vals.Add(key, value)
			}
			return nil
		},
	}
}

// customFieldError returns a validation error for target, an argument of a
// custom field option other than the ID. The message ends with the request
// key of the custom field, such as "(customField_5)", to tell which field
// failed.
func customFieldError(target string, id int, format string, args ...any) *validation.Error {
	return validation.Invalid(target, fmt.Sprintf(format, args...)+" ("+customFieldKey(id)+")")
}

// checkCustomFieldID validates that id, the ID of the custom field, is at
// least 1.
func checkCustomFieldID(id int) *validation.Error {
	return validation.PositiveInt("id", id)
}

// checkCustomFieldDate validates that date is formatted as yyyy-MM-dd.
func checkCustomFieldDate(id int, date string) *validation.Error {
	if validation.DateFormat("date", date) != nil {
		return customFieldError("date", id, "must be formatted as yyyy-MM-dd, got %q", date)
	}
	return nil
}

// checkCustomFieldItemIDs validates that itemIDs is not empty and that every
// item ID is at least 1.
func checkCustomFieldItemIDs(id int, itemIDs []int) *validation.Error {
	if len(itemIDs) == 0 {
		return customFieldError("itemIDs", id, "must not be empty")
	}
	for _, itemID := range itemIDs {
		if itemID < 1 {
			return customFieldError("itemIDs", id, "%d must not be less than 1", itemID)
		}
	}
	return nil
}

// customFieldKey returns the request key of the custom field id.
func customFieldKey(id int) string {
	return fmt.Sprintf("customField_%d", id)
}
