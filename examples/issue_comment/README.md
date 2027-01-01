# issue_comment

Post a build or deployment result to a Backlog issue. Optionally change its
status in the same request.

## Prerequisites

Set `BACKLOG_BASE_URL` to your space URL (for example, `https://example.backlog.com`)
and `BACKLOG_API_KEY` to your API key. In CI, use the job's secret settings for
the key.

## Usage

Run the command from this directory with an issue ID or key and a quoted
comment. Each invocation posts a new comment.

```sh
go run . PRJ-42 "Build 181 passed."
```

To mark the issue as resolved at the same time, pass the status ID before the
issue key. The predefined Resolved status has ID 3.

```sh
go run . -status-id 3 PRJ-42 "Deployed build 181 to staging."
```

The program reads the current status with `Issue.One`. If `-status-id` is
omitted, zero or already the current status, it calls `Issue.Comment.Add`.
For a different status, it calls `Issue.Update` with both `WithStatusID`
and `WithComment` so the comment appears only once.
