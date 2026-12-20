// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import assert from 'node:assert/strict';
import { generateKeyPairSync } from 'node:crypto';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { syncBuiltinESMExports } from 'node:module';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { beforeEach, test } from 'node:test';
import timers from 'node:timers/promises';

const { privateKey } = generateKeyPairSync('rsa', { modulusLength: 2048 });
const sha = 'a'.repeat(40);
const id = 42;
const success = { id, event: 'workflow_dispatch', head_branch: 'main', path: '.github/workflows/publish-images.yml',
  status: 'completed', conclusion: 'success', run_attempt: 1 };
const started = { workflow_run_id: id };
const commands = [];
const replies = [];
let invocation = 0;

async function request(url, options) {
  const body = options.body && JSON.parse(options.body);
  if (url === 'https://api.github.com/app/installations/7/access_tokens') {
    assert.deepEqual(body, { repositories: ['worker'], permissions: { actions: 'write' } });
    return Response.json({ token: 'test', expires_at: new Date(Date.now() + 3600000) });
  }
  assert.equal(options.headers.Authorization, 'Bearer test');
  const prefix = 'https://api.github.com/repos/example/worker/actions/';
  assert.ok(url.startsWith(prefix));
  commands.push([options.method, url.slice(prefix.length), body]);
  return Response.json(replies.shift());
}

beforeEach((t) => {
  const dir = mkdtempSync(join(tmpdir(), 'dispatch-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  commands.length = replies.length = 0;
  Object.assign(process.env, {
    RUNNER_TEMP: dir, GITHUB_EVENT_PATH: join(dir, 'event.json'), GITHUB_REPOSITORY_OWNER: 'example',
    GITHUB_RUN_ATTEMPT: '1', GITHUB_RUN_ID: '27', GITHUB_SHA: sha, GITHUB_ACTOR: 'tester',
    RELEASE_WORKFLOW_REPO: 'worker', RELEASE_APP_ID: '17', RELEASE_APP_INSTALLATION_ID: '7',
    RELEASE_APP_PRIVATE_KEY: privateKey.export({ type: 'pkcs8', format: 'pem' }),
    PROTECTED_IMAGES: 'sesame,controls-gateway',
  });
  t.mock.method(globalThis, 'fetch', request);
  t.mock.method(timers, 'setTimeout', async () => {});
  syncBuiltinESMExports();
});

async function invoke(command, ...results) {
  replies.push(...results);
  process.argv[2] = command;
  await import('./release.mjs?test=' + ++invocation);
}

test('a merge waits for its exact image run and sends only the selected images and source', async () => {
  await invoke('publish', started, { ...success, status: 'in_progress' }, success);
  const inputs = { source_sha: sha, images: '["sesame","controls-gateway"]' };
  assert.deepEqual(commands, [
    ['POST', 'workflows/publish-images.yml/dispatches', { ref: 'main', inputs, return_run_details: true }],
    ['GET', 'runs/42', undefined], ['GET', 'runs/42', undefined],
  ]);
});

test('a failed publication fails the merge check even on a rerun', async () => {
  process.env.GITHUB_RUN_ATTEMPT = '2';
  await assert.rejects(invoke('publish', started, { ...success, conclusion: 'failure' }), /did not succeed/);
  assert.equal(commands.length, 2);
});

test('a cancelled image job cannot cancel a release', async () => {
  await invoke('publish-cancel');
  await invoke('publish', started, success);
  await assert.rejects(invoke('publish-cancel', { ...success, path: '.github/workflows/release.yml' }), /Unexpected/);
  assert.equal(commands.at(-1)[0], 'GET');
});

for (const images of ['', 'none', 'gossip,', 'gossip/other']) {
  test('refuses invalid selection ' + JSON.stringify(images), async () => {
    process.env.PROTECTED_IMAGES = images;
    await assert.rejects(invoke('publish'), /Invalid image list/);
    assert.deepEqual(commands, []);
  });
}

test('release dispatch keeps the parent identity and resumes the failed run', async () => {
  const inputs = { kind: 'bump', target_sha: sha, services: 'sesame' };
  writeFileSync(process.env.GITHUB_EVENT_PATH, JSON.stringify({ inputs }));
  await invoke('dispatch', started);
  const release = { ...success, path: '.github/workflows/release.yml' };
  process.env.GITHUB_RUN_ATTEMPT = '2';
  await invoke('watch', { ...release, conclusion: 'failure' }, {}, { ...release, run_attempt: 2 });
  assert.deepEqual(commands[0], ['POST', 'workflows/release.yml/dispatches', {
    ref: 'main', inputs: { ...inputs, actor: 'tester', parent_run: '27:' + sha }, return_run_details: true,
  }]);
  assert.deepEqual(commands[2], ['POST', 'runs/42/rerun-failed-jobs', {}]);
});
