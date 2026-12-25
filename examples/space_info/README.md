# space_info

Display space information, disk usage, and recent activity.

## Prerequisites

- `BACKLOG_BASE_URL`: Your Backlog space URL (e.g. `https://example.backlog.com`)
- `BACKLOG_API_KEY`: Your Backlog API key

## Usage

```
export BACKLOG_BASE_URL=https://example.backlog.com
export BACKLOG_API_KEY=your_api_key

go run .
```

No arguments required.

Only administrators can get the disk usage. For other users, the program prints a warning and continues without it.

## Output

```
Space     : My Space (myspace)
Timezone  : Asia/Tokyo
Lang      : ja

Disk Usage (capacity: 10.00 GB)
  Issue      : 123.45 MB
  Wiki       : 12.34 MB
  File       : 456.78 MB
  Git        : 0 B
  Subversion : 0 B

Recent Activity (10 entries)
  [type:1] John Doe — Fix login bug (2026-05-14 10:00:00)
  ...
```
