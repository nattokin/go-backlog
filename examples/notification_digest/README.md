# notification_digest

List the notifications whose targets you have not checked yet, and optionally mark them as checked.

Backlog keeps two read states for a notification:

- `AlreadyRead`: the notification has been seen in the notification list. `Notification.ResetUnreadCount` sets it for all notifications.
- `ResourceAlreadyRead`: the target of the notification, such as an issue, has been checked. `Notification.MarkAsRead` sets it for one notification.

This program lists the notifications whose `ResourceAlreadyRead` is false. `Notification.List` cannot filter by it, so the program gets the latest 100 notifications and filters them.

## Prerequisites

- `BACKLOG_BASE_URL`: Your Backlog space URL (e.g. `https://example.backlog.com`)
- `BACKLOG_API_KEY`: Your Backlog API key

## Usage

```
export BACKLOG_BASE_URL=https://example.backlog.com
export BACKLOG_API_KEY=your_api_key

go run . [--mark-read]
```

## Options

| Flag | Description |
|------|-------------|
| `--mark-read` | Mark the listed notifications as checked with `Notification.MarkAsRead`, then mark all notifications as read with `Notification.ResetUnreadCount` |

## Output

```
2 unchecked notification(s)
2025-01-02 03:04  commented        MYPROJECT-5 Fix the login page by Alice
2025-01-03 03:04  commented        MYPROJECT PR #12 Add the export API by Bob
```

With `--mark-read`, the last line is:

```
2 notification(s) marked as checked
```

The number of unchecked notifications is counted only in the projects you participate in, so it can differ from the number of listed notifications.
