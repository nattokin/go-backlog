// publish-badge.js
// Writes the content of a badge to the branch "badges", which shields.io reads
// to draw the badge in the README. The branch has only the latest content: it
// is replaced each time with a commit that has no parent.
//
// Uses Node.js built-in modules only (no external dependencies).

'use strict';

const { createGitHubClient } = require('./github-client');

const BRANCH = 'badges';
const FILE = 'api-endpoints.json';

/**
 * @param {(method: string, path: string, opts?: { allow404?: boolean, data?: object }) => Promise<any>} github
 * @param {string} repo the path of the repository, such as "/repos/owner/name"
 * @param {string} badge the content of the badge, as JSON
 */
async function publishBadge(github, repo, badge) {
  const content = `${JSON.stringify(JSON.parse(badge), null, 2)}\n`;
  const tree = await github('POST', `${repo}/git/trees`, {
    data: { tree: [{ path: FILE, mode: '100644', type: 'blob', content }] },
  });
  const commit = await github('POST', `${repo}/git/commits`, {
    data: { message: 'Update the badge', tree: tree.sha, parents: [] },
  });

  if ((await github('GET', `${repo}/git/ref/heads/${BRANCH}`, { allow404: true })) === null) {
    await github('POST', `${repo}/git/refs`, { data: { ref: `refs/heads/${BRANCH}`, sha: commit.sha } });
  } else {
    await github('PATCH', `${repo}/git/refs/heads/${BRANCH}`, { data: { sha: commit.sha, force: true } });
  }
}

async function run() {
  const { GITHUB_TOKEN, GITHUB_REPOSITORY, BADGE } = process.env;
  await publishBadge(createGitHubClient(GITHUB_TOKEN, 'publish-badge'), `/repos/${GITHUB_REPOSITORY}`, BADGE ?? '');
  console.log(`Wrote ${FILE} to the branch ${BRANCH}.`);
}

if (require.main === module) {
  run().catch(err => {
    console.log(`::error title=Badge::${err.message}`);
    process.exitCode = 1;
  });
}

module.exports = { publishBadge };
