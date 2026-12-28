// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { publishBadge } = require('./publish-badge');

/** Runs publishBadge with a fake client, and returns the calls that write. */
async function publish(branchExists) {
  const writes = [];
  const github = async (method, path, opts = {}) => {
    if (method === 'GET') {
      assert.equal(path, '/repos/o/r/git/ref/heads/badges');
      return branchExists ? { ref: 'refs/heads/badges' } : null;
    }
    writes.push([method, path, opts.data]);
    return { sha: path.endsWith('/trees') ? 'tree-sha' : 'commit-sha' };
  };
  await publishBadge(github, '/repos/o/r', '{"schemaVersion":1}');
  return writes;
}

const objects = [
  [
    'POST',
    '/repos/o/r/git/trees',
    { tree: [{ path: 'api-endpoints.json', mode: '100644', type: 'blob', content: '{\n  "schemaVersion": 1\n}\n' }] },
  ],
  ['POST', '/repos/o/r/git/commits', { message: 'Update the badge', tree: 'tree-sha', parents: [] }],
];

test('publishBadge creates the branch when it does not exist', async () => {
  assert.deepEqual(await publish(false), [
    ...objects,
    ['POST', '/repos/o/r/git/refs', { ref: 'refs/heads/badges', sha: 'commit-sha' }],
  ]);
});

test('publishBadge replaces the content of an existing branch', async () => {
  assert.deepEqual(await publish(true), [
    ...objects,
    ['PATCH', '/repos/o/r/git/refs/heads/badges', { sha: 'commit-sha', force: true }],
  ]);
});

test('publishBadge writes nothing when the badge is not JSON', async () => {
  await assert.rejects(publishBadge(async () => assert.fail('called'), '/repos/o/r', ''), SyntaxError);
});
