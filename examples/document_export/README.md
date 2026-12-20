# document_export

Save the documents of a project as Markdown files, in directories that follow the document tree.

The program gets the hierarchy of the documents with `Document.Tree`, and the content of each document with `Document.One`. Documents in the trash are not saved.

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

Each document is saved as `<title>.md`, and its child documents are saved in a directory named after it:

```
OUTPUT_DIR/
  Guide.md
  Guide/
    Setup.md
    Troubleshooting.md
  Release notes.md
```

Characters that cannot be used in file names are replaced with `_`. When two documents in the same directory have the same title, or a document has no title, the document ID is added to the file name.

## Example

```
go run . MYPROJECT ./documents
```
