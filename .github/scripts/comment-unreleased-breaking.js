// @ts-check
// comment-unreleased-breaking.js
// Comments on a PR that has "!" in the title but only makes incompatible
// changes to APIs that are not released yet. Such a PR breaks nothing for
// users, and "!" would list it as a breaking change in the release notes.
//
// It is a comment and not a failure, because apidiff does not detect changes
// in behavior: the PR may break the behavior of a released API as well.
//
// check-api-compat.yml compares the APIs. This script only reads the results
// of its steps. A PR can change that workflow and so forge the results, but
// they only decide whether the fixed comment below is posted on that PR.
//
// Uses Node.js built-in modules only (no external dependencies).

'use strict';

const { createGitHubClient } = require('./github-client');

// The names of the steps in check-api-compat.yml.
const COMPARE_STEP = 'Compare public API';
const REPORT_STEP = 'Report incompatible changes to unreleased APIs only';

// Identifies the comment of this script.
const MARKER = '<!-- comment-unreleased-breaking -->';
const COMMENT_AUTHOR = 'github-actions[bot]';

const COMMENT = `${MARKER}
### This may not be a breaking change

The title has \`!\`, but the incompatible API changes in this pull request are only to APIs that are not in the latest release. If nothing else breaks for users, remove the \`!\` from the title and the \`BREAKING CHANGE:\` footer from the description, so that the release notes do not list it as a breaking change.

If this pull request also changes the behavior of a released API in a breaking way, keep them. The check cannot detect changes in behavior.
`;

/**
 * @typedef {{ name: string, conclusion: string | null }} Step
 * @typedef {{ number: number, title: string, head: { sha: string } }} PullRequest
 * @typedef {{ id: number, body?: string, user: { login: string } | null }} Comment
 * @typedef {{ action: 'none' } | { action: 'create' } | { action: 'update' | 'delete', id: number }} Plan
 */

/**
 * Tell whether the PR only makes incompatible changes to unreleased APIs.
 * @param {{ steps?: Step[] }[]} jobs
 * @returns {boolean | null} null if the APIs were not compared
 */
function onlyUnreleased(jobs) {
  const steps = jobs.flatMap(job => job.steps ?? []);
  const compare = steps.find(s => s.name === COMPARE_STEP);
  const report = steps.find(s => s.name === REPORT_STEP);
  if (compare?.conclusion !== 'success' || !report) return null;
  return report.conclusion === 'success';
}

/**
 * Decide what to do with the comment.
 * @param {{ title: string, unreleased: boolean, comments: Comment[] }} input
 * @returns {Plan}
 */
function planComment({ title, unreleased, comments }) {
  const existing = comments.find(c => c.user?.login === COMMENT_AUTHOR && c.body?.startsWith(MARKER));
  const wanted = unreleased && /^[a-z]+!:/.test(title);

  if (!wanted) return existing ? { action: 'delete', id: existing.id } : { action: 'none' };
  if (!existing) return { action: 'create' };
  // GitHub may drop the trailing newline.
  if (existing.body?.trim() === COMMENT.trim()) return { action: 'none' };
  return { action: 'update', id: existing.id };
}

/**
 * @param {ReturnType<typeof createGitHubClient>} request
 * @param {{ owner: string, repo: string, runId: string, headOwner: string, headBranch: string, headSha: string }} input
 */
async function run(request, { owner, repo, runId, headOwner, headBranch, headSha }) {
  const base = `/repos/${owner}/${repo}`;

  const { jobs } = await request('GET', `${base}/actions/runs/${runId}/jobs?per_page=100`);
  const unreleased = onlyUnreleased(jobs);
  if (unreleased === null) {
    console.log('The APIs were not compared. Skipping.');
    return;
  }

  // The event has no pull requests for a fork, so look for it by its branch.
  // One with another commit has a newer run, or will have one.
  const head = encodeURIComponent(`${headOwner}:${headBranch}`);
  /** @type {PullRequest[]} */
  const open = await request('GET', `${base}/pulls?state=open&head=${head}&per_page=100`);
  const prs = open.filter(pr => pr.head.sha === headSha);
  if (prs.length !== 1) {
    // With several, for different bases, the run does not tell which it is for.
    console.log(`Found ${prs.length} open pull requests for ${headSha}. Skipping.`);
    return;
  }
  const pr = prs[0];

  /** @type {Comment[]} */
  const comments = [];
  for (let page = 1; ; page++) {
    const list = await request('GET', `${base}/issues/${pr.number}/comments?per_page=100&page=${page}`);
    comments.push(...list);
    if (list.length < 100) break;
  }

  const plan = planComment({ title: pr.title, unreleased, comments });
  switch (plan.action) {
    case 'create':
      await request('POST', `${base}/issues/${pr.number}/comments`, { data: { body: COMMENT } });
      break;
    case 'update':
      await request('PATCH', `${base}/issues/comments/${plan.id}`, { data: { body: COMMENT } });
      break;
    case 'delete':
      await request('DELETE', `${base}/issues/comments/${plan.id}`, { allow404: true });
      break;
  }
  console.log(`Pull request #${pr.number}: ${plan.action}.`);
}

if (require.main === module) {
  const { GITHUB_TOKEN, REPO_OWNER, REPO_NAME, RUN_ID, HEAD_OWNER, HEAD_BRANCH, HEAD_SHA } = process.env;
  run(createGitHubClient(GITHUB_TOKEN, 'comment-unreleased-breaking-script'), {
    owner: REPO_OWNER ?? '',
    repo: REPO_NAME ?? '',
    runId: RUN_ID ?? '',
    headOwner: HEAD_OWNER ?? '',
    headBranch: HEAD_BRANCH ?? '',
    headSha: HEAD_SHA ?? '',
  }).catch(err => {
    console.error(err);
    process.exit(1);
  });
}

module.exports = { COMPARE_STEP, REPORT_STEP, COMMENT, onlyUnreleased, planComment, run };
