// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { deepStrictEqual } from 'node:assert';
import { sign } from 'node:crypto';
import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { setTimeout as wait } from 'node:timers/promises';

const env = process.env;
const target = env.RELEASE_WORKFLOW_REPO;
const workflow = 'release.yml';
const state = join(env.RUNNER_TEMP, 'release-run-id');
const encode = (value) => Buffer.from(JSON.stringify(value)).toString('base64url');

async function request(path, token, data) {
  const res = await fetch('https://api.github.com/' + path, {
    method: data ? 'POST' : 'GET',
    headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json', Accept: 'application/vnd.github+json' },
    body: JSON.stringify(data),
    redirect: 'error',
    signal: AbortSignal.timeout(30000),
  });
  if (!res.ok) throw new Error('Release API returned HTTP ' + res.status);
  const body = await res.text();
  if (body) return JSON.parse(body);
}

async function installation() {
  const now = Math.floor(Date.now() / 1000);
  const claims = { iat: now - 60, exp: now + 300, iss: env.RELEASE_APP_ID };
  const body = encode({ alg: 'RS256', typ: 'JWT' }) + '.' + encode(claims);
  const key = env.RELEASE_APP_PRIVATE_KEY.replaceAll('\\n', '\n');
  const signature = sign('RSA-SHA256', Buffer.from(body), key).toString('base64url');
  const route = 'app/installations/' + env.RELEASE_APP_INSTALLATION_ID + '/access_tokens';
  return request(route, body + '.' + signature, { repositories: [target], permissions: { actions: 'write' } });
}

let session;

async function actions(path, data) {
  if (!session || Date.parse(session.expires_at) <= Date.now() + 60000) session = await installation();
  return request('repos/' + env.GITHUB_REPOSITORY_OWNER + '/' + target + '/actions/' + path, session.token, data);
}

function runNumber(value) {
  if (!Number.isSafeInteger(value) || value < 1) throw new Error('Invalid release run ID');
  return String(value);
}

async function dispatch() {
  const { inputs } = JSON.parse(readFileSync(env.GITHUB_EVENT_PATH, 'utf8'));
  inputs.actor ||= env.GITHUB_ACTOR;
  inputs.parent_run = env.GITHUB_RUN_ID + ':' + env.GITHUB_SHA;
  const body = { ref: 'main', inputs, return_run_details: true };
  const result = await actions('workflows/' + workflow + '/dispatches', body);
  writeFileSync(state, runNumber(result.workflow_run_id), { flag: 'wx' });
}

async function release(id) {
  const run = await actions('runs/' + id);
  deepStrictEqual(
    [run.id, run.path, run.event, run.head_branch],
    [Number(id), '.github/workflows/' + workflow, 'workflow_dispatch', 'main'],
    'Unexpected release source',
  );
  return run;
}

function failed(run) {
  return run.status === 'completed' && run.conclusion !== 'success';
}

async function monitor(id, run) {
  let previous = 0;
  if (env.GITHUB_RUN_ATTEMPT !== '1' && failed(run)) {
    previous = run.run_attempt;
    await actions('runs/' + id + '/rerun-failed-jobs', {});
  }
  while (run.status !== 'completed' || run.run_attempt <= previous) {
    await wait(15000);
    run = await release(id);
  }
  if (failed(run)) throw new Error('The release did not succeed');
}

async function main(command) {
  if (!/^[a-z0-9][a-z0-9_.-]*$/i.test(target ?? '')) throw new Error('Missing release repository');
  if (command === 'dispatch') return dispatch();
  const id = runNumber(Number(readFileSync(state, 'utf8')));
  const run = await release(id);
  if (command === 'watch') return monitor(id, run);
  if (command === 'cancel' && run.status !== 'completed') await actions('runs/' + id + '/cancel', {});
}

await main(process.argv[2]);
