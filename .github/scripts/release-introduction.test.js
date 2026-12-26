// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { composeNotes } = require('./release-introduction');

const generated = "## What's Changed\n\n### Bug Fixes\n- Fix it (#1)\n";

test('composeNotes puts the introduction above the generated notes', () => {
  for (const version of ['v0.41.0', 'v0.40.1', 'v1.0.0']) {
    assert.deepEqual(composeNotes(version, 'v0.40.0', '\nHello.\n\nSecond paragraph.\n\n', generated), {
      error: null,
      notes: `Hello.\n\nSecond paragraph.\n\n${generated}`,
    });
  }
});

test('composeNotes keeps the generated notes when a minor or patch release has no introduction', () => {
  for (const [version, previous] of [
    ['v0.41.0', 'v0.40.0'],
    ['v0.40.1', 'v0.40.0'],
    ['v1.1.0', 'v1.0.0'],
  ]) {
    assert.deepEqual(composeNotes(version, previous, null, generated), { error: null, notes: generated });
  }
});

test('composeNotes fails when a major release has no introduction', () => {
  for (const [version, previous] of [
    ['v1.0.0', 'v0.40.1'],
    ['v2.0.0', 'v1.3.0'],
    ['v10.0.0', 'v9.0.0'],
  ]) {
    const { error } = composeNotes(version, previous, null, generated);
    assert.equal(
      error,
      `${version} is a major release and needs an introduction. Add .github/release-introductions/${version}.md to main.`,
    );
  }
});

test('composeNotes fails when the introduction is empty', () => {
  for (const introduction of ['', ' \n\n']) {
    assert.equal(
      composeNotes('v0.41.0', 'v0.40.0', introduction, generated).error,
      '.github/release-introductions/v0.41.0.md is empty.',
    );
  }
});
