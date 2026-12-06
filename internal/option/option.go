// Package option provides the request-option builder mechanism (APIParamOption,
// OptionService, ApplyOptions) used by the services of the root package.
package option

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/nattokin/go-backlog/internal/validation"
)

// Backlog API request parameter keys. Keys ending in "[]" are array
// parameters that may be repeated.
const (
	ParamActivityTypeIDs                   APIParamOptionType = "activityTypeId[]"
	ParamActualHours                       APIParamOptionType = "actualHours"
	ParamAlreadyRead                       APIParamOptionType = "alreadyRead"
	ParamAll                               APIParamOptionType = "all"
	ParamAllEvent                          APIParamOptionType = "allEvent"
	ParamAllowAddItem                      APIParamOptionType = "allowAddItem"
	ParamAllowInput                        APIParamOptionType = "allowInput"
	ParamApplicableIssueTypeIDs            APIParamOptionType = "applicableIssueTypes[]"
	ParamArchived                          APIParamOptionType = "archived"
	ParamAssigneeID                        APIParamOptionType = "assigneeId"
	ParamAssigneeIDs                       APIParamOptionType = "assigneeId[]"
	ParamAttachment                        APIParamOptionType = "attachment"
	ParamAttachmentIDs                     APIParamOptionType = "attachmentId[]"
	ParamBase                              APIParamOptionType = "base"
	ParamBranch                            APIParamOptionType = "branch"
	ParamCategoryIDs                       APIParamOptionType = "categoryId[]"
	ParamChartEnabled                      APIParamOptionType = "chartEnabled"
	ParamColor                             APIParamOptionType = "color"
	ParamComment                           APIParamOptionType = "comment"
	ParamCommentID                         APIParamOptionType = "commentId"
	ParamContent                           APIParamOptionType = "content"
	ParamCount                             APIParamOptionType = "count"
	ParamCreatedSince                      APIParamOptionType = "createdSince"
	ParamCreatedUntil                      APIParamOptionType = "createdUntil"
	ParamCreatedUserIDs                    APIParamOptionType = "createdUserId[]"
	ParamCustomField                       APIParamOptionType = "customField"
	ParamDescription                       APIParamOptionType = "description"
	ParamDueDate                           APIParamOptionType = "dueDate"
	ParamDueDateSince                      APIParamOptionType = "dueDateSince"
	ParamDueDateUntil                      APIParamOptionType = "dueDateUntil"
	ParamEstimatedHours                    APIParamOptionType = "estimatedHours"
	ParamExcludeGroupMembers               APIParamOptionType = "excludeGroupMembers"
	ParamExpand                            APIParamOptionType = "expand[]"
	ParamGrandchildIssueEnabled            APIParamOptionType = "grandchildIssueEnabled"
	ParamHasDueDate                        APIParamOptionType = "hasDueDate"
	ParamHookURL                           APIParamOptionType = "hookUrl"
	ParamIDs                               APIParamOptionType = "id[]"
	ParamInitialDate                       APIParamOptionType = "initialDate"
	ParamInitialShift                      APIParamOptionType = "initialShift"
	ParamInitialValue                      APIParamOptionType = "initialValue"
	ParamInitialValueType                  APIParamOptionType = "initialValueType"
	ParamIssueID                           APIParamOptionType = "issueId"
	ParamIssueIDs                          APIParamOptionType = "issueId[]"
	ParamIssueTypeID                       APIParamOptionType = "issueTypeId"
	ParamIssueTypeIDs                      APIParamOptionType = "issueTypeId[]"
	ParamItems                             APIParamOptionType = "items[]"
	ParamKey                               APIParamOptionType = "key"
	ParamKeyword                           APIParamOptionType = "keyword"
	ParamMailNotify                        APIParamOptionType = "mailNotify"
	ParamMax                               APIParamOptionType = "max"
	ParamMaxID                             APIParamOptionType = "maxId"
	ParamMilestoneIDs                      APIParamOptionType = "milestoneId[]"
	ParamMin                               APIParamOptionType = "min"
	ParamMinID                             APIParamOptionType = "minId"
	ParamName                              APIParamOptionType = "name"
	ParamNote                              APIParamOptionType = "note"
	ParamNotifiedUserIDs                   APIParamOptionType = "notifiedUserId[]"
	ParamOffset                            APIParamOptionType = "offset"
	ParamOrder                             APIParamOptionType = "order"
	ParamParentChild                       APIParamOptionType = "parentChild"
	ParamParentIssueID                     APIParamOptionType = "parentIssueId"
	ParamParentIssueIDs                    APIParamOptionType = "parentIssueId[]"
	ParamPriorityID                        APIParamOptionType = "priorityId"
	ParamPriorityIDs                       APIParamOptionType = "priorityId[]"
	ParamProjectIDs                        APIParamOptionType = "projectId[]"
	ParamProjectLeaderCanEditProjectLeader APIParamOptionType = "projectLeaderCanEditProjectLeader"
	ParamPullRequestCommentID              APIParamOptionType = "pullRequestCommentId"
	ParamPullRequestID                     APIParamOptionType = "pullRequestId"
	ParamReleaseDueDate                    APIParamOptionType = "releaseDueDate"
	ParamRequired                          APIParamOptionType = "required"
	ParamResolutionID                      APIParamOptionType = "resolutionId"
	ParamResolutionIDs                     APIParamOptionType = "resolutionId[]"
	ParamResourceAlreadyRead               APIParamOptionType = "resourceAlreadyRead"
	ParamSenderID                          APIParamOptionType = "senderId"
	ParamSharedFile                        APIParamOptionType = "sharedFile"
	ParamSince                             APIParamOptionType = "since"
	ParamSort                              APIParamOptionType = "sort"
	ParamStartDate                         APIParamOptionType = "startDate"
	ParamStartDateSince                    APIParamOptionType = "startDateSince"
	ParamStartDateUntil                    APIParamOptionType = "startDateUntil"
	ParamStatusID                          APIParamOptionType = "statusId"
	ParamStatusIDs                         APIParamOptionType = "statusId[]"
	ParamSubtaskingEnabled                 APIParamOptionType = "subtaskingEnabled"
	ParamSummary                           APIParamOptionType = "summary"
	ParamTemplateDescription               APIParamOptionType = "templateDescription"
	ParamTemplateSummary                   APIParamOptionType = "templateSummary"
	ParamTextFormattingRule                APIParamOptionType = "textFormattingRule"
	ParamTypeID                            APIParamOptionType = "typeId"
	ParamUnit                              APIParamOptionType = "unit"
	ParamUntil                             APIParamOptionType = "until"
	ParamUpdatedSince                      APIParamOptionType = "updatedSince"
	ParamUpdatedUntil                      APIParamOptionType = "updatedUntil"
	ParamVersionIDs                        APIParamOptionType = "versionId[]"
	ParamWebhookActivityTypeIDs            APIParamOptionType = "activityTypeIds[]"
	ParamWikiID                            APIParamOptionType = "wikiId"
)

// APIParamOptionType represents a distinct parameter key for Backlog API requests.
type APIParamOptionType string

// Value returns the parameter key as sent to the Backlog API.
func (t APIParamOptionType) Value() string {
	return string(t)
}

// OptionService provides builder methods for constructing *APIParamOption values.
// Each XxxOptionService selectively exposes only the valid methods for its API endpoint.
type OptionService struct{}

// APIParamOption is the option type used for all API request parameters.
//
// It pairs an API parameter key with optional validation (CheckFunc) and
// the logic to write the value into url.Values (SetFunc).
// OptionService builder methods return instances of this struct.
type APIParamOption struct {
	Type      APIParamOptionType       // canonical API parameter key
	KeyFunc   func() string            // optional; overrides key() when set
	CheckFunc func() *validation.Error // optional validation; nil means no validation
	SetFunc   func(url.Values) error   // applies the value to the request parameters
}

// Key returns the API parameter key. If KeyFunc is set it takes precedence over
// the default derived from Type, allowing root-package RequestOption
// implementations to be wrapped as *APIParamOption without losing their key.
func (o *APIParamOption) Key() string {
	if o.KeyFunc != nil {
		return o.KeyFunc()
	}
	return o.Type.Value()
}

// Check runs the option's validation and returns a *validation.Error if it
// fails, or nil if validation passes (including when CheckFunc is nil).
func (o *APIParamOption) Check() *validation.Error {
	if o.CheckFunc != nil {
		return o.CheckFunc()
	}
	return nil
}

// Set writes the option's value into v. It panics if SetFunc is nil, since
// every option built by OptionService has a setter.
func (o *APIParamOption) Set(v url.Values) error {
	if o.SetFunc == nil {
		panic("option has no setter")
	}
	return o.SetFunc(v)
}

// InvalidOptionKeyError represents an error for an invalid option key.
type InvalidOptionKeyError struct {
	Invalid   string
	ValidList []string
}

// NewInvalidOptionKeyError returns an *InvalidOptionKeyError for the key
// invalid, listing validList as the keys allowed for the operation.
func NewInvalidOptionKeyError(invalid string, validList []APIParamOptionType) *InvalidOptionKeyError {
	validKeys := []string{}
	for _, v := range validList {
		validKeys = append(validKeys, v.Value())
	}

	return &InvalidOptionKeyError{
		Invalid:   invalid,
		ValidList: validKeys,
	}
}

// Error implements the error interface.
func (e *InvalidOptionKeyError) Error() string {
	return fmt.Sprintf("invalid option key %q (allowed: %s)", e.Invalid, strings.Join(e.ValidList, ", "))
}

// InvalidOptionError represents an error for an invalid option, such as a
// nil option passed to ApplyOptions.
type InvalidOptionError struct {
	message string
}

// NewInvalidOptionError returns an *InvalidOptionError with the given message.
func NewInvalidOptionError(msg string) *InvalidOptionError {
	return &InvalidOptionError{message: msg}
}

// Error implements the error interface.
func (e *InvalidOptionError) Error() string {
	return e.message
}

// ValidateOption checks whether the given option key is permitted for the current API operation.
func ValidateOption(optionKey string, validOptions []APIParamOptionType) error {
	for _, valid := range validOptions {
		if optionKey == valid.Value() {
			return nil
		}
	}
	return NewInvalidOptionKeyError(optionKey, validOptions)
}

// ApplyOptions validates and applies request options to the given url.Values.
// Validation errors from Check() are collected into validation.Errors and returned
// together so callers can inspect all invalid inputs at once.
// InvalidOptionKeyError and nil options are returned immediately.
func ApplyOptions(v url.Values, validTypes []APIParamOptionType, opts ...*APIParamOption) error {
	var errs validation.Errors

	for _, opt := range opts {
		if opt == nil {
			return NewInvalidOptionError("nil option is not allowed")
		}
		if err := ValidateOption(opt.Key(), validTypes); err != nil {
			return err
		}
		if ve := opt.Check(); ve != nil {
			errs = append(errs, ve)
			continue
		}
		if err := opt.Set(v); err != nil {
			return err
		}
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// ApplyOptionsWithFixed validates and applies the options built from a
// method's fixed (required) arguments together with the caller-supplied opts.
//
// fixed are checked first, in order, so their validation errors come before
// those of opts. opts are applied with [ApplyOptions] against validTypes,
// which must not contain the keys of fixed: an option that tries to set a
// fixed argument's key is therefore rejected with an InvalidOptionKeyError
// instead of silently overriding the argument. fixed are written to v only
// when every check passes.
func ApplyOptionsWithFixed(v url.Values, validTypes []APIParamOptionType, fixed []*APIParamOption, opts ...*APIParamOption) error {
	var errs validation.Errors
	for _, f := range fixed {
		if ve := f.Check(); ve != nil {
			errs = append(errs, ve)
		}
	}
	if err := MergeValidationErrors(errs, ApplyOptions(v, validTypes, opts...)); err != nil {
		return err
	}
	for _, f := range fixed {
		if err := f.Set(v); err != nil {
			return err
		}
	}
	return nil
}

// MergeValidationErrors merges the error returned by ApplyOptions (optErr)
// into an already-collected validation.Errors value (ves) and returns a
// single error to propagate to the caller.
//
// If optErr is nil, MergeValidationErrors returns ves as an error only if it
// is non-empty (nil otherwise). If optErr is itself a validation.Errors
// value, its elements are appended to ves before that same check. If optErr
// is any other error (InvalidOptionError, InvalidOptionKeyError, or a
// SetFunc failure), it is a fail-fast error: it is returned as-is and ves is
// discarded, matching ApplyOptions' fail-fast semantics.
func MergeValidationErrors(ves validation.Errors, optErr error) error {
	if optErr != nil {
		var optVes validation.Errors
		if !errors.As(optErr, &optVes) {
			return optErr
		}
		ves = append(ves, optVes...)
	}
	if len(ves) > 0 {
		return ves
	}
	return nil
}
