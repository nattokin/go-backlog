package backlog_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	backlog "github.com/nattokin/go-backlog"
)

// ExampleWikiOptionService demonstrates updating a wiki page using multiple options.
func ExampleWikiOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	wiki, err := c.Wiki.Update(
		context.Background(),
		34,
		c.Wiki.Option.WithName("Minimum Wiki Page"),
		c.Wiki.Option.WithContent("Updated content."),
		c.Wiki.Option.WithMailNotify(true),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", wiki.ID, wiki.Name)
	// Output:
	// ID: 34, Name: Minimum Wiki Page
}

// ExampleIssueOptionService demonstrates filtering issues using multiple options.
func ExampleIssueOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.Issue.List(
		context.Background(),
		c.Issue.Option.WithProjectIDs([]int{10}),
		c.Issue.Option.WithKeyword("first"),
		c.Issue.Option.WithParentChild(backlog.IssueParentChildExcludeSubtasks),
		c.Issue.Option.WithCount(50),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Summary: %s\n", len(issues), issues[0].ID, issues[0].Summary)
	// Output:
	// Count: 2, ID: 1, Summary: First issue
}

// ExampleIssueOptionService_customField demonstrates updating issues with custom fields.
func ExampleIssueOptionService_customField() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	params := map[string]struct {
		id        int
		numValue  float64
		strValue  string
		dateValue string
		itemIDs   []int
	}{
		"Number": {
			id:       1,
			numValue: 1.5,
		},
		"Text": {
			id:       2,
			strValue: "test",
		},
		"Date": {
			id:        3,
			dateValue: "2024-01-01",
		},
		"Items": {
			id:      4,
			itemIDs: []int{1, 2},
		},
		"OtherValue": {
			id:       4,
			strValue: "test",
		},
	}

	issue, err := c.Issue.Update(
		context.Background(),
		"PRJ-1",
		c.Issue.Option.WithCustomFieldNumber(params["Number"].id, params["Number"].numValue),
		c.Issue.Option.WithCustomFieldText(params["Text"].id, params["Text"].strValue),
		c.Issue.Option.WithCustomFieldDate(params["Date"].id, params["Date"].dateValue),

		// Select items from the list custom field.
		c.Issue.Option.WithCustomFieldItems(params["Items"].id, params["Items"].itemIDs),
		// Set the "Other" text value for the list custom field.
		c.Issue.Option.WithCustomFieldOtherValue(params["OtherValue"].id, params["OtherValue"].strValue),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Summary: %s\n", issue.ID, issue.Summary)
	// Output:
	// ID: 1, Summary: First issue
}

// ExampleIssueOptionService_dateRange demonstrates filtering issues by date
// ranges. Dates are "yyyy-MM-dd" strings, and both ends of a range are included.
func ExampleIssueOptionService_dateRange() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.Issue.List(
		context.Background(),
		c.Issue.Option.WithProjectIDs([]int{10}),
		c.Issue.Option.WithCreatedSince("2024-01-01"),
		c.Issue.Option.WithCreatedUntil("2024-01-31"),
		c.Issue.Option.WithUpdatedSince("2024-02-01"),
		c.Issue.Option.WithUpdatedUntil("2024-02-29"),
		c.Issue.Option.WithStartDateSince("2024-02-01"),
		c.Issue.Option.WithStartDateUntil("2024-02-15"),
		c.Issue.Option.WithDueDateSince("2024-03-01"),
		c.Issue.Option.WithDueDateUntil("2024-03-31"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Count:", len(issues))
	// Output:
	// Count: 2
}

// ExampleIssueOptionService_noDueDate demonstrates listing the issues that
// have no due date. To list only the issues that have a due date, use
// WithDueDateSince with a date earlier than any due date instead.
func ExampleIssueOptionService_noDueDate() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.Issue.List(
		context.Background(),
		c.Issue.Option.WithProjectIDs([]int{10}),
		c.Issue.Option.WithHasNoDueDate(),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Count:", len(issues))
	// Output:
	// Count: 2
}

// ExampleIssueOptionService_filter demonstrates filtering issues by their
// attributes, sorting them, and getting the second page of the results.
func ExampleIssueOptionService_filter() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.Issue.List(
		context.Background(),
		c.Issue.Option.WithProjectIDs([]int{10}),
		c.Issue.Option.WithIssueTypeIDs([]int{2}),
		c.Issue.Option.WithCategoryIDs([]int{12}),
		c.Issue.Option.WithVersionIDs([]int{3}),
		c.Issue.Option.WithMilestoneIDs([]int{4}),
		c.Issue.Option.WithStatusIDs([]int{backlog.IssueStatusOpen, backlog.IssueStatusInProgress}),
		c.Issue.Option.WithPriorityIDs([]int{backlog.PriorityHigh}),
		c.Issue.Option.WithAssigneeIDs([]int{1}),
		c.Issue.Option.WithCreatedUserIDs([]int{2}),
		c.Issue.Option.WithResolutionIDs([]int{backlog.ResolutionFixed}),

		// Only issues that have attachments and linked shared files.
		c.Issue.Option.WithHasAttachment(true),
		c.Issue.Option.WithHasSharedFile(true),

		// Sort by due date, the earliest first.
		c.Issue.Option.WithSort(backlog.IssueSortDueDate),
		c.Issue.Option.WithOrder(backlog.OrderAsc),

		// Get the second page of 100 issues.
		// IssueService.All pages through all the issues instead.
		c.Issue.Option.WithCount(100),
		c.Issue.Option.WithOffset(100),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Count:", len(issues))
	// Output:
	// Count: 2
}

// ExampleIssueOptionService_childIssues demonstrates getting the number of
// child issues of an issue, and listing the child issues.
func ExampleIssueOptionService_childIssues() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	parents, err := c.Issue.List(
		context.Background(),
		c.Issue.Option.WithIDs([]int{1}),
		c.Issue.Option.WithExpand([]backlog.IssueExpand{backlog.IssueExpandChildIssueSummary}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	summary := parents[0].ChildIssueSummary
	fmt.Printf("Children: %d, Closed: %d\n", summary.Total, summary.Closed)

	children, err := c.Issue.List(
		context.Background(),
		c.Issue.Option.WithParentIssueIDs([]int{1}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Listed:", len(children))
	// Output:
	// Children: 3, Closed: 1
	// Listed: 2
}

// ExampleIssueOptionService_create demonstrates creating an issue with
// optional fields. The project, summary, issue type and priority are arguments.
func ExampleIssueOptionService_create() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.Create(
		context.Background(),
		10,
		"First issue",
		2,
		backlog.PriorityHigh,
		c.Issue.Option.WithDescription("Steps to reproduce: ..."),
		c.Issue.Option.WithStartDate("2024-02-01"),
		c.Issue.Option.WithDueDate("2024-02-15"),
		c.Issue.Option.WithEstimatedHours(8),
		c.Issue.Option.WithAssigneeID(1),
		c.Issue.Option.WithParentIssueID(2),
		c.Issue.Option.WithCategoryIDs([]int{12}),
		c.Issue.Option.WithVersionIDs([]int{3}),
		c.Issue.Option.WithMilestoneIDs([]int{4}),
		c.Issue.Option.WithNotifiedUserIDs([]int{1, 2}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Key: %s, Summary: %s\n", issue.IssueKey, issue.Summary)
	// Output:
	// Key: PRJ-1, Summary: First issue
}

// ExampleIssueOptionService_update demonstrates changing the issue type and
// priority of an issue and clearing its due date.
func ExampleIssueOptionService_update() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.Update(
		context.Background(),
		"PRJ-1",
		c.Issue.Option.WithIssueTypeID(3),
		c.Issue.Option.WithPriorityID(backlog.PriorityLow),
		c.Issue.Option.WithoutDueDate(),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Key: %s, Summary: %s\n", issue.IssueKey, issue.Summary)
	// Output:
	// Key: PRJ-1, Summary: First issue
}

// ExampleIssueOptionService_clear demonstrates clearing fields of an issue,
// including a custom field.
func ExampleIssueOptionService_clear() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.Update(
		context.Background(),
		"PRJ-1",
		c.Issue.Option.WithoutCategories(),
		c.Issue.Option.WithoutVersions(),
		c.Issue.Option.WithoutMilestones(),
		c.Issue.Option.WithoutResolution(),
		// The custom field can be of any type.
		c.Issue.Option.WithoutCustomField(5),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Key: %s, Summary: %s\n", issue.IssueKey, issue.Summary)
	// Output:
	// Key: PRJ-1, Summary: First issue
}

// ExampleIssueOptionService_close demonstrates closing an issue with a
// resolution, the actual hours and a comment.
func ExampleIssueOptionService_close() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.Update(
		context.Background(),
		"PRJ-1",
		c.Issue.Option.WithStatusID(backlog.IssueStatusClosed),
		c.Issue.Option.WithResolutionID(backlog.ResolutionFixed),
		c.Issue.Option.WithActualHours(6.5),
		c.Issue.Option.WithComment("Fixed in v1.2.0."),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Key: %s, Summary: %s\n", issue.IssueKey, issue.Summary)
	// Output:
	// Key: PRJ-1, Summary: First issue
}

// ExampleIssueOptionService_attach demonstrates attaching a file to an issue.
// Upload the file first, then pass the ID of the uploaded file.
func ExampleIssueOptionService_attach() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	attachment, err := c.Space.Attachment.Upload(context.Background(), "test.txt", strings.NewReader("hello"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.Update(
		context.Background(),
		"PRJ-1",
		c.Issue.Option.WithAttachmentIDs([]int{attachment.ID}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Key: %s, Summary: %s\n", issue.IssueKey, issue.Summary)
	// Output:
	// Key: PRJ-1, Summary: First issue
}

// ExampleIssueCommentOptionService demonstrates fetching comments in a range of
// comment IDs with count and order options.
func ExampleIssueCommentOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comments, err := c.Issue.Comment.List(
		context.Background(),
		"PRJ-1",
		c.Issue.Comment.Option.WithIDAfter(100),
		c.Issue.Comment.Option.WithIDBefore(200),
		c.Issue.Comment.Option.WithCount(20),
		c.Issue.Comment.Option.WithOrder(backlog.OrderDesc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Content: %s\n", len(comments), comments[0].ID, comments[0].Content)
	// Output:
	// Count: 3, ID: 1, Content: This is a comment.
}

// ExampleProjectOptionService demonstrates listing all the projects of the space
// except archived ones, as an administrator.
func ExampleProjectOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	projects, err := c.Project.List(
		context.Background(),
		c.Project.Option.WithAll(true),
		c.Project.Option.WithArchived(false),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ProjectKey: %s\n", len(projects), projects[0].ProjectKey)
	// Output:
	// Count: 3, ProjectKey: TEST
}

// ExampleRecentlyViewedOptionService demonstrates getting the second page of
// recently viewed issues.
func ExampleRecentlyViewedOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.RecentlyViewed.Issues(
		context.Background(),
		c.RecentlyViewed.Option.WithCount(20),
		c.RecentlyViewed.Option.WithOffset(20),
		c.RecentlyViewed.Option.WithOrder(backlog.OrderDesc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("IssueKey: %s\n", issues[0].Issue.IssueKey)
	// Output:
	// IssueKey: TEST-1
}

// ExampleUserStarOptionService demonstrates listing received stars in a range of
// star IDs with count and order.
func ExampleUserStarOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	stars, err := c.User.Star.List(
		context.Background(),
		1,
		c.User.Star.Option.WithIDAfter(100),
		c.User.Star.Option.WithIDBefore(200),
		c.User.Star.Option.WithCount(20),
		c.User.Star.Option.WithOrder(backlog.OrderDesc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Title: %s\n", stars[0].ID, stars[0].Title)
	// Output:
	// ID: 10, Title: [TEST-1] first issue
}

// ExampleWatchingOptionService demonstrates listing unread watchings sorted by creation time.
func ExampleWatchingOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	watchings, err := c.Watching.List(
		context.Background(),
		1,
		c.Watching.Option.WithResourceAlreadyRead(false),
		c.Watching.Option.WithSort(backlog.WatchingSortCreated),
		c.Watching.Option.WithOrder(backlog.OrderAsc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, IssueKey: %s\n", watchings[0].ID, watchings[0].Issue.IssueKey)
	// Output:
	// ID: 1, IssueKey: PRJ-1
}

// ExamplePullRequestOptionService demonstrates filtering pull requests by status,
// assignee, creator and related issue, and getting the second page.
func ExamplePullRequestOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	prs, err := c.PullRequest.List(
		context.Background(),
		"TEST",
		"myrepo",
		c.PullRequest.Option.WithStatusIDs([]backlog.PullRequestStatusType{backlog.PullRequestStatusTypeOpen}),
		c.PullRequest.Option.WithAssigneeIDs([]int{1}),
		c.PullRequest.Option.WithCreatedUserIDs([]int{2}),
		c.PullRequest.Option.WithIssueIDs([]int{1}),
		// Get the second page of 50 pull requests.
		c.PullRequest.Option.WithCount(50),
		c.PullRequest.Option.WithOffset(50),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Summary: %s\n", len(prs), prs[0].ID, prs[0].Summary)
	// Output:
	// Count: 2, ID: 2, Summary: test PR
}

// ExamplePullRequestCommentOptionService demonstrates fetching pull request comments
// in a range of comment IDs with count and order.
func ExamplePullRequestCommentOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comments, err := c.PullRequest.Comment.List(
		context.Background(),
		"TEST",
		"myrepo",
		1,
		c.PullRequest.Comment.Option.WithIDAfter(100),
		c.PullRequest.Comment.Option.WithIDBefore(200),
		c.PullRequest.Comment.Option.WithCount(20),
		c.PullRequest.Comment.Option.WithOrder(backlog.OrderDesc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Content: %s\n", len(comments), comments[0].ID, comments[0].Content)
	// Output:
	// Count: 2, ID: 1, Content: This is a comment.
}

// ExampleStarOptionService demonstrates adding a star to an issue.
func ExampleStarOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	err = c.Star.Add(context.Background(), c.Star.Option.WithIssueID(1))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("ok")
	// Output:
	// ok
}

// ExampleActivityOptionService_spaceWithOptions demonstrates filtering space activities
// by type and a range of activity IDs.
func ExampleActivityOptionService_spaceWithOptions() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	activities, err := c.Space.Activity.List(
		context.Background(),
		c.Space.Activity.Option.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}),
		c.Space.Activity.Option.WithIDAfter(3000),
		c.Space.Activity.Option.WithIDBefore(4000),
		c.Space.Activity.Option.WithCount(20),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Type: %d\n", activities[0].ID, activities[0].Type)
	// Output:
	// ID: 3153, Type: 2
}

// ExampleActivityOptionService_projectWithOptions demonstrates filtering project activities by type and order.
func ExampleActivityOptionService_projectWithOptions() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	activities, err := c.Project.Activity.List(
		context.Background(),
		"TEST",
		c.Project.Activity.Option.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}),
		c.Project.Activity.Option.WithOrder(backlog.OrderDesc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Type: %d\n", activities[0].ID, activities[0].Type)
	// Output:
	// ID: 3153, Type: 2
}

// ExampleActivityOptionService_userWithOptions demonstrates filtering user activities by type and count.
func ExampleActivityOptionService_userWithOptions() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	activities, err := c.User.Activity.List(
		context.Background(),
		1,
		c.User.Activity.Option.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}),
		c.User.Activity.Option.WithCount(20),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Type: %d\n", activities[0].ID, activities[0].Type)
	// Output:
	// ID: 3153, Type: 2
}

// ExampleProjectCustomFieldOptionService demonstrates updating a custom field using multiple options.
func ExampleProjectCustomFieldOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	field, err := c.Project.CustomField.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.CustomField.Option.WithName("Sprint"),
		c.Project.CustomField.Option.WithDescription("Sprint number"),
		c.Project.CustomField.Option.WithRequired(true),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", field.ID, field.Name)
	// Output:
	// ID: 1, Name: Sprint
}

// ExampleProjectCustomFieldOptionService_number demonstrates creating a
// Number type custom field with a range, an initial value and a unit.
func ExampleProjectCustomFieldOptionService_number() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	field, err := c.Project.CustomField.Create(
		context.Background(),
		"TEST",
		backlog.CustomFieldTypeNumber,
		"Story points",
		c.Project.CustomField.Option.WithMin(0),
		c.Project.CustomField.Option.WithMax(100),
		c.Project.CustomField.Option.WithInitialValue(1),
		c.Project.CustomField.Option.WithUnit("pt"),
		// Show the field only for these issue types.
		c.Project.CustomField.Option.WithApplicableIssueTypeIDs([]int{1, 2}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("ID:", field.ID)
	// Output:
	// ID: 1
}

// ExampleProjectCustomFieldOptionService_date demonstrates creating a Date
// type custom field whose initial value is a week from today, and changing
// the initial value to a fixed date. Dates are "yyyy-MM-dd" strings.
func ExampleProjectCustomFieldOptionService_date() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	field, err := c.Project.CustomField.Create(
		context.Background(),
		"TEST",
		backlog.CustomFieldTypeDate,
		"Review date",
		c.Project.CustomField.Option.WithMinDate("2024-01-01"),
		c.Project.CustomField.Option.WithMaxDate("2024-12-31"),
		c.Project.CustomField.Option.WithInitialValueType(backlog.CustomFieldInitialValueTypeShift),
		c.Project.CustomField.Option.WithInitialShift(7),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Created:", field.ID)

	field, err = c.Project.CustomField.Update(
		context.Background(),
		"TEST",
		field.ID,
		c.Project.CustomField.Option.WithInitialValueType(backlog.CustomFieldInitialValueTypeDate),
		c.Project.CustomField.Option.WithInitialDate("2024-04-01"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Updated:", field.ID)
	// Output:
	// Created: 1
	// Updated: 1
}

// ExampleProjectCustomFieldOptionService_list demonstrates creating a Single
// list type custom field with its items, and removing the items.
func ExampleProjectCustomFieldOptionService_list() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	field, err := c.Project.CustomField.Create(
		context.Background(),
		"TEST",
		backlog.CustomFieldTypeSingleList,
		"Component",
		c.Project.CustomField.Option.WithItems([]string{"Frontend", "Backend", "Infrastructure"}),
		// Allow adding items to the list.
		c.Project.CustomField.Option.WithAllowAddItem(true),
		// Allow an "Other" value entered as free text.
		c.Project.CustomField.Option.WithAllowInput(true),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Created:", field.ID)

	// Remove all the items.
	field, err = c.Project.CustomField.Update(
		context.Background(),
		"TEST",
		field.ID,
		c.Project.CustomField.Option.WithoutItems(),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Updated:", field.ID)
	// Output:
	// Created: 1
	// Updated: 1
}

// ExampleProjectCustomFieldOptionService_clear demonstrates making a custom
// field that is limited to some issue types apply to all of them.
func ExampleProjectCustomFieldOptionService_clear() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	field, err := c.Project.CustomField.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.CustomField.Option.WithoutApplicableIssueTypes(),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", field.ID, field.Name)
	// Output:
	// ID: 1, Name: Sprint
}

// ExampleProjectIssueTypeOptionService demonstrates updating an issue type using multiple options.
func ExampleProjectIssueTypeOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issueType, err := c.Project.IssueType.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.IssueType.Option.WithName("Bug"),
		c.Project.IssueType.Option.WithColor("#e30000"),
		// Text filled in when an issue of this type is created.
		c.Project.IssueType.Option.WithTemplateSummary("[Bug] "),
		c.Project.IssueType.Option.WithTemplateDescription("Steps to reproduce:\n\nExpected result:\n"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s, Color: %s\n", issueType.ID, issueType.Name, issueType.Color)
	// Output:
	// ID: 1, Name: Bug, Color: #e30000
}

// ExampleProjectIssueTypeOptionService_clear demonstrates removing the
// templates of an issue type.
func ExampleProjectIssueTypeOptionService_clear() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issueType, err := c.Project.IssueType.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.IssueType.Option.WithoutTemplateSummary(),
		c.Project.IssueType.Option.WithoutTemplateDescription(),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", issueType.ID, issueType.Name)
	// Output:
	// ID: 1, Name: Bug
}

// ExampleProjectStatusOptionService demonstrates updating a status using multiple options.
func ExampleProjectStatusOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	status, err := c.Project.Status.Update(
		context.Background(),
		"TEST",
		101,
		c.Project.Status.Option.WithName("In Review"),
		c.Project.Status.Option.WithColor("#3b9dbd"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", status.ID, status.Name)
	// Output:
	// ID: 101, Name: In Review
}

// ExampleProjectVersionOptionService demonstrates updating a version using multiple options.
func ExampleProjectVersionOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	version, err := c.Project.Version.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.Version.Option.WithName("Version 1.0"),
		c.Project.Version.Option.WithDescription("First stable release"),
		c.Project.Version.Option.WithStartDate("2024-01-01"),
		c.Project.Version.Option.WithReleaseDueDate("2024-03-31"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", version.ID, version.Name)
	// Output:
	// ID: 1, Name: Version 1.0
}

// ExampleProjectWebhookOptionService demonstrates updating a webhook using multiple options.
func ExampleProjectWebhookOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	wh, err := c.Project.Webhook.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.Webhook.Option.WithName("Example Webhook"),
		c.Project.Webhook.Option.WithAllEvent(true),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", wh.ID, wh.Name)
	// Output:
	// ID: 1, Name: Example Webhook
}

// ExampleNotificationOptionService demonstrates listing notifications from a
// sender in a range of notification IDs.
func ExampleNotificationOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	notifications, err := c.Notification.List(
		context.Background(),
		c.Notification.Option.WithSenderID(2),
		c.Notification.Option.WithIDAfter(200),
		c.Notification.Option.WithIDBefore(300),
		c.Notification.Option.WithCount(20),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for _, n := range notifications {
		fmt.Printf("ID: %d, Sender: %s\n", n.ID, n.Sender.Name)
	}
	// Output:
	// ID: 299, Sender: eguchi
}

// ExampleNotificationOptionService_count demonstrates counting notifications
// that have not been checked in the notification list.
func ExampleNotificationOptionService_count() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	count, err := c.Notification.Count(
		context.Background(),
		c.Notification.Option.WithAlreadyRead(false),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Unread:", count)
	// Output:
	// Unread: 138
}

// ExampleWikiHistoryOptionService demonstrates listing the oldest versions of
// a wiki page first.
func ExampleWikiHistoryOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	entries, err := c.Wiki.History.List(
		context.Background(),
		34,
		c.Wiki.History.Option.WithCount(10),
		c.Wiki.History.Option.WithOrder(backlog.OrderAsc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, WikiID: %d\n", len(entries), entries[0].WikiID)
	// Output:
	// Count: 2, WikiID: 34
}

// ExampleWikiHistoryOptionService_versionRange demonstrates getting the
// history entries between two versions. Neither bound is included, so
// WithVersionAfter(1) and WithVersionBefore(3) return only version 2.
func ExampleWikiHistoryOptionService_versionRange() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	entries, err := c.Wiki.History.List(
		context.Background(),
		34,
		c.Wiki.History.Option.WithVersionAfter(1),
		c.Wiki.History.Option.WithVersionBefore(3),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Version:", entries[0].Version)
	// Output:
	// Version: 2
}

// ExampleProjectSharedFileOptionService demonstrates getting the second page
// of shared files in a directory.
func ExampleProjectSharedFileOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	files, err := c.Project.SharedFile.List(
		context.Background(),
		"TEST",
		"/design/",
		c.Project.SharedFile.Option.WithCount(100),
		c.Project.SharedFile.Option.WithOffset(100),
		c.Project.SharedFile.Option.WithOrder(backlog.OrderAsc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", files[0].ID, files[0].Name)
	// Output:
	// ID: 454403, Name: 01_buz.png
}

// ExampleProjectUserOptionService demonstrates listing project members
// without the users who join only through a group.
func ExampleProjectUserOptionService() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	users, err := c.Project.User.List(
		context.Background(),
		"TEST",
		c.Project.User.Option.WithExcludeGroupMembers(true),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, UserID: %s\n", users[0].ID, users[0].UserID)
	// Output:
	// ID: 1, UserID: admin
}

// ExampleIssueCommentOptionService_add demonstrates adding a comment that
// notifies users and attaches an uploaded file.
func ExampleIssueCommentOptionService_add() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	attachment, err := c.Space.Attachment.Upload(context.Background(), "test.txt", strings.NewReader("hello"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comment, err := c.Issue.Comment.Add(
		context.Background(),
		"PRJ-1",
		"This is a comment.",
		c.Issue.Comment.Option.WithNotifiedUserIDs([]int{1, 2}),
		c.Issue.Comment.Option.WithAttachmentIDs([]int{attachment.ID}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Content: %s\n", comment.ID, comment.Content)
	// Output:
	// ID: 1, Content: This is a comment.
}

// ExamplePullRequestOptionService_create demonstrates creating a pull request
// with a related issue, an assignee, notified users and an attachment.
func ExamplePullRequestOptionService_create() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	attachment, err := c.Space.Attachment.Upload(context.Background(), "test.txt", strings.NewReader("hello"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	pr, err := c.PullRequest.Create(
		context.Background(),
		"TEST",
		"myrepo",
		"test PR",
		"Fixes the login error.",
		"main",
		"feature/login",
		c.PullRequest.Option.WithIssueID(1),
		c.PullRequest.Option.WithAssigneeID(1),
		c.PullRequest.Option.WithNotifiedUserIDs([]int{1, 2}),
		c.PullRequest.Option.WithAttachmentIDs([]int{attachment.ID}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Number: %d, Summary: %s\n", pr.Number, pr.Summary)
	// Output:
	// Number: 1, Summary: test PR
}

// ExamplePullRequestOptionService_update demonstrates updating the description
// of a pull request and leaving a comment about the change.
func ExamplePullRequestOptionService_update() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	pr, err := c.PullRequest.Update(
		context.Background(),
		"TEST",
		"myrepo",
		1,
		c.PullRequest.Option.WithDescription("Fixes the login error.\n\nAlso adds a test."),
		c.PullRequest.Option.WithComment("Added a test."),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Number: %d, Summary: %s\n", pr.Number, pr.Summary)
	// Output:
	// Number: 1, Summary: test PR
}

// ExamplePullRequestOptionService_clear demonstrates removing the assignee and
// the related issue of a pull request.
func ExamplePullRequestOptionService_clear() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	pr, err := c.PullRequest.Update(
		context.Background(),
		"TEST",
		"myrepo",
		1,
		c.PullRequest.Option.WithoutAssignee(),
		c.PullRequest.Option.WithoutIssue(),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Number: %d, Summary: %s\n", pr.Number, pr.Summary)
	// Output:
	// Number: 1, Summary: test PR
}

// ExamplePullRequestCommentOptionService_add demonstrates adding a comment to a
// pull request that notifies users and attaches an uploaded file.
func ExamplePullRequestCommentOptionService_add() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	attachment, err := c.Space.Attachment.Upload(context.Background(), "test.txt", strings.NewReader("hello"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comment, err := c.PullRequest.Comment.Add(
		context.Background(),
		"TEST",
		"myrepo",
		1,
		"This is a comment.",
		c.PullRequest.Comment.Option.WithNotifiedUserIDs([]int{1, 2}),
		c.PullRequest.Comment.Option.WithAttachmentIDs([]int{attachment.ID}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Content: %s\n", comment.ID, comment.Content)
	// Output:
	// ID: 1, Content: This is a comment.
}

// ExampleUserStarOptionService_count demonstrates counting the stars a user
// received in a period. Dates are "yyyy-MM-dd" strings.
func ExampleUserStarOptionService_count() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	count, err := c.User.Star.Count(
		context.Background(),
		1,
		c.User.Star.Option.WithSince("2024-01-01"),
		c.User.Star.Option.WithUntil("2024-12-31"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Stars:", count)
	// Output:
	// Stars: 42
}

// ExampleWatchingOptionService_issues demonstrates getting the second page of
// a user's watchings of the given issues.
func ExampleWatchingOptionService_issues() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	watchings, err := c.Watching.List(
		context.Background(),
		1,
		c.Watching.Option.WithIssueIDs([]int{1, 2, 3}),
		c.Watching.Option.WithCount(100),
		c.Watching.Option.WithOffset(100),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, IssueKey: %s\n", watchings[0].ID, watchings[0].Issue.IssueKey)
	// Output:
	// ID: 1, IssueKey: PRJ-1
}

// ExampleWatchingOptionService_count demonstrates counting the watchings that
// have not been checked in the watching list.
func ExampleWatchingOptionService_count() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	count, err := c.Watching.Count(
		context.Background(),
		1,
		c.Watching.Option.WithAlreadyRead(false),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Unread:", count)
	// Output:
	// Unread: 138
}

// ExampleProjectOptionService_create demonstrates creating a project with its
// settings. The project key and name are arguments.
func ExampleProjectOptionService_create() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	project, err := c.Project.Create(
		context.Background(),
		"TEST",
		"test",
		c.Project.Option.WithTextFormattingRule(backlog.TextFormattingRuleMarkdown),
		c.Project.Option.WithChartEnabled(true),
		c.Project.Option.WithSubtaskingEnabled(true),
		c.Project.Option.WithGrandchildIssueEnabled(true),
		c.Project.Option.WithProjectLeaderCanEditProjectLeader(true),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ProjectKey: %s, Name: %s\n", project.ProjectKey, project.Name)
	// Output:
	// ProjectKey: TEST, Name: test
}

// ExampleProjectOptionService_update demonstrates changing the key of a
// project.
func ExampleProjectOptionService_update() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	project, err := c.Project.Update(
		context.Background(),
		"TEST",
		c.Project.Option.WithKey("NEWKEY"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("ID:", project.ID)
	// Output:
	// ID: 6
}

// ExampleProjectVersionOptionService_archive demonstrates archiving a version.
func ExampleProjectVersionOptionService_archive() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	version, err := c.Project.Version.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.Version.Option.WithArchived(true),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", version.ID, version.Name)
	// Output:
	// ID: 1, Name: Version 1.0
}

// ExampleProjectVersionOptionService_clear demonstrates clearing the dates of a version.
func ExampleProjectVersionOptionService_clear() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	version, err := c.Project.Version.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.Version.Option.WithoutStartDate(),
		c.Project.Version.Option.WithoutReleaseDueDate(),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", version.ID, version.Name)
	// Output:
	// ID: 1, Name: Version 1.0
}

// ExampleProjectWebhookOptionService_activityTypes demonstrates changing a
// webhook to send only some kinds of events to a new URL.
func ExampleProjectWebhookOptionService_activityTypes() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	wh, err := c.Project.Webhook.Update(
		context.Background(),
		"TEST",
		1,
		c.Project.Webhook.Option.WithHookURL("https://example.com/hook"),
		c.Project.Webhook.Option.WithDescription("Notifies the team of new and updated issues."),
		c.Project.Webhook.Option.WithAllEvent(false),
		c.Project.Webhook.Option.WithActivityTypeIDs([]backlog.ActivityType{
			backlog.ActivityTypeIssueCreated,
			backlog.ActivityTypeIssueUpdated,
		}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", wh.ID, wh.Name)
	// Output:
	// ID: 1, Name: Example Webhook
}

// ExampleStarOptionService_targets demonstrates adding stars to targets other
// than issues. Pass exactly one target option to each call.
func ExampleStarOptionService_targets() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	targets := []backlog.RequestOption{
		c.Star.Option.WithCommentID(1),
		c.Star.Option.WithWikiID(34),
		c.Star.Option.WithPullRequestID(2),
		c.Star.Option.WithPullRequestCommentID(3),
	}
	for _, target := range targets {
		if err := c.Star.Add(context.Background(), target); err != nil {
			fmt.Println("error:", err)
			return
		}
	}
	fmt.Println("ok")
	// Output:
	// ok
}

// trimmedKeyword is a custom RequestOption that sets the "keyword" parameter
// with the surrounding spaces removed, and rejects a blank keyword.
type trimmedKeyword string

func (k trimmedKeyword) Type() string { return "keyword" }

func (k trimmedKeyword) Key() string { return "keyword" }

func (k trimmedKeyword) Check() *backlog.ValidationError {
	if strings.TrimSpace(string(k)) == "" {
		return backlog.NewValidationError("keyword", "invalid keyword: must not be blank")
	}
	return nil
}

func (k trimmedKeyword) Set(v url.Values) error {
	v.Set("keyword", strings.TrimSpace(string(k)))
	return nil
}

// ExampleRequestOption demonstrates a custom option. A method accepts it if
// it supports the option's Type, the same as the options of the option
// services. Use NewValidationError to report an invalid value from Check.
func ExampleRequestOption() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	wikis, err := c.Wiki.List(context.Background(), "TEST", trimmedKeyword("  design  "))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("Count:", len(wikis))

	// Check fails, so no request is sent.
	_, err = c.Wiki.List(context.Background(), "TEST", trimmedKeyword("   "))
	fmt.Println("error:", err)
	// Output:
	// Count: 2
	// error: backlog: invalid keyword: must not be blank
}

// ExampleOptionService_CaptureHeader demonstrates reading the rate limit status from the
// headers of a successful response.
func ExampleOptionService_CaptureHeader() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	var h backlog.ResponseHeader
	count, err := c.Wiki.Count(context.Background(), "PRJ", c.Option.CaptureHeader(&h))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("count:", count)
	fmt.Println("remaining:", h.Get("X-RateLimit-Remaining"))

	if rl := h.RateLimitStatus(); rl != nil {
		fmt.Println("limit:", rl.Limit)
		fmt.Println("reset:", rl.Reset.Format(time.RFC3339))
	}
	// Output:
	// count: 5
	// remaining: 599
	// limit: 600
	// reset: 2025-01-01T00:00:00Z
}

// ExampleOptionService_CaptureHeader_redirect demonstrates reading the headers
// of a download that Backlog redirects to another host.
func ExampleOptionService_CaptureHeader_redirect() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	var h backlog.ResponseHeader
	icon, err := c.User.Icon(context.Background(), 2, c.Option.CaptureHeader(&h))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer icon.Body.Close()

	// The response from Backlog has the rate limit status.
	if rl := h.RateLimitStatus(); rl != nil {
		fmt.Println("remaining:", rl.Remaining)
	}
	// The last redirect returned the file.
	if n := len(h.Redirects); n > 0 {
		fmt.Println("type:", h.Redirects[n-1].Get("Content-Type"))
	}
	// Output:
	// remaining: 59
	// type: image/png
}

// ExampleOptionService_CaptureRawJSON demonstrates reading the JSON body of a
// response as is.
func ExampleOptionService_CaptureRawJSON() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	var raw json.RawMessage
	count, err := c.Wiki.Count(context.Background(), "PRJ", c.Option.CaptureRawJSON(&raw))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("count:", count)
	fmt.Println("raw:", string(raw))
	// Output:
	// count: 5
	// raw: {"count": 5}
}
