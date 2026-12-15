// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { adminRefresh, userRefresh } from './admin-refresh.ts';

test('overview refreshes live data and the selected enrollment window without duplicating fleet polls', () => {
  const keys = adminRefresh('Admin/Overview', false);
  for (const key of ['accountStats', 'enrollment', 'days', 'liveCount', 'health', 'recentNotifications']) {
    assert.ok(keys.includes(key));
  }
  for (const key of ['fleet', 'trials', 'bot']) assert.ok(!keys.includes(key));
  assert.ok(adminRefresh('Admin/Overview', true).includes('bot'));
});

test('directory owns the count and independent feeds only refresh shared layout data', () => {
  assert.deepEqual(adminRefresh('Admin/Users', true), ['recentNotifications']);
  for (const section of ['Analytics', 'Shards', 'Events', 'Trials', 'Lanes', 'Deploys/Show', 'Campaigns/Show']) {
    assert.deepEqual(adminRefresh('Admin/' + section, true), ['recentNotifications', 'liveCount']);
  }
});

test('deployment history refreshes more frequently than cluster and plan checks', () => {
  const quick = adminRefresh('Admin/Deploys/Index', false);
  assert.ok(quick.includes('runs'));
  for (const key of ['flux', 'planned']) {
    assert.ok(!quick.includes(key));
    assert.ok(adminRefresh('Admin/Deploys/Index', true).includes(key));
  }
});

test('stream refreshes only affected props and keeps a periodic recovery read', () => {
  assert.deepEqual(userRefresh('Admin/Overview'), ['liveCount', 'accountStats']);
  assert.deepEqual(userRefresh('Admin/Users'), []);
  assert.deepEqual(userRefresh('Admin/Deploys/Index'), ['liveCount']);
  for (const key of userRefresh('Admin/Overview')) {
    assert.ok(!adminRefresh('Admin/Overview', false, true).includes(key));
    assert.ok(adminRefresh('Admin/Overview', true, true).includes(key));
  }
});
