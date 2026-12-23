// release-lib.js
// Shared by release-plan.js and check-milestone.js: versions, the types of
// commit titles that appear in the release notes, and the pull requests and
// milestones of the commits on main.
//
// Uses Node.js built-in modules only (no external dependencies).

'use strict';

const https = require('https');
const { execFileSync } = require('child_process');

const STABLE_VERSION = /^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/;
const PR_SUFFIX = /\(#(\d+)\)$/;
const TITLE_TYPE = /^([a-z]+)(?:\([^)]*\))?!?:/;

/**
 * Types whose commits appear in the release notes: those that the
 * commit_parsers of cliff.toml put in a group instead of skipping.
 * release-lib.test.js checks that the two agree.
 */
const RELEASE_NOTES_TYPES = ['feat', 'fix', 'refactor', 'docs'];

/**
 * @param {string} version
 * @returns {number[] | null}
 */
function parseVersion(version) {
  const m = STABLE_VERSION.exec(version);
  return m ? m.slice(1, 4).map(Number) : null;
}

/**
 * Compare two stable versions.
 * @param {string} a
 * @param {string} b
 * @returns {number | null} negative, zero or positive as a is less than, equal
 *   to or greater than b; null if either is not a stable version
 */
function compareVersions(a, b) {
  const x = parseVersion(a);
  const y = parseVersion(b);
  if (!x || !y) return null;
  for (let i = 0; i < 3; i++) {
    if (x[i] !== y[i]) return x[i] - y[i];
  }
  return 0;
}

/**
 * @param {string} subject the first line of a commit message
 * @returns {number | null}
 */
function prNumberOf(subject) {
  const m = PR_SUFFIX.exec(subject.trim());
  return m ? Number(m[1]) : null;
}

/**
 * @param {string} title a commit or pull request title
 * @returns {string | null} the Conventional Commits type, without scope or "!"
 */
function typeOf(title) {
  const m = TITLE_TYPE.exec(title);
  return m ? m[1] : null;
}

/**
 * @param {string} title a commit or pull request title
 * @returns {boolean} whether a change with this title appears in the release notes
 */
function inReleaseNotes(title) {
  const type = typeOf(title);
  return type !== null && RELEASE_NOTES_TYPES.includes(type);
}

/**
 * Create a function that calls the GitHub REST API.
 * @param {string | undefined} token
 * @param {string} userAgent
 * @returns {(method: string, path: string, opts?: { allow404?: boolean, data?: object }) => Promise<any>}
 */
function createGitHubClient(token, userAgent) {
  return (method, path, opts = {}) =>
    new Promise((resolve, reject) => {
      const body = opts.data ? JSON.stringify(opts.data) : undefined;
      const options = {
        hostname: 'api.github.com',
        path,
        method,
        headers: {
          'Authorization': `Bearer ${token}`,
          'Accept': 'application/vnd.github+json',
          'User-Agent': userAgent,
          'X-GitHub-Api-Version': '2022-11-28',
          ...(body
            ? { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(body) }
            : {}),
        },
      };

      const req = https.request(options, res => {
        let raw = '';
        res.on('data', chunk => { raw += chunk; });
        res.on('end', () => {
          if (res.statusCode === 404 && opts.allow404) {
            resolve(null);
            return;
          }
          if (res.statusCode >= 400) {
            reject(new Error(`GitHub API ${method} ${path} failed: ${res.statusCode} ${raw}`));
            return;
          }
          resolve(raw ? JSON.parse(raw) : null);
        });
      });

      req.on('error', reject);
      if (body) req.write(body);
      req.end();
    });
}

/**
 * List the first-parent commits in the range, from oldest to newest.
 * @param {string} range
 * @returns {{ sha: string, subject: string }[]}
 */
function listCommits(range) {
  const out = execFileSync('git', ['log', '--first-parent', '--reverse', '--format=%H%x1f%s', range], {
    encoding: 'utf8',
  });
  return out
    .split('\n')
    .filter(line => line !== '')
    .map(line => {
      const [sha, subject] = line.split('\x1f');
      return { sha, subject };
    });
}

/**
 * @typedef {{ sha: string, subject: string, pr: number | null, milestone: string | null, mergeCommitSha: string | null }} Commit
 *   mergeCommitSha is that of the pull request in pr, or null when pr is null
 *   or the pull request does not exist.
 */

/**
 * List the commits in the range with the pull requests in the "(#N)" suffix
 * of their titles and the milestones of those pull requests.
 * @param {string} range
 * @param {ReturnType<typeof createGitHubClient>} request
 * @param {string | undefined} owner
 * @param {string | undefined} repo
 * @returns {Promise<Commit[]>} from oldest to newest
 */
async function loadCommits(range, request, owner, repo) {
  /** @type {Commit[]} */
  const commits = [];
  for (const { sha, subject } of listCommits(range)) {
    const pr = prNumberOf(subject);
    let milestone = null;
    let mergeCommitSha = null;
    if (pr !== null) {
      const data = await request('GET', `/repos/${owner}/${repo}/pulls/${pr}`, { allow404: true });
      if (data) {
        milestone = data.milestone ? data.milestone.title : null;
        mergeCommitSha = data.merge_commit_sha;
      }
    }
    commits.push({ sha, subject, pr, milestone, mergeCommitSha });
  }
  return commits;
}

module.exports = {
  RELEASE_NOTES_TYPES,
  parseVersion,
  compareVersions,
  prNumberOf,
  typeOf,
  inReleaseNotes,
  createGitHubClient,
  listCommits,
  loadCommits,
};
