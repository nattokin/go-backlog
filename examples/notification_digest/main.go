// The notification_digest command lists the notifications whose targets you
// have not checked yet, and optionally marks them as checked.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/nattokin/go-backlog"
)

// reasons maps the reasons of notifications to labels for the output.
var reasons = map[backlog.NotificationReason]string{
	backlog.NotificationReasonIssueAssigned:          "assigned",
	backlog.NotificationReasonIssueCommented:         "commented",
	backlog.NotificationReasonIssueCreated:           "created",
	backlog.NotificationReasonIssueUpdated:           "updated",
	backlog.NotificationReasonFileAdded:              "file added",
	backlog.NotificationReasonProjectUserAdded:       "added to project",
	backlog.NotificationReasonPullRequestAssigned:    "assigned",
	backlog.NotificationReasonPullRequestCommented:   "commented",
	backlog.NotificationReasonPullRequestAdded:       "created",
	backlog.NotificationReasonPullRequestUpdated:     "updated",
	backlog.NotificationReasonDocumentCommented:      "commented",
	backlog.NotificationReasonDocumentCommentReplied: "replied",
	backlog.NotificationReasonDocumentMentioned:      "mentioned",
}

func main() {
	baseURL := os.Getenv("BACKLOG_BASE_URL")
	if baseURL == "" {
		log.Fatalln("You need Backlog base url.")
	}
	apiKey := os.Getenv("BACKLOG_API_KEY")
	if apiKey == "" {
		log.Fatalln("You need Backlog API key.")
	}

	markRead := flag.Bool("mark-read", false, "mark the listed notifications as checked")
	flag.Parse()

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	ctx := context.Background()

	// Count the notifications whose targets have not been checked.
	unchecked, err := c.Notification.Count(ctx, c.Notification.Option.WithResourceAlreadyRead(false))
	if err != nil {
		log.Fatalf("failed to count notifications: %v", err)
	}
	fmt.Printf("%d unchecked notification(s)\n", unchecked)
	if unchecked == 0 {
		return
	}

	// Notification.List cannot filter by whether a notification has been
	// checked, so get the latest 100 and filter them here.
	notifications, err := c.Notification.List(ctx, c.Notification.Option.WithCount(100))
	if err != nil {
		log.Fatalf("failed to fetch notifications: %v", err)
	}

	var listed []*backlog.Notification
	for _, n := range notifications {
		if n.ResourceAlreadyRead {
			continue
		}
		listed = append(listed, n)
		fmt.Printf("%s  %-16s %s%s\n", n.Created.Format("2006-01-02 15:04"), reason(n.Reason), target(n), sender(n))
	}

	if !*markRead {
		return
	}

	// MarkAsRead marks the target of each notification as checked.
	for _, n := range listed {
		if err := c.Notification.MarkAsRead(ctx, n.ID); err != nil {
			log.Fatalf("failed to mark notification %d as checked: %v", n.ID, err)
		}
	}

	// ResetUnreadCount marks all notifications as read in the notification
	// list. It does not mark their targets as checked, which MarkAsRead does.
	if _, err := c.Notification.ResetUnreadCount(ctx); err != nil {
		log.Fatalf("failed to reset the unread count: %v", err)
	}
	fmt.Printf("%d notification(s) marked as checked\n", len(listed))
}

// reason returns the label of the reason of a notification.
func reason(r backlog.NotificationReason) string {
	if s, ok := reasons[r]; ok {
		return s
	}
	return "other"
}

// target describes what a notification is about.
func target(n *backlog.Notification) string {
	switch {
	case n.Issue != nil:
		return fmt.Sprintf("%s %s", n.Issue.IssueKey, n.Issue.Summary)
	case n.PullRequest != nil:
		return fmt.Sprintf("%s PR #%d %s", projectKey(n), n.PullRequest.Number, n.PullRequest.Summary)
	case n.Document != nil:
		return fmt.Sprintf("%s %s", projectKey(n), n.Document.Title)
	case n.Project != nil:
		return n.Project.Name
	}
	return fmt.Sprintf("notification %d", n.ID)
}

// projectKey returns the key of the project of a notification, or "" if the
// notification has no project.
func projectKey(n *backlog.Notification) string {
	if n.Project == nil {
		return ""
	}
	return n.Project.ProjectKey
}

// sender returns the name of the user who caused a notification, prefixed
// with " by ", or "" if it is unknown.
func sender(n *backlog.Notification) string {
	if n.Sender == nil {
		return ""
	}
	return " by " + n.Sender.Name
}
