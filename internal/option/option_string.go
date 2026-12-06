package option

import (
	"net/url"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithBase sets `base`.
// The value must not be empty or whitespace-only.
func WithBase(base string) *Option {
	return nonEmptyStringOption(ParamBase, base)
}

// WithBranch sets `branch`.
// The value must not be empty or whitespace-only.
func WithBranch(branch string) *Option {
	return nonEmptyStringOption(ParamBranch, branch)
}

// WithColor sets `color`.
// The value must not be empty or whitespace-only.
func WithColor(color string) *Option {
	return nonEmptyStringOption(ParamColor, color)
}

// WithComment sets `comment`.
func WithComment(comment string) *Option {
	return &Option{
		Type:    ParamComment,
		SetFunc: setStringFunc(ParamComment, comment),
	}
}

// WithContent sets `content`.
// The value must not be empty or whitespace-only.
func WithContent(content string) *Option {
	return nonEmptyStringOption(ParamContent, content)
}

// WithDescription sets `description`.
func WithDescription(description string) *Option {
	return &Option{
		Type:    ParamDescription,
		SetFunc: setStringFunc(ParamDescription, description),
	}
}

// WithHookURL sets `hookUrl`.
// The value must not be empty or whitespace-only.
func WithHookURL(hookURL string) *Option {
	return nonEmptyStringOption(ParamHookURL, hookURL)
}

// WithKey sets `key`.
// The value must not be empty or whitespace-only.
func WithKey(key string) *Option {
	return nonEmptyStringOption(ParamKey, key)
}

// WithKeyword sets `keyword`.
func WithKeyword(keyword string) *Option {
	return &Option{
		Type:    ParamKeyword,
		SetFunc: setStringFunc(ParamKeyword, keyword),
	}
}

// WithIssueSort sets `sort` for the issue list endpoints.
// Only empty or whitespace-only values are rejected; the known sort keys are not checked
// so that values added to the API later can be used.
func WithIssueSort(sort string) *Option {
	return nonEmptyStringOption(ParamSort, sort)
}

// WithName sets `name`.
// The value must not be empty or whitespace-only.
func WithName(name string) *Option {
	return nonEmptyStringOption(ParamName, name)
}

// WithNote sets `note`.
func WithNote(note string) *Option {
	return &Option{
		Type:    ParamNote,
		SetFunc: setStringFunc(ParamNote, note),
	}
}

// WithOrder sets `order`.
// Only empty or whitespace-only values are rejected; the known orders are not checked
// so that values added to the API later can be used.
func WithOrder(order string) *Option {
	return nonEmptyStringOption(ParamOrder, order)
}

// WithSummary sets `summary`.
// The value must not be empty or whitespace-only.
func WithSummary(summary string) *Option {
	return nonEmptyStringOption(ParamSummary, summary)
}

// WithTemplateDescription sets `templateDescription`.
func WithTemplateDescription(description string) *Option {
	return &Option{
		Type:    ParamTemplateDescription,
		SetFunc: setStringFunc(ParamTemplateDescription, description),
	}
}

// WithTemplateSummary sets `templateSummary`.
func WithTemplateSummary(summary string) *Option {
	return &Option{
		Type:    ParamTemplateSummary,
		SetFunc: setStringFunc(ParamTemplateSummary, summary),
	}
}

// WithTextFormattingRule sets `textFormattingRule`.
// Only empty or whitespace-only values are rejected; the known formatting rules are not checked
// so that values added to the API later can be used.
func WithTextFormattingRule(format string) *Option {
	return nonEmptyStringOption(ParamTextFormattingRule, format)
}

// WithUnit sets `unit` for Number type custom fields.
func WithUnit(unit string) *Option {
	return &Option{
		Type:    ParamUnit,
		SetFunc: setStringFunc(ParamUnit, unit),
	}
}

// WithWatchingSort sets `sort` for the watching list endpoint.
// Only empty or whitespace-only values are rejected; the known sort keys are not checked
// so that values added to the API later can be used.
func WithWatchingSort(sort string) *Option {
	return nonEmptyStringOption(ParamSort, sort)
}

// nonEmptyStringOption builds a *Option that rejects empty or whitespace-only strings.
func nonEmptyStringOption(paramType ParamType, value string) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.NonEmptyString(paramType.Value(), value)
		},
		SetFunc: setStringFunc(paramType, value),
	}
}

func setStringFunc(key ParamType, value string) func(url.Values) error {
	return func(v url.Values) error {
		v.Set(key.Value(), value)
		return nil
	}
}
