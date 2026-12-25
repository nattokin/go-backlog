// The issue_bulk_create command creates issues in a project from a CSV file,
// including the values of custom fields.
package main

import (
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nattokin/go-backlog"
)

// The columns of the CSV file that are not custom fields.
const (
	colSummary     = "summary"
	colIssueType   = "issueType"
	colPriority    = "priority"
	colDescription = "description"
	colAssignee    = "assignee"
	colStartDate   = "startDate"
	colDueDate     = "dueDate"
)

// project holds what is needed to turn the names in the CSV file into IDs.
type project struct {
	id           int
	issueTypes   map[string]int
	priorities   map[string]int
	users        map[string]int
	customFields map[string]*backlog.CustomField
}

// issue is an issue to create, read from a row of the CSV file.
type issue struct {
	line        int
	summary     string
	issueTypeID int
	priorityID  int
	opts        []backlog.RequestOption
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

	dryRun := flag.Bool("dry-run", false, "check the CSV file without creating issues")
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		log.Fatalln("Usage: go run . [--dry-run] <PROJECT_KEY> <CSV_FILE>")
	}
	projectKey := args[0]
	csvFile := args[1]

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	ctx := context.Background()

	p, err := loadProject(ctx, c, projectKey)
	if err != nil {
		log.Fatalln(err)
	}

	f, err := os.Open(csvFile)
	if err != nil {
		log.Fatalln(err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		log.Fatalf("failed to read %s: %v", csvFile, err)
	}
	if len(rows) < 2 {
		log.Fatalf("%s has no issues to create", csvFile)
	}

	// Check all rows before creating any issue, so that a mistake in the file
	// does not leave it half imported.
	header := rows[0]
	var issues []*issue
	var errs []error
	for _, name := range []string{colSummary, colIssueType, colPriority} {
		if !slices.Contains(header, name) {
			errs = append(errs, fmt.Errorf("line 1: no %q column", name))
		}
	}
	for i, row := range rows[1:] {
		is, err := parseRow(c, p, header, row, i+2)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		issues = append(issues, is)
	}
	if err := errors.Join(errs...); err != nil {
		log.Fatalln(err)
	}

	if *dryRun {
		fmt.Printf("%d issue(s) can be created\n", len(issues))
		return
	}

	for _, is := range issues {
		created, err := c.Issue.Create(ctx, p.id, is.summary, is.issueTypeID, is.priorityID, is.opts...)
		if err != nil {
			log.Fatalf("line %d: failed to create issue: %v", is.line, err)
		}
		fmt.Printf("%s %s\n", created.IssueKey, created.Summary)
	}
}

// loadProject gets the issue types, priorities, users and custom fields that
// the names in the CSV file refer to.
func loadProject(ctx context.Context, c *backlog.Client, projectKey string) (*project, error) {
	pr, err := c.Project.One(ctx, projectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get project %q: %w", projectKey, err)
	}
	p := &project{
		id:           pr.ID,
		issueTypes:   map[string]int{},
		priorities:   map[string]int{},
		users:        map[string]int{},
		customFields: map[string]*backlog.CustomField{},
	}

	issueTypes, err := c.Project.IssueType.List(ctx, projectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get issue types: %w", err)
	}
	for _, t := range issueTypes {
		p.issueTypes[t.Name] = t.ID
	}

	priorities, err := c.Priority.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get priorities: %w", err)
	}
	for _, pri := range priorities {
		p.priorities[pri.Name] = pri.ID
	}

	// An assignee can be written as the user ID used to log in, or as the
	// name.
	users, err := c.Project.User.List(ctx, projectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get project users: %w", err)
	}
	for _, u := range users {
		p.users[u.Name] = u.ID
		if u.UserID != "" {
			p.users[u.UserID] = u.ID
		}
	}

	fields, err := c.Project.CustomField.List(ctx, projectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get custom fields: %w", err)
	}
	for _, f := range fields {
		p.customFields[f.Name] = f
	}

	return p, nil
}

// parseRow turns a row of the CSV file into an issue to create. line is the
// line number of the row, for error messages.
func parseRow(c *backlog.Client, p *project, header, row []string, line int) (*issue, error) {
	is := &issue{line: line}
	var errs []error
	fail := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("line %d: "+format, append([]any{line}, a...)...))
	}

	for i, name := range header {
		value := ""
		if i < len(row) {
			value = strings.TrimSpace(row[i])
		}

		switch name {
		case colSummary:
			is.summary = value
		case colIssueType:
			id, ok := p.issueTypes[value]
			if !ok {
				fail("unknown issue type %q", value)
			}
			is.issueTypeID = id
		case colPriority:
			id, ok := p.priorities[value]
			if !ok {
				fail("unknown priority %q", value)
			}
			is.priorityID = id
		}

		// The other columns are optional. Leave a cell empty to skip it.
		if value == "" {
			continue
		}
		switch name {
		case colSummary, colIssueType, colPriority:
		case colDescription:
			is.opts = append(is.opts, c.Issue.Option.WithDescription(value))
		case colAssignee:
			id, ok := p.users[value]
			if !ok {
				fail("unknown assignee %q", value)
				continue
			}
			is.opts = append(is.opts, c.Issue.Option.WithAssigneeID(id))
		case colStartDate:
			if err := checkDate(value); err != nil {
				fail("%s: %v", name, err)
				continue
			}
			is.opts = append(is.opts, c.Issue.Option.WithStartDate(value))
		case colDueDate:
			if err := checkDate(value); err != nil {
				fail("%s: %v", name, err)
				continue
			}
			is.opts = append(is.opts, c.Issue.Option.WithDueDate(value))
		default:
			f, ok := p.customFields[name]
			if !ok {
				fail("unknown column %q", name)
				continue
			}
			opt, err := customFieldOption(c, f, value)
			if err != nil {
				fail("%s: %v", name, err)
				continue
			}
			is.opts = append(is.opts, opt)
		}
	}

	if is.summary == "" {
		fail("summary is empty")
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return is, nil
}

// customFieldOption returns the option that sets a custom field to value.
// The option to use depends on the type of the custom field. The items of a
// list are written as their names, separated by ";".
func customFieldOption(c *backlog.Client, f *backlog.CustomField, value string) (backlog.RequestOption, error) {
	switch f.Type {
	case backlog.CustomFieldTypeText, backlog.CustomFieldTypeSentence:
		return c.Issue.Option.WithCustomFieldText(f.ID, value), nil

	case backlog.CustomFieldTypeNumber:
		n, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil, fmt.Errorf("not a number: %q", value)
		}
		return c.Issue.Option.WithCustomFieldNumber(f.ID, n), nil

	case backlog.CustomFieldTypeDate:
		if err := checkDate(value); err != nil {
			return nil, err
		}
		return c.Issue.Option.WithCustomFieldDate(f.ID, value), nil

	case backlog.CustomFieldTypeSingleList, backlog.CustomFieldTypeMultipleList,
		backlog.CustomFieldTypeCheckbox, backlog.CustomFieldTypeRadio:
		var ids []int
		for _, name := range strings.Split(value, ";") {
			name = strings.TrimSpace(name)
			id := 0
			for _, item := range f.Items {
				if item.Name == name {
					id = item.ID
					break
				}
			}
			if id == 0 {
				return nil, fmt.Errorf("unknown item %q", name)
			}
			ids = append(ids, id)
		}
		return c.Issue.Option.WithCustomFieldItems(f.ID, ids), nil
	}
	return nil, fmt.Errorf("unsupported custom field type %d", f.Type.ID())
}

// checkDate checks that value is a date in the "yyyy-MM-dd" format, which the
// date options require. The options check it too, but only when the issue is
// created.
func checkDate(value string) error {
	if _, err := time.Parse(time.DateOnly, value); err != nil {
		return fmt.Errorf("not a date in the yyyy-MM-dd format: %q", value)
	}
	return nil
}
