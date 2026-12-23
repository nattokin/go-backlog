// check-milestone.js
// Checks the milestone of a PR against main, so that it can be released.
//
// - A PR that appears in the release notes (see RELEASE_NOTES_TYPES in
//   release-lib.js) must have a milestone. Other PRs need none.
// - The milestone must be open and greater than the previous release.
// - No PR merged into main since the previous release may have a greater
//   milestone. Merging this PR after it would put a commit of an older
//   version after one of a newer version, and release-plan.js could not
//   release the older version.
//
// The milestone is the one that milestone-sync.js sets, which may come from
// the issues in "Closes #N": the sync does not trigger this workflow again.
// The result reflects main when the check runs; release-plan.js checks again
// at release.
//
// Uses Node.js built-in modules only (no external dependencies).

'use strict';

const { createGitHubClient } = require('./github-client');
const { parseVersion, compareVersions, inReleaseNotes, loadCommits } = require('./release-lib');
const { extractClosedIssues, planSync } = require('./milestone-sync');

/**
 * @typedef {{ title: string, state: string }} Milestone
 * @typedef {Pick<import('./release-lib').Commit, 'pr' | 'milestone'>} MergedCommit
 */

/**
 * @param {{ pr: number, title: string, milestone: Milestone | null, previous: string, commits: MergedCommit[] }} input
 *   commits are those on main since the previous release
 * @returns {string[]} the problems, empty if none
 */
function checkMilestone({ pr, title, milestone, previous, commits }) {
  if (!milestone) {
    return inReleaseNotes(title)
      ? ['This pull request appears in the release notes and must have a milestone.']
      : [];
  }

  const name = milestone.title;
  const problems = [];
  if (milestone.state !== 'open') {
    problems.push(`Milestone "${name}" is closed.`);
  }
  if (!parseVersion(name)) {
    problems.push(`Milestone "${name}" is not a version such as v1.2.3.`);
    return problems;
  }
  if (/** @type {number} */ (compareVersions(name, previous)) <= 0) {
    problems.push(`Milestone "${name}" is not greater than the previous release ${previous}.`);
  }

  const greater = commits.filter(c => {
    if (c.pr === pr || c.milestone === null) return false;
    const order = compareVersions(c.milestone, name);
    return order !== null && order > 0;
  });
  if (greater.length > 0) {
    const list = greater.map(c => `#${c.pr} "${c.milestone}"`).join(', ');
    problems.push(
      `Pull requests with a greater milestone are already on main: ${list}. ` +
        `Merging this pull request after them would make ${name} impossible to release.`,
    );
  }
  return problems;
}

async function run() {
  const owner = process.env.REPO_OWNER;
  const repo = process.env.REPO_NAME;
  const prNumber = parseInt(process.env.PR_NUMBER ?? '', 10);
  const base = process.env.BASE_REF ?? '';
  const request = createGitHubClient(process.env.GITHUB_TOKEN, 'check-milestone-script');

  // Read the current PR, as the event may be older than its title or milestone.
  const pr = await request('GET', `/repos/${owner}/${repo}/pulls/${prNumber}`);

  const issues = [];
  for (const n of extractClosedIssues(pr.body ?? '')) {
    const data = await request('GET', `/repos/${owner}/${repo}/issues/${n}`);
    issues.push({ number: n, milestone: data.milestone ?? null });
  }
  const sync = planSync(pr.milestone ?? null, issues);
  // On a mismatch, milestone-sync.js fails and reports it; check the PR's own.
  const milestone = (sync.error === null && sync.milestone) || pr.milestone || null;
  if (milestone && !pr.milestone) {
    console.log(`Milestone "${milestone.title}", which Milestone Sync sets from the issues this PR closes.`);
  } else {
    console.log(`Milestone: ${milestone ? `"${milestone.title}"` : 'none'}`);
  }

  const latest = await request('GET', `/repos/${owner}/${repo}/releases/latest`);
  const previous = latest.tag_name;
  const commits = await loadCommits(`${previous}..${base}`, request, owner, repo);
  console.log(`Previous release: ${previous}; ${commits.length} commit(s) on ${base} since then.`);

  const problems = checkMilestone({ pr: prNumber, title: pr.title, milestone, previous, commits });
  if (problems.length > 0) {
    problems.forEach(p => console.log(`::error title=Milestone::${p}`));
    process.exit(1);
  }
  console.log('The milestone can be released.');
}

if (require.main === module) {
  run().catch(err => {
    console.error(err);
    process.exit(1);
  });
}

module.exports = { checkMilestone };
