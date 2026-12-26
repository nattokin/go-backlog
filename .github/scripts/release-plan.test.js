// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { checkVersion, planRelease } = require('./release-plan');

/**
 * @param {number | null} pr
 * @param {string | null} milestone
 * @param {string} [type] the type of the title; fix appears in the release notes
 */
function commit(pr, milestone, type = 'fix') {
  const sha = String(pr ?? 0).padStart(40, '0');
  const subject = pr === null ? 'direct commit' : `${type}: change (#${pr})`;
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

test('planRelease stops before the first pull request of another milestone', () => {
  const commits = [commit(901, 'v0.40.1'), commit(902, null, 'ci'), commit(904, 'v0.40.1'), commit(903, 'v0.41.0')];
  const plan = planRelease('v0.40.1', commits);
  assert.equal(plan.error, null);
  if (plan.error !== null) return;
  assert.equal(plan.target.pr, 904);
  assert.deepEqual(plan.included.map(c => c.pr), [901, 902, 904]);
  assert.deepEqual(plan.left.map(c => c.pr), [903]);
});

test('planRelease includes the pull requests without a milestone after the last one with it', () => {
  const commits = [commit(901, 'v0.40.1'), commit(902, null, 'chore'), commit(903, null, 'ci')];
  const plan = planRelease('v0.40.1', commits);
  assert.equal(plan.error, null);
  if (plan.error !== null) return;
  assert.equal(plan.target.pr, 903);
  assert.deepEqual(plan.included.map(c => c.pr), [901, 902, 903]);
  assert.deepEqual(plan.left, []);
});

test('planRelease leaves everything from the first pull request of another milestone', () => {
  const commits = [commit(901, 'v0.40.1'), commit(902, null, 'ci'), commit(903, 'v0.41.0'), commit(904, null, 'chore')];
  const plan = planRelease('v0.40.1', commits);
  assert.equal(plan.error, null);
  if (plan.error !== null) return;
  assert.equal(plan.target.pr, 902);
  assert.deepEqual(plan.included.map(c => c.pr), [901, 902]);
  assert.deepEqual(plan.left.map(c => c.pr), [903, 904]);
});

test('planRelease fails when no pull request has the milestone', () => {
  const plan = planRelease('v0.40.1', [commit(902, null, 'ci'), commit(903, 'v0.41.0')]);
  assert.match(plan.error ?? '', /No pull request with milestone "v0.40.1"/);
  assert.match(planRelease('v0.40.1', []).error ?? '', /No pull request/);
});

test('planRelease fails when another milestone comes before the target', () => {
  const commits = [commit(901, 'v0.40.1'), commit(902, null, 'test'), commit(903, 'v0.41.0'), commit(904, 'v0.40.1')];
  const plan = planRelease('v0.40.1', commits);
  assert.match(plan.error ?? '', /#903 has milestone "v0.41.0"/);
});

test('planRelease fails when a commit without a pull request is included', () => {
  const plan = planRelease('v0.40.1', [commit(null, null), commit(901, 'v0.40.1')]);
  assert.match(plan.error ?? '', /has no pull request number/);
});

test('planRelease stops before a commit without a pull request after the last one with the milestone', () => {
  const commits = [commit(901, 'v0.40.1'), commit(902, null, 'ci'), commit(null, null), commit(903, null, 'ci')];
  const plan = planRelease('v0.40.1', commits);
  assert.equal(plan.error, null);
  if (plan.error !== null) return;
  assert.equal(plan.target.pr, 902);
  assert.deepEqual(plan.left.map(c => c.pr), [null, 903]);
});

test('planRelease fails when a pull request in the release notes has no milestone', () => {
  for (const type of ['feat', 'fix', 'refactor', 'docs', 'feat!']) {
    const before = planRelease('v0.40.1', [commit(902, null, type), commit(901, 'v0.40.1')]);
    assert.match(before.error ?? '', /must have a milestone: #902 "/, `${type} before the target`);
    const after = planRelease('v0.40.1', [commit(901, 'v0.40.1'), commit(902, null, type)]);
    assert.match(after.error ?? '', /must have a milestone: #902 "/, `${type} after the target`);
  }
});

test('planRelease lists every pull request in the release notes without a milestone', () => {
  const plan = planRelease('v0.40.1', [commit(902, null, 'feat'), commit(901, 'v0.40.1'), commit(903, null, 'docs')]);
  assert.match(plan.error ?? '', /#902 "feat: change \(#902\)", #903 "docs: change \(#903\)"\.$/);
});

test('planRelease needs no milestone for ci, chore and test', () => {
  const commits = [commit(902, null, 'ci'), commit(903, null, 'chore'), commit(901, 'v0.40.1'), commit(904, null, 'test')];
  assert.equal(planRelease('v0.40.1', commits).error, null);
});
