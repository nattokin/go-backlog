// Package option provides the request options used by the services of the
// root package: the Option type, the builder functions (WithName, WithCount,
// ...) that return them, and Apply, which validates and applies them.
package option

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/nattokin/go-backlog/internal/validation"
)

// Backlog API request parameter keys. Keys ending in "[]" are array
// parameters that may be repeated.
const (
	ParamActivityTypeIDs                   ParamType = "activityTypeId[]"
	ParamActualHours                       ParamType = "actualHours"
	ParamAlreadyRead                       ParamType = "alreadyRead"
	ParamAddLast                           ParamType = "addLast"
	ParamAll                               ParamType = "all"
	ParamAllEvent                          ParamType = "allEvent"
	ParamAllowAddItem                      ParamType = "allowAddItem"
	ParamAllowInput                        ParamType = "allowInput"
	ParamApplicableIssueTypeIDs            ParamType = "applicableIssueTypes[]"
	ParamArchived                          ParamType = "archived"
	ParamAssigneeID                        ParamType = "assigneeId"
	ParamAssigneeIDs                       ParamType = "assigneeId[]"
	ParamAttachment                        ParamType = "attachment"
	ParamAttachmentIDs                     ParamType = "attachmentId[]"
	ParamBase                              ParamType = "base"
	ParamBranch                            ParamType = "branch"
	ParamCategoryIDs                       ParamType = "categoryId[]"
	ParamChartEnabled                      ParamType = "chartEnabled"
	ParamColor                             ParamType = "color"
	ParamComment                           ParamType = "comment"
	ParamCommentID                         ParamType = "commentId"
	ParamContent                           ParamType = "content"
	ParamCount                             ParamType = "count"
	ParamCreatedSince                      ParamType = "createdSince"
	ParamCreatedUntil                      ParamType = "createdUntil"
	ParamCreatedUserIDs                    ParamType = "createdUserId[]"
	ParamCustomField                       ParamType = "customField"
	ParamDescription                       ParamType = "description"
	ParamDueDate                           ParamType = "dueDate"
	ParamDueDateSince                      ParamType = "dueDateSince"
	ParamDueDateUntil                      ParamType = "dueDateUntil"
	ParamEmoji                             ParamType = "emoji"
	ParamEstimatedHours                    ParamType = "estimatedHours"
	ParamExcludeGroupMembers               ParamType = "excludeGroupMembers"
	ParamExpand                            ParamType = "expand[]"
	ParamGrandchildIssueEnabled            ParamType = "grandchildIssueEnabled"
	ParamHasDueDate                        ParamType = "hasDueDate"
	ParamHookURL                           ParamType = "hookUrl"
	ParamIDs                               ParamType = "id[]"
	ParamInitialDate                       ParamType = "initialDate"
	ParamInitialShift                      ParamType = "initialShift"
	ParamInitialValue                      ParamType = "initialValue"
	ParamInitialValueType                  ParamType = "initialValueType"
	ParamIssueID                           ParamType = "issueId"
	ParamIssueIDs                          ParamType = "issueId[]"
	ParamIssueTypeID                       ParamType = "issueTypeId"
	ParamIssueTypeIDs                      ParamType = "issueTypeId[]"
	ParamItems                             ParamType = "items[]"
	ParamKey                               ParamType = "key"
	ParamKeyword                           ParamType = "keyword"
	ParamMailNotify                        ParamType = "mailNotify"
	ParamMax                               ParamType = "max"
	ParamMaxID                             ParamType = "maxId"
	ParamMilestoneIDs                      ParamType = "milestoneId[]"
	ParamMin                               ParamType = "min"
	ParamMinID                             ParamType = "minId"
	ParamName                              ParamType = "name"
	ParamNote                              ParamType = "note"
	ParamNotifiedUserIDs                   ParamType = "notifiedUserId[]"
	ParamOffset                            ParamType = "offset"
	ParamOrder                             ParamType = "order"
	ParamParentChild                       ParamType = "parentChild"
	ParamParentID                          ParamType = "parentId"
	ParamParentIssueID                     ParamType = "parentIssueId"
	ParamParentIssueIDs                    ParamType = "parentIssueId[]"
	ParamPriorityID                        ParamType = "priorityId"
	ParamPriorityIDs                       ParamType = "priorityId[]"
	ParamProjectIDs                        ParamType = "projectId[]"
	ParamProjectLeaderCanEditProjectLeader ParamType = "projectLeaderCanEditProjectLeader"
	ParamPullRequestCommentID              ParamType = "pullRequestCommentId"
	ParamPullRequestID                     ParamType = "pullRequestId"
	ParamReleaseDueDate                    ParamType = "releaseDueDate"
	ParamRequired                          ParamType = "required"
	ParamResolutionID                      ParamType = "resolutionId"
	ParamResolutionIDs                     ParamType = "resolutionId[]"
	ParamResourceAlreadyRead               ParamType = "resourceAlreadyRead"
	ParamSenderID                          ParamType = "senderId"
	ParamSharedFile                        ParamType = "sharedFile"
	ParamSince                             ParamType = "since"
	ParamSort                              ParamType = "sort"
	ParamStartDate                         ParamType = "startDate"
	ParamStartDateSince                    ParamType = "startDateSince"
	ParamStartDateUntil                    ParamType = "startDateUntil"
	ParamStatusID                          ParamType = "statusId"
	ParamStatusIDs                         ParamType = "statusId[]"
	ParamSubtaskingEnabled                 ParamType = "subtaskingEnabled"
	ParamSummary                           ParamType = "summary"
	ParamTemplateDescription               ParamType = "templateDescription"
	ParamTemplateSummary                   ParamType = "templateSummary"
	ParamTextFormattingRule                ParamType = "textFormattingRule"
	ParamTitle                             ParamType = "title"
	ParamTypeID                            ParamType = "typeId"
	ParamUnit                              ParamType = "unit"
	ParamUntil                             ParamType = "until"
	ParamUpdatedSince                      ParamType = "updatedSince"
	ParamUpdatedUntil                      ParamType = "updatedUntil"
	ParamUseDevAttributes                  ParamType = "useDevAttributes"
	ParamUseDocument                       ParamType = "useDocument"
	ParamUseFileSharing                    ParamType = "useFileSharing"
	ParamUseGit                            ParamType = "useGit"
	ParamUseOriginalImageSizeAtWiki        ParamType = "useOriginalImageSizeAtWiki"
	ParamUseResolvedForChart               ParamType = "useResolvedForChart"
	ParamUseWiki                           ParamType = "useWiki"
	ParamUseWikiTreeView                   ParamType = "useWikiTreeView"
	ParamVersionIDs                        ParamType = "versionId[]"
	ParamWebhookActivityTypeIDs            ParamType = "activityTypeIds[]"
	ParamWikiID                            ParamType = "wikiId"
)

// Types of the options that clear a field. They differ from the types of the
// options that set the field, since not every operation that sets a field can
// clear it. They are never sent: the leading underscore marks that they are
// not parameter keys.
const (
	ClearActualHours            ParamType = "_clearActualHours"
	ClearApplicableIssueTypeIDs ParamType = "_clearApplicableIssueTypes"
	ClearAssigneeID             ParamType = "_clearAssigneeId"
	ClearCategoryIDs            ParamType = "_clearCategoryId"
	ClearCustomField            ParamType = "_clearCustomField"
	ClearDueDate                ParamType = "_clearDueDate"
	ClearEmoji                  ParamType = "_clearEmoji"
	ClearEstimatedHours         ParamType = "_clearEstimatedHours"
	ClearIssueID                ParamType = "_clearIssueId"
	ClearItems                  ParamType = "_clearItems"
	ClearMilestoneIDs           ParamType = "_clearMilestoneId"
	ClearParentIssueID          ParamType = "_clearParentIssueId"
	ClearReleaseDueDate         ParamType = "_clearReleaseDueDate"
	ClearResolutionID           ParamType = "_clearResolutionId"
	ClearStartDate              ParamType = "_clearStartDate"
	ClearTemplateDescription    ParamType = "_clearTemplateDescription"
	ClearTemplateSummary        ParamType = "_clearTemplateSummary"
	ClearVersionIDs             ParamType = "_clearVersionId"
)

// Types of the options that filter by a field whose request key is generated.
// They differ from the types of the options that set the field, since an
// operation that sets a field does not filter by it. Like the types that clear
// a field, they are never sent.
const (
	FilterCustomField ParamType = "_filterCustomField"
)

// ParamType represents a distinct parameter key for Backlog API requests.
type ParamType string

// Value returns the parameter key as sent to the Backlog API.
func (t ParamType) Value() string {
	return string(t)
}

// Option is the option type used for all API request parameters.
//
// It pairs the type of an API parameter with the request key it writes,
// optional validation (CheckFunc) and the logic to write the value into
// url.Values (SetFunc).
// The builder functions of this package (WithName, WithCount, ...) return it.
// A builder that validates its value takes target, the name of the argument
// as the caller wrote it, such as "count" or "perPage", and reports its
// validation errors for it.
type Option struct {
	Type       ParamType                // the type of API parameter; Apply checks it against the supported types unless it is empty
	KeyFunc    func() string            // optional; the request key the option writes, when it differs from Type
	CheckFunc  func() *validation.Error // optional validation; nil means no validation
	SetFunc    func(url.Values) error   // applies the value to the request parameters
	ConfigFunc func(*CallConfig)        // optional; changes the settings of the call that are not request parameters

	// name is the name of the method that built the option, such as
	// "WithCount", set with SetName. It is empty for an option built from a
	// fixed argument of a method, and for an option the caller implements.
	name string
}

// SetName sets the name of the method that built the option, such as
// "WithCount", and returns o. The name is placed before the messages of the
// option's errors.
func (o *Option) SetName(name string) *Option {
	o.name = name
	return o
}

// Name returns the name set with SetName, or "" if none is set.
func (o *Option) Name() string { return o.name }

// Key returns the request key the option writes. It is KeyFunc() when KeyFunc
// is set, such as "customField_5" for an option of type customField, and
// Type.Value() otherwise. Apply rejects two options with the same key.
func (o *Option) Key() string {
	if o.KeyFunc != nil {
		return o.KeyFunc()
	}
	return o.Type.Value()
}

// Check runs the option's validation and returns a *validation.Error if it
// fails, or nil if validation passes (including when CheckFunc is nil).
// When the option has a name, the message of the error starts with it.
// The error of an option without a name, a custom option, is returned as is,
// since its implementer writes the message.
func (o *Option) Check() *validation.Error {
	if o.CheckFunc == nil {
		return nil
	}
	ve := o.CheckFunc()
	if ve == nil || o.name == "" {
		return ve
	}
	return validation.NewError(ve.Target(), optionErrorMessage(ve.Message(), o))
}

// Set writes the option's value into v. It panics if SetFunc is nil, since
// every option built by the builder functions has a setter.
func (o *Option) Set(v url.Values) error {
	if o.SetFunc == nil {
		panic("option has no setter")
	}
	return o.SetFunc(v)
}

// CallConfig holds the settings of a single API call that are not request
// parameters. Apply writes it with the ConfigFunc of the options, and a method
// of the root package passes it down to the HTTP call that sends the request.
// The zero value means that nothing is set.
type CallConfig struct {
	// ResponseFunc, if set, is called with the response of the call before
	// its status is checked, so it is called for an error status too. It
	// must not read or close the body. It is not called when no response is
	// received. When the call follows redirects, it is called only with the
	// first response.
	ResponseFunc func(*http.Response)
	// RedirectFunc, if set, is called with each response received by following
	// a redirect, in order, after ResponseFunc. Like ResponseFunc, it must not
	// read or close the body.
	RedirectFunc func(*http.Response)
	// JSONFunc, if set, receives the JSON body of a successful response when
	// the call decodes one. It is first called with nil for every request, so
	// that it ends up with nil when the call decodes no JSON, receives an
	// error response, or receives no response.
	JSONFunc func(json.RawMessage)
}

// UnsupportedError reports an option whose type the operation does not
// support.
type UnsupportedError struct {
	// Option is the unsupported option. Its Type is the unsupported type.
	Option *Option
	// Supported are the types the operation supports.
	Supported []ParamType
}

// NewUnsupportedError returns an *UnsupportedError for opt, listing
// supported as the types the operation supports.
func NewUnsupportedError(opt *Option, supported []ParamType) *UnsupportedError {
	return &UnsupportedError{Option: opt, Supported: supported}
}

// Error implements the error interface.
// The message names the option, such as "WithCount: option is not
// supported", and gives its type only for a custom option, such as
// `custom option: option of type "content" is not supported`. It does not
// list the supported types, which are API parameters.
func (e *UnsupportedError) Error() string {
	msg := "option is not supported"
	if e.Option.name == "" {
		msg = fmt.Sprintf("option of type %q is not supported", e.Option.Type.Value())
	}
	return optionErrorMessage(msg, e.Option)
}

// DuplicateError reports options that write the same request key.
type DuplicateError struct {
	// Options are all the options with the same key, two or more, in the
	// order they were passed. The same option can be passed more than once.
	Options []*Option
}

// NewDuplicateError returns a *DuplicateError for first, second and opts,
// which write the same request key.
func NewDuplicateError(first, second *Option, opts ...*Option) *DuplicateError {
	return &DuplicateError{Options: append([]*Option{first, second}, opts...)}
}

// Key returns the request key written by the options.
func (e *DuplicateError) Key() string { return e.Options[0].Key() }

// Error implements the error interface.
// The message names the options, such as "WithCount: option is specified
// more than once". The request key, which is an API parameter, is given only
// to tell a custom option, such as
// `WithCount, custom option: option key "count" is specified more than once`,
// or a custom field, at the end of the message as in "(customField_5)".
func (e *DuplicateError) Error() string {
	var msg string
	switch {
	case slices.ContainsFunc(e.Options, func(o *Option) bool { return o.name == "" }):
		msg = fmt.Sprintf("option key %q is specified more than once", e.Key())
	case slices.Contains([]ParamType{ParamCustomField, FilterCustomField, ClearCustomField}, e.Options[0].Type):
		msg = "option is specified more than once (" + e.Key() + ")"
	default:
		msg = "option is specified more than once"
	}
	return optionErrorMessage(msg, e.Options[0], e.Options[1:]...)
}

// optionErrorMessage returns the message of an error caused by opt, or by
// opt and opts when several options cause it together, such as the options
// of a duplicate.
//
// The names of the options are placed before msg, such as "WithCount: msg",
// or "WithCustomFieldText, WithCustomFieldDate: msg" for two options.
// An option without a name, which the caller implements, is named
// customOptionName. Each name is placed only once.
func optionErrorMessage(msg string, opt *Option, opts ...*Option) string {
	var names []string
	for _, o := range slices.Concat([]*Option{opt}, opts) {
		name := o.name
		if name == "" {
			name = customOptionName
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ") + ": " + msg
}

// customOptionName is the name given in error messages to an option without
// a name, that is, an option the caller implements.
const customOptionName = "custom option"

// InvalidError represents an error for an invalid option, such as a
// nil option passed to Apply.
type InvalidError struct {
	message string
}

// NewInvalidError returns an *InvalidError with the given message.
func NewInvalidError(msg string) *InvalidError {
	return &InvalidError{message: msg}
}

// Error implements the error interface.
func (e *InvalidError) Error() string {
	return e.message
}

// checkDuplicates returns a *DuplicateError for the first key, in the order
// the keys first appear in opts, that more than one option writes. The error
// holds every option with that key. It returns nil if all keys are distinct.
func checkDuplicates(opts []*Option) error {
	var keys []string
	byKey := make(map[string][]*Option, len(opts))
	for _, opt := range opts {
		key := opt.Key()
		if key == "" {
			// An option that writes no request key cannot be duplicated.
			continue
		}
		if _, ok := byKey[key]; !ok {
			keys = append(keys, key)
		}
		byKey[key] = append(byKey[key], opt)
	}

	for _, key := range keys {
		if same := byKey[key]; len(same) > 1 {
			return NewDuplicateError(same[0], same[1], same[2:]...)
		}
	}
	return nil
}

// validateType checks whether the operation supports the type of opt.
func validateType(opt *Option, supported []ParamType) error {
	// An option without a type, such as one that sets only the CallConfig or
	// a custom option that sends a parameter the operation does not list, is
	// not checked.
	if opt.Type == "" || slices.Contains(supported, opt.Type) {
		return nil
	}
	return NewUnsupportedError(opt, supported)
}

// Apply validates and applies request options to the given url.Values and
// CallConfig.
//
// fixed are the options built from a method's fixed (required) arguments, and
// opts are the options supplied by the caller. Pass nil for fixed when the
// method has no fixed arguments. Apply panics if cfg is nil, even when no
// option changes it, so that a method that passes nil fails in its tests.
//
// Apply works in three steps:
//
//  1. It checks how opts are used and returns the first mistake at once.
//     First, for every option, it checks that the option is not nil
//     (InvalidError) and that its Type is in validTypes (UnsupportedError).
//     Then it checks that no two options have the same Key (DuplicateError),
//     reporting every option with the first duplicated key.
//     validTypes must not contain the types of fixed, so an option that
//     tries to set a fixed argument is rejected as unsupported instead of
//     overriding the argument.
//     An option with an empty Type is not checked against validTypes, and
//     an option with an empty Key is not checked for duplicates. Such an
//     option, if it writes to v, is trusted not to break the request.
//  2. It calls Check on fixed and then on opts, and returns the validation
//     errors together as validation.Errors.
//  3. Only when every check passes, it calls Set on fixed and then on opts.
//     An error from Set is returned at once. When every Set succeeds, it
//     calls the ConfigFunc of fixed and then of opts, in order, with cfg.
//
// Nothing is written to v unless every check passes, and nothing is written
// to cfg unless every Set succeeds.
func Apply(v url.Values, cfg *CallConfig, validTypes []ParamType, fixed []*Option, opts ...*Option) error {
	if cfg == nil {
		panic("option: Apply called with a nil CallConfig")
	}

	for _, opt := range opts {
		if opt == nil {
			return NewInvalidError("nil option is not allowed")
		}
		if err := validateType(opt, validTypes); err != nil {
			return err
		}
	}

	if err := checkDuplicates(opts); err != nil {
		return err
	}

	all := slices.Concat(fixed, opts)

	var errs validation.Errors
	for _, o := range all {
		if ve := o.Check(); ve != nil {
			errs = append(errs, ve)
		}
	}
	if len(errs) > 0 {
		return errs
	}

	for _, o := range all {
		if err := o.Set(v); err != nil {
			return err
		}
	}
	for _, o := range all {
		if o.ConfigFunc != nil {
			o.ConfigFunc(cfg)
		}
	}
	return nil
}

// ApplyRequired calls Apply without fixed options, for an operation that has
// nothing to send unless opts set a parameter. If every option is valid but
// nothing is written to v, it returns a validation error for "opt", as
// validation.Errors. v must be empty.
func ApplyRequired(v url.Values, cfg *CallConfig, validTypes []ParamType, opts ...*Option) error {
	if err := Apply(v, cfg, validTypes, nil, opts...); err != nil {
		return err
	}
	if len(v) == 0 {
		return validation.Errors{validation.Invalid("opt", "must include an option that sets a parameter")}
	}
	return nil
}

// MergeValidationErrors merges the error returned by Apply (optErr)
// into an already-collected validation.Errors value (ves) and returns a
// single error to propagate to the caller.
//
// If optErr is nil, MergeValidationErrors returns ves as an error only if it
// is non-empty (nil otherwise). If optErr is itself a validation.Errors
// value, its elements are appended to ves before that same check. If optErr
// is any other error (InvalidError, UnsupportedError, DuplicateError, or a
// SetFunc failure), it is a fail-fast error: it is returned as-is and ves is
// discarded, matching the fail-fast semantics of Apply.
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
