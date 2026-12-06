package validation

import (
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
)

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// DateFormat validates that date is formatted as yyyy-MM-dd.
func DateFormat(field, date string) *Error {
	if !datePattern.MatchString(date) {
		return NewError(field, fmt.Sprintf("invalid %s: must be formatted as yyyy-MM-dd, got %q", field, date))
	}
	return nil
}

// IDOrKey validates that value is not empty/whitespace-only, not the literal "0",
// and usable as a single path segment (see PathSegment).
func IDOrKey(field, value string) *Error {
	if strings.TrimSpace(value) == "" {
		return NewError(field, fmt.Sprintf("invalid %s: must not be empty", field))
	}
	if value == "0" {
		return NewError(field, fmt.Sprintf("invalid %s: must not be '0'", field))
	}
	return PathSegment(field, value)
}

// IntRange validates that value is within [min, max].
func IntRange(field string, value, min, max int) *Error {
	if value < min || value > max {
		return NewError(field, fmt.Sprintf("invalid %s: must be between %d and %d", field, min, max))
	}
	return nil
}

// NonEmptyString validates that value is not empty or whitespace-only.
func NonEmptyString(field, value string) *Error {
	if strings.TrimSpace(value) == "" {
		return NewError(field, fmt.Sprintf("invalid %s: must not be empty", field))
	}
	return nil
}

// NonEmptyInts validates that values has at least one element.
func NonEmptyInts(field string, values []int) *Error {
	if len(values) == 0 {
		return NewError(field, fmt.Sprintf("invalid %s: must not be empty", field))
	}
	return nil
}

// NonNilReader validates that r is not nil.
func NonNilReader(field string, r io.Reader) *Error {
	if r == nil {
		return NewError(field, fmt.Sprintf("invalid %s: must not be nil", field))
	}
	return nil
}

// NonNegativeInt validates that value is not less than 0.
func NonNegativeInt(field string, value int) *Error {
	if value < 0 {
		return NewError(field, fmt.Sprintf("invalid %s: must not be less than 0", field))
	}
	return nil
}

// NonNegativeInts validates that every element of values is not less than 0.
func NonNegativeInts(field string, values []int) *Error {
	for _, v := range values {
		if v < 0 {
			return NewError(field, fmt.Sprintf("invalid %s: %d must not be less than 0", field, v))
		}
	}
	return nil
}

// PathSegment validates that value can be placed in a request path as
// a single segment without changing the path structure: it must not be "." or
// "..", and must not contain "/", "\" or control characters.
func PathSegment(field, value string) *Error {
	switch {
	case value == "." || value == "..":
		return NewError(field, fmt.Sprintf("invalid %s: must not be '.' or '..'", field))
	case strings.ContainsAny(value, `/\`):
		return NewError(field, fmt.Sprintf("invalid %s: must not contain '/' or '\\'", field))
	case strings.IndexFunc(value, unicode.IsControl) >= 0:
		return NewError(field, fmt.Sprintf("invalid %s: must not contain control characters", field))
	}
	return nil
}

// PositiveFloat64 validates that value is greater than 0.
func PositiveFloat64(field string, value float64) *Error {
	if value <= 0 {
		return NewError(field, fmt.Sprintf("invalid %s: must be greater than 0", field))
	}
	return nil
}

// PositiveInt validates that value is not less than 1.
func PositiveInt(field string, value int) *Error {
	if value < 1 {
		return NewError(field, fmt.Sprintf("invalid %s: must not be less than 1", field))
	}
	return nil
}

// PositiveInts validates that every element of values is not less than 1.
func PositiveInts(field string, values []int) *Error {
	for _, v := range values {
		if v < 1 {
			return NewError(field, fmt.Sprintf("invalid %s: %d must not be less than 1", field, v))
		}
	}
	return nil
}

// ActivityID validates that activityID is at least 1.
func ActivityID(activityID int) *Error {
	return PositiveInt("activityID", activityID)
}

// AttachmentID validates that attachmentID is at least 1.
func AttachmentID(attachmentID int) *Error {
	return PositiveInt("attachmentID", attachmentID)
}

// CategoryID validates that categoryID is at least 1.
func CategoryID(categoryID int) *Error {
	return PositiveInt("categoryID", categoryID)
}

// CommentID validates that commentID is at least 1.
func CommentID(commentID int) *Error {
	return PositiveInt("commentID", commentID)
}

// CustomFieldID validates that customFieldID is at least 1.
func CustomFieldID(customFieldID int) *Error {
	return PositiveInt("customFieldID", customFieldID)
}

// DirPath validates that dirPath is not empty and that each directory
// name in it is a valid path segment. Empty names from leading, trailing or
// repeated slashes are allowed, so "/" denotes the root.
func DirPath(dirPath string) *Error {
	if ve := NonEmptyString("dirPath", dirPath); ve != nil {
		return ve
	}
	for _, name := range strings.Split(dirPath, "/") {
		if name == "" {
			continue
		}
		if ve := PathSegment("dirPath", name); ve != nil {
			return ve
		}
	}
	return nil
}

// IssueIDOrKey validates issueIDOrKey with IDOrKey.
func IssueIDOrKey(issueIDOrKey string) *Error {
	return IDOrKey("issueIDOrKey", issueIDOrKey)
}

// IssueTypeID validates that issueTypeID is at least 1.
func IssueTypeID(issueTypeID int) *Error {
	return PositiveInt("issueTypeID", issueTypeID)
}

// ItemID validates that itemID is at least 1.
func ItemID(itemID int) *Error {
	return PositiveInt("itemID", itemID)
}

// NotificationID validates that notificationID is at least 1.
func NotificationID(notificationID int) *Error {
	return PositiveInt("notificationID", notificationID)
}

// PRNumber validates that prNumber is at least 1.
func PRNumber(prNumber int) *Error {
	return PositiveInt("prNumber", prNumber)
}

// ProjectID validates that projectID is at least 1.
func ProjectID(projectID int) *Error {
	return PositiveInt("projectID", projectID)
}

// ProjectIDOrKey validates projectIDOrKey with IDOrKey.
func ProjectIDOrKey(projectIDOrKey string) *Error {
	return IDOrKey("projectIDOrKey", projectIDOrKey)
}

// RepositoryIDOrName validates repositoryIDOrName with IDOrKey.
func RepositoryIDOrName(repositoryIDOrName string) *Error {
	return IDOrKey("repositoryIDOrName", repositoryIDOrName)
}

// SharedFileID validates that sharedFileID is at least 1.
func SharedFileID(sharedFileID int) *Error {
	return PositiveInt("sharedFileID", sharedFileID)
}

// StarID validates that starID is at least 1.
func StarID(starID int) *Error {
	return PositiveInt("starID", starID)
}

// StatusID validates that statusID is at least 1.
func StatusID(statusID int) *Error {
	return PositiveInt("statusID", statusID)
}

// UserID validates that userID is at least 1.
func UserID(userID int) *Error {
	return PositiveInt("userID", userID)
}

// VersionID validates that versionID is at least 1.
func VersionID(versionID int) *Error {
	return PositiveInt("versionID", versionID)
}

// WatchingID validates that watchingID is at least 1.
func WatchingID(watchingID int) *Error {
	return PositiveInt("watchingID", watchingID)
}

// WebhookID validates that webhookID is at least 1.
func WebhookID(webhookID int) *Error {
	return PositiveInt("webhookID", webhookID)
}

// WikiID validates that wikiID is at least 1.
func WikiID(wikiID int) *Error {
	return PositiveInt("wikiID", wikiID)
}
