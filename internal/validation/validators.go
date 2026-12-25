package validation

import (
	"fmt"
	"io"
	"math"
	"regexp"
	"strings"
	"unicode"
)

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// DateFormat validates that date is formatted as yyyy-MM-dd.
func DateFormat(target, date string) *Error {
	if !datePattern.MatchString(date) {
		return Invalid(target, fmt.Sprintf("must be formatted as yyyy-MM-dd, got %q", date))
	}
	return nil
}

// FiniteFloat64 validates that value is neither NaN nor infinite.
func FiniteFloat64(target string, value float64) *Error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Invalid(target, "must be a finite number")
	}
	return nil
}

// IDOrKey validates that value is not empty/whitespace-only, not the literal "0",
// and usable as a single path segment (see PathSegment).
func IDOrKey(target, value string) *Error {
	if strings.TrimSpace(value) == "" {
		return Invalid(target, "must not be empty")
	}
	if value == "0" {
		return Invalid(target, "must not be '0'")
	}
	return PathSegment(target, value)
}

// IntRange validates that value is within [min, max].
func IntRange(target string, value, min, max int) *Error {
	if value < min || value > max {
		return Invalid(target, fmt.Sprintf("must be between %d and %d", min, max))
	}
	return nil
}

// NonEmptyString validates that value is not empty or whitespace-only.
func NonEmptyString(target, value string) *Error {
	if strings.TrimSpace(value) == "" {
		return Invalid(target, "must not be empty")
	}
	return nil
}

// NonEmptyInts validates that values has at least one element.
func NonEmptyInts(target string, values []int) *Error {
	if len(values) == 0 {
		return Invalid(target, "must not be empty")
	}
	return nil
}

// NonEmptyStrings validates that values has at least one element and that no
// element is empty or whitespace-only.
func NonEmptyStrings(target string, values []string) *Error {
	if len(values) == 0 {
		return Invalid(target, "must not be empty")
	}
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return Invalid(target, "must not contain empty values")
		}
	}
	return nil
}

// NonNilReader validates that r is not nil.
func NonNilReader(target string, r io.Reader) *Error {
	if r == nil {
		return Invalid(target, "must not be nil")
	}
	return nil
}

// NonNegativeFloat64 validates that value is finite and not less than 0.
func NonNegativeFloat64(target string, value float64) *Error {
	if ve := FiniteFloat64(target, value); ve != nil {
		return ve
	}
	if value < 0 {
		return Invalid(target, "must not be less than 0")
	}
	return nil
}

// NonNegativeInt validates that value is not less than 0.
func NonNegativeInt(target string, value int) *Error {
	if value < 0 {
		return Invalid(target, "must not be less than 0")
	}
	return nil
}

// NonNegativeInts validates that every element of values is not less than 0.
func NonNegativeInts(target string, values []int) *Error {
	for _, v := range values {
		if v < 0 {
			return Invalid(target, fmt.Sprintf("%d must not be less than 0", v))
		}
	}
	return nil
}

// PathSegment validates that value can be placed in a request path as
// a single segment without changing the path structure: it must not be "." or
// "..", and must not contain "/", "\" or control characters.
func PathSegment(target, value string) *Error {
	switch {
	case value == "." || value == "..":
		return Invalid(target, "must not be '.' or '..'")
	case strings.ContainsAny(value, `/\`):
		return Invalid(target, "must not contain '/' or '\\'")
	case strings.IndexFunc(value, unicode.IsControl) >= 0:
		return Invalid(target, "must not contain control characters")
	}
	return nil
}

// PositiveInt validates that value is not less than 1.
func PositiveInt(target string, value int) *Error {
	if value < 1 {
		return Invalid(target, "must not be less than 1")
	}
	return nil
}

// PositiveInts validates that every element of values is not less than 1.
func PositiveInts(target string, values []int) *Error {
	for _, v := range values {
		if v < 1 {
			return Invalid(target, fmt.Sprintf("%d must not be less than 1", v))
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

// DocumentID validates that documentID is not empty/whitespace-only and is
// usable as a single path segment (see PathSegment).
// Unlike most IDs, a document ID is a string.
func DocumentID(documentID string) *Error {
	if ve := NonEmptyString("documentID", documentID); ve != nil {
		return ve
	}
	return PathSegment("documentID", documentID)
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

// TeamID validates that teamID is at least 1.
func TeamID(teamID int) *Error {
	return PositiveInt("teamID", teamID)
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
