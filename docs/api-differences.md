# Differences from the Backlog API documentation

The [Backlog API documentation](https://developer.nulab.com/docs/backlog/) is the specification that go-backlog follows, but the API does not always behave as it says. This page lists the known differences, and how go-backlog handles each of them.

- The behavior was checked on real Backlog spaces. "Checked" gives the date and the issue with the details. Backlog may have changed since then, and other plans may behave differently.
- The documentation was read on 2026-12-26, in [English](https://developer.nulab.com/docs/backlog/) and [Japanese](https://developer.nulab.com/ja/docs/backlog/). Where the two differ, the row says which one is meant.
- "As is" means that go-backlog neither works around the behavior nor hides it.

Contents:

- [Requests](#requests)
- [Documented values that are not used](#documented-values-that-are-not-used)
- [Responses](#responses)
- [Differences between the English and Japanese pages](#differences-between-the-english-and-japanese-pages)
- [Behavior that is not documented](#behavior-that-is-not-documented)
- [Not confirmed yet](#not-confirmed-yet)
- [Updating this page](#updating-this-page)

## Requests

The API does not accept or apply these as documented.

| API | Documentation | Actual behavior | go-backlog | Checked |
|---|---|---|---|---|
| [Get Document List] | `sort` accepts `score`, `title`, `created` and `updated`, and the default is `score` | Without `keyword`, only `created` and `updated` work. `score` and `title` give the same order as `created`, and the default is the same as `updated` | Has constants only for `created` and `updated` | 2026-12-25, [#1192], [#1198] |
| [Get Document List] | `sort` and `order` can be used with `keyword` | With `keyword`, `sort=title` returns 400, and the other values and `order` are ignored | The doc comments of `WithSort` and `WithOrder` say so | 2026-12-25, [#1192], [#1198] |
| [Get Document List] | `offset` is required | It can be left out, and is then 0 | `WithOffset` is an option | 2026-12-14, [#892] |
| [Get Document List] | Nothing about an `offset` past the end | With `keyword`, an `offset` equal to or greater than the number of matches returns 400 (code 1, with an empty message), unless there are no matches. Without `keyword`, it returns `[]` | `DocumentService.All` treats this error as the end of the results | 2026-12-25, [#1191], [#1196] |
| [Add Project] | `useWiki` enables the wiki | It is ignored, and the project is created with `useWiki` set to `false`. [Update Project] applies it | `WithUseWiki` is accepted only by `ProjectService.Update` | 2026-12-24, [#1086] |
| [Add Custom Field] | An empty `applicableIssueTypes[]` enables the field for all issue types | An empty value returns 400. Leaving the parameter out enables the field for all issue types. [Update Custom Field] accepts an empty value | `WithApplicableIssueTypeIDs` rejects an empty slice. `WithoutApplicableIssueTypes` is accepted only by `Update` | 2026-12-24, [#1074], [#1075] |
| [Add Comment Notification] | `notifiedUserId[]` is not marked as required | Leaving it out returns 400 | `userIDs` is an argument of `IssueCommentService.Notify`, and must not be empty | 2026-12-24, [#1080] |
| [Add Webhook] | `activityTypeIds[]` is not marked as required | It is required unless `allEvent` is `true`. Leaving it out returns 400 | The doc comment of `ProjectWebhookService.Create` says so | 2026-12-26, [#1074], [#1217] |
| [Update Space Notification] | `content` is required (Japanese page) | An empty `content` is accepted, and clears the notification | `SpaceService.UpdateNotification` accepts an empty string | 2026-12-20, [#1010] |
| [Delete Wiki Page] | `mailNotify` sends a mail about the deletion | No mail is sent, even with `true`. [Add Wiki Page] and [Update Wiki Page] send one | `WithMailNotify` is accepted, and its doc comment says so | 2026-12-25, [#1130] |
| [Get Wiki Page History] | `minId` and `maxId` are IDs | They are compared with `version` | The options are named `WithVersionAfter` and `WithVersionBefore` | 2026-12-07, [#845] |
| All the lists with `minId` and `maxId` | They are the minimum and the maximum ID | The given ID itself is not returned | The options are named `WithIDAfter` and `WithIDBefore` | 2026-12-25, [#1122] |
| [Count User Received Stars] | `since` is "after the given date" (English page). `until` is on or before the given date (Japanese page) | `since` includes the given date. `until` does not | The doc comments of `WithSince` and `WithUntil` say so | 2026-12-25, [#1127] |
| [Count Issue] | `parentChild` accepts 0 to 4 | It accepts 0 to 10, as [Get Issue List] does | `IssueParentChild` has all the values, and `IssueService.Count` accepts them | 2026-12-25, [#1128] |
| [Post Attachment File], [Get Issue Attachment] | A user limited to viewing cannot use them (see [Permission and Restriction](https://developer.nulab.com/docs/backlog/auth/)) | A guest limited to viewing gets 200 | As is | 2026-12-25, [#1153] |

## Documented values that are not used

go-backlog has no constants for these values. They can still be passed or compared as a number, such as `ActivityType(50)`.

| Value | Documentation | Actual behavior | Checked |
|---|---|---|---|
| Activity type 21 | Pull Request Deleted | Never seen. Neither the API nor the web UI can delete a pull request on its own, and deleting its repository records nothing | 2026-12-26, [#1064] |
| Activity types 50 and 51 | Related Issue Added, Related Issue Deleted | Relating and unrelating issues records no activity. Webhooks accept the values, but are not sent for them | 2026-12-21, [#1024], [#1053], [#1054] |
| Notification reason 5 | File Added | Never seen. Attaching a file to an issue gives 4 (Issue Updated) | 2026-12-26, [#1185], [#1194] |
| Notification reason 9 | Other | Never seen, and no action that causes it is known | 2026-12-26, [#1185], [#1194] |
| Notification reason 18 | Issues added in bulk, notified (Japanese page) | Never seen. The batch import on the web page has no field for users to notify | 2026-12-26, [#1194], [#1214] |

## Responses

### Status codes and headers

| API | Documentation | Actual behavior | go-backlog | Checked |
|---|---|---|---|---|
| [Get User Icon], [Get Team Icon] | 200 with the image | 303 without a body. The image is on another host | Follows the redirects of downloads, without sending the credential to another host | 2026-12-20, [#1003] |
| Downloads of files | `Content-Type: application/octet-stream` | The type of the file, such as `text/plain` or `image/png`. [Get Space Logo] returns `application/octet-stream` | `FileData.ContentType` has the value as is | 2026-12-20, [#903], [#1188] |
| Downloads of files | `Content-Disposition: attachment;filename="..."` | `attachment; filename*=UTF-8''...`, with the name percent-encoded | `FileData.Filename` has the decoded name | 2026-12-20, [#903], [#1188] |
| Error for an invalid or expired OAuth 2.0 access token | `WWW-Authenticate` starts with an extra quote: `"Bearer error="invalid_token", ...` | `Bearer error="invalid_token", ...`, without the extra quote | Reads the actual form into `OAuthError` | 2026-12-27, [#1131], [#1189] |

### Shapes and values

| API | Example in the documentation | Actual response | go-backlog | Checked |
|---|---|---|---|---|
| [Get Document] | `json` is a string that contains JSON | An object | `Document.JSON` accepts both, and holds the JSON of the content | 2026-12-14, [#892] |
| [Get Document List] | `json` is a string that contains JSON | `null` | `Document.JSON` is nil | 2026-12-14, [#892] |
| [Link Shared Files to Wiki] | An object | An array of the files that were newly linked | `WikiSharedFileService.Link` returns a slice | 2026-12-21, [#939] |
| [Get List of Recently Viewed Issues], [Get List of Recently Viewed Projects], [Get List of Recently Viewed Wikis] | An object | An array of these objects | `Issues`, `Projects` and `Wikis` of `RecentlyViewedService` return a slice | 2026-12-20, [#924] |
| [Get Watching] | Has `alreadyRead` | Has `resourceAlreadyRead` instead, as [Get Watching List] does | `Watching.ResourceAlreadyRead` | 2026-12-20, [#935] |
| [Add Watching], [Update Watching], [Delete Watching] | Have neither `alreadyRead` nor `resourceAlreadyRead` | Have `resourceAlreadyRead` | `Watching.ResourceAlreadyRead` | 2026-12-20, [#935] |
| [Get Comment List] and the other APIs that return an issue comment | `changeLog` is `null` when nothing changed | `[]` | An empty `ChangeLogs` | 2026-12-20, [#904] |
| [Get Comment List] | `content` is a string | `null` for an update of the issue without a comment. In [Get Pull Request Comment], it is `""` | `""` in both cases | 2026-12-20, [#904], [#922] |
| [Get Pull Request List] | `issue` has only `id` | `issue` has the same keys as [Get Issue] | `PullRequest.Issue` is an `*Issue` | 2026-12-20, [#920] |

### Keys that are not in the examples

The API returns these keys, but the example of the documentation does not have them. Where only some pages lack a key, the table says so.

| Returned by | Keys | go-backlog | Checked |
|---|---|---|---|
| Users in most responses | `keyword`, and `iconUrl` in `nulabAccount`. Only the examples about documents have them | `User.Keyword`, `NulabAccount.IconURL` | 2026-12-15, [#896] |
| [Get Document] | `childDocumentIds` | `Document.ChildDocumentIDs` | 2026-12-14, [#892] |
| [Get Issue] and the other APIs that return an issue | `externalFileLinks`. Only the examples of related issues have it, as `[]` | `Issue.ExternalFileLinks` | 2026-12-21, [#1042] |
| `attachments` of [Get Issue], and [Get List of Wiki Attachments] | `createdUser`, `created` | `Attachment.CreatedUser`, `Attachment.Created` | 2026-12-21, [#902], [#937] |
| [Get Comment List], in `changeLog` | The items are not shown. They have `field`, `newValue`, `originalValue`, `attachmentInfo`, `attributeInfo` and `notificationInfo` | `ChangeLog` | 2026-12-25, [#904], [#1117] |
| [Get Pull Request Comment] | `oldBlobId`, `newBlobId`, `filePath` and `position`. They have values only for a comment on a line of the diff | `PullRequestComment.Location` | 2026-12-20, [#988] |
| [Get Pull Request List], [Add Pull Request] | `attachments`, `stars`. [Add Pull Request] also lacks `mergeCommit` | `PullRequest.Attachments`, `PullRequest.Stars`, `PullRequest.MergeCommit` | 2026-12-20, [#920] |
| [Get Wiki Page] and the other APIs that return a wiki page | `migration`. It is `null` until the migration of the wiki to documents is started | `Wiki.Migration` | 2026-12-26, [#1203], [#1210] |
| [Get Wiki Page List], [Get List of Recently Viewed Wikis] | `content`, `attachments`, `sharedFiles`, `stars`. `content` is `null` in [Get Wiki Page List] | The same fields of `Wiki`. `Content` is `""` for `null` | 2026-12-20, [#924], [#936] |
| [Get Custom Field List] and the other APIs that return a custom field | `displayOrder`, `useIssueType`, `version`. For numbers, `min`, `max`, `initialValue` and `unit`. For dates, `min`, `max` and `initialDate`. For checkboxes and radio buttons, `allowInput` | The same fields of `CustomField` | 2026-12-21, [#912] |
| [Get Project List] | `grandchildIssueEnabled` | `Project.GrandchildIssueEnabled` | 2026-12-20, [#909] |
| [Get Project Disk Usage] | `pullRequest` | `ProjectDiskUsage.PullRequest` | 2026-12-20, [#909] |
| [Get Licence] | `created`, `createdUserId`, `initialCosts`, `issueTemplate`, `licenceKey`, `nulabAppsIntegration`, `paymentId`, `paymentMonth`, `price`, `subscribedOn`, `trialExpiryDate`, `updated`, `updatedUserId` | Fields of `Licence`, except for `initialCosts`, `licenceKey`, `paymentId`, `paymentMonth` and `price`, whose types are not confirmed | 2026-12-26, [#927], [#1201] |
| [Get Recent Updates], [Get Project Recent Updates], [Get User Recent Updates], [Get Activity] | The examples show `content` only for one issue activity. Its keys depend on the type of the activity | `ActivityContent` has a field for each kind | 2026-12-26, [#910], [#1202] |

## Differences between the English and Japanese pages

| API | English | Japanese | Actual behavior | go-backlog |
|---|---|---|---|---|
| [Get List of Shared Files] | `count` is 1 to 100, and 20 by default | 1 to 1000, and 1000 by default | As the Japanese page says (2026-12-03, [#526]) | `WithCount` accepts 1 to 1000 |
| [Count Document], [Get Document Tree] | `projectIdOrKey` is not marked as required | Required | Required. Without it, the API returns 400 and 404 (2026-12-14, [#892]) | An argument of `Count` and `Tree` |
| [Update Space Notification] | `content` is not listed | Listed, and required | Used, but can be empty (2026-12-20, [#1010]) | An argument of `UpdateNotification` |
| [Add Webhook] | `name`, `hookUrl` and `allEvent` are not marked as required | Required | `name` and `hookUrl` are required, and leaving one out returns 400. `allEvent` can be left out, and is then `false` (2026-12-26, [#1217]) | `name` and `hookURL` are arguments of `Create`. `WithAllEvent` is an option |
| [Add List Item for List Type Custom Field] | `name` is not marked as required | Required | Required. Leaving it out returns 400, and so does an empty value (2026-12-27, [#1232]) | An argument of `AddListItem` |
| [Get Notification], [Get Activity] | Do not list the notification reason 16 | Issues added in bulk (set as the assignee) | Returned for a user who is set as the assignee by the batch import on the web page (2026-12-26, [#1214]) | `NotificationReasonIssueMultiAssigned` |
| [Get Notification], [Get Activity] | Do not list the notification reason 18 | Issues added in bulk (notified) | Never seen (2026-12-26, [#1194], [#1214]) | No constant |
| [Get Notification] | The example lacks `document`, `documentComment` and `documentCommentReply` | Has them | Returned. `documentCommentReply` was always `null`, also for a reply (2026-12-25, [#1125]) | `Notification.Document`, `Notification.DocumentComment` |
| [Get Activity] | `notifications` in the example lacks `resourceAlreadyRead` | Has it | Returned (2026-12-20, [#928]) | `Notification.ResourceAlreadyRead` |
| [Get Space Disk Usage] | The example lacks `pullRequest`, and `document` outside `details` | Has them | Returned (2026-12-20, [#927]) | `Document` and `PullRequest` of `SpaceDiskUsage` and `ProjectDiskUsage` |
| [Update Project] | The example lacks `useGit` | Has it | Returned (2026-12-20, [#909]) | `Project.UseGit` |

## Behavior that is not documented

Neither the English nor the Japanese pages describe these.

### Filtering and paging

| API | Behavior | Checked |
|---|---|---|
| [Get Issue List], [Count Issue] | `createdSince`, `createdUntil`, `updatedSince` and `updatedUntil` include the given date, in the time zone of the user who makes the request | 2026-12-25, [#1127] |
| [Get Issue List], [Count Issue] | `startDateSince`, `startDateUntil`, `dueDateSince` and `dueDateUntil` include the given date | 2026-12-25, [#1127], [#1176] |
| [Count User Received Stars] | The day of `since` and `until` is in the time zone of the space, not of the user | 2026-12-25, [#1127] |
| [Get Issue List], [Count Issue] | `parentChild=7` (top level issue) does not return issues without subtasks. `parentChild=9` leaves out only the top level issues that have 3rd level subtasks | 2026-12-25, [#1128] |
| [Get Issue List] | An unknown value of `sort` is not an error. The issues are sorted by ID | 2026-12-25, [#1186] |
| [Get Issue List], [Count Issue] | A new issue takes a while, up to about a minute, to appear in the results of the custom field filters | 2026-12-25, [#1118] |
| [Get Pull Request List], [Get Number of Pull Requests] | `statusId[]` accepts only 1 (Open), 2 (Closed) and 3 (Merged). Other values return 400 | 2026-12-25, [#1123] |
| [Get Document List] | Without `projectId[]`, it returns the documents of all projects | 2026-12-25, [#1129] |
| [Get Wiki Page History] | In descending order, entries created in the same second are in ascending order of `version`. Paging with `maxId` can then skip or repeat entries, so `WikiHistoryService.All` uses only the ascending order | 2026-12-25, [#1164] |
| Lists that accept several values, such as `statusId[]` | An empty value returns 400. `activityTypeId[]` of the recent updates and `expand[]` of issues are ignored instead | 2026-12-24, [#1074] |

### Adding and updating

| API | Behavior | Checked |
|---|---|---|
| [Update Issue] | An empty value clears `dueDate`, `startDate`, `estimatedHours`, `actualHours`, `assigneeId`, `parentIssueId`, `resolutionId`, `categoryId[]`, `versionId[]`, `milestoneId[]` and `customField_{id}`. go-backlog has a `Without...` option for each | 2026-12-24, [#501], [#1072] |
| [Update Pull Request], [Update Version/Milestone], [Update Issue Type] | An empty value clears `assigneeId` and `issueId`, `startDate` and `releaseDueDate`, and `templateSummary` and `templateDescription`. go-backlog has a `Without...` option for each | 2026-12-25, [#501], [#1126] |
| [Update Issue] | A request that changes nothing can return 400 (code 7, `No comment content.`) | 2026-12-24, [#1072] |
| [Update Issue] | A custom field and its `customField_{id}_otherValue` are replaced together. Sending only one of them clears the other | 2026-12-24, [#1072] |
| [Update Custom Field] | An empty `items[]` deletes all the items of a list. [Add Custom Field] returns 400 for it | 2026-12-24, [#1074] |
| [Add Document] | Text in the form of an HTML tag, such as `<name>`, is removed from `content` without an error | 2026-12-26, [#1200] |
| [Add Document] | A `parentId` in another project returns 404 | 2026-12-25, [#1129] |
| [Delete Document] | The document is deleted permanently, and does not go to the trash | 2026-12-14, [#892] |
| [Add Document Attachment] | An empty file returns 400 (code 1, `Internal error`) | 2026-12-25, [#1184] |
| [Link Shared Files to Issue], [Link Shared Files to Wiki] | An ID that is already linked or does not exist is not an error. Only the files that were newly linked are returned | 2026-12-21, [#906], [#939] |
| [Add Pull Request Comment] | An ID in `attachmentId[]` that does not exist is not an error. The comment is added without the file | 2026-12-26, [#1216] |
| [Add Star] | A request without a target returns 204, as if it had succeeded. `StarService.Add` takes the target as a required argument | 2026-12-20, [#930] |

### Values in responses

| API | Behavior | Checked |
|---|---|---|
| Dates without a time, such as `startDate` and `dueDate` of issues | They are returned as midnight UTC of the date, also in a space whose time zone is not UTC | 2026-12-22, [#1050] |
| [Get User List], [Get List of Teams] | `nulabAccount` of a user, and `createdUser` of a team, can be `null` | 2026-12-15, [#896] |
| [Get User], [Get User List] | `lastLoginTime` is `null` for a user who was just added to the space | 2026-12-20, [#932] |
| [Get Space Notification] | `updated` is `null` if the notification has never been set | 2026-12-20, [#927] |
| [Get Document Comment] | `statusId` is 0 (unresolved), 1 (resolved) or 2 (resolved and hidden) | 2026-12-14, [#892] |
| [Get Document Comment] | `commentType` is `comment` or `reaction`. A reaction is empty, and its emoji is in `replies` | 2026-12-25, [#1187] |
| [Get Comment List] | `typeId` of `attributeInfo` differs from `typeId` of custom fields: 1 is text and sentence, 2 is number, 3 is date, and 4 is the list types | 2026-12-25, [#1117] |
| [Get Custom Field List] | `version` does not fit in 32 bits | 2026-12-21, [#912] |
| [Get List of Shared Files] | `type` is `file` or `directory` | 2026-12-25, [#1123] |
| [Get Notification] | For a reply to a comment on a document (reason 15), the reply is in `replies` of `documentComment` | 2026-12-25, [#1125] |
| [Get Notification] | For issues added in bulk (reason 16), one notification stands for all the issues, and `issue` is `null` | 2026-12-26, [#1214] |
| Recent updates | `notifications` is always `[]`. Only [Get Activity] returns them | 2026-12-20, [#910], [#928] |
| [Get Recent Updates] | `shared_files` of wiki activities was always `[]`, also after linking a shared file | 2026-12-22, [#1036], [#1059] |
| Error 429 | The response also has a `Retry-After` header | 2026-12-25, [#1131] |

### Limits of the plan

A feature that the plan does not include is not always reported with the documented error code 2 (`LicenceError`).

| API | Behavior on a plan without the feature | Checked |
|---|---|---|
| [Add Project], [Update Project] | `chartEnabled`, `subtaskingEnabled` and `grandchildIssueEnabled` stay `false` without an error | 2026-12-25, [#1119] |
| [Add Custom Field], [Add Status] | 400 with code 2 | 2026-12-20, [#912], [#914] |
| [Add Related Issue] | 403 with code 5 | 2026-12-25, [#905], [#1153] |

## Not confirmed yet

These issues ask for information that could not be obtained on the spaces used for the checks. Comments are welcome.

| Question | Issue |
|---|---|
| Whether [Get Wiki Page Attachment] redirects | [#1195] |
| The types of `price`, `initialCosts`, `paymentId`, `paymentMonth` and `licenceKey` of [Get Licence] | [#1120], [#1206] |
| Some values in the content of member and Subversion activities | [#1207] |
| What causes the notification reasons 5, 9 and 18 | [#1194] |
| The values of `statusId` of documents other than 1, and `updatedUser` of teams | [#1208] |

## Updating this page

- Update this page in the pull request that changes how go-backlog handles a difference.
- Add only what was checked on a real space, with the date and the issue. Do not write values that identify a space, a user or a contract.
- Remove a row when Backlog or its documentation is corrected.

[Add Comment Notification]: https://developer.nulab.com/docs/backlog/api/2/add-comment-notification/
[Add Custom Field]: https://developer.nulab.com/docs/backlog/api/2/add-custom-field/
[Add Document]: https://developer.nulab.com/docs/backlog/api/2/add-document/
[Add Document Attachment]: https://developer.nulab.com/docs/backlog/api/2/add-document-attachment/
[Add List Item for List Type Custom Field]: https://developer.nulab.com/docs/backlog/api/2/add-list-item-for-list-type-custom-field/
[Add Project]: https://developer.nulab.com/docs/backlog/api/2/add-project/
[Add Pull Request]: https://developer.nulab.com/docs/backlog/api/2/add-pull-request/
[Add Pull Request Comment]: https://developer.nulab.com/docs/backlog/api/2/add-pull-request-comment/
[Add Related Issue]: https://developer.nulab.com/docs/backlog/api/2/add-related-issue/
[Add Star]: https://developer.nulab.com/docs/backlog/api/2/add-star/
[Add Status]: https://developer.nulab.com/docs/backlog/api/2/add-status/
[Add Watching]: https://developer.nulab.com/docs/backlog/api/2/add-watching/
[Add Webhook]: https://developer.nulab.com/docs/backlog/api/2/add-webhook/
[Add Wiki Page]: https://developer.nulab.com/docs/backlog/api/2/add-wiki-page/
[Count Document]: https://developer.nulab.com/docs/backlog/api/2/count-document/
[Count Issue]: https://developer.nulab.com/docs/backlog/api/2/count-issue/
[Count User Received Stars]: https://developer.nulab.com/docs/backlog/api/2/count-user-received-stars/
[Delete Document]: https://developer.nulab.com/docs/backlog/api/2/delete-document/
[Delete Watching]: https://developer.nulab.com/docs/backlog/api/2/delete-watching/
[Delete Wiki Page]: https://developer.nulab.com/docs/backlog/api/2/delete-wiki-page/
[Get Activity]: https://developer.nulab.com/docs/backlog/api/2/get-activity/
[Get Comment List]: https://developer.nulab.com/docs/backlog/api/2/get-comment-list/
[Get Custom Field List]: https://developer.nulab.com/docs/backlog/api/2/get-custom-field-list/
[Get Document]: https://developer.nulab.com/docs/backlog/api/2/get-document/
[Get Document Comment]: https://developer.nulab.com/docs/backlog/api/2/get-document-comment/
[Get Document List]: https://developer.nulab.com/docs/backlog/api/2/get-document-list/
[Get Document Tree]: https://developer.nulab.com/docs/backlog/api/2/get-document-tree/
[Get Issue]: https://developer.nulab.com/docs/backlog/api/2/get-issue/
[Get Issue Attachment]: https://developer.nulab.com/docs/backlog/api/2/get-issue-attachment/
[Get Issue List]: https://developer.nulab.com/docs/backlog/api/2/get-issue-list/
[Get Licence]: https://developer.nulab.com/docs/backlog/api/2/get-licence/
[Get List of Recently Viewed Issues]: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-issues/
[Get List of Recently Viewed Projects]: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-projects/
[Get List of Recently Viewed Wikis]: https://developer.nulab.com/docs/backlog/api/2/get-list-of-recently-viewed-wikis/
[Get List of Shared Files]: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files/
[Get List of Teams]: https://developer.nulab.com/docs/backlog/api/2/get-list-of-teams/
[Get List of Wiki Attachments]: https://developer.nulab.com/docs/backlog/api/2/get-list-of-wiki-attachments/
[Get Notification]: https://developer.nulab.com/docs/backlog/api/2/get-notification/
[Get Number of Pull Requests]: https://developer.nulab.com/docs/backlog/api/2/get-number-of-pull-requests/
[Get Project Disk Usage]: https://developer.nulab.com/docs/backlog/api/2/get-project-disk-usage/
[Get Project List]: https://developer.nulab.com/docs/backlog/api/2/get-project-list/
[Get Project Recent Updates]: https://developer.nulab.com/docs/backlog/api/2/get-project-recent-updates/
[Get Pull Request Comment]: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-comment/
[Get Pull Request List]: https://developer.nulab.com/docs/backlog/api/2/get-pull-request-list/
[Get Recent Updates]: https://developer.nulab.com/docs/backlog/api/2/get-recent-updates/
[Get Space Disk Usage]: https://developer.nulab.com/docs/backlog/api/2/get-space-disk-usage/
[Get Space Logo]: https://developer.nulab.com/docs/backlog/api/2/get-space-logo/
[Get Space Notification]: https://developer.nulab.com/docs/backlog/api/2/get-space-notification/
[Get Team Icon]: https://developer.nulab.com/docs/backlog/api/2/get-team-icon/
[Get User]: https://developer.nulab.com/docs/backlog/api/2/get-user/
[Get User Icon]: https://developer.nulab.com/docs/backlog/api/2/get-user-icon/
[Get User List]: https://developer.nulab.com/docs/backlog/api/2/get-user-list/
[Get User Recent Updates]: https://developer.nulab.com/docs/backlog/api/2/get-user-recent-updates/
[Get Watching]: https://developer.nulab.com/docs/backlog/api/2/get-watching/
[Get Watching List]: https://developer.nulab.com/docs/backlog/api/2/get-watching-list/
[Get Wiki Page]: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page/
[Get Wiki Page Attachment]: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-attachment/
[Get Wiki Page History]: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-history/
[Get Wiki Page List]: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-list/
[Link Shared Files to Issue]: https://developer.nulab.com/docs/backlog/api/2/link-shared-files-to-issue/
[Link Shared Files to Wiki]: https://developer.nulab.com/docs/backlog/api/2/link-shared-files-to-wiki/
[Post Attachment File]: https://developer.nulab.com/docs/backlog/api/2/post-attachment-file/
[Update Custom Field]: https://developer.nulab.com/docs/backlog/api/2/update-custom-field/
[Update Issue]: https://developer.nulab.com/docs/backlog/api/2/update-issue/
[Update Issue Type]: https://developer.nulab.com/docs/backlog/api/2/update-issue-type/
[Update Project]: https://developer.nulab.com/docs/backlog/api/2/update-project/
[Update Pull Request]: https://developer.nulab.com/docs/backlog/api/2/update-pull-request/
[Update Space Notification]: https://developer.nulab.com/docs/backlog/api/2/update-space-notification/
[Update Version/Milestone]: https://developer.nulab.com/docs/backlog/api/2/update-version-milestone/
[Update Watching]: https://developer.nulab.com/docs/backlog/api/2/update-watching/
[Update Wiki Page]: https://developer.nulab.com/docs/backlog/api/2/update-wiki-page/

[#501]: https://github.com/nattokin/go-backlog/issues/501
[#526]: https://github.com/nattokin/go-backlog/issues/526
[#845]: https://github.com/nattokin/go-backlog/issues/845
[#892]: https://github.com/nattokin/go-backlog/issues/892
[#896]: https://github.com/nattokin/go-backlog/issues/896
[#902]: https://github.com/nattokin/go-backlog/issues/902
[#903]: https://github.com/nattokin/go-backlog/issues/903
[#904]: https://github.com/nattokin/go-backlog/issues/904
[#905]: https://github.com/nattokin/go-backlog/issues/905
[#906]: https://github.com/nattokin/go-backlog/issues/906
[#909]: https://github.com/nattokin/go-backlog/issues/909
[#910]: https://github.com/nattokin/go-backlog/issues/910
[#912]: https://github.com/nattokin/go-backlog/issues/912
[#914]: https://github.com/nattokin/go-backlog/issues/914
[#920]: https://github.com/nattokin/go-backlog/issues/920
[#922]: https://github.com/nattokin/go-backlog/issues/922
[#924]: https://github.com/nattokin/go-backlog/issues/924
[#927]: https://github.com/nattokin/go-backlog/issues/927
[#928]: https://github.com/nattokin/go-backlog/issues/928
[#930]: https://github.com/nattokin/go-backlog/issues/930
[#932]: https://github.com/nattokin/go-backlog/issues/932
[#935]: https://github.com/nattokin/go-backlog/issues/935
[#936]: https://github.com/nattokin/go-backlog/issues/936
[#937]: https://github.com/nattokin/go-backlog/issues/937
[#939]: https://github.com/nattokin/go-backlog/issues/939
[#988]: https://github.com/nattokin/go-backlog/issues/988
[#1003]: https://github.com/nattokin/go-backlog/issues/1003
[#1010]: https://github.com/nattokin/go-backlog/issues/1010
[#1024]: https://github.com/nattokin/go-backlog/issues/1024
[#1036]: https://github.com/nattokin/go-backlog/issues/1036
[#1042]: https://github.com/nattokin/go-backlog/issues/1042
[#1050]: https://github.com/nattokin/go-backlog/issues/1050
[#1053]: https://github.com/nattokin/go-backlog/issues/1053
[#1054]: https://github.com/nattokin/go-backlog/issues/1054
[#1059]: https://github.com/nattokin/go-backlog/issues/1059
[#1064]: https://github.com/nattokin/go-backlog/issues/1064
[#1072]: https://github.com/nattokin/go-backlog/issues/1072
[#1074]: https://github.com/nattokin/go-backlog/issues/1074
[#1075]: https://github.com/nattokin/go-backlog/issues/1075
[#1080]: https://github.com/nattokin/go-backlog/issues/1080
[#1086]: https://github.com/nattokin/go-backlog/issues/1086
[#1117]: https://github.com/nattokin/go-backlog/issues/1117
[#1118]: https://github.com/nattokin/go-backlog/issues/1118
[#1119]: https://github.com/nattokin/go-backlog/issues/1119
[#1120]: https://github.com/nattokin/go-backlog/issues/1120
[#1122]: https://github.com/nattokin/go-backlog/issues/1122
[#1123]: https://github.com/nattokin/go-backlog/issues/1123
[#1125]: https://github.com/nattokin/go-backlog/issues/1125
[#1126]: https://github.com/nattokin/go-backlog/issues/1126
[#1127]: https://github.com/nattokin/go-backlog/issues/1127
[#1128]: https://github.com/nattokin/go-backlog/issues/1128
[#1129]: https://github.com/nattokin/go-backlog/issues/1129
[#1130]: https://github.com/nattokin/go-backlog/issues/1130
[#1131]: https://github.com/nattokin/go-backlog/issues/1131
[#1153]: https://github.com/nattokin/go-backlog/issues/1153
[#1164]: https://github.com/nattokin/go-backlog/issues/1164
[#1176]: https://github.com/nattokin/go-backlog/issues/1176
[#1184]: https://github.com/nattokin/go-backlog/issues/1184
[#1185]: https://github.com/nattokin/go-backlog/issues/1185
[#1186]: https://github.com/nattokin/go-backlog/issues/1186
[#1187]: https://github.com/nattokin/go-backlog/issues/1187
[#1188]: https://github.com/nattokin/go-backlog/issues/1188
[#1189]: https://github.com/nattokin/go-backlog/issues/1189
[#1191]: https://github.com/nattokin/go-backlog/issues/1191
[#1192]: https://github.com/nattokin/go-backlog/issues/1192
[#1194]: https://github.com/nattokin/go-backlog/issues/1194
[#1195]: https://github.com/nattokin/go-backlog/issues/1195
[#1196]: https://github.com/nattokin/go-backlog/issues/1196
[#1198]: https://github.com/nattokin/go-backlog/issues/1198
[#1200]: https://github.com/nattokin/go-backlog/issues/1200
[#1201]: https://github.com/nattokin/go-backlog/issues/1201
[#1202]: https://github.com/nattokin/go-backlog/issues/1202
[#1203]: https://github.com/nattokin/go-backlog/issues/1203
[#1206]: https://github.com/nattokin/go-backlog/issues/1206
[#1207]: https://github.com/nattokin/go-backlog/issues/1207
[#1208]: https://github.com/nattokin/go-backlog/issues/1208
[#1210]: https://github.com/nattokin/go-backlog/issues/1210
[#1214]: https://github.com/nattokin/go-backlog/issues/1214
[#1216]: https://github.com/nattokin/go-backlog/issues/1216
[#1217]: https://github.com/nattokin/go-backlog/issues/1217
[#1232]: https://github.com/nattokin/go-backlog/issues/1232
