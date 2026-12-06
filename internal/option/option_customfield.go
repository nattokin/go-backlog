package option

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// WithCustomFieldNum sets `customField_{id}` to value for a Number type
// custom field.
func (s *OptionService) WithCustomFieldNum(id int, value float64) *APIParamOption {
	return customFieldOption(id, value)
}

// WithCustomFieldString sets `customField_{id}` to value for a Text or
// Sentence type custom field. value must not be empty or whitespace-only.
func (s *OptionService) WithCustomFieldString(id int, value string) *APIParamOption {
	return customFieldOption(id, value)
}

// customFieldOption returns an option that sets a custom field value for
// Text, Sentence and Number types.
func customFieldOption[T string | float64](id int, value T) *APIParamOption {
	return &APIParamOption{
		Type: ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := checkCustomFieldID(id); ve != nil {
				return ve
			}

			if v, ok := any(value).(string); ok && strings.TrimSpace(v) == "" {
				return customFieldError("value of customField_%d must not be empty", id)
			}
			return nil
		},
		SetFunc: func(vals url.Values) error {
			key := fmt.Sprintf("customField_%d", id)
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
func (s *OptionService) WithCustomFieldDate(id int, date string) *APIParamOption {
	return &APIParamOption{
		Type: ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := checkCustomFieldID(id); ve != nil {
				return ve
			}
			if validate.ValidateDateFormat("date", date) != nil {
				return customFieldError("date of customField_%d must be formatted as yyyy-MM-dd, got %q", id, date)
			}
			return nil
		},
		SetFunc: func(vals url.Values) error {
			vals.Set(fmt.Sprintf("customField_%d", id), date)
			return nil
		},
	}
}

// WithCustomFieldItems sets `customField_{id}` to the selected items of a
// list-type custom field, repeating the key for each item.
func (s *OptionService) WithCustomFieldItems(id int, itemIDs []int) *APIParamOption {
	return &APIParamOption{
		Type: ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := checkCustomFieldID(id); ve != nil {
				return ve
			}
			for _, itemID := range itemIDs {
				if itemID < 1 {
					return customFieldError("itemIDs of customField_%d: %d must not be less than 1", id, itemID)
				}
			}
			return nil
		},
		SetFunc: func(vals url.Values) error {
			key := fmt.Sprintf("customField_%d", id)
			for _, itemID := range itemIDs {
				vals.Add(key, strconv.Itoa(itemID))
			}
			return nil
		},
	}
}

// WithCustomFieldOther sets `customField_{id}_otherValue`, the free-text
// "Other" value of a list-type custom field where allowInput is enabled.
func (s *OptionService) WithCustomFieldOther(id int, value string) *APIParamOption {
	return &APIParamOption{
		Type: ParamCustomField,
		CheckFunc: func() *validation.Error {
			return checkCustomFieldID(id)
		},
		SetFunc: func(vals url.Values) error {
			key := fmt.Sprintf("customField_%d_otherValue", id)
			vals.Set(key, value)
			return nil
		},
	}
}

// customFieldError returns a validation error for a custom field option.
// Every custom field option reports its errors with the customField target,
// and the message says which input of the option is invalid.
func customFieldError(format string, args ...any) *validation.Error {
	name := ParamCustomField.Value()
	return validation.NewError(name, "invalid "+name+": "+fmt.Sprintf(format, args...))
}

// checkCustomFieldID validates that the custom field ID is at least 1.
func checkCustomFieldID(id int) *validation.Error {
	if id < 1 {
		return customFieldError("id must not be less than 1")
	}
	return nil
}
