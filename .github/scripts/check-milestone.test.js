// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { checkMilestone } = require('./check-milestone');

/**
 * @param {string} title
 * @param {string} [state]
 */
function milestone(title, state = 'open') {
  return { title, state };
}

const base = { pr: 900, previous: 'v0.41.0', commits: [] };

test('checkMilestone passes a pull request whose milestone can be released', () => {
  const commits = [
    { pr: 901, milestone: 'v0.42.0' },
    { pr: 902, milestone: null },
    { pr: null, milestone: null },
    { pr: 903, milestone: 'Backlog' },
  ];
  assert.deepEqual(checkMilestone({ ...base, title: 'feat: add a thing', milestone: milestone('v0.42.0'), commits }), []);
  assert.deepEqual(checkMilestone({ ...base, title: 'feat: add a thing', milestone: milestone('v0.43.0'), commits }), []);
});

test('checkMilestone requires a milestone only for the release notes', () => {
  for (const title of ['feat: add a thing', 'fix!: change a thing', 'refactor: move a thing', 'docs: describe a thing']) {
    const problems = checkMilestone({ ...base, title, milestone: null });
    assert.equal(problems.length, 1, title);
    assert.match(problems[0], /must have a milestone/, title);
  }
  for (const title of ['ci: run a thing', 'chore: bump a thing', 'test: check a thing']) {
    assert.deepEqual(checkMilestone({ ...base, title, milestone: null }), [], title);
  }
});

test('checkMilestone rejects a closed milestone', () => {
  const problems = checkMilestone({ ...base, title: 'feat: add a thing', milestone: milestone('v0.42.0', 'closed') });
  assert.deepEqual(problems, ['Milestone "v0.42.0" is closed.']);
});

test('checkMilestone rejects a milestone that is not a version', () => {
  const problems = checkMilestone({ ...base, title: 'ci: run a thing', milestone: milestone('Backlog') });
  assert.deepEqual(problems, ['Milestone "Backlog" is not a version such as v1.2.3.']);
});

test('checkMilestone rejects a milestone not greater than the previous release', () => {
  for (const name of ['v0.41.0', 'v0.40.9']) {
    const problems = checkMilestone({ ...base, title: 'fix: change a thing', milestone: milestone(name) });
    assert.deepEqual(problems, [`Milestone "${name}" is not greater than the previous release v0.41.0.`]);
  }
});

test('checkMilestone rejects a milestone older than one already on main', () => {
  const commits = [
    { pr: 901, milestone: 'v0.41.1' },
    { pr: 902, milestone: 'v0.42.0' },
    { pr: 903, milestone: 'v0.43.0' },
  ];
  const problems = checkMilestone({ ...base, title: 'ci: run a thing', milestone: milestone('v0.41.1'), commits });
  assert.equal(problems.length, 1);
  assert.equal(
    problems[0],
    'Pull requests with a greater milestone are already on main: #902 "v0.42.0", #903 "v0.43.0". ' +
      'Merging this pull request after them would make v0.41.1 impossible to release.',
  );
});

test('checkMilestone ignores the pull request itself on main', () => {
  const commits = [{ pr: 900, milestone: 'v0.43.0' }];
  assert.deepEqual(checkMilestone({ ...base, title: 'feat: add a thing', milestone: milestone('v0.42.0'), commits }), []);
});
