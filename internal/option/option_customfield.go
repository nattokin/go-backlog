package option

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// WithCustomFieldNum sets `customField_{id}` to value for a Number type
// custom field.
func (s *OptionService) WithCustomFieldNum(id int, value float64) *APIParamOption {
	return customFieldOption(id, value)
}

// WithCustomFieldString sets `customField_{id}` to value for a Text or
// Sentence type custom field. value must not be empty.
func (s *OptionService) WithCustomFieldString(id int, value string) *APIParamOption {
	return customFieldOption(id, value)
}

// customFieldOption returns an option that sets a custom field value for
// Text, Sentence and Number types.
func customFieldOption[T string | float64](id int, value T) *APIParamOption {
	return &APIParamOption{
		Type: ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := validate.ValidateCustomFieldID(id); ve != nil {
				return ve
			}

			name := ParamCustomField.Value()
			switch v := any(value).(type) {
			case string:
				if v == "" {
					return validation.NewError(name, fmt.Sprintf("%s value must not be empty", name))
				}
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
			if ve := validate.ValidateCustomFieldID(id); ve != nil {
				return ve
			}
			return validate.ValidateDateFormat(ParamCustomField.Value(), date)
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
			if ve := validate.ValidateCustomFieldID(id); ve != nil {
				return ve
			}
			return validateItemIDs(itemIDs)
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
			return validate.ValidateCustomFieldID(id)
		},
		SetFunc: func(vals url.Values) error {
			key := fmt.Sprintf("customField_%d_otherValue", id)
			vals.Set(key, value)
			return nil
		},
	}
}

// validateItemIDs validates that every element of ids is at least 1.
func validateItemIDs(ids []int) *validation.Error {
	for _, id := range ids {
		if id < 1 {
			return validation.NewError("customField_itemID", fmt.Sprintf("customField itemID must not be less than 1, got %d", id))
		}
	}
	return nil
}
