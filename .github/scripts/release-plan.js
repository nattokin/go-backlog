// release-plan.js
// Checks a release requested from release.yml and decides which commit to tag.
//
// - The previous release is the latest published stable release.
// - The version must be a stable version greater than the previous release,
//   and its tag must not exist yet.
// - An open milestone with the same name as the version must exist and have
//   no open issues or pull requests.
// - The commits from the previous release to HEAD are matched with the pull
//   requests in the "(#N)" suffix of their titles (squash merges). Only the
//   milestone of the pull request is used; pull requests without a milestone
//   are not checked.
// - The commit to tag is the newest commit whose pull request has the target
//   milestone, not HEAD, because changes for two unreleased versions can be on
//   main at the same time. Every commit up to it must have a pull request, and
//   none of them may have another milestone. The commits after it are left for
//   a later release.
//
// Uses Node.js built-in modules only (no external dependencies).

'use strict';

const https = require('https');
const fs = require('fs');
const { execFileSync } = require('child_process');

const STABLE_VERSION = /^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/;
const PR_SUFFIX = /\(#(\d+)\)$/;

/**
 * @param {string} version
 * @returns {number[] | null}
 */
function parseVersion(version) {
  const m = STABLE_VERSION.exec(version);
  return m ? m.slice(1, 4).map(Number) : null;
}

/**
 * Check the requested version against the previous release.
 * @param {string} version
 * @param {string} previous
 * @returns {string | null} an error message, or null
 */
function checkVersion(version, previous) {
  const v = parseVersion(version);
  if (!v) return `"${version}" is not a stable version such as v1.2.3.`;
  const p = parseVersion(previous);
  if (!p) return `The previous release "${previous}" is not a stable version.`;
  for (let i = 0; i < 3; i++) {
    if (v[i] > p[i]) return null;
    if (v[i] < p[i]) break;
  }
  return `${version} is not greater than the previous release ${previous}.`;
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
 * @typedef {{ sha: string, subject: string, pr: number | null, milestone: string | null }} Commit
 * @typedef {{ error: string } | { error: null, target: Commit, included: Commit[], left: Commit[] }} Plan
 */

/**
 * Decide which commit to tag.
 * @param {string} version the target milestone
 * @param {Commit[]} commits from oldest to newest
 * @returns {Plan}
 */
function planRelease(version, commits) {
  let last = -1;
  commits.forEach((c, i) => {
    if (c.milestone === version) last = i;
  });
  if (last < 0) {
    return { error: `No pull request with milestone "${version}" has been merged since the previous release.` };
  }

  const included = commits.slice(0, last + 1);
  const problems = [];
  for (const c of included) {
    if (c.pr === null) {
      problems.push(`${c.sha.slice(0, 7)} "${c.subject}" has no pull request number.`);
    } else if (c.milestone !== null && c.milestone !== version) {
      problems.push(`#${c.pr} has milestone "${c.milestone}".`);
    }
  }
  if (problems.length > 0) {
    return {
      error:
        `The commits up to the last pull request of "${version}" (#${commits[last].pr}) ` +
        `include commits that do not belong to it: ${problems.join(' ')}`,
    };
  }

  return { error: null, target: commits[last], included, left: commits.slice(last + 1) };
}

// ──────────────────────────────────────────────────────────────
//  GitHub API and git
// ──────────────────────────────────────────────────────────────

const owner = process.env.REPO_OWNER;
const repo = process.env.REPO_NAME;
const token = process.env.GITHUB_TOKEN;

/**
 * @param {string} method
 * @param {string} path
 * @param {{ allow404?: boolean }} [opts]
 */
function githubRequest(method, path, opts = {}) {
  return new Promise((resolve, reject) => {
    const options = {
      hostname: 'api.github.com',
      path,
      method,
      headers: {
        'Authorization': `Bearer ${token}`,
        'Accept': 'application/vnd.github+json',
        'User-Agent': 'release-plan-script',
        'X-GitHub-Api-Version': '2022-11-28',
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

/** @param {string} message */
function fail(message) {
  console.log(`::error title=Release aborted::${message}`);
  process.exit(1);
}

/**
 * @param {string} name
 * @param {string} value
 */
function setOutput(name, value) {
  if (process.env.GITHUB_OUTPUT) fs.appendFileSync(process.env.GITHUB_OUTPUT, `${name}=${value}\n`);
}

/** @param {string} text */
function addSummary(text) {
  if (process.env.GITHUB_STEP_SUMMARY) fs.appendFileSync(process.env.GITHUB_STEP_SUMMARY, text + '\n');
}

/** @param {Commit} c */
function describe(c) {
  return `- ${c.sha.slice(0, 7)} ${c.subject}${c.milestone ? ` [${c.milestone}]` : ''}`;
}

async function run() {
  const version = process.env.VERSION ?? '';

  const latest = await githubRequest('GET', `/repos/${owner}/${repo}/releases/latest`);
  const previous = latest.tag_name;
  console.log(`Previous release: ${previous}`);

  const versionError = checkVersion(version, previous);
  if (versionError) fail(versionError);

  const refs = await githubRequest('GET', `/repos/${owner}/${repo}/git/matching-refs/tags/${version}`);
  if (refs.some(r => r.ref === `refs/tags/${version}`)) {
    fail(`The tag ${version} already exists. Delete it if it was left by a failed release.`);
  }

  const milestones = await githubRequest('GET', `/repos/${owner}/${repo}/milestones?state=open&per_page=100`);
  const milestone = milestones.find(m => m.title === version);
  if (!milestone) fail(`No open milestone named "${version}".`);
  if (milestone.open_issues !== 0) {
    fail(`Milestone "${version}" has ${milestone.open_issues} open issue(s) or pull request(s).`);
  }

  /** @type {Commit[]} */
  const commits = [];
  for (const { sha, subject } of listCommits(`${previous}..HEAD`)) {
    const pr = prNumberOf(subject);
    let prMilestone = null;
    if (pr !== null) {
      const data = await githubRequest('GET', `/repos/${owner}/${repo}/pulls/${pr}`, { allow404: true });
      if (!data || data.merge_commit_sha !== sha) {
        fail(`${sha.slice(0, 7)} "${subject}" is not the merge commit of pull request #${pr}.`);
      }
      prMilestone = data.milestone ? data.milestone.title : null;
    }
    commits.push({ sha, subject, pr, milestone: prMilestone });
  }

  const plan = planRelease(version, commits);
  if (plan.error !== null) fail(plan.error);

  console.log(`Commit to tag: ${plan.target.sha}`);
  console.log('Included:');
  plan.included.forEach(c => console.log(describe(c)));
  if (plan.left.length > 0) {
    console.log('Left for a later release:');
    plan.left.forEach(c => console.log(describe(c)));
  }

  setOutput('previous', previous);
  setOutput('sha', plan.target.sha);
  setOutput('milestone-number', String(milestone.number));

  addSummary(`## ${version}\n`);
  addSummary(`Previous release: ${previous}  \nCommit to tag: ${plan.target.sha}\n`);
  addSummary('### Included\n');
  plan.included.forEach(c => addSummary(describe(c)));
  if (plan.left.length > 0) {
    addSummary('\n### Left for a later release\n');
    plan.left.forEach(c => addSummary(describe(c)));
  }
}

if (require.main === module) {
  run().catch(err => {
    console.error(err);
    process.exit(1);
  });
}

module.exports = { checkVersion, prNumberOf, planRelease };
