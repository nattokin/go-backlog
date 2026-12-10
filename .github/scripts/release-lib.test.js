// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('fs');
const path = require('path');
const {
  RELEASE_NOTES_TYPES,
  parseVersion,
  compareVersions,
  prNumberOf,
  typeOf,
  inReleaseNotes,
} = require('./release-lib');

test('parseVersion reads a stable version', () => {
  assert.deepEqual(parseVersion('v0.41.2'), [0, 41, 2]);
  for (const v of ['0.41.0', 'v0.41', 'v0.41.0-rc.1', 'v0.041.0', 'v0.41.0 ']) {
    assert.equal(parseVersion(v), null, v);
  }
});

test('compareVersions compares each part as a number', () => {
  assert.ok(/** @type {number} */ (compareVersions('v0.10.0', 'v0.9.0')) > 0);
  assert.ok(/** @type {number} */ (compareVersions('v0.41.0', 'v0.41.1')) < 0);
  assert.ok(/** @type {number} */ (compareVersions('v1.0.0', 'v0.99.99')) > 0);
  assert.equal(compareVersions('v0.41.0', 'v0.41.0'), 0);
  assert.equal(compareVersions('v0.41.0', 'Backlog'), null);
  assert.equal(compareVersions('later', 'v0.41.0'), null);
});

test('prNumberOf reads the suffix of a squash commit title', () => {
  assert.equal(prNumberOf('ci: automate release tagging (#864)'), 864);
  assert.equal(prNumberOf('fix: refer to #12 in a message'), null);
  assert.equal(prNumberOf('Merge branch main'), null);
});

test('typeOf reads the type of a title', () => {
  assert.equal(typeOf('feat: add RateLimitService (#878)'), 'feat');
  assert.equal(typeOf('refactor!: rename things'), 'refactor');
  assert.equal(typeOf('chore(deps): bump testify'), 'chore');
  assert.equal(typeOf('Merge branch main'), null);
  assert.equal(typeOf('Feat: add a thing'), null);
});

test('inReleaseNotes is true for the types in the release notes', () => {
  assert.equal(inReleaseNotes('feat: add a thing'), true);
  assert.equal(inReleaseNotes('fix!: change a thing'), true);
  assert.equal(inReleaseNotes('docs: describe a thing'), true);
  assert.equal(inReleaseNotes('ci: run a thing'), false);
  assert.equal(inReleaseNotes('chore(deps): bump a thing'), false);
  assert.equal(inReleaseNotes('Merge branch main'), false);
});

test('RELEASE_NOTES_TYPES matches the groups of cliff.toml', () => {
  const cliff = fs.readFileSync(path.join(__dirname, '..', '..', 'cliff.toml'), 'utf8');
  const parsers = [...cliff.matchAll(/\{\s*message\s*=\s*"\^([a-z]+)!?"\s*,\s*(group|skip)\s*=/g)];
  assert.ok(parsers.length > 0, 'no commit_parsers found in cliff.toml');

  const grouped = new Set(parsers.filter(m => m[2] === 'group').map(m => m[1]));
  const skipped = new Set(parsers.filter(m => m[2] === 'skip').map(m => m[1]));
  assert.deepEqual([...grouped].sort(), [...RELEASE_NOTES_TYPES].sort());
  for (const type of skipped) {
    assert.ok(!grouped.has(type), `${type} is both grouped and skipped`);
  }
});
