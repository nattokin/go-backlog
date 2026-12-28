// check-api-endpoints.js
// Compares docs/api-endpoints.md with the Backlog API documentation (#1239).
//
// Endpoints are matched one by one, by the last part of the URL of their page,
// such as "get-issue-list". These are problems, and make the script fail:
//
// - An endpoint in the documentation is not in the list.
// - An endpoint in the list is not in the documentation.
// - A method calls an endpoint that is not in the documentation, and is not
//   marked as Deprecated.
//
// The content of the badge is written to the output "badge" before the script
// fails, so that the badge shows the current count. It is not written when the
// documentation cannot be read, because the count would be wrong.
//
// doc_test.go checks that the list has the same endpoints as the code.
//
// Uses Node.js built-in modules only (no external dependencies).

'use strict';

const fs = require('fs');

const DOCUMENTATION_URL = 'https://developer.nulab.com/docs/backlog/';
const LIST_FILE = 'docs/api-endpoints.md';

/**
 * @param {string} html a page of the documentation, whose menu links to every endpoint
 * @returns {string[]} the endpoints, without duplicates
 */
function parseDocumentation(html) {
  const links = html.matchAll(/href="(?:https:\/\/developer\.nulab\.com)?\/docs\/backlog\/api\/2\/([a-z0-9-]+)\/?"/g);
  return [...new Set([...links].map(m => m[1]))];
}

/**
 * @param {string} markdown the contents of LIST_FILE
 * @returns {string[]} the endpoints, without duplicates
 */
function parseList(markdown) {
  const entries = markdown.matchAll(
    /^- \[[^\]]+\]\(https:\/\/developer\.nulab\.com\/docs\/backlog\/api\/2\/([a-z0-9-]+)\/\)/gm,
  );
  return [...new Set([...entries].map(m => m[1]))];
}

/**
 * @param {string} source a Go file
 * @returns {{ name: string, endpoint: string, deprecated: boolean }[]} the
 *   methods whose doc comment links to an endpoint
 */
function parseMethods(source) {
  const methods = [];
  for (const [, comment, receiver, name] of source.matchAll(/((?:^\/\/.*\n)+)^func \(\w+ \*?(\w+)\) (\w+)\(/gm)) {
    const link = comment.match(
      /^\/\/ Backlog API docs: https:\/\/developer\.nulab\.com\/docs\/backlog\/api\/2\/([a-z0-9-]+)\/$/m,
    );
    if (link === null) continue;
    methods.push({
      name: `${receiver}.${name}`,
      endpoint: link[1],
      // A paragraph that starts with "Deprecated: ".
      deprecated: /(?:^|\n\/\/\n)\/\/ Deprecated: /.test(comment),
    });
  }
  return methods;
}

/**
 * @param {string[]} documented the endpoints in the documentation
 * @param {string[]} listed the endpoints in the list
 * @param {{ name: string, endpoint: string, deprecated: boolean }[]} methods
 * @returns {{ total: number, supported: number, problems: string[] }}
 */
function compare(documented, listed, methods) {
  const inDocumentation = new Set(documented);
  const inList = new Set(listed);
  const missing = documented.filter(e => !inList.has(e));

  return {
    total: documented.length,
    supported: documented.length - missing.length,
    problems: [
      ...missing.map(e => `${e} is in the documentation, but not in ${LIST_FILE}.`),
      ...listed
        .filter(e => !inDocumentation.has(e))
        .map(e => `${e} is in ${LIST_FILE}, but not in the documentation.`),
      ...methods
        .filter(m => !inDocumentation.has(m.endpoint) && !m.deprecated)
        .map(m => `${m.name} calls ${m.endpoint}, which is not in the documentation, but is not marked as Deprecated.`),
    ],
  };
}

/**
 * @param {number} supported
 * @param {number} total
 * @returns {object} the content of a badge, see https://shields.io/badges/endpoint-badge
 */
function createBadge(supported, total) {
  const complete = supported === total;
  // Rounded down, so that it is 100% only when nothing is missing.
  const percentage = Math.floor((supported * 100) / total);
  return {
    schemaVersion: 1,
    label: 'Backlog API endpoints',
    message: complete ? `${supported}/${total}` : `${supported}/${total} (${percentage}%)`,
    color: complete ? 'brightgreen' : 'yellow',
  };
}

/**
 * @param {string[]} documented
 * @param {string[]} listed
 * @returns {boolean} whether documented has so few endpoints that the page was
 *   probably not read correctly, such as after a change of its structure
 */
function looksIncomplete(documented, listed) {
  return documented.length === 0 || documented.length < listed.length / 2;
}

async function run() {
  const res = await fetch(DOCUMENTATION_URL, { signal: AbortSignal.timeout(60_000) });
  if (!res.ok) throw new Error(`GET ${DOCUMENTATION_URL} failed: ${res.status}`);
  const documented = parseDocumentation(await res.text());

  const listed = parseList(fs.readFileSync(LIST_FILE, 'utf8'));
  if (listed.length === 0) throw new Error(`${LIST_FILE} has no endpoints.`);
  if (looksIncomplete(documented, listed)) {
    throw new Error(
      `Found only ${documented.length} endpoints in ${DOCUMENTATION_URL}, but ${LIST_FILE} has ${listed.length}. ` +
        'The structure of the page may have changed.',
    );
  }

  const methods = fs
    .readdirSync('.')
    .filter(f => f.endsWith('.go') && !f.endsWith('_test.go'))
    .flatMap(f => parseMethods(fs.readFileSync(f, 'utf8')));
  if (methods.length === 0) throw new Error('No method links to the documentation of an endpoint.');

  const { total, supported, problems } = compare(documented, listed, methods);
  const badge = createBadge(supported, total);
  console.log(`${badge.label}: ${badge.message}`);
  if (process.env.GITHUB_OUTPUT) {
    fs.appendFileSync(process.env.GITHUB_OUTPUT, `badge=${JSON.stringify(badge)}\n`);
  }

  for (const p of problems) console.log(`::error title=Supported endpoints::${p}`);
  if (problems.length > 0) process.exitCode = 1;
}

if (require.main === module) {
  run().catch(err => {
    console.log(`::error title=Supported endpoints::${err.message}`);
    process.exitCode = 1;
  });
}

module.exports = { parseDocumentation, parseList, parseMethods, compare, createBadge, looksIncomplete };
