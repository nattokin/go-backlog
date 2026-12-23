// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const {
  COMPARE_STEP,
  REPORT_STEP,
  COMMENT,
  onlyUnreleased,
  planComment,
  run,
} = require('./comment-unreleased-breaking');

const BOT = { login: 'github-actions[bot]' };

/**
 * @param {string | null} compare
 * @param {string | null} report
 */
function jobs(compare, report) {
  return [{ steps: [{ name: COMPARE_STEP, conclusion: compare }, { name: REPORT_STEP, conclusion: report }] }];
}

test('the steps are in check-api-compat.yml', () => {
  const file = path.join(__dirname, '../workflows/check-api-compat.yml');
  const lines = fs.readFileSync(file, 'utf8').split('\n').map(l => l.trim());
  for (const name of [COMPARE_STEP, REPORT_STEP]) {
    assert.ok(lines.includes(`- name: ${name}`), name);
  }
});

test('onlyUnreleased reads the results of the steps', () => {
  assert.equal(onlyUnreleased(jobs('success', 'success')), true);
  assert.equal(onlyUnreleased(jobs('success', 'skipped')), false);
});

test('onlyUnreleased returns null when the APIs were not compared', () => {
  assert.equal(onlyUnreleased(jobs('failure', 'skipped')), null);
  assert.equal(onlyUnreleased(jobs('cancelled', 'skipped')), null);
  assert.equal(onlyUnreleased([{ steps: [{ name: COMPARE_STEP, conclusion: 'success' }] }]), null);
  assert.equal(onlyUnreleased([{}]), null);
  assert.equal(onlyUnreleased([]), null);
});

test('planComment creates the comment only for "!" and unreleased APIs', () => {
  const title = 'refactor!: rename a thing';
  assert.deepEqual(planComment({ title, unreleased: true, comments: [] }), { action: 'create' });
  assert.deepEqual(planComment({ title, unreleased: false, comments: [] }), { action: 'none' });
  assert.deepEqual(
    planComment({ title: 'refactor: rename a thing!: again', unreleased: true, comments: [] }),
    { action: 'none' },
  );
});

test('planComment keeps one comment', () => {
  const title = 'refactor!: rename a thing';
  const current = [{ id: 1, body: COMMENT.trim(), user: BOT }];
  const old = [{ id: 1, body: `${COMMENT.split('\n')[0]}\nold text`, user: BOT }];

  assert.deepEqual(planComment({ title, unreleased: true, comments: current }), { action: 'none' });
  assert.deepEqual(planComment({ title, unreleased: true, comments: old }), { action: 'update', id: 1 });
  assert.deepEqual(planComment({ title, unreleased: false, comments: current }), { action: 'delete', id: 1 });
  assert.deepEqual(
    planComment({ title: 'refactor: rename a thing', unreleased: true, comments: current }),
    { action: 'delete', id: 1 },
  );
});

test('planComment leaves the comments of others untouched', () => {
  const comments = [
    { id: 1, body: COMMENT, user: { login: 'someone' } },
    { id: 2, body: COMMENT, user: null },
    { id: 3, body: 'Another comment', user: BOT },
  ];
  assert.deepEqual(planComment({ title: 'fix: a thing', unreleased: false, comments }), { action: 'none' });
  assert.deepEqual(planComment({ title: 'fix!: a thing', unreleased: true, comments }), { action: 'create' });
});

const input = { owner: 'o', repo: 'r', runId: '7', headOwner: 'fork', headBranch: 'fix/a&b', headSha: 'abc' };
const PULLS = '/repos/o/r/pulls?state=open&head=fork%3Afix%2Fa%26b&per_page=100';

/**
 * Run the script against canned responses to GET, and return the other calls.
 * @param {Record<string, any>} responses
 */
async function writes(responses) {
  /** @type {any[]} */
  const calls = [];
  await run(async (method, url, opts) => {
    if (method === 'GET') {
      assert.ok(url in responses, `unexpected GET ${url}`);
      return responses[url];
    }
    calls.push([method, url, opts?.data]);
    return null;
  }, input);
  return calls;
}

test('run finds the comment on a later page', async () => {
  const others = Array.from({ length: 100 }, (_, i) => ({ id: i, body: 'x', user: BOT }));
  const responses = {
    '/repos/o/r/actions/runs/7/jobs?per_page=100': { jobs: jobs('success', 'skipped') },
    [PULLS]: [{ number: 5, title: 'fix!: a thing', head: { sha: 'abc' } }],
    '/repos/o/r/issues/5/comments?per_page=100&page=1': others,
    '/repos/o/r/issues/5/comments?per_page=100&page=2': [{ id: 200, body: COMMENT, user: BOT }],
  };
  assert.deepEqual(await writes(responses), [['DELETE', '/repos/o/r/issues/comments/200', undefined]]);
});

test('run creates and updates the comment', async () => {
  const responses = {
    '/repos/o/r/actions/runs/7/jobs?per_page=100': { jobs: jobs('success', 'success') },
    [PULLS]: [{ number: 5, title: 'fix!: a thing', head: { sha: 'abc' } }],
    '/repos/o/r/issues/5/comments?per_page=100&page=1': [],
  };
  assert.deepEqual(await writes(responses), [['POST', '/repos/o/r/issues/5/comments', { body: COMMENT }]]);

  const old = { id: 9, body: `${COMMENT.split('\n')[0]}\nold text`, user: BOT };
  assert.deepEqual(
    await writes({ ...responses, '/repos/o/r/issues/5/comments?per_page=100&page=1': [old] }),
    [['PATCH', '/repos/o/r/issues/comments/9', { body: COMMENT }]],
  );
});

test('run does nothing without a comparison or a single matching pull request', async () => {
  const jobsUrl = '/repos/o/r/actions/runs/7/jobs?per_page=100';
  const pr = { number: 5, title: 'fix!: a thing', head: { sha: 'abc' } };

  assert.deepEqual(await writes({ [jobsUrl]: { jobs: jobs('failure', 'skipped') } }), []);
  for (const pulls of [[], [{ ...pr, head: { sha: 'newer' } }], [pr, { ...pr, number: 6 }]]) {
    assert.deepEqual(await writes({ [jobsUrl]: { jobs: jobs('success', 'success') }, [PULLS]: pulls }), []);
  }
});
