// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { AccessKey } from '#lib/access';
import type { AdminUserWire } from '#lib/wire/users';
import { actionsFor, subscriptionLeftBy, USER_ACTIONS, type UserActionGroup } from './user-actions.ts';

const user: AdminUserWire = { id: 21, username: 'crumbs', is_active: true, status: 'free', banned: false };
const allButBotToken = (key: AccessKey) => key !== 'bot.token';
const everything = () => true;

const groups: UserActionGroup[] = ['service', 'support', 'danger'];
const service = ['toggleActive', 'ban', 'restart'];
const removal = ['reset', 'clearToken', 'delete'];

const cases = [
  { name: 'an ordinary account offers every action', isBot: false, can: allButBotToken, offered: [...service, 'impersonate', ...removal] },
  { name: 'the bot account and its login are never removed', isBot: true, can: everything, offered: [...service, 'impersonate'] },
  { name: 'viewing as the bot needs its token permission', isBot: true, can: allButBotToken, offered: service }
];

for (const { name, isBot, can, offered } of cases) {
  test(name, () => {
    const actions = groups.flatMap((group) => actionsFor(group, { user, isBot, can }));
    assert.deepEqual(actions.map((action) => action.id), offered);
  });
}

const subscriber: AdminUserWire = { ...user, subscription_ref: 'tbx-r-1' };
const running = { login: 'crumbs', reference: 'tbx-r-1' };

const subscriptionCases = [
  { name: 'a ban names the running subscription', id: 'ban', account: subscriber, named: running },
  { name: 'a deletion names the running subscription', id: 'delete', account: subscriber, named: running },
  { name: 'a subscription that is already ending is not named', id: 'ban', account: { ...subscriber, subscription_cancel_pending: true }, named: null },
  { name: 'an account without a subscription has none to name', id: 'delete', account: user, named: null },
  { name: 'an action that keeps the service names no subscription', id: 'restart', account: subscriber, named: null }
];

for (const { name, id, account, named } of subscriptionCases) {
  test(name, () => {
    const action = USER_ACTIONS.find((candidate) => candidate.id === id)!;
    assert.deepEqual(subscriptionLeftBy(action, account), named);
  });
}
