// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { checkVersion, prNumberOf, planRelease } = require('./release-plan');

/**
 * @param {number | null} pr
 * @param {string | null} milestone
 */
function commit(pr, milestone) {
  const sha = String(pr ?? 0).padStart(40, '0');
  const subject = pr === null ? 'direct commit' : `fix: change (#${pr})`;
  return { sha, subject, pr, milestone };
}

test('checkVersion accepts a version greater than the previous release', () => {
  assert.equal(checkVersion('v0.40.1', 'v0.40.0'), null);
  assert.equal(checkVersion('v0.41.0', 'v0.40.9'), null);
  assert.equal(checkVersion('v1.0.0', 'v0.40.1'), null);
  assert.equal(checkVersion('v0.10.0', 'v0.9.0'), null);
});

test('checkVersion rejects a version that is not greater', () => {
  assert.match(checkVersion('v0.40.0', 'v0.40.0') ?? '', /not greater/);
  assert.match(checkVersion('v0.39.9', 'v0.40.0') ?? '', /not greater/);
  assert.match(checkVersion('v0.9.0', 'v0.10.0') ?? '', /not greater/);
});

test('checkVersion rejects a version that is not stable', () => {
  for (const v of ['0.41.0', 'v0.41', 'v0.41.0-rc.1', 'v0.041.0', 'v0.41.0 ']) {
    assert.match(checkVersion(v, 'v0.40.0') ?? '', /not a stable version/, v);
  }
});

test('prNumberOf reads the suffix of a squash commit title', () => {
  assert.equal(prNumberOf('ci: automate release tagging (#864)'), 864);
  assert.equal(prNumberOf('fix: refer to #12 in a message'), null);
  assert.equal(prNumberOf('Merge branch main'), null);
});

test('planRelease tags the newest pull request of the milestone', () => {
  const commits = [commit(901, 'v0.40.1'), commit(902, null), commit(904, 'v0.40.1'), commit(903, 'v0.41.0')];
  const plan = planRelease('v0.40.1', commits);
  assert.equal(plan.error, null);
  if (plan.error !== null) return;
  assert.equal(plan.target.pr, 904);
  assert.deepEqual(plan.included.map(c => c.pr), [901, 902, 904]);
  assert.deepEqual(plan.left.map(c => c.pr), [903]);
});

test('planRelease leaves pull requests without a milestone after the target', () => {
  const plan = planRelease('v0.40.1', [commit(901, 'v0.40.1'), commit(902, null)]);
  assert.equal(plan.error, null);
  if (plan.error !== null) return;
  assert.equal(plan.target.pr, 901);
  assert.deepEqual(plan.left.map(c => c.pr), [902]);
});

test('planRelease fails when no pull request has the milestone', () => {
  const plan = planRelease('v0.40.1', [commit(902, null), commit(903, 'v0.41.0')]);
  assert.match(plan.error ?? '', /No pull request with milestone "v0.40.1"/);
  assert.match(planRelease('v0.40.1', []).error ?? '', /No pull request/);
});

test('planRelease fails when another milestone comes before the target', () => {
  const commits = [commit(901, 'v0.40.1'), commit(902, null), commit(903, 'v0.41.0'), commit(904, 'v0.40.1')];
  const plan = planRelease('v0.40.1', commits);
  assert.match(plan.error ?? '', /#903 has milestone "v0.41.0"/);
});

test('planRelease fails when a commit without a pull request is included', () => {
  const plan = planRelease('v0.40.1', [commit(null, null), commit(901, 'v0.40.1')]);
  assert.match(plan.error ?? '', /has no pull request number/);
});

test('planRelease ignores a commit without a pull request after the target', () => {
  const plan = planRelease('v0.40.1', [commit(901, 'v0.40.1'), commit(null, null)]);
  assert.equal(plan.error, null);
});
