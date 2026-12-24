// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { describe, expect, test } from 'bun:test';
import { exportFlows, FLOW_FILE_FORMAT, FLOW_FILE_VERSION, planFlowImport, setupGaps, SETUP_LOGIN, type SetupCode, type SetupNote } from './flow-share';
import { SETUP_TEXT } from './flow-setup';
import type { Action, Definition, Params } from './types';

interface Shared {
  definition: Definition;
  notes: SetupNote[];
}

type Text = string;

interface StepCase {
  name: Text;
  type: Text;
  params: Params;
  want: Params;
  code?: SetupCode;
}

const ID = '4815162342';
const NAME = 'realfriend';

function throughExport(...definitions: Definition[]): Shared {
  const { file, report } = exportFlows(definitions.map((definition) => ({ name: 'one', definition })));
  return { definition: file.flows[0]!.definition, notes: report[0]!.setup };
}

function throughImport(...definitions: Definition[]): Shared {
  const flows = definitions.map((definition, i) => ({ ref: `f${i + 1}`, name: 'one', definition }));
  const file = { format: FLOW_FILE_FORMAT, version: FLOW_FILE_VERSION, flows };
  const plan = planFlowImport(JSON.stringify(file), { count: 0, names: [], commands: [], alerts: [] });
  if (!plan.ok) throw new Error(JSON.stringify(plan.issues));
  return { definition: plan.entries[0]!.definition!, notes: plan.entries[0]!.setup };
}

const recipe = (...actions: Action[]): Definition => ({ version: 1, trigger: { type: 'manual', params: {} }, actions });

const target = (name: Text, type: Text, params: Params, want: Params): StepCase => ({ name, type, params, want, code: 'login_target' });
const command = (name: Text, text: Text): StepCase => ({ name, type: 'chat', params: { text }, want: { text: SETUP_TEXT }, code: 'slash_command' });
const kept = (name: Text, type: Text, params: Params): StepCase => ({ name, type, params, want: params });

const steps: StepCase[] = [
  target('a picked viewer', 'mod', { who: 'user', user_id: ID, on: true }, { who: 'login', login: SETUP_LOGIN, on: true }),
  target('a picked viewer with a name', 'vip', { who: 'user', user_id: ID, login: NAME, on: true }, { who: 'login', login: SETUP_LOGIN, on: true }),
  target('a typed name with an id', 'unban', { who: 'login', login: NAME, user_id: ID }, { who: 'login', login: SETUP_LOGIN }),
  target('a typed name', 'raid', { login: NAME }, { login: SETUP_LOGIN }),
  target('a name as a fallback', 'timeout', { login: `{touser|${NAME}}`, seconds: 60 }, { login: SETUP_LOGIN, seconds: 60 }),
  target('a name as an option', 'shoutout', { login: `{choice:${NAME}}` }, { login: SETUP_LOGIN }),
  target('a name beside a nested token', 'shoutout', { login: `{choice:{user},${NAME}}` }, { login: SETUP_LOGIN }),
  target('a name in a branch', 'warn', { login: `{if:args:${NAME}}`, reason: 'spam' }, { login: SETUP_LOGIN, reason: 'spam' }),
  target('a repeated name', 'whisper', { login: `{repeat:1:${NAME}}`, text: 'hi' }, { login: SETUP_LOGIN, text: 'hi' }),
  target('a name in a title lookup', 'mod', { login: `{title:${NAME}}`, on: true }, { login: SETUP_LOGIN, on: true }),
  target('a name inside a game lookup', 'vip', { login: `{game:{choice:${NAME}}}`, on: true }, { login: SETUP_LOGIN, on: true }),
  target('a name in a nested lookup', 'shoutout', { login: `{choice:{followage:${NAME}},{user}}` }, { login: SETUP_LOGIN }),
  target('a name in a check', 'points_add', { login: `{if:user.login=${NAME}::@@}`, amount: 5 }, { login: SETUP_LOGIN, amount: 5 }),
  target('a name looked up in a check', 'points_add', { login: `{if:title:${NAME}::@@}`, amount: 5 }, { login: SETUP_LOGIN, amount: 5 }),
  target('a counter', 'mod', { login: '{counter:x}', on: true }, { login: SETUP_LOGIN, on: true }),
  target('a use count', 'unban', { login: '{count:x}' }, { login: SETUP_LOGIN }),
  target('a balance', 'vip', { login: '{points}', on: true }, { login: SETUP_LOGIN, on: true }),
  target('a watch time beside the viewer', 'shoutout', { login: '{choice:{user},{watchtime}}' }, { login: SETUP_LOGIN }),
  target('a countdown name', 'mod', { login: '{event.name}', on: true }, { login: SETUP_LOGIN, on: true }),
  target('a reward title', 'raid', { login: '{event.reward}' }, { login: SETUP_LOGIN }),
  target('a reward cost', 'unban', { login: '{event.cost}' }, { login: SETUP_LOGIN }),
  kept('a check on a balance', 'shoutout', { login: '{if:points:@:}{user}' }),
  { name: 'the viewer with a leftover id', type: 'ban', params: { who: 'viewer', user_id: ID }, want: { who: 'viewer' } },
  { name: 'the mentioned viewer with a leftover id', type: 'ban', params: { who: 'mention', user_id: ID }, want: { who: 'mention' } },
  { name: 'a token with a leftover id', type: 'points_add', params: { who: 'login', login: '{user}', user_id: ID, amount: 5 }, want: { who: 'login', login: '{user}', amount: 5 } },
  kept('a choice of tokens', 'shoutout', { login: '@{choice:{user},{touser}}' }),
  kept('a typed argument', 'shoutout', { login: '{arg:target}' }),
  kept('a lookup of the viewer', 'shoutout', { login: '{title:{user}}' }),

  command('a verb beside a nested token', '{choice:{user},/pin x}'),
  command('a verb as a fallback', `{args|/shoutout ${NAME}}`),
  command('a verb behind a nested token in a fallback', '{arg:one|{arg:two}/pin x}'),
  command('a verb behind a nested branch in a fallback', '{arg:one|{if:args::hi}/pin x}'),
  command('a verb behind a nested choice in a fallback', '{arg:one|{choice:/,z}pin x}'),
  command('a verb as a nested option', '{choice:{arg:one|a,/pin x},b}'),
  command('a verb in a branch', '{if:args:hi:/pin x}'),
  command('a verb behind a branch', '{if:args::hi}/pin x'),
  command('a verb behind a token', '{arg:one}/pin x'),
  command('a verb on a later line', 'hi\n/announce x'),
  command('a verb cut from its slash', '{if:args:/:z}pin x'),
  { name: 'a verb in a clip reply', type: 'clip', params: { title: '', seconds: 30, reply: `/shoutout ${NAME}` }, want: { title: '', seconds: 30, reply: SETUP_TEXT }, code: 'slash_command' },
  {
    name: 'a verb in a countdown reply',
    type: 'countdown_start',
    params: { name: 'raid', seconds: 60, left_reply: 'soon', ready_reply: '/pin x' },
    want: { name: 'raid', seconds: 60, left_reply: 'soon', ready_reply: SETUP_TEXT },
    code: 'slash_command'
  },
  kept('a score', 'chat', { text: '{var:wins}/{var:losses}' }),
  kept('a score out of ten', 'chat', { text: '{var:wins}/10 wins' }),
  kept('a price', 'chat', { text: 'Only {choice:5,10}/day' }),
  kept('an address', 'chat', { text: '{arg:site|https://example.org/a}' }),
  kept('a verb inside a sentence', 'chat', { text: '{user} /lurk' })
];

const addedNumbers: (StepCase & { scope: Text })[] = [
  { scope: 'channel', ...target('a channel variable', 'mod', { login: '{var:x}', on: true }, { login: SETUP_LOGIN, on: true }) },
  { scope: 'viewer', ...target('a viewer variable', 'vip', { login: '{viewervar:X}', on: true }, { login: SETUP_LOGIN, on: true }) },
  { scope: 'channel', ...target('a variable the viewer picks', 'raid', { login: '{var:{arg:name}}' }, { login: SETUP_LOGIN }) },
  { scope: 'channel', ...target('a variable handed on by a text step', 'points_add', { login: '{local:y}', amount: 5 }, { login: SETUP_LOGIN, amount: 5 }) },
  { scope: 'channel', ...kept('another variable', 'mod', { login: '{var:z}', on: true }) }
];

function expectStep({ definition, notes }: Shared, { type, want, code }: StepCase): void {
  const step = code ? { type, enabled: false, params: want } : { type, params: want };
  const gaps = code ? [{ path: 'actions[0]', code: 'setup_required' }] : [];
  expect({ step: definition.actions![0], gaps: setupGaps(definition), noted: notes.some((note) => note.code === code) }).toEqual({ step, gaps, noted: code !== undefined });
}

interface StoredCase {
  name: Text;
  type: Text;
  params: Params;
  blanked: Text[];
  login: Text;
}

const channelVar = { scope: 'channel', name: 'who', value: NAME };
const stored: StoredCase[] = [
  { name: 'a name in a text step', type: 'text', params: { op: 'lower', input: NAME, save_as: 'who' }, blanked: ['input'], login: '{local:who}' },
  { name: 'a pick from a list of names', type: 'text', params: { op: 'split_pick', input: `alice,${NAME}`, arg1: ',', arg2: 'random', save_as: 'Who' }, blanked: ['input'], login: '@{local:who}' },
  { name: 'a name swapped in', type: 'text', params: { op: 'replace', input: '{args}', arg1: 'me', arg2: NAME, save_as: 'who' }, blanked: ['arg2'], login: '{local:who}' },
  { name: 'a calculated name', type: 'math', params: { expression: ID, save_as: 'who' }, blanked: ['expression'], login: '{local:who}' },
  { name: 'a name in a channel variable', type: 'var_set', params: channelVar, blanked: ['value'], login: '{var:who}' },
  { name: 'a name in a viewer variable', type: 'var_set', params: { ...channelVar, scope: 'viewer' }, blanked: ['value'], login: '{viewervar:WHO}' },
  { name: 'a name looked up for a variable', type: 'var_set', params: { ...channelVar, value: `{title:${NAME}}` }, blanked: ['value'], login: '{var:who}' },
  { name: 'a variable among other options', type: 'var_set', params: channelVar, blanked: ['value'], login: '{choice:{user},{var:who}}' },
  { name: 'a variable the viewer picks', type: 'var_set', params: channelVar, blanked: ['value'], login: '{var:{arg:name}}' },
  { name: 'a counter in a variable', type: 'var_set', params: { ...channelVar, value: '{counter:x}' }, blanked: ['value'], login: '{var:who}' },
  { name: 'a balance in a calculation', type: 'math', params: { expression: '{points}', save_as: 'who' }, blanked: ['expression'], login: '{local:who}' },
  { name: 'a name in the stream title', type: 'set_title', params: { title: NAME }, blanked: ['title'], login: '{title}' },
  { name: 'a name in the stream category', type: 'set_game', params: { game: NAME }, blanked: ['game'], login: '{game}' },
  { name: 'the viewer in a variable', type: 'var_set', params: { ...channelVar, value: '{user}' }, blanked: [], login: '{var:who}' },
  { name: 'typed words in a text step', type: 'text', params: { op: 'replace', input: '{args}', arg1: '@', arg2: '', save_as: 'who' }, blanked: [], login: '{local:who}' },
  { name: 'a variable no step targets', type: 'var_set', params: { scope: 'channel', name: 'mood', value: 'happy' }, blanked: [], login: '{var:who}' },
  { name: 'a channel variable beside a viewer one', type: 'var_set', params: { ...channelVar, value: 'happy' }, blanked: [], login: '{viewervar:who}' }
];

const comparisons: { name: Text; params: Params; blanked?: Text }[] = [
  { name: 'a fixed id', params: { left: '{user.id}', op: 'eq', right: ID }, blanked: 'right' },
  { name: 'a fixed name first', params: { left: NAME, op: 'ne', right: '@{touser}' }, blanked: 'left' },
  { name: 'a fixed name against a nested viewer', params: { left: '{choice:{event.login}}', op: 'starts', right: NAME }, blanked: 'right' },
  { name: 'a tier', params: { left: '{event.tier}', op: 'eq', right: '1000' } },
  { name: 'two viewers', params: { left: '{user}', op: 'eq', right: '{touser}' } },
  { name: 'no viewer', params: { left: '{user}', op: 'ne', right: '' } },
  { name: 'a balance', params: { left: '{points:{user}}', op: 'gte', right: '100' } }
];

for (const [way, share] of Object.entries({ export: throughExport, import: throughImport })) {
  describe(way, () => {
    test.each(steps)('$type: $name', (step) => expectStep(share(recipe({ type: step.type, params: step.params })), step));

    test.each(addedNumbers)('$type: $name waits only when a number was added to it', ({ scope, ...step }) => {
      const handed = { type: 'text', params: { op: 'trim', input: '{var:x}', save_as: 'y' } };
      const add = { type: 'var_add', params: { scope, name: 'x', amount: Number(ID) } };
      expectStep(share(recipe({ type: step.type, params: step.params }, handed), recipe(add)), step);
    });

    test.each(stored)('$type: $name waits only when a step targets it', ({ type, params, blanked, login }) => {
      const store = { type, params };
      const mod = { type: 'mod', params: { login, on: true } };
      const cleared = { ...params, ...Object.fromEntries(blanked.map((key) => [key, SETUP_LOGIN])) };
      const step = blanked.length > 0 ? { type, enabled: false, params: cleared } : store;
      const gaps = blanked.map(() => ({ path: 'actions[0]', code: 'setup_required' }));
      const noted = blanked.map((key) => `actions[0].params.${key}`);
      const seen = ({ definition, notes }: Shared) => ({
        step: definition.actions![0],
        gaps: setupGaps(definition),
        noted: notes.filter(({ code }) => code === 'login_target').map(({ path }) => path)
      });
      expect(seen(share(recipe(store, mod)))).toEqual({ step, gaps, noted });
      expect(seen(share(recipe(store), recipe(mod)))).toEqual({ step, gaps, noted });
    });

    test('names handed from step to step wait for the owner', () => {
      const first = { type: 'text', params: { op: 'trim', input: NAME, save_as: 'first' } };
      const { definition } = share(
        recipe(
          { type: 'if', params: { condition: { type: 'live', params: { state: 'live' } }, then: [first] } },
          { type: 'var_set', params: { scope: 'channel', name: 'second', value: '{local:first}' } },
          { type: 'mod', params: { login: '{var:second}', on: true } }
        )
      );
      expect(setupGaps(definition)).toEqual([{ path: 'actions[0].params.then[0]', code: 'setup_required' }]);
      expect(JSON.stringify(definition)).not.toContain(NAME);
    });

    test.each(comparisons)('comparing $name waits only when it picks one viewer', ({ params, blanked }) => {
      const compare = { type: 'compare', params };
      const branch = { type: 'if', params: { condition: compare, then: [{ type: 'chat', params: { text: 'hi' } }] } };
      const { definition, notes } = share({ ...recipe(branch), conditions: [compare] });
      const cleared = { type: 'compare', params: blanked ? { ...params, [blanked]: SETUP_LOGIN } : params };
      const paths = blanked ? ['conditions[0]', 'actions[0].params.condition'] : [];
      const waiting = blanked ? ['conditions[0]', 'actions[0]'] : [];
      expect([definition.conditions![0], definition.actions![0]!.params!.condition]).toEqual([cleared, cleared]);
      expect(notes).toEqual(paths.map((path) => ({ code: 'users_list', path })));
      expect(setupGaps(definition)).toEqual(waiting.map((path) => ({ path, code: 'setup_required' })));
    });

    test('an empty branch leaves the other recipes importable', () => {
      const empty = { type: 'parallel', params: { branches: [null, null] } };
      const { definition } = share(recipe({ type: 'raid', params: { login: NAME } }), recipe(empty));
      expect(definition.actions).toEqual([{ type: 'raid', enabled: false, params: { login: SETUP_LOGIN } }]);
    });

    test('time left replies never run a chat command', () => {
      const cooldown = { global_s: 60, left_command: '!timeleft', ready_reply: 'go {user}' };
      const { definition, notes } = share({
        version: 1,
        trigger: { type: 'command', params: { name: '!hug' } },
        conditions: [{ type: 'cooldown', params: { ...cooldown, left_reply: `/shoutout ${NAME}` } }],
        actions: [{ type: 'chat', params: { text: 'hi' } }]
      });
      expect(definition.conditions).toEqual([{ type: 'cooldown', params: cooldown }]);
      expect(notes.map((note) => note.code)).toContain('slash_command');
    });
  });
}
