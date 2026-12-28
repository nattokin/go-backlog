// publish-badge.js
// Writes the content of a badge to the branch "badges", which shields.io reads
// to draw the badge in the README. A commit is added only when the content
// changed, and without a force push, so that the branch can be protected.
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
 * @returns {Promise<boolean>} whether the content changed
 */
async function publishBadge(github, repo, badge) {
  const content = `${JSON.stringify(JSON.parse(badge), null, 2)}\n`;
  const ref = await github('GET', `${repo}/git/ref/heads/${BRANCH}`, { allow404: true });
  const parent = ref === null ? null : await github('GET', `${repo}/git/commits/${ref.object.sha}`);

  const tree = await github('POST', `${repo}/git/trees`, {
    data: {
      ...(parent === null ? {} : { base_tree: parent.tree.sha }),
      tree: [{ path: FILE, mode: '100644', type: 'blob', content }],
    },
  });
  if (parent !== null && tree.sha === parent.tree.sha) return false;

  const commit = await github('POST', `${repo}/git/commits`, {
    data: { message: 'Update the badge', tree: tree.sha, parents: parent === null ? [] : [parent.sha] },
  });
  if (parent === null) {
    await github('POST', `${repo}/git/refs`, { data: { ref: `refs/heads/${BRANCH}`, sha: commit.sha } });
  } else {
    await github('PATCH', `${repo}/git/refs/heads/${BRANCH}`, { data: { sha: commit.sha, force: false } });
  }
  return true;
}

async function run() {
  const { GITHUB_TOKEN, GITHUB_REPOSITORY, BADGE } = process.env;
  const github = createGitHubClient(GITHUB_TOKEN, 'publish-badge');
  const changed = await publishBadge(github, `/repos/${GITHUB_REPOSITORY}`, BADGE ?? '');
  console.log(changed ? `Wrote ${FILE} to the branch ${BRANCH}.` : `${FILE} did not change.`);
}

if (require.main === module) {
  run().catch(err => {
    console.log(`::error title=Badge::${err.message}`);
    process.exitCode = 1;
  });
}

module.exports = { publishBadge };
