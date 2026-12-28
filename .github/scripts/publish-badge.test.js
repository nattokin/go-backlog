// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { publishBadge } = require('./publish-badge');

const file = { path: 'api-endpoints.json', mode: '100644', type: 'blob', content: '{\n  "schemaVersion": 1\n}\n' };

/**
 * Runs publishBadge with a fake client.
 * @param {string | null} oldTree the tree of the branch, or null if the branch does not exist
 * @returns {Promise<{ changed: boolean, writes: any[] }>} the result and the calls that write
 */
async function publish(oldTree) {
  const writes = [];
  const github = async (method, path, opts = {}) => {
    switch (`${method} ${path}`) {
      case 'GET /repos/o/r/git/ref/heads/badges':
        return oldTree === null ? null : { object: { sha: 'old-commit' } };
      case 'GET /repos/o/r/git/commits/old-commit':
        return { sha: 'old-commit', tree: { sha: oldTree } };
    }
    writes.push([method, path, opts.data]);
    return { sha: path.endsWith('/trees') ? 'new-tree' : 'new-commit' };
  };
  return { changed: await publishBadge(github, '/repos/o/r', '{"schemaVersion":1}'), writes };
}

test('publishBadge creates the branch when it does not exist', async () => {
  assert.deepEqual(await publish(null), {
    changed: true,
    writes: [
      ['POST', '/repos/o/r/git/trees', { tree: [file] }],
      ['POST', '/repos/o/r/git/commits', { message: 'Update the badge', tree: 'new-tree', parents: [] }],
      ['POST', '/repos/o/r/git/refs', { ref: 'refs/heads/badges', sha: 'new-commit' }],
    ],
  });
});

test('publishBadge adds a commit without a force push when the content changed', async () => {
  assert.deepEqual(await publish('old-tree'), {
    changed: true,
    writes: [
      ['POST', '/repos/o/r/git/trees', { base_tree: 'old-tree', tree: [file] }],
      ['POST', '/repos/o/r/git/commits', { message: 'Update the badge', tree: 'new-tree', parents: ['old-commit'] }],
      ['PATCH', '/repos/o/r/git/refs/heads/badges', { sha: 'new-commit', force: false }],
    ],
  });
});

test('publishBadge adds no commit when the content is the same', async () => {
  assert.deepEqual(await publish('new-tree'), {
    changed: false,
    writes: [['POST', '/repos/o/r/git/trees', { base_tree: 'new-tree', tree: [file] }]],
  });
});

test('publishBadge writes nothing when the badge is not JSON', async () => {
  await assert.rejects(publishBadge(async () => assert.fail('called'), '/repos/o/r', ''), SyntaxError);
});
