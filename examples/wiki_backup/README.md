# wiki_backup

Back up all wiki pages in a project to local Markdown files, including attachments and version history.

## Prerequisites

- `BACKLOG_BASE_URL`: Your Backlog space URL (e.g. `https://example.backlog.com`)
- `BACKLOG_API_KEY`: Your Backlog API key

## Usage

```
export BACKLOG_BASE_URL=https://example.backlog.com
export BACKLOG_API_KEY=your_api_key

go run . <PROJECT_KEY> <OUTPUT_DIR>
```

## Output

```
OUTPUT_DIR/
  Home.md
  Getting Started.md
  API Reference.md
  history/
    123/
      1.md
      2.md
    456/
      1.md
    789/
      1.md
      2.md
      3.md
  attachments/
    123/
      diagram.png
    789/
      spec.pdf
```

Each wiki page is saved as `<OUTPUT_DIR>/<wiki-name>.md`. Every version of the page is saved as `<OUTPUT_DIR>/history/<wiki-id>/<version>.md`. Attachments are saved under `<OUTPUT_DIR>/attachments/<wiki-id>/`, named after the base name of the filename returned by the API, or `attachment-<ATTACHMENT_ID>` when the API returns none. When another attachment of the page already uses the same filename, the file is saved as `<ATTACHMENT_ID>_<filename>`. Characters unsafe for filenames (`/ \ : * ? " < > |`) in wiki names are replaced with `_`. When another page already uses the same filename, the page is saved as `<wiki-name>_<wiki-id>.md`.

```
3 wiki page(s) found in MYPROJECT
  [123] Home — 2 version(s), 1 attachment(s)
  [456] Getting Started — 1 version(s), 0 attachment(s)
  [789] API Reference — 3 version(s), 1 attachment(s)
```
