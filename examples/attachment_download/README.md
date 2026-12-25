# attachment_download

Download all attachments from an issue or wiki page to a local directory.

## Prerequisites

- `BACKLOG_BASE_URL`: Your Backlog space URL (e.g. `https://example.backlog.com`)
- `BACKLOG_API_KEY`: Your Backlog API key

## Usage

```
export BACKLOG_BASE_URL=https://example.backlog.com
export BACKLOG_API_KEY=your_api_key

# Download attachments from an issue
go run . --target issue <ISSUE_ID> <OUTPUT_DIR>

# Download attachments from a wiki page
go run . --target wiki <WIKI_ID> <OUTPUT_DIR>
```

## Options

| Flag | Default | Description |
|------|---------|-------------|
| `--target` | `issue` | Target type: `issue` or `wiki` |

## Arguments

| Argument | Description |
|----------|-------------|
| `ID` | Numeric ID of the issue or wiki page |
| `OUTPUT_DIR` | Directory to save downloaded files |

## Output

Files are saved to `<OUTPUT_DIR>/` using the base name of the filename returned by the API, or `attachment-<ATTACHMENT_ID>` when the API returns none. When another attachment already uses the same filename, the file is saved as `<ATTACHMENT_ID>_<filename>`. Files are written through `os.Root`, so they never land outside `<OUTPUT_DIR>`.

```
3 attachment(s) found on issue 100
  downloading report.pdf...
  downloading screenshot.png...
  downloading data.csv...
```

## Note

This example demonstrates the `io.Reader`-based `FileData` response and the caller's responsibility to close `FileData.Body` after use.
