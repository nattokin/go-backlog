# issue_export

Export issues in a project to TSV format on stdout.

## Prerequisites

- `BACKLOG_BASE_URL`: Your Backlog space URL (e.g. `https://example.backlog.com`)
- `BACKLOG_API_KEY`: Your Backlog API key

## Usage

```
export BACKLOG_BASE_URL=https://example.backlog.com
export BACKLOG_API_KEY=your_api_key

go run . [--status <id,...>] <PROJECT_KEY>
```

## Options

| Flag | Description |
|------|-------------|
| `--status` | Comma-separated status IDs to filter (e.g. `1,2,3`). A value that is not a number is an error |

## Output

TSV with the following columns:

| Column | Description |
|--------|-------------|
| ID | Issue ID |
| Key | Issue key (e.g. `PROJECT-123`) |
| Summary | Issue summary |
| Status | Status name |
| Assignee | Assignee name |
| Priority | Priority name |
| Comments | Number of comments |
| Attachments | Number of attachments |
| Created | Created datetime |
| Updated | Last updated datetime |

## Example

```
go run . MYPROJECT > issues.tsv
go run . --status 1,2 MYPROJECT > open_issues.tsv
```
