package issue

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// WithCustomField returns a *option.APIParamOption that sets a custom field value for
// Text, Sentence and Number types.
func WithCustomField[T string | float64](id int, value T) *option.APIParamOption {
	return &option.APIParamOption{
		Type: option.ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := validate.ValidateCustomFieldID(id); ve != nil {
				return ve
			}

			name := option.ParamCustomField.Value()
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

// WithCustomFieldDate returns a *option.APIParamOption that sets the value of a
// Date type custom field. The date must be formatted as yyyy-MM-dd.
func WithCustomFieldDate(id int, date string) *option.APIParamOption {
	return &option.APIParamOption{
		Type: option.ParamCustomField,
		CheckFunc: func() *validation.Error {
			if ve := validate.ValidateCustomFieldID(id); ve != nil {
				return ve
			}
			return validate.ValidateDateFormat(option.ParamCustomField.Value(), date)
		},
		SetFunc: func(vals url.Values) error {
			vals.Set(fmt.Sprintf("customField_%d", id), date)
			return nil
		},
	}
}

// WithCustomFieldItems returns a *option.APIParamOption that sets predefined item selections
// for list-type custom fields.
func WithCustomFieldItems(id int, itemIDs []int) *option.APIParamOption {
	return &option.APIParamOption{
		Type: option.ParamCustomField,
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

// WithCustomFieldOther returns a *option.APIParamOption that sets the free-text "Other"
// value for list-type custom fields where allowInput is enabled.
func WithCustomFieldOther(id int, value string) *option.APIParamOption {
	return &option.APIParamOption{
		Type: option.ParamCustomField,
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

func validateItemIDs(ids []int) *validation.Error {
	for _, id := range ids {
		if id < 1 {
			return validation.NewError("customField_itemID", fmt.Sprintf("customField itemID must not be less than 1, got %d", id))
		}
	}
	return nil
}
