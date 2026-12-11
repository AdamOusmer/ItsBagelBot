// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import type { Definition } from '../lib/automations/types.ts';
import { consoleLocales, readConsoleTree } from '../lib/i18n/tree-fs.ts';
import type { MessageTree } from '../lib/i18n/types.ts';
import { rehearsalInputs } from '../../dashboard/resources/js/lib/flow/rehearse-effects.ts';

const GOLDEN = fileURLToPath(new URL('../../../pkg/automation/testdata/initial_scenarios.golden.jsonl', import.meta.url));
const SAMPLE_KEYS = { resubMessage: 'flows.test.sampleResubMessage', streamTitle: 'flows.test.sampleStreamTitle' } as const;

const chat = (text: string) => ({ type: 'chat', params: { text } });
const event = (kind: string, filters: Record<string, string> = {}) => ({ type: 'event', params: { kind, filters } });

const TRIGGERS: Record<string, Definition['trigger']> = {
  'command.start': { type: 'command', params: { name: '!hug', match: 'start' } },
  'command.exact': { type: 'command', params: { name: '!lurk', match: 'exact' } },
  'command.anywhere': { type: 'command', params: { name: 'bagel', match: 'anywhere' } },
  reward: { type: 'reward', params: { id: 'reward-1' } },
  countdown: { type: 'countdown', params: { name: 'break' } },
  timer: { type: 'timer', params: { interval_s: 600 } },
  manual: { type: 'manual', params: {} },
  follow: event('channel.follow'),
  'sub.new': event('channel.subscribe'),
  'sub.new.gifted': event('channel.subscribe', { tier: '2000', is_gift: 'true' }),
  'sub.resub': event('channel.subscription.message'),
  'sub.resub.months': event('channel.subscription.message', { months: '24', streak: '6' }),
  'sub.gift': event('channel.subscription.gift'),
  'sub.gift.amount': event('channel.subscription.gift', { amount: '50', anonymous: 'true' }),
  cheer: event('channel.cheer'),
  'cheer.threshold': event('channel.cheer', { amount: '1000' }),
  raid: event('channel.raid'),
  'raid.threshold': event('channel.raid', { viewers: '100' }),
  'unban.request': event('channel.unban_request.create'),
  'channel.update': event('channel.update'),
  'ad.break': event('channel.ad_break.begin'),
  'stream.online': event('stream.online'),
  'stream.offline': event('stream.offline')
};

const ACTIONS: Record<string, Definition['actions']> = {
  plain: [chat('hello {user}')],
  counters: [
    { type: 'counter_add', params: { name: ' Deaths ', amount: 1 } },
    { type: 'counter_set', params: { name: 'wins', value: 3 } },
    chat('{counter:Deaths} deaths, {counter:streak|0} streak')
  ]
};

function lookup(tree: MessageTree, key: string): string | undefined {
  const value = key.split('.').reduce<unknown>((node, part) => (node as MessageTree | undefined)?.[part], tree);
  return typeof value === 'string' ? value : undefined;
}

function cases(): string[] {
  const english = readConsoleTree('en');
  const lines: string[] = [];
  for (const locale of consoleLocales()) {
    const tree = readConsoleTree(locale);
    const t = (key: string) => lookup(tree, key) ?? lookup(english, key) ?? key;
    const samples = { resubMessage: t(SAMPLE_KEYS.resubMessage), streamTitle: t(SAMPLE_KEYS.streamTitle) };
    for (const [trigger, triggerDef] of Object.entries(TRIGGERS)) {
      for (const [actions, actionDefs] of Object.entries(ACTIONS)) {
        const definition: Definition = { version: 1, trigger: triggerDef, actions: actionDefs };
        const { scenario } = rehearsalInputs(definition, undefined, t as never);
        lines.push(JSON.stringify({ name: `${locale}/${trigger}/${actions}`, samples, definition, scenario }));
      }
    }
  }
  return lines;
}

if (!process.argv.includes('--write')) {
  console.error('Refusing to rewrite the golden. Run: bun scripts/gen-rehearsal-scenarios.ts --write');
  process.exit(1);
}
writeFileSync(GOLDEN, `${cases().join('\n')}\n`);
console.log(`wrote ${GOLDEN}`);
