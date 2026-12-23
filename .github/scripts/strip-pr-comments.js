// @ts-check
'use strict';

// Removes HTML comments, such as the guidance in the PR template, from the
// PR description, because the description becomes the squash merge commit
// message.

const { createGitHubClient } = require('./github-client');
const { stripHtmlComments } = require('./pr-description');

// ──────────────────────────────────────────────────────────────
//  Environment variables (injected by the workflow)
// ──────────────────────────────────────────────────────────────

const {
  GITHUB_TOKEN,
  REPO_OWNER,
  REPO_NAME,
  PR_NUMBER,
  PR_BODY,
} = process.env;

const githubRequest = createGitHubClient(GITHUB_TOKEN, 'strip-pr-comments-script');

// ──────────────────────────────────────────────────────────────
//  Entry point
// ──────────────────────────────────────────────────────────────

async function main() {
  const prNumber = parseInt(PR_NUMBER ?? '', 10);
  const eventBody = PR_BODY ?? '';

  // Work on the current description, and leave it to the next "edited" event
  // if it changed after this event, so that a newer edit is not overwritten.
  const pr = await githubRequest('GET', `/repos/${REPO_OWNER}/${REPO_NAME}/pulls/${prNumber}`);
  const body = pr.body ?? '';
  if (body !== eventBody) {
    console.log('The description changed after this event. Skipping.');
    return;
  }

  const stripped = stripHtmlComments(body);
  if (stripped === body) {
    console.log('No HTML comments to remove.');
    return;
  }

  await githubRequest('PATCH', `/repos/${REPO_OWNER}/${REPO_NAME}/pulls/${prNumber}`, { data: { body: stripped } });
  console.log(`Removed HTML comments from the description of PR #${prNumber}.`);
}

main().catch(err => {
  console.error(err);
  process.exit(1);
});
