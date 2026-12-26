// release-introduction.js
// Puts the hand-written introduction of a release, if there is one, above the
// notes that git-cliff generated.
//
// - The introduction of v1.2.3 is .github/release-introductions/v1.2.3.md. It
//   is read from the checked-out commit, the head of main, not from the commit
//   to tag, so it can be merged after the last pull request of the release.
// - A release that raises the major version must have an introduction. For
//   other releases it is optional.
//
// Runs after release-plan.js, which checks that the version is valid.
// Uses Node.js built-in modules only (no external dependencies).

'use strict';

const crypto = require('crypto');
const fs = require('fs');
const path = require('path');
const { parseVersion } = require('./release-lib');

const INTRODUCTION_DIR = '.github/release-introductions';

/**
 * @param {string} version
 * @param {string} previous
 * @returns {boolean} whether version raises the major version of previous
 */
function isMajorRelease(version, previous) {
  const v = parseVersion(version);
  const p = parseVersion(previous);
  return v !== null && p !== null && v[0] > p[0];
}

/**
 * Put the introduction above the generated notes.
 * @param {string} version
 * @param {string} previous
 * @param {string | null} introduction null if the file does not exist
 * @param {string} generated the notes that git-cliff generated
 * @returns {{ error: string } | { error: null, notes: string }}
 */
function composeNotes(version, previous, introduction, generated) {
  const file = `${INTRODUCTION_DIR}/${version}.md`;
  if (introduction === null) {
    if (isMajorRelease(version, previous)) {
      return { error: `${version} is a major release and needs an introduction. Add ${file} to main.` };
    }
    return { error: null, notes: generated };
  }
  if (introduction.trim() === '') return { error: `${file} is empty.` };
  return { error: null, notes: `${introduction.trim()}\n\n${generated}` };
}

/**
 * @param {string} file
 * @returns {string | null} the contents, or null if the file does not exist
 */
function readIfExists(file) {
  return fs.existsSync(file) ? fs.readFileSync(file, 'utf8') : null;
}

function run() {
  const version = process.env.VERSION ?? '';
  const previous = process.env.PREVIOUS ?? '';
  const notesFile = process.env.NOTES_FILE ?? '';

  const introduction = readIfExists(path.join(INTRODUCTION_DIR, `${version}.md`));
  const result = composeNotes(version, previous, introduction, fs.readFileSync(notesFile, 'utf8'));
  if (result.error !== null) {
    console.log(`::error title=Release aborted::${result.error}`);
    if (process.env.GITHUB_STEP_SUMMARY) {
      fs.appendFileSync(process.env.GITHUB_STEP_SUMMARY, `### Release aborted\n\n${result.error}\n`);
    }
    process.exit(1);
  }
  console.log(introduction === null ? 'This release has no introduction.' : 'Added the introduction.');

  fs.writeFileSync(notesFile, result.notes);
  if (process.env.GITHUB_OUTPUT) {
    const delimiter = `EOF_${crypto.randomUUID()}`;
    fs.appendFileSync(process.env.GITHUB_OUTPUT, `content<<${delimiter}\n${result.notes}\n${delimiter}\n`);
  }
}

if (require.main === module) run();

module.exports = { composeNotes };
