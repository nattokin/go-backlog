// github-client.js
// A client for the GitHub REST API, shared by the workflow scripts.
//
// Uses Node.js built-in modules only (no external dependencies).

'use strict';

const https = require('https');

/**
 * Create a function that calls the GitHub REST API.
 * @param {string | undefined} token
 * @param {string} userAgent
 * @returns {(method: string, path: string, opts?: { allow404?: boolean }) => Promise<any>}
 */
function createGitHubClient(token, userAgent) {
  return (method, path, opts = {}) =>
    new Promise((resolve, reject) => {
      const options = {
        hostname: 'api.github.com',
        path,
        method,
        headers: {
          'Authorization': `Bearer ${token}`,
          'Accept': 'application/vnd.github+json',
          'User-Agent': userAgent,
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

module.exports = { createGitHubClient };
