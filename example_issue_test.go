package backlog_test

import (
	"context"
	"encoding/json"
	"fmt"

	backlog "github.com/nattokin/go-backlog"
)

func ExampleIssueService_List() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.Issue.List(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Summary: %s\n", len(issues), issues[0].ID, issues[0].Summary)
	// Output:
	// Count: 2, ID: 1, Summary: First issue
}

func ExampleIssueService_All() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	seq, err := c.Issue.All(context.Background(), 100)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	var ids []int
	for issue, err := range seq {
		if err != nil {
			break
		}
		ids = append(ids, issue.ID)
	}
	fmt.Printf("Count: %d, IDs: %v\n", len(ids), ids)
	// Output:
	// Count: 2, IDs: [1 2]
}

func ExampleIssueService_Count() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	count, err := c.Issue.Count(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d\n", count)
	// Output:
	// Count: 2
}

func ExampleIssueService_One() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.One(context.Background(), "PRJ-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, IssueKey: %s, Summary: %s\n", issue.ID, issue.IssueKey, issue.Summary)
	// Output:
	// ID: 1, IssueKey: PRJ-1, Summary: First issue
}

func ExampleIssueService_Create() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.Create(context.Background(), 10, "First issue", 2, backlog.PriorityNormal)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Summary: %s\n", issue.ID, issue.Summary)
	// Output:
	// ID: 1, Summary: First issue
}

func ExampleIssueService_Update() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.Update(context.Background(), "PRJ-1", c.Issue.Option.WithSummary("First issue"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Summary: %s\n", issue.ID, issue.Summary)
	// Output:
	// ID: 1, Summary: First issue
}

func ExampleIssueService_Delete() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.Delete(context.Background(), "PRJ-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, IssueKey: %s\n", issue.ID, issue.IssueKey)
	// Output:
	// ID: 1, IssueKey: PRJ-1
}

func ExampleIssueService_Participants() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	users, err := c.Issue.Participants(context.Background(), "PRJ-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Name: %s\n", len(users), users[0].ID, users[0].Name)
	// Output:
	// Count: 4, ID: 1, Name: admin
}

func ExampleIssueAttachmentService_List() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	attachments, err := c.Issue.Attachment.List(context.Background(), "TEST-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", attachments[0].ID, attachments[0].Name)
	// Output:
	// ID: 2, Name: A.png
}

func ExampleIssueAttachmentService_Download() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	file, err := c.Issue.Attachment.Download(context.Background(), "TEST-1", 2)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer file.Body.Close()

	fmt.Printf("ContentType: %s, FileName: %s\n", file.ContentType, file.Filename)
	// Output:
	// ContentType: image/png, FileName: A.png
}

func ExampleIssueAttachmentService_Delete() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	attachment, err := c.Issue.Attachment.Delete(context.Background(), "TEST-1", 8)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", attachment.ID, attachment.Name)
	// Output:
	// ID: 8, Name: IMG0088.png
}

func ExampleIssueCommentService_List() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comments, err := c.Issue.Comment.List(context.Background(), "PRJ-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d, Content: %s\n", len(comments), comments[0].ID, comments[0].Content)
	// Output:
	// Count: 3, ID: 1, Content: This is a comment.
}

func ExampleIssueCommentService_All() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	seq, err := c.Issue.Comment.All(context.Background(), "PRJ-1", 100)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	var ids []int
	for comment, err := range seq {
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		ids = append(ids, comment.ID)
	}
	fmt.Printf("Count: %d, IDs: %v\n", len(ids), ids)
	// Output:
	// Count: 3, IDs: [1 2 3]
}

func ExampleIssueCommentService_Add() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comment, err := c.Issue.Comment.Add(context.Background(), "PRJ-1", "This is a comment.")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Content: %s\n", comment.ID, comment.Content)
	// Output:
	// ID: 1, Content: This is a comment.
}

func ExampleIssueCommentService_Count() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	count, err := c.Issue.Comment.Count(context.Background(), "PRJ-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d\n", count)
	// Output:
	// Count: 2
}

func ExampleIssueCommentService_Delete() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comment, err := c.Issue.Comment.Delete(context.Background(), "PRJ-1", 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Content: %s\n", comment.ID, comment.Content)
	// Output:
	// ID: 1, Content: This is a comment.
}

func ExampleIssueCommentService_Notifications() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	notifications, err := c.Issue.Comment.Notifications(context.Background(), "PRJ-1", 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Count: %d, ID: %d\n", len(notifications), notifications[0].ID)
	// Output:
	// Count: 1, ID: 25
}

func ExampleIssueCommentService_Notify() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comment, err := c.Issue.Comment.Notify(context.Background(), "PRJ-1", 1, []int{5686})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Content: %s\n", comment.ID, comment.Content)
	// Output:
	// ID: 1, Content: This is a comment.
}

func ExampleIssueCommentService_One() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comment, err := c.Issue.Comment.One(context.Background(), "PRJ-1", 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Content: %s\n", comment.ID, comment.Content)
	// Output:
	// ID: 1, Content: This is a comment.
}

func ExampleIssueCommentService_Update() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	comment, err := c.Issue.Comment.Update(context.Background(), "PRJ-1", 1, "This is a comment.")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Content: %s\n", comment.ID, comment.Content)
	// Output:
	// ID: 1, Content: This is a comment.
}

func ExampleIssueSharedFileService_Link() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	files, err := c.Issue.SharedFile.Link(context.Background(), "TEST-1", []int{454403, 454404})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", files[0].ID, files[0].Name)
	// Output:
	// ID: 454403, Name: 01_buz.png
}

func ExampleIssueRelatedIssueService_List() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.Issue.RelatedIssue.List(context.Background(), "TEST-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("IssueKey: %s, Type: %s\n", issues[0].IssueKey, issues[0].Type)
	// Output:
	// IssueKey: PRJ-1, Type: RELATES
}

func ExampleIssueRelatedIssueService_Add() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.RelatedIssue.Add(context.Background(), "TEST-1", 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("IssueKey: %s, Type: %s\n", issue.IssueKey, issue.Type)
	// Output:
	// IssueKey: PRJ-1, Type: RELATES
}

func ExampleIssueRelatedIssueService_Remove() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issue, err := c.Issue.RelatedIssue.Remove(context.Background(), "TEST-1", 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("IssueKey: %s, Type: %s\n", issue.IssueKey, issue.Type)
	// Output:
	// IssueKey: PRJ-1, Type: RELATES
}

func ExampleIssueSharedFileService_List() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	files, err := c.Issue.SharedFile.List(context.Background(), "TEST-1")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", files[0].ID, files[0].Name)
	// Output:
	// ID: 454403, Name: 01_buz.png
}

func ExampleIssueSharedFileService_Unlink() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	file, err := c.Issue.SharedFile.Unlink(context.Background(), "TEST-1", 454403)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("ID: %d, Name: %s\n", file.ID, file.Name)
	// Output:
	// ID: 454403, Name: 01_buz.png
}

func ExampleIssueStarService_Add() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	err = c.Issue.Star.Add(context.Background(), 1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("ok")
	// Output:
	// ok
}

func ExampleIssueStarService_Remove() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	err = c.Issue.Star.Remove(context.Background(), 42)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("ok")
	// Output:
	// ok
}

func ExampleIssueCustomField_MarshalJSON() {
	field := &backlog.IssueCustomField{
		ID:    5,
		Type:  backlog.CustomFieldTypeSingleList,
		Name:  "Browser",
		Items: []*backlog.CustomFieldItem{{ID: 1, Name: "Firefox"}},
	}

	b, err := json.Marshal(field)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(string(b))
	// Output:
	// {"id":5,"fieldTypeId":5,"name":"Browser","value":{"id":1,"name":"Firefox","displayOrder":0},"otherValue":null}
}
