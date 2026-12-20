# rate_limit

Export the comments of all issues in a project as [JSON Lines](https://jsonlines.org/) on stdout, waiting whenever the rate limit of the Backlog API is reached.

This example sends a request for each page of issues and comments, so a large project can reach the rate limit. It shows how to handle it:

- `CaptureHeader` saves the `X-RateLimit-*` headers of each response. When no requests remain, the program waits until the limit is reset before sending the next request.
- When the API responds with `429 Too Many Requests`, the program reads the reset time from `APIResponseError.RateLimitStatus`, waits until then, and sends the request again, up to 3 times.
- Press Ctrl+C to stop, even while waiting.

## Prerequisites

- `BACKLOG_BASE_URL`: Your Backlog space URL (e.g. `https://example.backlog.com`)
- `BACKLOG_API_KEY`: Your Backlog API key

## Usage

```
export BACKLOG_BASE_URL=https://example.backlog.com
export BACKLOG_API_KEY=your_api_key

go run . <PROJECT_KEY>
```

## Output

One JSON object per comment, oldest first for each issue. Comments that only change fields of the issue have no content and are skipped.

```
{"issueKey":"MYPROJECT-1","commentId":101,"author":"Alice","created":"2025-01-01T00:00:00Z","content":"Looks good."}
```

Messages about waiting for the rate limit are written to stderr:

```
2025/01/01 00:00:00 rate limit reached; waiting 42s
```

## Example

```
go run . MYPROJECT > comments.jsonl
```
