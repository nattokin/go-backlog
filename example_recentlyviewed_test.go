package backlog_test

import (
	"context"
	"fmt"

	backlog "github.com/nattokin/go-backlog"
)

func ExampleRecentlyViewedService_Issues() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.RecentlyViewed.Issues(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("IssueKey: %s\n", issues[0].Issue.IssueKey)
	// Output:
	// IssueKey: TEST-1
}

func ExampleRecentlyViewedService_AllIssues() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	seq, err := c.RecentlyViewed.AllIssues(context.Background(), 100)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for entry, err := range seq {
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Println(entry.Issue.IssueKey)
	}
	// Output:
	// TEST-1
	// TEST-2
}

func ExampleRecentlyViewedService_AddIssue() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.RecentlyViewed.AddIssue(context.Background(), "TEST-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("IssueKey: %s\n", issue.IssueKey)
	// Output:
	// IssueKey: TEST-1
}

func ExampleRecentlyViewedService_Projects() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	projects, err := c.RecentlyViewed.Projects(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ProjectKey: %s\n", projects[0].Project.ProjectKey)
	// Output:
	// ProjectKey: TEST
}

func ExampleRecentlyViewedService_AllProjects() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	seq, err := c.RecentlyViewed.AllProjects(context.Background(), 100)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for entry, err := range seq {
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Println(entry.Project.ProjectKey)
	}
	// Output:
	// TEST
	// DEMO
}

func ExampleRecentlyViewedService_Wikis() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	wikis, err := c.RecentlyViewed.Wikis(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Name: %s\n", wikis[0].Wiki.Name)
	// Output:
	// Name: Home
}

func ExampleRecentlyViewedService_AllWikis() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	seq, err := c.RecentlyViewed.AllWikis(context.Background(), 100)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for entry, err := range seq {
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Println(entry.Wiki.Name)
	}
	// Output:
	// Home
	// Guide
}

func ExampleRecentlyViewedService_AddWiki() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	wiki, err := c.RecentlyViewed.AddWiki(context.Background(), 10)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Name: %s\n", wiki.Name)
	// Output:
	// Name: Home
}
