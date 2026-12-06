// @ts-check
'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { unwrapFooters } = require('./unwrap-footers');

test('joins a wrapped line that looks like a footer token', () => {
  // The footer of the squash commit of #821, as wrapped by GitHub.
  const input = [
    'fix!: align the validation errors of the custom field options (#821)',
    '',
    'Body.',
    '',
    'BREAKING CHANGE: Every validation error now has the target',
    '`customField`, for example `invalid customField: id must not be less than 1` or `invalid',
    'customField: value of customField_5 must not be empty`. Before, an',
    'invalid ID had the target `customFieldID`.',
    'Closes #819',
    '',
  ].join('\n');

  const want = [
    'fix!: align the validation errors of the custom field options (#821)',
    '',
    'Body.',
    '',
    'BREAKING CHANGE: Every validation error now has the target `customField`, for example `invalid customField: id must not be less than 1` or `invalid customField: value of customField_5 must not be empty`. Before, an invalid ID had the target `customFieldID`.',
    'Closes #819',
    '',
  ].join('\n');

  assert.equal(unwrapFooters(input), want);
});

test('keeps every footer token on its own line', () => {
  const input = [
    'feat: subject',
    '',
    'BREAKING CHANGE: something',
    'breaks.',
    'Closes #1',
    'Closes #2',
    'Refs #3',
    'Co-authored-by: A <a@example.com>',
  ].join('\n');

  const want = [
    'feat: subject',
    '',
    'BREAKING CHANGE: something breaks.',
    'Closes #1',
    'Closes #2',
    'Refs #3',
    'Co-authored-by: A <a@example.com>',
  ].join('\n');

  assert.equal(unwrapFooters(input), want);
});

test('accepts BREAKING-CHANGE with a hyphen', () => {
  const input = 'feat!: subject\n\nBREAKING-CHANGE: a\nb\n';
  assert.equal(unwrapFooters(input), 'feat!: subject\n\nBREAKING-CHANGE: a b\n');
});

test('leaves a message whose last paragraph is not a footer unchanged', () => {
  const input = 'refactor: subject\n\nThe body wraps\nkey: value here.\n';
  assert.equal(unwrapFooters(input), input);
});

test('leaves a message with only a subject unchanged', () => {
  assert.equal(unwrapFooters('docs: subject\n'), 'docs: subject\n');
  assert.equal(unwrapFooters('Closes #1'), 'Closes #1');
});

test('leaves a footer paragraph without wrapped lines unchanged', () => {
  const input = 'fix: subject\n\nBody.\n\nCloses #1\nRefs #2\n';
  assert.equal(unwrapFooters(input), input);
});
