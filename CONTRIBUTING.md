# Contributing to go-backlog

Thank you for your interest in contributing to go-backlog. This document describes how to report issues, how to submit pull requests, and the conventions that the code and tests follow.

By taking part in this project, you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Reporting issues

- Use the issue templates for bug reports and feature requests.
- Write issues in English, and use a plain title without prefixes such as `fix:`.
- Do not report a security vulnerability in a public issue. Follow the [Security Policy](SECURITY.md) instead.
- Before starting work on a new feature or a large change, open an issue to discuss it. Small fixes, such as typos, can go straight to a pull request.
- Closed issues and pull requests are locked automatically after a period of inactivity. To follow up on one, open a new issue and link to the old one.

## Development

### Requirements

- Go, at the version required by `go.mod` or later
- [golangci-lint](https://golangci-lint.run/) v2, for linting

### Checks

Run these before you open a pull request. CI runs the same checks.

```
golangci-lint run
go test ./... -race -shuffle=on
```

Coverage is measured on CI by Codecov. Keep it at 100% for each package, measured with the tests of that package alone: code in `internal` that only the tests of the root package reach does not count. Do not leave code paths that tests cannot reach; if a branch cannot be tested, reconsider the design instead.

## Pull requests

### Scope

- Create a branch from `main` and open the pull request against `main`.
- Keep a pull request focused on one change.
- Write the title, the description and the commit messages in English.
- Keep mechanical changes (renaming, moving or splitting files and packages) in a separate pull request from changes that alter behavior. Mixed together, a behavior change is easy to miss in review, and tests may not catch it.
- Keep the diff minimal. Do not reformat or restructure code that the change does not need to touch.
- Enable "Allow edits by maintainers" so that the maintainer can push small fixes to your branch.

### Title

Pull requests are squash merged, and the title and description become the commit message. Write the title in the [Conventional Commits](https://www.conventionalcommits.org/) format:

| Type | Use for |
|---|---|
| `feat` | A new feature |
| `fix` | A bug fix |
| `refactor` | A code change that neither adds a feature nor fixes a bug |
| `docs` | Documentation only |
| `test` | Tests only |
| `chore` | Maintenance that does not affect the library, other than CI |
| `ci` | CI configuration and workflows |

- Add `!` after the type for a breaking change, such as `feat!: ...`. Changes are compared with the latest release, so a change that only breaks an API that is not released yet does not need it. A workflow leaves a comment when `!` looks unnecessary.
- Do not use scopes, such as `fix(client): ...`.
- Do not put issue numbers in the title. The pull request number is appended on merge.
- `test`, `chore` and `ci` changes do not appear in the release notes.

A workflow checks that `docs`, `test`, `ci` and `chore` pull requests leave the library unchanged, so that a change that affects users does not drop out of the release notes:

| Type | Allowed changes |
|---|---|
| `docs` | Markdown files, comments in Go files, examples (`example_*_test.go`), the programs in `examples/` and `doc_test.go` |
| `test` | Markdown files, test files (`*_test.go`), `internal/testutil` and comments in Go files |
| `ci` | Markdown files and files under `.github/` |
| `chore` | Markdown files, other files outside `.github/` that are not Go files, and the `require` directives of `go.mod` |

- These types must not have `!`. A change that breaks users needs a type that appears in the release notes.
- Directive comments, such as `//go:build`, count as code.
- In `go.mod`, a change other than `require` affects users. Raise the minimum Go version with `feat`; it is not treated as a breaking change.

### Description

Follow the pull request template:

- `## Summary` says what the pull request does and why.
- `## Changes` lists the changes.
- Footers go after the last blank line of the description, one per line:
  - `Closes #N` closes the issue when the pull request is merged.
  - `Refs #N` references an issue without closing it, for example for partial work.
  - For a breaking change, add `BREAKING CHANGE: ` followed by what breaks and how to migrate. It is copied into the release notes as is, so write it so that it can be read on its own.
- For several issues, repeat the keyword on its own line for each issue. Do not write `Closes #12, #34`.
- Do not use closing keywords such as `Closes` or `Fixes` outside the footers.

Workflows check the title and the description, and set the labels and the milestone of the pull request from them.

### Review

The maintainer reviews pull requests and merges them. If a review gets no response:

1. After one to two weeks, the maintainer leaves a reminder and asks whether they may take over the pull request.
2. After another one to two weeks without a response, the maintainer finishes the work, either by pushing to your branch or by opening a new pull request that credits you with a `Co-authored-by:` trailer. In the latter case, the original pull request is closed.

When a release is close, the maintainer may take over sooner.

## Coding guidelines

### Package layout

- The root package `backlog` holds the services, which know the Backlog API endpoints.
- `internal` holds the building blocks that do not know any endpoint: the HTTP client, the API models, options, pagination, validation and test utilities.
- The models in `internal/model` mirror the JSON that the API returns, including dates as strings. The public models wrap them in types for users, and the conversion is done in `convert.go`.

### Naming

Methods that get data are named after what they return:

- For the service's own resource: `One`, `List`, `Count` and `All`.
- For other resources: a plural noun, such as `IssueService.Participants`. Do not use names like `ParticipantList`. An iterator over every page adds `All`, such as `RecentlyViewedService.AllIssues`.
- For a resource that has only one instance and no ID: a noun, such as `SpaceService.Info` and `UserService.Me`.

Methods that change data are named with verbs:

- Independent resources, and those that a project defines, such as categories, versions and webhooks: `Create`, `Update` and `Delete`.
- Child resources of other resources, such as the comments of an issue: `Add` and `Delete`.
- Associations between existing resources: `Add` and `Remove`.

There are two exceptions:

- Attaching files that are already uploaded to the space uses `Attach`, such as `WikiAttachmentService.Attach`. It consumes the uploaded files, so `Add` would read as adding a new file or linking an existing resource. A method that sends the file itself uses `Add`, such as `DocumentAttachmentService.Add`. Removing an attachment uses `Delete`.
- Links to shared files use `Link` and `Unlink`, as the API does. Shared files exist on their own, so `Add` would read as uploading a new file.

Options are named by whether they are part of the request sent to the API:

- An option that builds the request starts with `With`, such as `WithKeyword` and `WithCount`.
- An option that does not change the request, such as one that handles the response of the call, does not start with `With` and is named after what it does, such as `CaptureHeader`.

Options that clear a field on update depend on what the field holds after it is cleared:

- For a field that becomes `null`, and for a list, add an option without a value that starts with `Without`, such as `WithoutDueDate` and `WithoutCategories`.
- For a field that becomes an empty string, pass an empty value to the `With` option, such as `WithDescription("")`.
- For a custom field, use `WithoutCustomField` whatever its type is.

Options that filter by a list or replace a list reject an empty slice, so that a missing value does not silently match everything or clear the field.

Options are provided by the `Option` field that matches where they are accepted:

- Options accepted by the methods of one service belong to its option service, such as `WikiOptionService` (`c.Wiki.Option`).
- Options accepted by every method belong to `OptionService` (`c.Option`).

### Arguments

- Put the arguments that identify the target first, and the other arguments after them.
- Name ID arguments after the resource, such as `userID`, `projectIDOrKey` and `repositoryIDOrName`, not `id`.
- Take parameters that the API requires as arguments, and optional parameters as options (`opts ...RequestOption`).
- Give every method an `opts ...RequestOption` parameter, even if it takes no API parameters as options, so that options for the call itself can be passed to any method (#871). Such a method calls `Apply` with no supported types.
- When at least one value is required, express it in the signature, such as `opt RequestOption, opts ...RequestOption`.

### Typed values and IDs

- Values that the user picks from a set defined by Backlog, such as `PullRequestStatusType` and `ActivityType`, get their own type and constants. If the value is an API ID, the type has an `ID() int` method.
- IDs of resources that can be obtained from the API, such as issue statuses, priorities and resolutions, stay `int`. Predefined IDs get untyped constants, such as `IssueStatusOpen`.
- Do not validate a typed value against its known constants. The constants are a guide, and other values must stay usable when Backlog adds them. Do reject values that can never be valid: negative values, zero when no constant is zero, and empty strings.
- Do validate constraints that types cannot express, such as date formats, email addresses, IDs of at least 1 and ranges.
- Do not add a constant whose meaning is not certain, for example when the documentation and the official clients disagree. Open an issue to verify it first, because renaming or removing a constant later is a breaking change.
- Do not add a constant for a value that is documented but not used by the API. Record it in [docs/api-differences.md](docs/api-differences.md) instead.
- Do not drop values that the API returns from the public models.
- Hold dates and times in the public models as `time.Time`, with the zero value for no value.
- Hold sizes in bytes as `int64`, because `int` is too small for them on 32-bit platforms.

### Errors

- Validation errors read `invalid <argument>: <reason>`, where `<argument>` is the Go argument name. Errors from an option start with the option name, such as `WithCount: invalid count: must be between 1 and 100`.
- Return every validation error together, so that a program that takes user input can report all of them at once.
- Unsupported and duplicate options are programming errors. Report them as soon as one is found.

### Documentation

- Every exported identifier needs a doc comment, including those in internal packages. The linter checks this.
- Link the doc comment of a method to the page of the endpoint in the [Backlog API documentation](https://developer.nulab.com/docs/backlog/).
- List in the doc comment of a method all the `With` options it accepts, introduced as "the following options" so that the list reads as complete. Do not list the options of `OptionService`, which every method accepts. Point to them instead, with "It also accepts the options of [OptionService], which every method accepts." after the list, or "This method accepts only the options of [OptionService], which every method accepts." when the method accepts no `With` option. A test checks that every method mentions `[OptionService]`.
- When the official documentation limits an endpoint to some roles, say so in the doc comment of the method, before the paragraph about options: "Only administrators can use this method." or "Only administrators and project administrators can use this method." Methods available to all roles get no sentence. A test keeps the list of limited methods (`methodRoles` in `doc_test.go`) in sync with the doc comments.
- Write only facts that can be verified. Do not write limits or behavior that you cannot confirm.
- Keep the list of supported endpoints in [docs/api-endpoints.md](docs/api-endpoints.md) in one-to-one correspondence with the official documentation. Do not list services that only delegate to another service, or endpoints that the documentation does not describe. A test checks that the list has the same endpoints as the doc comments of the methods.
- Add or update `Example` functions for new public APIs.

### Backlog API specification

The [Backlog API documentation](https://developer.nulab.com/docs/backlog/) is the specification. The official clients, [backlog-js](https://github.com/nulab/backlog-js) and [backlog4j](https://github.com/nulab/backlog4j), are useful references, but not the specification: a difference from them does not by itself mean that go-backlog is wrong, and something they do not do may still be needed here. When the documentation does not settle the behavior, say so in the issue or the pull request.

When the API is found to behave differently from the documentation, add the difference to [docs/api-differences.md](docs/api-differences.md) in the same pull request that handles it.

## Testing

- Put tests in the test file paired with the implementation file, such as `issue_test.go` for `issue.go`.
- Prefer external tests (`package backlog_test`) that call the public `Client` with a mock `Doer` from `internal/testutil/mock`. Use internal tests only when the behavior cannot be reached through the public API.
- Write table-driven tests, and run them in parallel with `t.Parallel()`.
- Check the HTTP method and the path of each request, to confirm that the method calls the right endpoint.
- For errors, check the type with `errors.As` (or `mock.ErrorAs`) and the message, not only that an error was returned. Without the message, a change in the error text goes unnoticed.
- Put shared test data in `internal/testutil/fixture`. Follow the structure of real API responses where it is known, but make up all the values. Never include values from a real space.

## Breaking changes

The [compatibility section](README.md#compatibility) of the README defines what counts as a breaking change. Mark one with `!` in the title and a `BREAKING CHANGE:` footer in the description.

Until v1.0.0, breaking changes are accepted when they make the API better.

From v1.0.0, breaking changes are made only in a new major version:

- A workflow rejects pull requests to `main` that make incompatible changes to the released API, even if they are marked as breaking.
- The workflow cannot detect a change that breaks only the behavior. If your change might do so, say so in the description.
- To replace an API, add the new one and keep the old one working. Mark the old one with a `Deprecated:` paragraph in its doc comment that names the replacement. It is removed in the next major version at the earliest.
- When Backlog announces the end date of an API endpoint, mark its methods as `Deprecated:` in the same way, and keep them until the next major version.
- If an improvement is not possible without a breaking change, open an issue so that it can be considered for the next major version.

## Releases

The maintainer publishes releases with a release workflow, based on milestones. Contributors do not need to set milestones or tags.

- A pull request that appears in the release notes (`feat`, `fix`, `refactor` and `docs`) must have a milestone. The maintainer sets it, so the milestone check of a contributor's pull request may fail until then.
- The milestone must be open and greater than the previous release, and no pull request already on `main` may have a greater milestone. Otherwise its version could not be released.
- The release workflow checks the same again at release, for every pull request since the previous release.
- The release notes are generated from the commits. To put an introduction above them, add `.github/release-introductions/<version>.md`, such as `v1.2.3.md`, in a `chore` pull request before the release. A release that raises the major version must have one.
