// @ts-check
'use strict';

// unwrap-footers rejoins the footer lines of a squash commit message that
// GitHub wrapped at about 72 columns.
//
// git-cliff treats any line of the form "token: value" as the start of a new
// footer. When GitHub wraps a long BREAKING CHANGE footer so that a line
// begins with, for example, "customField: value of ...", git-cliff ends the
// BREAKING CHANGE footer there and drops the rest of its description.
//
// The footer tokens our PRs may use are fixed (see check-pr.js), so in the
// footer paragraph every line that does not begin with one of them is a
// continuation of the line before it. This script joins those lines.
//
// It is used by cliff.toml as a commit preprocessor: it reads a commit
// message from stdin and writes the unwrapped message to stdout.

const FOOTER_START = [
  /^BREAKING[ -]CHANGE: /,
  /^(Closes|Refs) #\d+/,
  /^[A-Za-z-]+-by: /, // Co-authored-by, Signed-off-by, ... added by GitHub
];

/**
 * @param {string} line
 * @returns {boolean}
 */
function isFooterStart(line) {
  return FOOTER_START.some(re => re.test(line));
}

/**
 * Returns message with the wrapped lines of its footer paragraph joined.
 * A message whose last paragraph does not begin with a footer token is
 * returned unchanged.
 *
 * @param {string} message
 * @returns {string}
 */
function unwrapFooters(message) {
  const trailing = message.match(/\n*$/)?.[0] ?? '';
  const body = message.slice(0, message.length - trailing.length);

  const sep = body.lastIndexOf('\n\n');
  const head = sep === -1 ? '' : body.slice(0, sep + 2);
  const lastParagraph = sep === -1 ? body : body.slice(sep + 2);

  const lines = lastParagraph.split('\n');
  if (sep === -1 || !isFooterStart(lines[0])) {
    return message;
  }

  /** @type {string[]} */
  const footers = [];
  for (const line of lines) {
    if (isFooterStart(line) || footers.length === 0) {
      footers.push(line);
    } else {
      footers[footers.length - 1] += ' ' + line.trim();
    }
  }
  return head + footers.join('\n') + trailing;
}

module.exports = { unwrapFooters };

if (require.main === module) {
  let input = '';
  process.stdin.setEncoding('utf8');
  process.stdin.on('data', chunk => { input += chunk; });
  process.stdin.on('end', () => { process.stdout.write(unwrapFooters(input)); });
}
