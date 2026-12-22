package option

import (
	"net/url"

	"github.com/nattokin/go-backlog/internal/validation"
)

// WithBase sets `base`.
// The value must not be empty or whitespace-only.
func WithBase(target string, base string) *Option {
	return nonEmptyStringOption(ParamBase, target, base)
}

// WithBranch sets `branch`.
// The value must not be empty or whitespace-only.
func WithBranch(target string, branch string) *Option {
	return nonEmptyStringOption(ParamBranch, target, branch)
}

// WithColor sets `color`.
// The value must not be empty or whitespace-only.
func WithColor(target string, color string) *Option {
	return nonEmptyStringOption(ParamColor, target, color)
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
func WithContent(target string, content string) *Option {
	return nonEmptyStringOption(ParamContent, target, content)
}

// WithDescription sets `description`.
func WithDescription(description string) *Option {
	return &Option{
		Type:    ParamDescription,
		SetFunc: setStringFunc(ParamDescription, description),
	}
}

// WithDocumentSort sets `sort` for the document list endpoint.
// Only empty or whitespace-only values are rejected; the known sort keys are not checked
// so that values added to the API later can be used.
func WithDocumentSort(target string, sort string) *Option {
	return nonEmptyStringOption(ParamSort, target, sort)
}

// WithEmoji sets `emoji`.
// An empty value is allowed: the document update endpoint removes the emoji with it.
func WithEmoji(emoji string) *Option {
	return &Option{
		Type:    ParamEmoji,
		SetFunc: setStringFunc(ParamEmoji, emoji),
	}
}

// WithHookURL sets `hookUrl`.
// The value must not be empty or whitespace-only.
func WithHookURL(target string, hookURL string) *Option {
	return nonEmptyStringOption(ParamHookURL, target, hookURL)
}

// WithKey sets `key`.
// The value must not be empty or whitespace-only.
func WithKey(target string, key string) *Option {
	return nonEmptyStringOption(ParamKey, target, key)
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
func WithIssueSort(target string, sort string) *Option {
	return nonEmptyStringOption(ParamSort, target, sort)
}

// WithName sets `name`.
// The value must not be empty or whitespace-only.
func WithName(target string, name string) *Option {
	return nonEmptyStringOption(ParamName, target, name)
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
func WithOrder(target string, order string) *Option {
	return nonEmptyStringOption(ParamOrder, target, order)
}

// WithParentID sets `parentId`.
// The value must not be empty or whitespace-only.
func WithParentID(target string, parentID string) *Option {
	return nonEmptyStringOption(ParamParentID, target, parentID)
}

// WithSpaceNotificationContent sets `content` for updating the space notification.
// Unlike [WithContent], the value may be empty, which clears the notification.
func WithSpaceNotificationContent(content string) *Option {
	return &Option{
		Type:    ParamContent,
		SetFunc: setStringFunc(ParamContent, content),
	}
}

// WithSummary sets `summary`.
// The value must not be empty or whitespace-only.
func WithSummary(target string, summary string) *Option {
	return nonEmptyStringOption(ParamSummary, target, summary)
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
func WithTextFormattingRule(target string, format string) *Option {
	return nonEmptyStringOption(ParamTextFormattingRule, target, format)
}

// WithTitle sets `title`.
// An empty value is allowed: the document update endpoint clears the title with it.
func WithTitle(title string) *Option {
	return &Option{
		Type:    ParamTitle,
		SetFunc: setStringFunc(ParamTitle, title),
	}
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
func WithWatchingSort(target string, sort string) *Option {
	return nonEmptyStringOption(ParamSort, target, sort)
}

// nonEmptyStringOption builds a *Option that rejects empty or whitespace-only strings.
func nonEmptyStringOption(paramType ParamType, target string, value string) *Option {
	return &Option{
		Type: paramType,
		CheckFunc: func() *validation.Error {
			return validation.NonEmptyString(target, value)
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
