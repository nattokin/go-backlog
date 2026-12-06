package backlog_test

import (
	"context"
	"fmt"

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
