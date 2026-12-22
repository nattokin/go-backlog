package fixture

import (
	"strings"

	backlog "github.com/nattokin/go-backlog"
)

type relatedIssueFixtures struct {
	// SingleJSON has the keys that Add and Remove Related Issue returned on a
	// real space: the keys of an issue and type. The issue part is
	// Issue.SingleJSON, with made-up values.
	SingleJSON string
	Single     *backlog.RelatedIssue
	// ListJSON has the keys that Get List of Related Issues returned on a real
	// space: the elements have the same keys as SingleJSON.
	ListJSON string
	List     []*backlog.RelatedIssue
}

// RelatedIssue provides test fixtures for RelatedIssue-related tests.
// Each related issue is the issue of [Issue] with the type of the relation.
var RelatedIssue = relatedIssueFixtures{
	SingleJSON: withRelationType(Issue.SingleJSON),
	Single: &backlog.RelatedIssue{
		Issue: Issue.Single,
		Type:  backlog.IssueRelationTypeRelates,
	},
	ListJSON: "[" + withRelationType(Issue.SingleJSON) + "]",
	List: []*backlog.RelatedIssue{
		{
			Issue: Issue.Single,
			Type:  backlog.IssueRelationTypeRelates,
		},
	},
}

// withRelationType adds the type of the relation to the issue JSON object.
func withRelationType(issueJSON string) string {
	return strings.Replace(issueJSON, "{", `{
    "type": "RELATES",`, 1)
}
