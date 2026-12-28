// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const {
  parseDocumentation,
  parseList,
  parseMethods,
  compare,
  createBadge,
  looksIncomplete,
} = require('./check-api-endpoints');

const method = (endpoint, deprecated = false) => ({ name: `Service.${endpoint}`, endpoint, deprecated });

test('parseDocumentation returns each linked endpoint once', () => {
  const html = `
    <a class="x" href="/docs/backlog/api/2/get-issue-list/">Get Issue List</a>
    <a href="/docs/backlog/api/2/get-space/">Get Space</a>
    <a href="https://developer.nulab.com/docs/backlog/api/2/get-space">Get Space</a>
    <a href="/docs/backlog/auth/">Authentication</a>
    <a href="/ja/docs/backlog/api/2/get-ja/">Japanese</a>
    <a href="https://example.com/docs/backlog/api/2/get-other/">Other</a>`;
  assert.deepEqual(parseDocumentation(html), ['get-issue-list', 'get-space']);
});

test('parseList returns only the entries', () => {
  const markdown = `# Supported API endpoints

See [Get Team](https://developer.nulab.com/docs/backlog/api/2/get-team/).

## Client.[Issue](https://pkg.go.dev/github.com/nattokin/go-backlog#IssueService)

- [Get Issue List](https://developer.nulab.com/docs/backlog/api/2/get-issue-list/) - Returns a list of issues.
- [Get Issue](https://developer.nulab.com/docs/backlog/api/2/get-issue/) - Returns an issue.
`;
  assert.deepEqual(parseList(markdown), ['get-issue-list', 'get-issue']);
});

test('parseMethods returns the endpoint of each method and whether it is deprecated', () => {
  const source = `package backlog

// IssueService is not a method.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-type/
type IssueService struct{}

// List returns issues. It is not Deprecated: that is only a word here.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-list/
func (s *IssueService) List(ctx context.Context) error {
	// Deprecated: a comment in the body.
	return nil
}

// One returns an issue.
//
// Deprecated: Backlog removed the endpoint.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue/
func (s *IssueService) One(ctx context.Context) error { return nil }

// Delete deletes an issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-issue/
//
// Deprecated: Backlog removed the endpoint.
func (s *IssueService) Delete(ctx context.Context) error { return nil }

// Helper has no link.
func (s *IssueService) Helper() {}
`;
  assert.deepEqual(parseMethods(source), [
    { name: 'IssueService.List', endpoint: 'get-issue-list', deprecated: false },
    { name: 'IssueService.One', endpoint: 'get-issue', deprecated: true },
    { name: 'IssueService.Delete', endpoint: 'delete-issue', deprecated: true },
  ]);
});

test('compare finds no problem when everything matches', () => {
  assert.deepEqual(compare(['a', 'b'], ['b', 'a'], [method('a'), method('b')]), {
    total: 2,
    supported: 2,
    problems: [],
  });
});

test('compare does not count a removed endpoint in place of an added one', () => {
  assert.deepEqual(compare(['a', 'new'], ['a', 'old'], [method('a'), method('old')]), {
    total: 2,
    supported: 1,
    problems: [
      'new is in the documentation, but not in docs/api-endpoints.md.',
      'old is in docs/api-endpoints.md, but not in the documentation.',
      'Service.old calls old, which is not in the documentation, but is not marked as Deprecated.',
    ],
  });
});

test('compare accepts a deprecated method of a removed endpoint', () => {
  assert.deepEqual(compare(['a'], ['a'], [method('a'), method('old', true)]).problems, []);
});

test('compare reports a removed endpoint without lowering the count', () => {
  assert.deepEqual(compare(['a'], ['a'], [method('a'), method('old')]), {
    total: 1,
    supported: 1,
    problems: ['Service.old calls old, which is not in the documentation, but is not marked as Deprecated.'],
  });
});

test('createBadge shows the percentage, rounded down, only when endpoints are missing', () => {
  for (const [supported, total, message, color] of /** @type {const} */ ([
    [155, 155, '155/155', 'brightgreen'],
    [154, 155, '154/155 (99%)', 'yellow'],
    [999, 1000, '999/1000 (99%)', 'yellow'],
  ])) {
    assert.deepEqual(createBadge(supported, total), {
      schemaVersion: 1,
      label: 'Backlog API endpoints',
      message,
      color,
    });
  }
});

test('looksIncomplete reports a page with no or few endpoints', () => {
  const listed = ['a', 'b', 'c', 'd'];
  assert.equal(looksIncomplete([], listed), true);
  assert.equal(looksIncomplete(['a'], listed), true);
  assert.equal(looksIncomplete(['a', 'b'], listed), false);
  assert.equal(looksIncomplete([], []), true);
});
