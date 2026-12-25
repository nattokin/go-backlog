# issue_bulk_create

Create issues in a project from a CSV file, including the values of custom fields.

The CSV file uses names instead of IDs. The program gets the issue types, priorities, users and custom fields of the project, turns the names into IDs, and passes custom field values with the option that matches the type of each custom field. It checks all rows before creating any issue, and reports every problem it finds.

## Prerequisites

- `BACKLOG_BASE_URL`: Your Backlog space URL (e.g. `https://example.backlog.com`)
- `BACKLOG_API_KEY`: Your Backlog API key

## Usage

```
export BACKLOG_BASE_URL=https://example.backlog.com
export BACKLOG_API_KEY=your_api_key

go run . [--dry-run] <PROJECT_KEY> <CSV_FILE>
```

## Options

| Flag | Description |
|------|-------------|
| `--dry-run` | Check the CSV file without creating issues |

## CSV format

The first row is the header. `summary`, `issueType` and `priority` are required; the other columns are optional, and an empty cell is skipped.

| Column | Value |
|--------|-------|
| `summary` | Summary of the issue |
| `issueType` | Name of an issue type of the project |
| `priority` | Name of a priority |
| `description` | Description of the issue |
| `assignee` | User ID or name of a project member |
| `startDate` | Start date in the `yyyy-MM-dd` format |
| `dueDate` | Due date in the `yyyy-MM-dd` format |
| Name of a custom field | Value of the custom field (see below) |

Custom field values depend on the type of the custom field:

| Type | Value | Option |
|------|-------|--------|
| Text, Sentence | Text | `WithCustomFieldText` |
| Number | Number, such as `3` or `1.5` | `WithCustomFieldNumber` |
| Date | Date in the `yyyy-MM-dd` format | `WithCustomFieldDate` |
| Single list, Multiple list, Checkbox, Radio | Names of items, separated by `;` | `WithCustomFieldItems` |

Example:

```
summary,issueType,priority,assignee,dueDate,Sprint,Story points,OS
Fix the login page,Bug,High,alice,2025-02-01,Sprint 1,3,macOS;Linux
Write the API guide,Task,Normal,,,,,
```

## Output

The key and summary of each created issue:

```
MYPROJECT-1 Fix the login page
MYPROJECT-2 Write the API guide
```

## Example

```
go run . --dry-run MYPROJECT issues.csv
go run . MYPROJECT issues.csv
```
