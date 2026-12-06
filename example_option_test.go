package backlog_test

import (
	"context"
	"fmt"
	"strings"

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
		"Num": {
			id:       1,
			numValue: 1.5,
		},
		"String": {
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
		"Other": {
			id:       4,
			strValue: "test",
		},
	}

	issue, err := c.Issue.Update(
		context.Background(),
		"PRJ-1",
		c.Issue.Option.WithCustomFieldNum(params["Num"].id, params["Num"].numValue),
		c.Issue.Option.WithCustomFieldString(params["String"].id, params["String"].strValue),
		c.Issue.Option.WithCustomFieldDate(params["Date"].id, params["Date"].dateValue),

		// Select items from the list custom field.
		c.Issue.Option.WithCustomFieldItems(params["Items"].id, params["Items"].itemIDs),
		// Set the "Other" text value for the list custom field.
		c.Issue.Option.WithCustomFieldOther(params["Other"].id, params["Other"].strValue),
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
		c.Issue.Option.WithAttachment(true),
		c.Issue.Option.WithSharedFile(true),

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
		// An empty string clears the due date.
		c.Issue.Option.WithDueDate(""),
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

// ExampleIssueCommentOptionService demonstrates fetching comments with count and order options.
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
		c.Issue.Comment.Option.WithCount(20),
		c.Issue.Comment.Option.WithOrder(backlog.OrderDesc),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Content: %s\n", len(comments), comments[0].ID, comments[0].Content)
	// Output:
	// Count: 2, ID: 1, Content: This is a comment.
}

// ExampleProjectOptionService demonstrates listing all projects including archived ones.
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

// ExampleRecentlyViewedOptionService demonstrates listing recently viewed issues with count and order.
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

// ExampleUserStarOptionService demonstrates listing received stars with count and order.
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

// ExamplePullRequestOptionService demonstrates filtering pull requests by status and count.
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
		c.PullRequest.Option.WithCount(50),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Summary: %s\n", len(prs), prs[0].ID, prs[0].Summary)
	// Output:
	// Count: 2, ID: 2, Summary: test PR
}

// ExamplePullRequestCommentOptionService demonstrates fetching pull request comments with count and order.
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

// ExampleActivityOptionService_spaceWithOptions demonstrates filtering space activities by type and count.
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
		c.Project.CustomField.Option.WithInitialValueType(backlog.CustomFieldInitialValueShift),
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
		c.Project.CustomField.Option.WithInitialValueType(backlog.CustomFieldInitialValueDate),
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
// list type custom field with its items.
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
	fmt.Println("ID:", field.ID)
	// Output:
	// ID: 1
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
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s, Color: %s\n", issueType.ID, issueType.Name, issueType.Color)
	// Output:
	// ID: 1, Name: Bug, Color: #e30000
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
		1,
		c.Project.Status.Option.WithName("Open"),
		c.Project.Status.Option.WithColor("#ed8077"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", status.ID, status.Name)
	// Output:
	// ID: 1, Name: Open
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
// sender that are older than a given notification ID.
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
		c.Notification.Option.WithMaxID(300),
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
	fmt.Printf("Count: %d, PageID: %d\n", len(entries), entries[0].PageID)
	// Output:
	// Count: 2, PageID: 34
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
