package backlog

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  CustomField models
// ──────────────────────────────────────────────────────────────

// CustomField represents a custom field defined in the project.
//
// The type-specific settings are set only for the matching custom field type
// and hold their zero value otherwise:
//   - Min, Max, InitialValue, Unit: number type
//   - MinDate, MaxDate, InitialDate: date type
//   - AllowInput: checkbox and radio types
//
// Min, Max and InitialValue are pointers because 0 is a valid setting.
// MinDate, MaxDate and InitialDate.Date hold midnight UTC of the date
// (e.g. 2024-01-15T00:00:00Z is 2024-01-15), in the same way as the StartDate field of [Version].
// Use t.Format(time.DateOnly) to get the date.
type CustomField struct {
	ID                     int
	Type                   CustomFieldType
	Name                   string
	Description            string
	Required               bool
	ApplicableIssueTypeIDs []int
	AllowAddItem           bool
	Items                  []*CustomFieldItem

	Min          *float64
	Max          *float64
	InitialValue *float64
	Unit         string
	MinDate      time.Time
	MaxDate      time.Time
	InitialDate  *CustomFieldInitialDate
	AllowInput   bool

	ProjectID    int
	UseIssueType bool
	DisplayOrder int
	Version      int64
}

// CustomFieldInitialDate represents how the initial value of a date type [CustomField] is decided.
type CustomFieldInitialDate struct {
	InitialValueType CustomFieldInitialValueType
	Shift            int
	Date             time.Time
}

// CustomFieldItem represents one item in a list type [CustomField].
type CustomFieldItem struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	DisplayOrder int    `json:"displayOrder"`
}

// ──────────────────────────────────────────────────────────────
//  ProjectCustomFieldService
// ──────────────────────────────────────────────────────────────

var projectCustomFieldCreateValidTypes = []option.ParamType{
	option.ParamDescription,
	option.ParamRequired,
	option.ParamApplicableIssueTypeIDs,
	option.ParamMin,
	option.ParamMax,
	option.ParamInitialValue,
	option.ParamUnit,
	option.ParamInitialValueType,
	option.ParamInitialDate,
	option.ParamInitialShift,
	option.ParamItems,
	option.ParamAllowInput,
	option.ParamAllowAddItem,
}

var projectCustomFieldUpdateValidTypes = []option.ParamType{
	option.ParamName,
	option.ParamDescription,
	option.ParamRequired,
	option.ParamApplicableIssueTypeIDs,
	option.ParamMin,
	option.ParamMax,
	option.ParamInitialValue,
	option.ParamUnit,
	option.ParamInitialValueType,
	option.ParamInitialDate,
	option.ParamInitialShift,
	option.ParamItems,
	option.ParamAllowInput,
	option.ParamAllowAddItem,
	option.ClearApplicableIssueTypeIDs,
	option.ClearItems,
}

// ProjectCustomFieldService handles communication with the project custom-field-related
// methods of the Backlog API.
type ProjectCustomFieldService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectCustomFieldService] methods.
	Option *ProjectCustomFieldOptionService
}

// List returns a list of custom fields in a project.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-custom-field-list/
func (s *ProjectCustomFieldService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*CustomField, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "customFields")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.CustomField{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return customFieldsFromModel(v), nil
}

// Create creates a new custom field in the project.
//
// fieldType specifies the custom field type.
// Use the [CustomFieldType] constants; other positive values are sent to the API as is.
//
// Only administrators and project administrators can use this method.
//
// This method supports the following options returned by methods in
// [ProjectCustomFieldOptionService]:
//   - [ProjectCustomFieldOptionService.WithDescription]
//   - [ProjectCustomFieldOptionService.WithRequired]
//   - [ProjectCustomFieldOptionService.WithApplicableIssueTypeIDs]
//   - [ProjectCustomFieldOptionService.WithMin] (Number type)
//   - [ProjectCustomFieldOptionService.WithMax] (Number type)
//   - [ProjectCustomFieldOptionService.WithInitialValue] (Number type)
//   - [ProjectCustomFieldOptionService.WithUnit] (Number type)
//   - [ProjectCustomFieldOptionService.WithInitialValueType] (Date type)
//   - [ProjectCustomFieldOptionService.WithInitialDate] (Date type)
//   - [ProjectCustomFieldOptionService.WithInitialShift] (Date type)
//   - [ProjectCustomFieldOptionService.WithMinDate] (Date type)
//   - [ProjectCustomFieldOptionService.WithMaxDate] (Date type)
//   - [ProjectCustomFieldOptionService.WithItems] (List types)
//   - [ProjectCustomFieldOptionService.WithAllowInput] (List types)
//   - [ProjectCustomFieldOptionService.WithAllowAddItem] (List types)
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-custom-field/
func (s *ProjectCustomFieldService) Create(ctx context.Context, projectIDOrKey string, fieldType CustomFieldType, name string, opts ...RequestOption) (*CustomField, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithFieldType("fieldType", int(fieldType)), option.WithName("name", name)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, projectCustomFieldCreateValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "customFields")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.CustomField{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return customFieldFromModel(&v), nil
}

// Update updates a custom field in a project.
//
// Only administrators and project administrators can use this method.
//
// At least one option that sets a parameter is required.
//
// This method supports the following options returned by methods in
// [ProjectCustomFieldOptionService]:
//   - [ProjectCustomFieldOptionService.WithName]
//   - [ProjectCustomFieldOptionService.WithDescription]
//   - [ProjectCustomFieldOptionService.WithRequired]
//   - [ProjectCustomFieldOptionService.WithApplicableIssueTypeIDs]
//   - [ProjectCustomFieldOptionService.WithMin] (Number type)
//   - [ProjectCustomFieldOptionService.WithMax] (Number type)
//   - [ProjectCustomFieldOptionService.WithInitialValue] (Number type)
//   - [ProjectCustomFieldOptionService.WithUnit] (Number type)
//   - [ProjectCustomFieldOptionService.WithInitialValueType] (Date type)
//   - [ProjectCustomFieldOptionService.WithInitialDate] (Date type)
//   - [ProjectCustomFieldOptionService.WithInitialShift] (Date type)
//   - [ProjectCustomFieldOptionService.WithMinDate] (Date type)
//   - [ProjectCustomFieldOptionService.WithMaxDate] (Date type)
//   - [ProjectCustomFieldOptionService.WithItems] (List types)
//   - [ProjectCustomFieldOptionService.WithAllowInput] (List types)
//   - [ProjectCustomFieldOptionService.WithAllowAddItem] (List types)
//   - [ProjectCustomFieldOptionService.WithoutApplicableIssueTypes]
//   - [ProjectCustomFieldOptionService.WithoutItems] (List types)
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-custom-field/
func (s *ProjectCustomFieldService) Update(ctx context.Context, projectIDOrKey string, customFieldID int, opt RequestOption, opts ...RequestOption) (*CustomField, error) {
	form := url.Values{}
	options := append([]*option.Option{toInnerOption(opt)}, toInnerOptions(opts)...)

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CustomFieldID(customFieldID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.ApplyRequired(form, &cfg, projectCustomFieldUpdateValidTypes, options...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "customFields", strconv.Itoa(customFieldID))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.CustomField{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return customFieldFromModel(&v), nil
}

// Delete deletes a custom field from a project.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-custom-field/
func (s *ProjectCustomFieldService) Delete(ctx context.Context, projectIDOrKey string, customFieldID int, opts ...RequestOption) (*CustomField, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CustomFieldID(customFieldID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "customFields", strconv.Itoa(customFieldID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.CustomField{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return customFieldFromModel(&v), nil
}

// AddListItem adds a list item to a list type custom field.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-list-item-for-list-type-custom-field/
func (s *ProjectCustomFieldService) AddListItem(ctx context.Context, projectIDOrKey string, customFieldID int, name string, opts ...RequestOption) (*CustomField, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithName("name", name)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CustomFieldID(customFieldID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "customFields", strconv.Itoa(customFieldID), "items")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.CustomField{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return customFieldFromModel(&v), nil
}

// UpdateListItem updates a list item in a list type custom field.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-list-item-for-list-type-custom-field/
func (s *ProjectCustomFieldService) UpdateListItem(ctx context.Context, projectIDOrKey string, customFieldID, itemID int, name string, opts ...RequestOption) (*CustomField, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithName("name", name)}

	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CustomFieldID(customFieldID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.ItemID(itemID); ve != nil {
		ves = append(ves, ve)
	}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "customFields", strconv.Itoa(customFieldID), "items", strconv.Itoa(itemID))
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.CustomField{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return customFieldFromModel(&v), nil
}

// DeleteListItem deletes a list item from a list type custom field.
//
// Only administrators and project administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-list-item-for-list-type-custom-field/
func (s *ProjectCustomFieldService) DeleteListItem(ctx context.Context, projectIDOrKey string, customFieldID, itemID int, opts ...RequestOption) (*CustomField, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.CustomFieldID(customFieldID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.ItemID(itemID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "customFields", strconv.Itoa(customFieldID), "items", strconv.Itoa(itemID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.CustomField{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return customFieldFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  ProjectCustomFieldOptionService
// ──────────────────────────────────────────────────────────────

// ProjectCustomFieldOptionService provides the option builders for the methods of
// ProjectCustomFieldService.
type ProjectCustomFieldOptionService struct{}

// WithName sets the custom field name.
func (s *ProjectCustomFieldOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: option.WithName("name", name).SetName("WithName")}
}

// WithDescription sets the custom field description.
func (s *ProjectCustomFieldOptionService) WithDescription(description string) RequestOption {
	return &requestOption{opt: option.WithDescription(description).SetName("WithDescription")}
}

// WithRequired sets whether the custom field is required.
func (s *ProjectCustomFieldOptionService) WithRequired(required bool) RequestOption {
	return &requestOption{opt: option.WithRequired(required).SetName("WithRequired")}
}

// WithApplicableIssueTypeIDs sets the issue type IDs to which the custom field applies.
// ids must not be empty. To apply the custom field to all issue types, leave
// this option out on create, and use
// [ProjectCustomFieldOptionService.WithoutApplicableIssueTypes] on update.
func (s *ProjectCustomFieldOptionService) WithApplicableIssueTypeIDs(ids []int) RequestOption {
	return &requestOption{opt: option.WithApplicableIssueTypeIDs("ids", ids).SetName("WithApplicableIssueTypeIDs")}
}

// WithMin sets the minimum value for a number type custom field.
//
// Returns an error if min is NaN or infinite.
func (s *ProjectCustomFieldOptionService) WithMin(min float64) RequestOption {
	return &requestOption{opt: option.WithMin(min).SetName("WithMin")}
}

// WithMax sets the maximum value for a number type custom field.
//
// Returns an error if max is NaN or infinite.
func (s *ProjectCustomFieldOptionService) WithMax(max float64) RequestOption {
	return &requestOption{opt: option.WithMax(max).SetName("WithMax")}
}

// WithInitialValue sets the initial value for a number type custom field.
//
// Returns an error if value is NaN or infinite.
func (s *ProjectCustomFieldOptionService) WithInitialValue(value float64) RequestOption {
	return &requestOption{opt: option.WithInitialValue(value).SetName("WithInitialValue")}
}

// WithUnit sets the unit string for a number type custom field.
func (s *ProjectCustomFieldOptionService) WithUnit(unit string) RequestOption {
	return &requestOption{opt: option.WithUnit(unit).SetName("WithUnit")}
}

// WithInitialValueType sets how the initial value of a date type custom field is decided.
// Use the [CustomFieldInitialValueType] constants; other positive values are sent to the API as is.
func (s *ProjectCustomFieldOptionService) WithInitialValueType(initialValueType CustomFieldInitialValueType) RequestOption {
	return &requestOption{opt: option.WithInitialValueType("initialValueType", int(initialValueType)).SetName("WithInitialValueType")}
}

// WithInitialDate sets the initial date ("yyyy-MM-dd") for a date type custom field
// when the initial value type is [CustomFieldInitialValueTypeDate].
func (s *ProjectCustomFieldOptionService) WithInitialDate(date string) RequestOption {
	return &requestOption{opt: option.WithInitialDate("date", date).SetName("WithInitialDate")}
}

// WithInitialShift sets the number of days to shift from today for a date type custom field
// when the initial value type is [CustomFieldInitialValueTypeShift].
func (s *ProjectCustomFieldOptionService) WithInitialShift(days int) RequestOption {
	return &requestOption{opt: option.WithInitialShift(days).SetName("WithInitialShift")}
}

// WithMinDate sets the minimum date ("yyyy-MM-dd") for a date type custom field.
// Use WithMin for a number type custom field.
func (s *ProjectCustomFieldOptionService) WithMinDate(date string) RequestOption {
	return &requestOption{opt: option.WithMinDate("date", date).SetName("WithMinDate")}
}

// WithMaxDate sets the maximum date ("yyyy-MM-dd") for a date type custom field.
// Use WithMax for a number type custom field.
func (s *ProjectCustomFieldOptionService) WithMaxDate(date string) RequestOption {
	return &requestOption{opt: option.WithMaxDate("date", date).SetName("WithMaxDate")}
}

// WithItems sets the list items for a list type custom field.
// items must not be empty. To remove all the items on update, use
// [ProjectCustomFieldOptionService.WithoutItems].
func (s *ProjectCustomFieldOptionService) WithItems(items []string) RequestOption {
	return &requestOption{opt: option.WithItems("items", items).SetName("WithItems")}
}

// WithAllowInput sets whether free-text input is allowed for a list type custom field.
func (s *ProjectCustomFieldOptionService) WithAllowInput(enabled bool) RequestOption {
	return &requestOption{opt: option.WithAllowInput(enabled).SetName("WithAllowInput")}
}

// WithAllowAddItem sets whether users can add new items to a list type custom field.
func (s *ProjectCustomFieldOptionService) WithAllowAddItem(enabled bool) RequestOption {
	return &requestOption{opt: option.WithAllowAddItem(enabled).SetName("WithAllowAddItem")}
}

// WithoutApplicableIssueTypes removes the limit on the issue types to which the
// custom field applies, so that it applies to all issue types.
func (s *ProjectCustomFieldOptionService) WithoutApplicableIssueTypes() RequestOption {
	return &requestOption{opt: option.WithoutApplicableIssueTypes().SetName("WithoutApplicableIssueTypes")}
}

// WithoutItems removes all the list items of a list type custom field.
func (s *ProjectCustomFieldOptionService) WithoutItems() RequestOption {
	return &requestOption{opt: option.WithoutItems().SetName("WithoutItems")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectCustomFieldService(method *client.Method) *ProjectCustomFieldService {
	return &ProjectCustomFieldService{
		method: method,

		Option: newProjectCustomFieldOptionService(),
	}
}

func newProjectCustomFieldOptionService() *ProjectCustomFieldOptionService {
	return &ProjectCustomFieldOptionService{}
}
