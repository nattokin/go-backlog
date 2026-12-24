package option

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithCustomFieldNum sets `customField_{id}` to value for a Number type
// custom field. value must be finite.
func WithCustomFieldNum(id int, value float64) *Option {
	return customFieldOption(id, value)
}

// WithCustomFieldString sets `customField_{id}` to value for a Text or
// Sentence type custom field. value must not be empty or whitespace-only.
func WithCustomFieldString(id int, value string) *Option {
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
			if validation.DateFormat("date", date) != nil {
				return customFieldError("date", id, "must be formatted as yyyy-MM-dd, got %q", date)
			}
			return nil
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
			if len(itemIDs) == 0 {
				return customFieldError("itemIDs", id, "must not be empty")
			}
			for _, itemID := range itemIDs {
				if itemID < 1 {
					return customFieldError("itemIDs", id, "%d must not be less than 1", itemID)
				}
			}
			return nil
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

// WithCustomFieldOther sets `customField_{id}_otherValue`, the free-text
// "Other" value of a list-type custom field where allowInput is enabled.
// value must not be empty or whitespace-only.
func WithCustomFieldOther(id int, value string) *Option {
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

// customFieldKey returns the request key of the custom field id.
func customFieldKey(id int) string {
	return fmt.Sprintf("customField_%d", id)
}
