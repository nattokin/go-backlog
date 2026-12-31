go-backlog
====
[![Go Reference](https://pkg.go.dev/badge/github.com/nattokin/go-backlog.svg)](https://pkg.go.dev/github.com/nattokin/go-backlog)
[![Test](https://github.com/nattokin/go-backlog/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/nattokin/go-backlog/actions/workflows/test.yml?query=branch%3Amain)
[![codecov](https://codecov.io/gh/nattokin/go-backlog/branch/main/graph/badge.svg)](https://codecov.io/gh/nattokin/go-backlog)
[![Backlog API endpoints](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fnattokin%2Fgo-backlog%2Fbadges%2Fapi-endpoints.json)](docs/api-endpoints.md)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

[Go](https://go.dev) client library for [Nulab Backlog API](https://developer.nulab.com/docs/backlog/)

## Features

- **Type-safe option builders** — Filter and configure requests using strongly-typed option methods (e.g. `WithKeyword`, `WithCount`, `WithOrder`), avoiding raw string/map parameters.
- **Idiomatic Go structs** — API responses are mapped to Go structs with proper types (`time.Time` values, typed constants, etc.) instead of raw JSON.
- **Context support** — Every API method accepts `context.Context` for cancellation and timeout control.
- **Pagination iterators** — The `All` methods, such as `Issue.All`, `PullRequest.All` and `Issue.Comment.All`, return an iterator that fetches the results page by page, so you can range over every item without handling offsets.
- **Structured error types** — API errors and invalid arguments are returned as typed values (e.g. `*APIError`, `*ValidationError`), enabling precise handling with `errors.As`.

## Requirements

- Go >= 1.26

## Installation

```
go get github.com/nattokin/go-backlog
```

## Examples

`NewClient` authenticates with a Backlog [API key](https://developer.nulab.com/docs/backlog/auth/#api-key), which is sent in the `Backlog-API-Key` request header. The base URL is the URL of your Backlog space, such as `https://example.backlog.com`.

```go
c, err := backlog.NewClient(
    "https://example.backlog.com",
    os.Getenv("BACKLOG_API_KEY"),
)
if err != nil {
    log.Fatal(err)
}

// Get the latest issues in the space.
issues, err := c.Issue.List(context.Background())
if err != nil {
    log.Fatal(err)
}
for _, issue := range issues {
    fmt.Println(issue.IssueKey, issue.Summary)
}

// Filter by keyword using an option.
issues, err = c.Issue.List(context.Background(),
    c.Issue.Option.WithKeyword("design"),
)
```

To authenticate with an [OAuth 2.0](https://developer.nulab.com/docs/backlog/auth/) access token, use `NewOAuthClient`. It takes a function that returns the access token and calls it for each request, so you can refresh the token while the client is in use.

```go
c, err := backlog.NewOAuthClient(
    "https://example.backlog.com",
    func(ctx context.Context) (string, error) {
        // Return the current access token, refreshing it when needed.
        return accessToken, nil
    },
)
```

The [package documentation](https://pkg.go.dev/github.com/nattokin/go-backlog) explains authentication, options, pagination and error handling, and has an example for every API method. Complete programs can be found in the [examples/](examples/) directory.

## Compatibility

From v1.0.0, go-backlog follows [Semantic Versioning](https://semver.org/). Breaking changes are made only in a new major version, which has a new module path such as `github.com/nattokin/go-backlog/v2`. A breaking change is one that removes or renames an exported identifier, changes its type or signature, or changes the documented behavior in an incompatible way.

The following are not covered by this promise:

- **New fields in structs.** Write struct literals with field names. Do not compare the structs with `==` or use them as map keys, because a struct that is comparable today stops being comparable when a slice or a map is added to it.
- **The result of encoding the public models with `encoding/json`.** Today the keys are the Go field names, and a `time.Time` field without a value is written as `0001-01-01T00:00:00Z`. To store or pass on the data as JSON, convert it to your own types.
- **The text of error messages.** Use `errors.As` and `errors.Is` to tell errors apart.
- **The values of `RequestOption.Type` that are not API parameters**, such as `_clearAssigneeId`.
- **IDs greater than 2147483647 on 32-bit platforms.** IDs are `int`, so a response that has such an ID cannot be decoded there.

Releases before v1.0.0 can contain breaking changes in any version. The [release notes](https://github.com/nattokin/go-backlog/releases) describe them and how to migrate.

### Supported Go versions

go-backlog supports the Go version in [go.mod](go.mod) and later. Raising that version is not a breaking change.

### API endpoints that Backlog removes

When Backlog announces the end date of an API endpoint, its methods are marked as `Deprecated`. They are kept until the next major version, and return the error of the API once the endpoint is gone.

## Supported API endpoints

go-backlog supports every endpoint in the [Backlog API documentation](https://developer.nulab.com/docs/backlog/). See [Supported API endpoints](docs/api-endpoints.md) for the list.

The API does not always behave as its documentation says. See [Differences from the Backlog API documentation](docs/api-differences.md) for the known differences.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for how to report issues and submit pull requests. To report a security vulnerability, follow the [Security Policy](SECURITY.md) instead of opening a public issue.

## License

Released under the [MIT License](LICENSE).
