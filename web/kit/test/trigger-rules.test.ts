// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

import { expect, test } from 'bun:test';
import { createDiscardGuard } from '@bagel/ui/svelte/discard-guard';
import {
  parseRules,
  serializeRules,
  TriggerRules,
  type Rule,
  type RuleHost,
  type RuleOutcome
} from '../../dashboard/resources/js/lib/components/modules/trigger-rules.svelte';

type Answer = [phrase: string, response: string];

const list = (...answers: Answer[]): Rule[] =>
  answers.map(([phrase, response]) => ({ phrase, response, match: 'word', enabled: true }));

const hi: Answer = ['hi', 'hello there'];
const lurk: Answer = ['lurk', 'enjoy the lurk'];
const raid: Answer = ['raid', 'welcome raiders'];

function triggersPage(...answers: Answer[]) {
  let stored = list(...answers);
  let elsewhere: Rule[] | null = null;
  let refusals = 0;
  const status: Record<string, string> = {};
  const discard = createDiscardGuard(() => rules.dirty());
  const host: RuleHost = {
    expanded: null,
    editMessage: '',
    busy: false,
    locked: false,
    text: {
      newRule: () => '',
      match: () => '',
      event: () => '',
      saveFailed: () => '',
      couldNotToggle: () => '',
      saved: () => ''
    },
    guard: discard.guard,
    cancelGuard: discard.cancel,
    closeInspector: () => host.doClose(),
    doClose: () => {
      host.expanded = null;
      rules.index = null;
    },
    setSaving: (key) => void (status[key] = 'saving'),
    clearStatus: (key) => void (status[key] = 'idle'),
    clearRuleStatuses: () => {
      for (const key of Object.keys(status)) status[key] = 'idle';
    },
    ackSaved: (key) => void (status[key] = 'saved'),
    flagError: (key) => void (status[key] = 'error'),
    persist: async (serialized) => {
      if (refusals > 0) {
        refusals -= 1;
        return 'failed';
      }
      if (!elsewhere) {
        stored = parseRules(serialized);
        return 'saved';
      }
      stored = elsewhere;
      elsewhere = null;
      rules.reset(serializeRules(stored));
      return 'conflict';
    }
  };
  const rules = new TriggerRules(serializeRules(stored), host);
  return {
    discard,
    host,
    rules,
    status,
    refuse: (times: number) => void (refusals = times),
    stored: () => stored,
    changeElsewhere: (...next: Answer[]) => {
      elsewhere = list(...next);
    }
  };
}

test.each<{ name: string; before: Answer[]; open: number; after: Answer[]; want: Answer[] }>([
  {
    name: 'moves up with its trigger',
    before: [hi, lurk, raid], open: 1, after: [lurk, raid],
    want: [['lurk', 'typed'], raid]
  },
  {
    name: 'still saves when its trigger becomes the only one',
    before: [hi, lurk], open: 1, after: [lurk],
    want: [['lurk', 'typed']]
  },
  {
    name: 'follows a trigger whose answer changed',
    before: [hi, lurk], open: 1, after: [['lurk', 'see you soon']],
    want: [['lurk', 'typed']]
  },
  {
    name: 'adds its trigger back when it was removed',
    before: [hi, lurk, raid], open: 1, after: [hi, raid],
    want: [hi, raid, ['lurk', 'typed']]
  },
  {
    name: 'tells two triggers with the same phrase apart',
    before: [hi, lurk, ['lurk', 'see you soon']], open: 2, after: [lurk, ['lurk', 'see you soon']],
    want: [lurk, ['lurk', 'typed']]
  },
  {
    name: 'leaves the other trigger with the same phrase alone',
    before: [lurk, ['lurk', 'see you soon']], open: 1, after: [lurk],
    want: [lurk, ['lurk', 'typed']]
  }
])('an open trigger $name after the list changed elsewhere', async ({ before, open, after, want }) => {
  const page = triggersPage(...before);
  page.rules.open(open);
  page.host.editMessage = 'typed';
  page.changeElsewhere(...after);
  await page.rules.save();
  await page.rules.save();
  expect(page.stored()).toEqual(list(...want));
});

test('deleting an open trigger is confirmed again once the list changed elsewhere', async () => {
  const page = triggersPage(hi, lurk, raid);
  page.rules.open(1);
  page.rules.askDelete();
  page.rules.reset(serializeRules(list(lurk, raid)));
  expect(page.rules.deleteIndex).toBeNull();
  page.rules.askDelete();
  page.rules.confirmDelete();
  await Bun.sleep(0);
  expect(page.stored()).toEqual(list(raid));
});

test('leaving an edited trigger is confirmed again once the list changed elsewhere', () => {
  const page = triggersPage(hi, lurk, raid);
  page.rules.open(1);
  page.host.editMessage = 'typed';
  page.rules.open(2);
  page.rules.reset(serializeRules(list(lurk, raid)));
  expect(page.discard.open).toBe(false);
  page.discard.confirm();
  expect([page.rules.phrase, page.host.editMessage]).toEqual(['lurk', 'typed']);
  page.rules.open(1);
  page.discard.confirm();
  expect(page.rules.phrase).toBe('raid');
});

test('another trigger opens once the delete is saved', async () => {
  const page = triggersPage(hi, lurk, raid);
  page.rules.open(0);
  page.rules.askDelete();
  page.rules.confirmDelete();
  page.rules.open(1);
  await Bun.sleep(0);
  expect(page.host.expanded).toBeNull();
  page.rules.open(1);
  expect(page.rules.phrase).toBe('raid');
});

test('a new trigger stays open until it is saved', async () => {
  const page = triggersPage(hi);
  page.rules.add();
  page.rules.phrase = 'lurk';
  page.host.editMessage = 'enjoy the lurk';
  const saving = page.rules.save();
  page.rules.add();
  await saving;
  expect([page.rules.index, page.rules.phrase]).toEqual([1, 'lurk']);
  expect(page.stored()).toEqual(list(hi, lurk));
  expect(page.status).toEqual({ 'rule:new': 'idle', 'rule:1': 'saved' });
});

test('a deleted trigger leaves no save message on the row that takes its place', async () => {
  const page = triggersPage(hi, lurk);
  page.rules.open(0);
  page.rules.askDelete();
  page.rules.confirmDelete();
  await Bun.sleep(0);
  expect(page.rules.rules).toEqual(list(lurk));
  expect(page.status).toEqual({ 'rule:0': 'idle' });
});

test('a deleted trigger clears the save messages of the rows that move up', async () => {
  const page = triggersPage(hi, lurk, raid);
  page.status['rule:1'] = 'saved';
  page.rules.open(0);
  page.rules.askDelete();
  page.rules.confirmDelete();
  await Bun.sleep(0);
  expect(page.status).toEqual({ 'rule:0': 'idle', 'rule:1': 'idle' });
});

test('a list changed elsewhere leaves no save message on its rows', async () => {
  const page = triggersPage(hi, lurk);
  page.changeElsewhere(lurk);
  await page.rules.toggle(0);
  expect(page.status).toEqual({ 'rule:0': 'idle' });
});

test.each([1, 2])('a switch refused %d time(s) goes back to its saved position', async (times) => {
  const page = triggersPage(hi, lurk);
  page.refuse(times);
  await Promise.all(Array.from({ length: times }, () => page.rules.toggle(0)));
  expect(page.rules.rules).toEqual(list(hi, lurk));
});

test('an open trigger keeps its row when its switch meets a changed list', async () => {
  const see: Answer = ['lurk', 'see you soon'];
  const page = triggersPage(hi, lurk, see);
  page.rules.open(2);
  page.changeElsewhere(lurk, see);
  await page.rules.toggle(2);
  expect([page.rules.index, page.host.expanded]).toEqual([1, 'rule:1']);
  expect(page.rules.rules).toEqual(list(lurk, see));
});

test('a refused switch is not stored by the next save', async () => {
  const page = triggersPage(hi, lurk);
  page.refuse(1);
  await Promise.all([page.rules.toggle(0), page.rules.toggle(1)]);
  expect(page.stored().map((rule) => rule.enabled)).toEqual([true, false]);
  expect(page.rules.rules).toEqual(page.stored());
});

test('a save waits for the switch before it and keeps it', async () => {
  const page = triggersPage(hi, lurk);
  page.rules.open(1);
  page.host.editMessage = 'typed';
  await Promise.all([page.rules.toggle(1), page.rules.save()]);
  expect(page.stored()).toEqual([...list(hi), { ...list(['lurk', 'typed'])[0], enabled: false }]);
  expect(page.rules.rules).toEqual(page.stored());
});

test('a refused switch goes back when the next one meets a conflict', async () => {
  const page = triggersPage(hi, lurk);
  const answers: RuleOutcome[] = ['failed', 'conflict'];
  page.host.persist = async () => answers.shift() ?? 'saved';
  await Promise.all([page.rules.toggle(0), page.rules.toggle(1)]);
  expect(page.rules.rules).toEqual(list(hi, lurk));
});

test('a switch moves before its save is answered', async () => {
  const page = triggersPage(hi, lurk);
  const saving = page.rules.toggle(0);
  expect(page.rules.rules[0].enabled).toBe(false);
  await saving;
  expect(page.stored()[0].enabled).toBe(false);
});
