// Package validate provides input validation helpers shared across service packages.
package validate

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"

	"github.com/nattokin/go-backlog/internal/validation"
)

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

var validIssueSorts = []string{
	"issueType", "category", "version", "milestone", "summary", "status",
	"priority", "attachment", "sharedFile", "created", "createdUser",
	"updated", "updatedUser", "assignee", "startDate", "dueDate",
	"estimatedHours", "actualHours", "childIssue",
}

var validIssueExpands = []string{"childIssueSummary"}

var validTextFormattingRules = []string{"backlog", "markdown"}

var validWatchingSorts = []string{"created", "updated", "issueUpdated"}

// ValidateDateFormat validates that date is formatted as yyyy-MM-dd.
func ValidateDateFormat(field, date string) *validation.Error {
	if !datePattern.MatchString(date) {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must be formatted as yyyy-MM-dd, got %q", field, date))
	}
	return nil
}

// ValidateEmail validates that value is a single, well-formed email address.
func ValidateEmail(field, value string) *validation.Error {
	addr, err := mail.ParseAddress(value)
	if err != nil || addr.Address != value {
		return validation.NewError(field, fmt.Sprintf("invalid %s: not a valid email address", field))
	}
	return nil
}

// ValidateIDOrKey validates that value is not empty/whitespace-only, not the literal "0",
// and usable as a single path segment (see ValidatePathSegment).
func ValidateIDOrKey(field, value string) *validation.Error {
	if strings.TrimSpace(value) == "" {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must not be empty", field))
	}
	if value == "0" {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must not be '0'", field))
	}
	return ValidatePathSegment(field, value)
}

// ValidateIntRange validates that value is within [min, max].
func ValidateIntRange(field string, value, min, max int) *validation.Error {
	if value < min || value > max {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must be between %d and %d", field, min, max))
	}
	return nil
}

// ValidateIssueExpand validates that expand is one of the Backlog issue expansion fields.
func ValidateIssueExpand(field, expand string) *validation.Error {
	for _, v := range validIssueExpands {
		if expand == v {
			return nil
		}
	}
	return validation.NewError(field, fmt.Sprintf("invalid %s: must be a valid expand value, got %q", field, expand))
}

// ValidateIssueSort validates that sort is one of the Backlog issue-list sort keys.
func ValidateIssueSort(field, sort string) *validation.Error {
	for _, v := range validIssueSorts {
		if sort == v {
			return nil
		}
	}
	return validation.NewError(field, fmt.Sprintf("invalid %s: must be a valid sort value", field))
}

// ValidateNonEmptyString validates that value is not empty or whitespace-only.
func ValidateNonEmptyString(field, value string) *validation.Error {
	if strings.TrimSpace(value) == "" {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must not be empty", field))
	}
	return nil
}

// ValidateNonNegativeInt validates that value is not less than 0.
func ValidateNonNegativeInt(field string, value int) *validation.Error {
	if value < 0 {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must not be less than 0", field))
	}
	return nil
}

// ValidateNonNegativeInts validates that every element of values is not less than 0.
func ValidateNonNegativeInts(field string, values []int) *validation.Error {
	for _, v := range values {
		if v < 0 {
			return validation.NewError(field, fmt.Sprintf("invalid %s: %d must not be less than 0", field, v))
		}
	}
	return nil
}

// ValidateOrder validates that order is "asc" or "desc".
func ValidateOrder(field, order string) *validation.Error {
	if order != "asc" && order != "desc" {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must be only 'asc' or 'desc'", field))
	}
	return nil
}

// ValidatePassword validates that password is at least 8 characters long.
func ValidatePassword(field, password string) *validation.Error {
	if len(password) < 8 {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must be at least 8 characters long", field))
	}
	return nil
}

// ValidatePathSegment validates that value can be placed in a request path as
// a single segment without changing the path structure: it must not be "." or
// "..", and must not contain "/", "\" or control characters.
func ValidatePathSegment(field, value string) *validation.Error {
	switch {
	case value == "." || value == "..":
		return validation.NewError(field, fmt.Sprintf("invalid %s: must not be '.' or '..'", field))
	case strings.ContainsAny(value, `/\`):
		return validation.NewError(field, fmt.Sprintf("invalid %s: must not contain '/' or '\\'", field))
	case strings.IndexFunc(value, unicode.IsControl) >= 0:
		return validation.NewError(field, fmt.Sprintf("invalid %s: must not contain control characters", field))
	}
	return nil
}

// ValidatePositiveFloat64 validates that value is greater than 0.
func ValidatePositiveFloat64(field string, value float64) *validation.Error {
	if value <= 0 {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must be greater than 0", field))
	}
	return nil
}

// ValidatePositiveInt validates that value is not less than 1.
func ValidatePositiveInt(field string, value int) *validation.Error {
	if value < 1 {
		return validation.NewError(field, fmt.Sprintf("invalid %s: must not be less than 1", field))
	}
	return nil
}

// ValidatePositiveInts validates that every element of values is not less than 1.
func ValidatePositiveInts(field string, values []int) *validation.Error {
	for _, v := range values {
		if v < 1 {
			return validation.NewError(field, fmt.Sprintf("invalid %s: %d must not be less than 1", field, v))
		}
	}
	return nil
}

// ValidateTextFormattingRule validates that format is "backlog" or "markdown".
func ValidateTextFormattingRule(field, format string) *validation.Error {
	for _, v := range validTextFormattingRules {
		if format == v {
			return nil
		}
	}
	return validation.NewError(field, fmt.Sprintf("invalid %s: must be only 'backlog' or 'markdown'", field))
}

// ValidateWatchingSort validates that sort is one of the Backlog watching-list sort keys.
func ValidateWatchingSort(field, sort string) *validation.Error {
	for _, v := range validWatchingSorts {
		if sort == v {
			return nil
		}
	}
	return validation.NewError(field, fmt.Sprintf("invalid %s: must be a valid sort value", field))
}

// ValidateActivityID validates that activityID is at least 1.
func ValidateActivityID(activityID int) *validation.Error {
	return ValidatePositiveInt("activityID", activityID)
}

// ValidateAttachmentID validates that attachmentID is at least 1.
func ValidateAttachmentID(attachmentID int) *validation.Error {
	return ValidatePositiveInt("attachmentID", attachmentID)
}

// ValidateCommentID validates that commentID is at least 1.
func ValidateCommentID(commentID int) *validation.Error {
	return ValidatePositiveInt("commentID", commentID)
}

// ValidateCustomFieldID validates that customFieldID is at least 1.
func ValidateCustomFieldID(customFieldID int) *validation.Error {
	return ValidatePositiveInt("customFieldID", customFieldID)
}

// ValidateDirPath validates that dirPath is not empty and that each directory
// name in it is a valid path segment. Empty names from leading, trailing or
// repeated slashes are allowed, so "/" denotes the root.
func ValidateDirPath(dirPath string) *validation.Error {
	if ve := ValidateNonEmptyString("dirPath", dirPath); ve != nil {
		return ve
	}
	for _, name := range strings.Split(dirPath, "/") {
		if name == "" {
			continue
		}
		if ve := ValidatePathSegment("dirPath", name); ve != nil {
			return ve
		}
	}
	return nil
}

// ValidateIssueIDOrKey validates issueIDOrKey with ValidateIDOrKey.
func ValidateIssueIDOrKey(issueIDOrKey string) *validation.Error {
	return ValidateIDOrKey("issueIDOrKey", issueIDOrKey)
}

// ValidateNotificationID validates that notificationID is at least 1.
func ValidateNotificationID(notificationID int) *validation.Error {
	return ValidatePositiveInt("notificationID", notificationID)
}

// ValidatePRNumber validates that prNumber is at least 1.
func ValidatePRNumber(prNumber int) *validation.Error {
	return ValidatePositiveInt("prNumber", prNumber)
}

// ValidateProjectID validates that projectID is at least 1.
func ValidateProjectID(projectID int) *validation.Error {
	return ValidatePositiveInt("projectID", projectID)
}

// ValidateProjectIDOrKey validates projectIDOrKey with ValidateIDOrKey.
func ValidateProjectIDOrKey(projectIDOrKey string) *validation.Error {
	return ValidateIDOrKey("projectIDOrKey", projectIDOrKey)
}

// ValidateRepositoryIDOrName validates repositoryIDOrName with ValidateIDOrKey.
func ValidateRepositoryIDOrName(repositoryIDOrName string) *validation.Error {
	return ValidateIDOrKey("repositoryIDOrName", repositoryIDOrName)
}

// ValidateSharedFileID validates that fileID is at least 1.
func ValidateSharedFileID(fileID int) *validation.Error {
	return ValidatePositiveInt("fileID", fileID)
}

// ValidateStarID validates that starID is at least 1.
func ValidateStarID(starID int) *validation.Error {
	return ValidatePositiveInt("starID", starID)
}

// ValidateUserID validates that userID is at least 1.
func ValidateUserID(userID int) *validation.Error {
	return ValidatePositiveInt("userID", userID)
}

// ValidateVersionID validates that versionID is at least 1.
func ValidateVersionID(versionID int) *validation.Error {
	return ValidatePositiveInt("versionID", versionID)
}

// ValidateWatchingID validates that watchingID is at least 1.
func ValidateWatchingID(watchingID int) *validation.Error {
	return ValidatePositiveInt("watchingID", watchingID)
}

// ValidateWebhookID validates that webhookID is at least 1.
func ValidateWebhookID(webhookID int) *validation.Error {
	return ValidatePositiveInt("webhookID", webhookID)
}

// ValidateWikiID validates that wikiID is at least 1.
func ValidateWikiID(wikiID int) *validation.Error {
	return ValidatePositiveInt("wikiID", wikiID)
}
